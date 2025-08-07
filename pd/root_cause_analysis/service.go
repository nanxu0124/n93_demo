package root_cause_analysis

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"
	"time"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pd/common"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/ccfos/nightingale/v6/pkg/tplx"
	"github.com/toolkits/pkg/logger"
)

// Service 根因分析服务
type Service struct {
	ctx        *ctx.Context
	config     *Config
	httpClient *common.HTTPClient
}

// ChatCompletionRequest 聊天完成请求
type ChatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// Message AI对话消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse 聊天完成响应
type ChatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

// NewService 创建根因分析服务
func NewService(ctx *ctx.Context, config *Config) (*Service, error) {
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %v", err)
	}

	var httpClient *common.HTTPClient
	if config.Enabled {
		httpClient = common.NewHTTPClient(&config.HTTPClient)
	}

	return &Service{
		ctx:        ctx,
		config:     config,
		httpClient: httpClient,
	}, nil
}

// ProcessRootCauseAnalysis 处理根因分析
func (s *Service) ProcessRootCauseAnalysis(secondaryAggr *models.AlertSecondaryAggregation) (*models.RCATask, error) {
	if !s.config.Enabled {
		return nil, fmt.Errorf("root cause analysis is disabled")
	}

	logger.Infof("Starting root cause analysis for aggrId: %d, secondaryAggrId: %d", 
		secondaryAggr.AggrId, secondaryAggr.SecondaryAggrId)

	// 创建根因分析任务
	task, err := s.createRCATask(secondaryAggr)
	if err != nil {
		return nil, fmt.Errorf("failed to create RCA task: %v", err)
	}

	// 异步执行根因分析
	go s.executeRootCauseAnalysis(task, secondaryAggr)

	return task, nil
}

// createRCATask 创建根因分析任务
func (s *Service) createRCATask(secondaryAggr *models.AlertSecondaryAggregation) (*models.RCATask, error) {
	taskId := time.Now().UnixNano()
	
	requestParamsMap := map[string]interface{}{
		"analysis_depth": s.config.AnalysisDepth,
		"model_name":     s.config.ModelName,
		"max_tokens":     s.config.MaxTokens,
		"temperature":    s.config.Temperature,
	}
	
	requestParamsJSON, _ := json.Marshal(requestParamsMap)
	
	task := &models.RCATask{
		TaskId:          taskId,
		AggrId:          secondaryAggr.AggrId,
		SecondaryAggrId: secondaryAggr.SecondaryAggrId,
		TaskType:        "root_cause_analysis",
		Status:          1, // 进行中
		AIModelName:     s.config.ModelName,
		RequestParams:   requestParamsJSON,
	}

	if err := models.RCATaskCreate(s.ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

// executeRootCauseAnalysis 执行根因分析
func (s *Service) executeRootCauseAnalysis(task *models.RCATask, secondaryAggr *models.AlertSecondaryAggregation) {
	startTime := time.Now()
	
	// 更新任务开始时间
	task.Update(s.ctx, map[string]interface{}{
		"start_at": startTime.Unix(),
	})

	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("Root cause analysis panic: %v", r)
			s.handleTaskError(task, fmt.Sprintf("Analysis panic: %v", r))
		}
	}()

	// 1. 获取告警事件详情
	events, err := models.AlertCurEventGetByIds(s.ctx, secondaryAggr.EventIdList)
	if err != nil {
		s.handleTaskError(task, fmt.Sprintf("Failed to get events: %v", err))
		return
	}

	if len(events) == 0 {
		s.handleTaskError(task, "No events found for analysis")
		return
	}

	// 2. 准备分析请求
	request := &common.AnalysisRequest{
		TaskId:          task.TaskId,
		AggrId:          task.AggrId,
		SecondaryAggrId: task.SecondaryAggrId,
		Events:          events,
		AnalysisDepth:   s.config.AnalysisDepth,
		SystemContext: map[string]interface{}{
			"timestamp":    time.Now().Unix(),
			"events_count": len(events),
			"aggr_ids":     secondaryAggr.AggrIdList,
		},
	}

	// 3. 调用AI模型进行根因分析
	response, err := s.callAIForRootCauseAnalysis(request)
	if err != nil {
		s.handleTaskError(task, fmt.Sprintf("AI analysis failed: %v", err))
		return
	}

	// 4. 保存分析结果
	s.saveAnalysisResult(task, response, startTime)
}

// callAIForRootCauseAnalysis 调用AI模型进行根因分析
func (s *Service) callAIForRootCauseAnalysis(request *common.AnalysisRequest) (*common.AnalysisResponse, error) {
	// 1. 准备提示词模板
	promptContent, err := s.preparePrompt(request)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare prompt: %v", err)
	}

	// 2. 构建聊天请求
	chatRequest := &ChatCompletionRequest{
		Model: s.config.ModelName,
		Messages: []Message{
			{
				Role:    "system",
				Content: "You are an expert in IT system root cause analysis. Analyze the provided alert events and provide detailed root cause analysis with actionable recommendations.",
			},
			{
				Role:    "user",
				Content: promptContent,
			},
		},
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
	}

	// 3. 发送请求并解析响应
	aiResponse, err := s.sendChatRequest(chatRequest)
	if err != nil {
		return nil, err
	}

	// 4. 解析AI响应为结构化数据
	response, err := s.parseAIResponse(aiResponse, request.TaskId)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// preparePrompt 准备提示词
func (s *Service) preparePrompt(request *common.AnalysisRequest) (string, error) {
	var defs = []string{
		"{{$request := .}}",
	}

	text := strings.Join(append(defs, s.config.PromptTemplate), "")
	t, err := template.New("rca_prompt").Funcs(template.FuncMap(tplx.TemplateFuncMap)).Parse(text)
	if err != nil {
		return "", fmt.Errorf("failed to parse prompt template: %v", err)
	}

	var body bytes.Buffer
	err = t.Execute(&body, request)
	if err != nil {
		return "", fmt.Errorf("failed to execute prompt template: %v", err)
	}

	return body.String(), nil
}

// sendChatRequest 发送聊天请求
func (s *Service) sendChatRequest(request *ChatCompletionRequest) (string, error) {
	response, err := s.httpClient.PostJSON("", request)
	if err != nil {
		return "", err
	}

	if !response.Success {
		return "", fmt.Errorf("AI service returned error: %s", response.ErrorMessage)
	}

	// 解析聊天响应
	var chatResp ChatCompletionResponse
	respBytes, _ := json.Marshal(response.Data)
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", fmt.Errorf("failed to parse AI response: %v", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from AI model")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// parseAIResponse 解析AI响应
func (s *Service) parseAIResponse(aiResponse string, taskId int64) (*common.AnalysisResponse, error) {
	response := &common.AnalysisResponse{
		Success:         true,
		TaskId:          taskId,
		Summary:         aiResponse,
		ConfidenceScore: 0.8,
		AnalysisMethod:  "AI-powered pattern analysis",
		ProcessingTime:  time.Now().UnixMilli(),
		ModelVersion:    s.config.ModelName,
	}

	// 尝试解析JSON格式的AI响应
	var structuredResp struct {
		RootCauses      []common.RootCause      `json:"root_causes"`
		Recommendations []common.Recommendation `json:"recommendations"`
		Summary         string                  `json:"summary"`
		ConfidenceScore float64                 `json:"confidence_score"`
		AnalysisMethod  string                  `json:"analysis_method"`
	}

	if err := json.Unmarshal([]byte(aiResponse), &structuredResp); err == nil {
		// 成功解析结构化响应
		response.RootCauses = structuredResp.RootCauses
		response.Recommendations = structuredResp.Recommendations
		if structuredResp.Summary != "" {
			response.Summary = structuredResp.Summary
		}
		if structuredResp.ConfidenceScore > 0 {
			response.ConfidenceScore = structuredResp.ConfidenceScore
		}
		if structuredResp.AnalysisMethod != "" {
			response.AnalysisMethod = structuredResp.AnalysisMethod
		}
	} else {
		// 无法解析为结构化数据，使用原始文本
		logger.Warningf("Failed to parse structured AI response, using raw text: %v", err)
	}

	return response, nil
}

// saveAnalysisResult 保存分析结果
func (s *Service) saveAnalysisResult(task *models.RCATask, response *common.AnalysisResponse, startTime time.Time) {
	endTime := time.Now()
	processingTime := endTime.Sub(startTime).Milliseconds()

	result := map[string]interface{}{
		"root_causes":      response.RootCauses,
		"summary":          response.Summary,
		"recommendations":  response.Recommendations,
		"confidence_score": response.ConfidenceScore,
		"analysis_method":  response.AnalysisMethod,
		"model_version":    response.ModelVersion,
	}

	resultJSON, _ := json.Marshal(result)

	// 完成任务
	task.Update(s.ctx, map[string]interface{}{
		"status":          2, // 完成
		"result":          resultJSON,
		"processing_time": processingTime,
		"end_at":          endTime.Unix(),
	})

	logger.Infof("Root cause analysis completed for task %d, processing time: %dms", 
		task.TaskId, processingTime)
}

// handleTaskError 处理任务错误
func (s *Service) handleTaskError(task *models.RCATask, errorMessage string) {
	logger.Errorf("RCA task %d failed: %s", task.TaskId, errorMessage)
	
	task.Update(s.ctx, map[string]interface{}{
		"status":        3, // 失败
		"error_message": errorMessage,
		"end_at":        time.Now().Unix(),
	})
}

// GetRootCauseAnalysisResult 获取根因分析结果
func (s *Service) GetRootCauseAnalysisResult(taskId int64) (*models.RCATask, error) {
	return models.RCATaskGet(s.ctx, taskId)
}

// Close 关闭服务
func (s *Service) Close() error {
	if s.httpClient != nil {
		return s.httpClient.Close()
	}
	return nil
}
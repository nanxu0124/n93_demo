package rca

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"text/template"
	"time"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/ccfos/nightingale/v6/pkg/tplx"
	"github.com/google/uuid"
	"github.com/toolkits/pkg/logger"
)

// RootCauseAnalysisConfig 根因分析配置
type RootCauseAnalysisConfig struct {
	Enabled        bool    `json:"enabled"`
	AIModelURL     string  `json:"ai_model_url"`
	APIKey         string  `json:"api_key"`
	ModelName      string  `json:"model_name"`
	PromptTemplate string  `json:"prompt_template"`
	Timeout        int     `json:"timeout"`     // 超时时间（毫秒）
	MaxRetries     int     `json:"max_retries"` // 最大重试次数
	SkipSSLVerify  bool    `json:"skip_ssl_verify"`
	Proxy          string  `json:"proxy"`
	MaxTokens      int     `json:"max_tokens"`  // 最大token数
	Temperature    float64 `json:"temperature"` // 温度参数
}

// RootCauseAnalysisService 根因分析服务
type RootCauseAnalysisService struct {
	config *RootCauseAnalysisConfig
	client *http.Client
	ctx    *ctx.Context
}

// RootCauseAnalysisRequest 根因分析请求
type RootCauseAnalysisRequest struct {
	TaskId          string                  `json:"task_id"`
	AggrId          string                  `json:"aggr_id"`
	SecondaryAggrId string                  `json:"secondary_aggr_id"`
	Events          []*models.AlertCurEvent `json:"events"`
	SecondaryGroups []AggregatedGroup       `json:"secondary_groups"`
	SystemContext   map[string]interface{}  `json:"system_context"`
	AnalysisDepth   string                  `json:"analysis_depth"` // shallow, deep, comprehensive
}

// RootCauseAnalysisResponse 根因分析响应
type RootCauseAnalysisResponse struct {
	Success         bool             `json:"success"`
	TaskId          string           `json:"task_id"`
	RootCauses      []RootCause      `json:"root_causes"`
	Summary         string           `json:"summary"`
	Recommendations []Recommendation `json:"recommendations"`
	ConfidenceScore float64          `json:"confidence_score"`
	AnalysisMethod  string           `json:"analysis_method"`
	ErrorMessage    string           `json:"error_message"`
	ProcessingTime  int64            `json:"processing_time"`
	ModelVersion    string           `json:"model_version"`
}

// RootCause 根因信息
type RootCause struct {
	Id          string          `json:"id"`
	Type        string          `json:"type"`        // infrastructure, application, network, dependency
	Component   string          `json:"component"`   // 组件名称
	Description string          `json:"description"` // 根因描述
	Evidence    []string        `json:"evidence"`    // 证据列表
	Confidence  float64         `json:"confidence"`  // 置信度
	Impact      string          `json:"impact"`      // 影响范围
	Timeline    []TimelineEvent `json:"timeline"`    // 时间线
}

// Recommendation 建议
type Recommendation struct {
	Id          string   `json:"id"`
	Type        string   `json:"type"`        // immediate, short_term, long_term
	Priority    string   `json:"priority"`    // high, medium, low
	Action      string   `json:"action"`      // 建议操作
	Description string   `json:"description"` // 详细描述
	Steps       []string `json:"steps"`       // 执行步骤
	Resources   []string `json:"resources"`   // 所需资源
}

// TimelineEvent 时间线事件
type TimelineEvent struct {
	Timestamp   int64  `json:"timestamp"`
	Event       string `json:"event"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
}

// Message AI对话消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionRequest 聊天完成请求
type ChatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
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

// NewRootCauseAnalysisService 创建根因分析服务
func NewRootCauseAnalysisService(ctx *ctx.Context, config *RootCauseAnalysisConfig) *RootCauseAnalysisService {
	service := &RootCauseAnalysisService{
		config: config,
		ctx:    ctx,
	}
	service.initHTTPClient()
	return service
}

// initHTTPClient 初始化HTTP客户端
func (r *RootCauseAnalysisService) initHTTPClient() {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: r.config.SkipSSLVerify},
	}

	if r.config.Proxy != "" {
		proxyURL, err := url.Parse(r.config.Proxy)
		if err != nil {
			logger.Errorf("Failed to parse proxy url: %v", err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	r.client = &http.Client{
		Timeout:   time.Duration(r.config.Timeout) * time.Millisecond,
		Transport: transport,
	}
}

// ProcessRootCauseAnalysis 处理根因分析
func (r *RootCauseAnalysisService) ProcessRootCauseAnalysis(secondaryAggr *models.AlertSecondaryAggregation) (*models.RCATask, error) {
	// TODO: 实现根因分析的核心逻辑
	// 1. 创建根因分析任务
	requestParamsMap := make(map[string]interface{})
	requestParamsMap["analysis_depth"] = "comprehensive"
	requestParamsMap["model_name"] = r.config.ModelName
	
	requestParamsJSON, _ := json.Marshal(requestParamsMap)
	
	task := &models.RCATask{
		TaskId:          uuid.New().String(),
		AggrId:          secondaryAggr.AggrId,
		SecondaryAggrId: secondaryAggr.SecondaryAggrId,
		TaskType:        "root_cause_analysis",
		Status:          1, // 进行中
		Progress:        0,
		AIModelName:     r.config.ModelName,
		RequestParams:   requestParamsJSON,
	}

	err := models.RCATaskCreate(r.ctx, task)
	if err != nil {
		return nil, fmt.Errorf("failed to create RCA task: %v", err)
	}

	// TODO: 2. 异步执行根因分析
	go r.executeRootCauseAnalysis(task, secondaryAggr)

	return task, nil
}

// executeRootCauseAnalysis 执行根因分析
func (r *RootCauseAnalysisService) executeRootCauseAnalysis(task *models.RCATask, secondaryAggr *models.AlertSecondaryAggregation) {
	startTime := time.Now()

	// 更新任务状态为进行中
	task.Update(r.ctx, map[string]interface{}{
		"status":   1,
		"start_at": startTime.Unix(),
		"progress": 10,
	})

	// TODO: 1. 获取告警事件详情
	events, err := models.AlertCurEventGetByIds(r.ctx, secondaryAggr.EventIdList)
	if err != nil {
		r.handleTaskError(task, fmt.Sprintf("Failed to get events: %v", err))
		return
	}

	task.Update(r.ctx, map[string]interface{}{"progress": 30})

	// TODO: 2. 准备分析请求
	request := &RootCauseAnalysisRequest{
		TaskId:          task.TaskId,
		AggrId:          task.AggrId,
		SecondaryAggrId: task.SecondaryAggrId,
		Events:          events,
		AnalysisDepth:   "comprehensive",
		SystemContext: map[string]interface{}{
			"timestamp":    time.Now().Unix(),
			"events_count": len(events),
		},
	}

	// 从二级收敛结果中提取聚合组信息
	var rootCauseMap map[string]interface{}
	if err := json.Unmarshal(secondaryAggr.RootCauseAnalysis, &rootCauseMap); err == nil {
		if groups, ok := rootCauseMap["groups"]; ok {
			if groupsData, err := json.Marshal(groups); err == nil {
				var aggregatedGroups []AggregatedGroup
				if err := json.Unmarshal(groupsData, &aggregatedGroups); err == nil {
					request.SecondaryGroups = aggregatedGroups
				}
			}
		}
	}

	task.Update(r.ctx, map[string]interface{}{"progress": 50})

	// TODO: 3. 调用AI模型进行根因分析
	response, err := r.callAIForRootCauseAnalysis(request)
	if err != nil {
		r.handleTaskError(task, fmt.Sprintf("AI analysis failed: %v", err))
		return
	}

	task.Update(r.ctx, map[string]interface{}{"progress": 80})

	// TODO: 4. 保存分析结果
	result := map[string]interface{}{
		"root_causes":      response.RootCauses,
		"summary":          response.Summary,
		"recommendations":  response.Recommendations,
		"confidence_score": response.ConfidenceScore,
		"analysis_method":  response.AnalysisMethod,
		"model_version":    response.ModelVersion,
	}

	endTime := time.Now()
	processingTime := endTime.Sub(startTime).Milliseconds()

	// 完成任务
	task.Update(r.ctx, map[string]interface{}{
		"status":          2, // 完成
		"progress":        100,
		"result":          result,
		"processing_time": processingTime,
		"end_at":          endTime.Unix(),
	})

	logger.Infof("Root cause analysis completed for task %s, processing time: %dms",
		task.TaskId, processingTime)
}

// callAIForRootCauseAnalysis 调用AI模型进行根因分析
func (r *RootCauseAnalysisService) callAIForRootCauseAnalysis(request *RootCauseAnalysisRequest) (*RootCauseAnalysisResponse, error) {
	// TODO: 实现调用AI模型的具体逻辑
	// 1. 准备提示词模板
	promptContent, err := r.preparePrompt(request)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare prompt: %v", err)
	}

	// TODO: 2. 构建聊天请求
	chatRequest := &ChatCompletionRequest{
		Model: r.config.ModelName,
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
		MaxTokens:   r.config.MaxTokens,
		Temperature: r.config.Temperature,
	}

	// TODO: 3. 发送请求并解析响应
	aiResponse, err := r.sendChatRequest(chatRequest)
	if err != nil {
		return nil, err
	}

	// TODO: 4. 解析AI响应为结构化数据
	response, err := r.parseAIResponse(aiResponse, request.TaskId)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// preparePrompt 准备提示词
func (r *RootCauseAnalysisService) preparePrompt(request *RootCauseAnalysisRequest) (string, error) {
	// TODO: 实现提示词模板渲染
	// 使用Go template渲染提示词模板

	var defs = []string{
		"{{$request := .}}",
	}

	text := strings.Join(append(defs, r.config.PromptTemplate), "")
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
func (r *RootCauseAnalysisService) sendChatRequest(request *ChatCompletionRequest) (string, error) {
	// TODO: 实现HTTP请求发送逻辑
	// 参考aisummary包的实现
	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", r.config.AIModelURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+r.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var chatResp ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %v", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from AI model")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// parseAIResponse 解析AI响应
func (r *RootCauseAnalysisService) parseAIResponse(aiResponse, taskId string) (*RootCauseAnalysisResponse, error) {
	// TODO: 实现AI响应解析逻辑
	// 尝试将AI的文本响应解析为结构化数据
	// 如果解析失败，至少保留原始文本作为摘要

	response := &RootCauseAnalysisResponse{
		Success:         true,
		TaskId:          taskId,
		Summary:         aiResponse,
		ConfidenceScore: 0.8,
		AnalysisMethod:  "AI-powered analysis",
		ProcessingTime:  time.Now().UnixMilli(),
		ModelVersion:    r.config.ModelName,
	}

	// TODO: 尝试从AI响应中提取结构化信息
	// 这里可以使用正则表达式或其他方法解析AI返回的文本
	// 例如查找根因、建议等关键信息

	return response, nil
}

// handleTaskError 处理任务错误
func (r *RootCauseAnalysisService) handleTaskError(task *models.RCATask, errorMessage string) {
	logger.Errorf("RCA task %s failed: %s", task.TaskId, errorMessage)

	task.Update(r.ctx, map[string]interface{}{
		"status":        3, // 失败
		"error_message": errorMessage,
		"end_at":        time.Now().Unix(),
	})
}

// GetRootCauseAnalysisResult 获取根因分析结果
func (r *RootCauseAnalysisService) GetRootCauseAnalysisResult(taskId string) (*models.RCATask, error) {
	// TODO: 实现获取根因分析结果的逻辑
	return models.RCATaskGet(r.ctx, taskId)
}

package rca

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/google/uuid"
	"github.com/toolkits/pkg/logger"
)

// SecondaryAggregationConfig 二级收敛配置
type SecondaryAggregationConfig struct {
	Enabled       bool   `json:"enabled"`
	AIModelURL    string `json:"ai_model_url"`
	APIKey        string `json:"api_key"`
	ModelName     string `json:"model_name"`
	Timeout       int    `json:"timeout"`     // 超时时间（毫秒）
	MaxRetries    int    `json:"max_retries"` // 最大重试次数
	SkipSSLVerify bool   `json:"skip_ssl_verify"`
	Proxy         string `json:"proxy"`
}

// SecondaryAggregationService 二级收敛服务
type SecondaryAggregationService struct {
	config *SecondaryAggregationConfig
	client *http.Client
	ctx    *ctx.Context
}

// SecondaryAggregationRequest AI二级收敛请求
type SecondaryAggregationRequest struct {
	AggrId      string                  `json:"aggr_id"`
	Events      []*models.AlertCurEvent `json:"events"`
	RuleContext map[string]interface{}  `json:"rule_context"`
	TimeWindow  int64                   `json:"time_window"` // 时间窗口（秒）
	Threshold   float64                 `json:"threshold"`   // 相似度阈值
}

// SecondaryAggregationResponse AI二级收敛响应
type SecondaryAggregationResponse struct {
	Success          bool              `json:"success"`
	AggregatedGroups []AggregatedGroup `json:"aggregated_groups"`
	ErrorMessage     string            `json:"error_message"`
	ProcessingTime   int64             `json:"processing_time"`
	ModelVersion     string            `json:"model_version"`
}

// AggregatedGroup 聚合组
type AggregatedGroup struct {
	GroupId        string   `json:"group_id"`
	EventIds       []int64  `json:"event_ids"`
	Reason         string   `json:"reason"`          // 聚合原因
	Confidence     float64  `json:"confidence"`      // 置信度
	CommonPatterns []string `json:"common_patterns"` // 共同模式
}

// NewSecondaryAggregationService 创建二级收敛服务
func NewSecondaryAggregationService(ctx *ctx.Context, config *SecondaryAggregationConfig) *SecondaryAggregationService {
	service := &SecondaryAggregationService{
		config: config,
		ctx:    ctx,
	}
	service.initHTTPClient()
	return service
}

// initHTTPClient 初始化HTTP客户端
func (s *SecondaryAggregationService) initHTTPClient() {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: s.config.SkipSSLVerify},
	}

	if s.config.Proxy != "" {
		proxyURL, err := url.Parse(s.config.Proxy)
		if err != nil {
			logger.Errorf("Failed to parse proxy url: %v", err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	s.client = &http.Client{
		Timeout:   time.Duration(s.config.Timeout) * time.Millisecond,
		Transport: transport,
	}
}

// ProcessSecondaryAggregation 处理二级收敛
func (s *SecondaryAggregationService) ProcessSecondaryAggregation(aggrId string) (*models.AlertSecondaryAggregation, error) {
	// TODO: 实现二级收敛的核心逻辑
	// 1. 根据aggrId获取一级收敛数据
	aggregation, err := models.AlertAggregationGet(s.ctx, aggrId)
	if err != nil {
		return nil, fmt.Errorf("failed to get aggregation: %v", err)
	}

	// TODO: 2. 根据eventIds获取告警事件详情
	events, err := s.getEventsByIds(aggregation.EventIdList)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %v", err)
	}

	// TODO: 3. 构建AI请求参数
	request := &SecondaryAggregationRequest{
		AggrId:     aggrId,
		Events:     events,
		TimeWindow: 3600, // 1小时时间窗口
		Threshold:  0.8,  // 80%相似度阈值
		RuleContext: map[string]interface{}{
			"rule_id":    aggregation.RuleId,
			"group_id":   aggregation.GroupId,
			"datasource": aggregation.Datasource,
			"cluster":    aggregation.Cluster,
		},
	}

	// TODO: 4. 调用AI模型进行二级收敛
	response, err := s.callAIForSecondaryAggregation(request)
	if err != nil {
		return nil, fmt.Errorf("failed to call AI for secondary aggregation: %v", err)
	}

	// TODO: 5. 处理AI响应，创建二级收敛记录
	secondaryAggr, err := s.createSecondaryAggregation(aggrId, response)
	if err != nil {
		return nil, fmt.Errorf("failed to create secondary aggregation: %v", err)
	}

	return secondaryAggr, nil
}

// getEventsByIds 根据事件ID列表获取告警事件
func (s *SecondaryAggregationService) getEventsByIds(eventIds []int64) ([]*models.AlertCurEvent, error) {
	// TODO: 实现根据事件ID列表获取告警事件的逻辑
	// 调用models.AlertCurEventGetByIds方法
	return models.AlertCurEventGetByIds(s.ctx, eventIds)
}

// callAIForSecondaryAggregation 调用AI模型进行二级收敛
func (s *SecondaryAggregationService) callAIForSecondaryAggregation(request *SecondaryAggregationRequest) (*SecondaryAggregationResponse, error) {
	// TODO: 实现调用AI模型的具体逻辑
	// 1. 序列化请求体
	// 2. 发送HTTP请求到AI模型
	// 3. 解析响应
	// 4. 返回结构化结果

	logger.Infof("Calling AI model for secondary aggregation, aggrId: %s, events count: %d",
		request.AggrId, len(request.Events))

	// 暂时返回模拟响应
	var eventIds []int64
	for _, event := range request.Events {
		eventIds = append(eventIds, event.Id)
	}
	
	return &SecondaryAggregationResponse{
		Success: true,
		AggregatedGroups: []AggregatedGroup{
			{
				GroupId:        uuid.New().String(),
				EventIds:       eventIds,
				Reason:         "Similar error patterns and timing",
				Confidence:     0.85,
				CommonPatterns: []string{"database connection timeout", "same host"},
			},
		},
		ProcessingTime: 1500,
		ModelVersion:   s.config.ModelName,
	}, nil
}

// createSecondaryAggregation 创建二级收敛记录
func (s *SecondaryAggregationService) createSecondaryAggregation(aggrId string, response *SecondaryAggregationResponse) (*models.AlertSecondaryAggregation, error) {
	// TODO: 实现创建二级收敛记录的逻辑
	// 1. 合并所有聚合组的事件ID
	// 2. 创建AlertSecondaryAggregation记录
	// 3. 保存到数据库

	var allEventIds []int64
	for _, group := range response.AggregatedGroups {
		allEventIds = append(allEventIds, group.EventIds...)
	}

	rootCauseAnalysisMap := make(map[string]interface{})
	rootCauseAnalysisMap["groups"] = response.AggregatedGroups
	rootCauseAnalysisMap["model_version"] = response.ModelVersion
	rootCauseAnalysisMap["processing_time"] = response.ProcessingTime
	
	rootCauseAnalysisJSON, _ := json.Marshal(rootCauseAnalysisMap)
	
	secondaryAggr := &models.AlertSecondaryAggregation{
		AggrId:           aggrId,
		SecondaryAggrId:  uuid.New().String(),
		EventIdList:      allEventIds,
		AIAnalysisResult: "AI analysis completed successfully",
		ConfidenceScore:  0.85,
		Status:           1, // 完成
		RootCauseAnalysis: rootCauseAnalysisJSON,
	}

	err := models.AlertSecondaryAggregationCreate(s.ctx, secondaryAggr)
	if err != nil {
		return nil, err
	}

	return secondaryAggr, nil
}

// GetSecondaryAggregationStatus 获取二级收敛状态
func (s *SecondaryAggregationService) GetSecondaryAggregationStatus(aggrId string) (*models.AlertSecondaryAggregation, error) {
	// TODO: 实现获取二级收敛状态的逻辑
	// 查询数据库中的二级收敛记录
	return nil, nil
}

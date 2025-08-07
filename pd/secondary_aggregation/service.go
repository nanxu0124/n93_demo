package secondary_aggregation

import (
	"fmt"
	"time"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pd/common"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/toolkits/pkg/logger"
)

// Service 二级收敛服务
type Service struct {
	ctx        *ctx.Context
	config     *Config
	httpClient *common.HTTPClient
}

// NewService 创建二级收敛服务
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

// ProcessSecondaryAggregation 处理二级收敛
func (s *Service) ProcessSecondaryAggregation(aggrId int64, aggregation *models.AlertAggregation) (*models.AlertSecondaryAggregation, error) {
	if !s.config.Enabled {
		return nil, fmt.Errorf("secondary aggregation is disabled")
	}

	logger.Infof("Starting secondary aggregation for aggrId: %d", aggrId)
	startTime := time.Now()

	// 1. 获取目标规则名称
	targetRuleNames := aggregation.GetRuleNames()
	if len(targetRuleNames) == 0 {
		return nil, fmt.Errorf("no target rule names found for aggregation %d", aggrId)
	}

	// 2. 获取历史聚合数据
	hisAggrEvents, err := s.getHistoricalAggregations(aggregation.CreateAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical aggregations: %v", err)
	}

	// 3. 构建历史聚合的规则名称映射
	sourceAggrRuleNames := s.buildSourceRuleNamesMap(hisAggrEvents)

	// 4. 调用远程服务进行二级收敛
	aggrIdEventMap, err := s.callRemoteAggregationService(targetRuleNames, sourceAggrRuleNames)
	if err != nil {
		return nil, fmt.Errorf("failed to call remote aggregation service: %v", err)
	}

	// 5. 构建二级收敛结果
	secondaryAggr, err := s.buildSecondaryAggregation(aggrId, aggregation, aggrIdEventMap)
	if err != nil {
		return nil, fmt.Errorf("failed to build secondary aggregation: %v", err)
	}

	// 6. 保存到数据库
	if err := models.AlertSecondaryAggregationCreate(s.ctx, secondaryAggr); err != nil {
		return nil, fmt.Errorf("failed to save secondary aggregation: %v", err)
	}

	processingTime := time.Since(startTime).Milliseconds()
	logger.Infof("Secondary aggregation completed for aggrId: %d, processing time: %dms, events count: %d",
		aggrId, processingTime, len(secondaryAggr.EventIdList))

	return secondaryAggr, nil
}

// getHistoricalAggregations 获取历史聚合数据
func (s *Service) getHistoricalAggregations(createAt int64) ([]*models.AlertAggregation, error) {
	startTime := createAt - s.config.TimeWindow
	endTime := createAt

	hisAggrEvents, err := models.AlertAggregationGetsByTimeRange(s.ctx, startTime, endTime)
	if err != nil {
		return nil, err
	}

	// 限制查询结果数量，避免内存压力
	if len(hisAggrEvents) > s.config.MaxEventCount {
		logger.Warningf("Too many historical aggregations found (%d), limiting to %d", 
			len(hisAggrEvents), s.config.MaxEventCount)
		hisAggrEvents = hisAggrEvents[:s.config.MaxEventCount]
	}

	return hisAggrEvents, nil
}

// buildSourceRuleNamesMap 构建历史聚合的规则名称映射
func (s *Service) buildSourceRuleNamesMap(hisAggrEvents []*models.AlertAggregation) map[int64]map[string]int {
	sourceAggrRuleNames := make(map[int64]map[string]int)
	
	for _, hisAggr := range hisAggrEvents {
		ruleNames := hisAggr.GetRuleNames()
		if len(ruleNames) > 0 {
			sourceAggrRuleNames[hisAggr.AggrId] = ruleNames
		}
	}
	
	return sourceAggrRuleNames
}

// callRemoteAggregationService 调用远程聚合服务
func (s *Service) callRemoteAggregationService(targetRuleNames map[string]int, sourceAggrRuleNames map[int64]map[string]int) (map[int64][]int64, error) {
	request := &common.AggregationRequest{
		TargetRuleNames:     targetRuleNames,
		SourceAggrRuleNames: sourceAggrRuleNames,
		TimeWindow:          s.config.TimeWindow,
		Threshold:           s.config.Threshold,
	}

	response, err := s.httpClient.PostJSON("", request)
	if err != nil {
		return nil, err
	}

	if !response.Success {
		return nil, fmt.Errorf("remote service returned error: %s", response.ErrorMessage)
	}

	// 解析响应数据
	var aggrResp common.AggregationResponse
	if err := s.parseResponse(response.Data, &aggrResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	if !aggrResp.Success {
		return nil, fmt.Errorf("aggregation failed: %s", aggrResp.ErrorMessage)
	}

	return aggrResp.AggrIdEventMap, nil
}

// parseResponse 解析响应数据
func (s *Service) parseResponse(data interface{}, target interface{}) error {
	// 这里可以实现更复杂的响应解析逻辑
	// 目前简单地假设data就是我们需要的格式
	if respMap, ok := data.(map[int64][]int64); ok {
		if aggrResp, ok := target.(*common.AggregationResponse); ok {
			aggrResp.Success = true
			aggrResp.AggrIdEventMap = respMap
		}
	}
	return nil
}

// buildSecondaryAggregation 构建二级收敛记录
func (s *Service) buildSecondaryAggregation(aggrId int64, aggregation *models.AlertAggregation, aggrIdEventMap map[int64][]int64) (*models.AlertSecondaryAggregation, error) {
	// 初始化事件和聚合ID列表
	eventIdList := make([]int64, 0)
	aggrIdList := make([]int64, 0)

	// 添加当前聚合的事件
	eventIdList = append(eventIdList, aggregation.EventIdList...)
	aggrIdList = append(aggrIdList, aggrId)

	// 添加二级收敛匹配到的其他聚合的事件
	for relatedAggrId, eventIds := range aggrIdEventMap {
		if relatedAggrId != aggrId { // 避免重复添加当前聚合
			eventIdList = append(eventIdList, eventIds...)
			aggrIdList = append(aggrIdList, relatedAggrId)
		}
	}

	// 生成二级收敛ID
	secondaryAggrId := time.Now().UnixNano()

	// 计算置信度（基于匹配到的聚合数量）
	confidence := s.calculateConfidence(len(aggrIdList), len(eventIdList))

	secondaryAggr := &models.AlertSecondaryAggregation{
		AggrId:          aggrId,
		SecondaryAggrId: secondaryAggrId,
		AggrIdList:      aggrIdList,
		EventIdList:     eventIdList,
		ConfidenceScore: confidence,
		Status:          1, // 完成状态
	}

	return secondaryAggr, nil
}

// calculateConfidence 计算置信度
func (s *Service) calculateConfidence(aggrCount, eventCount int) float64 {
	if aggrCount <= 1 {
		return 0.5 // 没有其他聚合，置信度较低
	}

	// 基于聚合数量和事件数量计算置信度
	// 这里可以实现更复杂的算法
	baseConfidence := float64(aggrCount-1) / 10.0 // 每多一个聚合增加0.1
	if baseConfidence > 0.9 {
		baseConfidence = 0.9
	}

	return baseConfidence + 0.1 // 最低0.1，最高1.0
}

// GetSecondaryAggregation 获取二级收敛结果
func (s *Service) GetSecondaryAggregation(aggrId int64) (*models.AlertSecondaryAggregation, error) {
	return models.AlertSecondaryAggregationGetByAggrId(s.ctx, aggrId)
}

// Close 关闭服务
func (s *Service) Close() error {
	if s.httpClient != nil {
		return s.httpClient.Close()
	}
	return nil
}
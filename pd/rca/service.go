package rca

import (
	"encoding/json"
	"fmt"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/toolkits/pkg/logger"
)

// RCAConfig 根因分析总配置
type RCAConfig struct {
	SecondaryAggregation SecondaryAggregationConfig `json:"secondary_aggregation"`
	RootCauseAnalysis    RootCauseAnalysisConfig    `json:"root_cause_analysis"`
}

// RCAService 根因分析服务总入口
type RCAService struct {
	ctx                         *ctx.Context
	config                      *RCAConfig
	secondaryAggregationService *SecondaryAggregationService
	rootCauseAnalysisService    *RootCauseAnalysisService
}

// RCAResponse 根因分析响应
type RCAResponse struct {
	Success              bool                              `json:"success"`
	TaskId               string                            `json:"task_id"`
	AggrId               string                            `json:"aggr_id"`
	SecondaryAggregation *models.AlertSecondaryAggregation `json:"secondary_aggregation"`
	RCATask              *models.RCATask                   `json:"rca_task"`
	Message              string                            `json:"message"`
	ErrorMessage         string                            `json:"error_message"`
}

// RCAStatusResponse 根因分析状态响应
type RCAStatusResponse struct {
	Success              bool                              `json:"success"`
	AggrId               string                            `json:"aggr_id"`
	SecondaryAggregation *models.AlertSecondaryAggregation `json:"secondary_aggregation"`
	RCATasks             []*models.RCATask                 `json:"rca_tasks"`
	OverallStatus        string                            `json:"overall_status"` // pending, processing, completed, failed
	Progress             int                               `json:"progress"`
	ErrorMessage         string                            `json:"error_message"`
}

// NewRCAService 创建根因分析服务
func NewRCAService(ctx *ctx.Context, config *RCAConfig) *RCAService {
	return &RCAService{
		ctx:                         ctx,
		config:                      config,
		secondaryAggregationService: NewSecondaryAggregationService(ctx, &config.SecondaryAggregation),
		rootCauseAnalysisService:    NewRootCauseAnalysisService(ctx, &config.RootCauseAnalysis),
	}
}

// ProcessRCA 处理根因分析请求 - 主入口方法
func (s *RCAService) ProcessRCA(aggrId string) (*RCAResponse, error) {
	logger.Infof("Starting RCA process for aggregation: %s", aggrId)

	response := &RCAResponse{
		Success: false,
		AggrId:  aggrId,
	}

	// TODO: 1. 检查一级收敛数据是否存在
	aggregation, err := models.AlertAggregationGet(s.ctx, aggrId)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Failed to get aggregation data: %v", err)
		return response, err
	}

	logger.Infof("Found aggregation data for %s, events count: %d", aggrId, len(aggregation.EventIdList))

	// TODO: 2. 检查是否已经执行过二级收敛
	existingSecondaryAggr, err := s.getExistingSecondaryAggregation(aggrId)
	if err != nil {
		logger.Warningf("Error checking existing secondary aggregation: %v", err)
	}

	var secondaryAggr *models.AlertSecondaryAggregation

	if existingSecondaryAggr != nil {
		// 使用现有的二级收敛结果
		secondaryAggr = existingSecondaryAggr
		logger.Infof("Using existing secondary aggregation for %s", aggrId)
	} else {
		// TODO: 3. 执行二级收敛
		logger.Infof("Performing secondary aggregation for %s", aggrId)
		secondaryAggr, err = s.secondaryAggregationService.ProcessSecondaryAggregation(aggrId)
		if err != nil {
			response.ErrorMessage = fmt.Sprintf("Secondary aggregation failed: %v", err)
			return response, err
		}
		logger.Infof("Secondary aggregation completed for %s, secondary_aggr_id: %s", 
			aggrId, secondaryAggr.SecondaryAggrId)
	}

	response.SecondaryAggregation = secondaryAggr

	// TODO: 4. 执行根因分析
	logger.Infof("Starting root cause analysis for %s", aggrId)
	rcaTask, err := s.rootCauseAnalysisService.ProcessRootCauseAnalysis(secondaryAggr)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Root cause analysis failed: %v", err)
		return response, err
	}

	response.RCATask = rcaTask
	response.TaskId = rcaTask.TaskId
	response.Success = true
	response.Message = "RCA process initiated successfully"

	logger.Infof("RCA process initiated successfully for %s, task_id: %s", aggrId, rcaTask.TaskId)

	return response, nil
}

// GetRCAStatus 获取根因分析状态
func (s *RCAService) GetRCAStatus(aggrId string) (*RCAStatusResponse, error) {
	// TODO: 实现获取根因分析状态的逻辑
	response := &RCAStatusResponse{
		Success: false,
		AggrId:  aggrId,
	}

	// TODO: 1. 获取二级收敛数据
	secondaryAggr, err := s.getExistingSecondaryAggregation(aggrId)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Failed to get secondary aggregation: %v", err)
		return response, err
	}

	if secondaryAggr == nil {
		response.OverallStatus = "pending"
		response.Progress = 0
		response.Success = true
		return response, nil
	}

	response.SecondaryAggregation = secondaryAggr

	// TODO: 2. 获取相关的RCA任务
	rcaTasks, err := s.getRCATasksByAggregation(aggrId)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Failed to get RCA tasks: %v", err)
		return response, err
	}

	response.RCATasks = rcaTasks

	// TODO: 3. 计算整体状态和进度
	if len(rcaTasks) == 0 {
		response.OverallStatus = "pending"
		response.Progress = 50 // 二级收敛已完成
	} else {
		// 计算平均进度和整体状态
		totalProgress := 0
		hasRunning := false
		hasCompleted := false
		hasFailed := false

		for _, task := range rcaTasks {
			totalProgress += task.Progress
			switch task.Status {
			case 1: // 进行中
				hasRunning = true
			case 2: // 完成
				hasCompleted = true
			case 3: // 失败
				hasFailed = true
			}
		}

		response.Progress = 50 + (totalProgress/len(rcaTasks))/2 // 二级收敛占50%权重

		if hasFailed && !hasRunning {
			response.OverallStatus = "failed"
		} else if hasRunning {
			response.OverallStatus = "processing"
		} else if hasCompleted {
			response.OverallStatus = "completed"
		} else {
			response.OverallStatus = "pending"
		}
	}

	response.Success = true
	return response, nil
}

// GetRCAResult 获取根因分析结果
func (s *RCAService) GetRCAResult(taskId string) (*models.RCATask, error) {
	// TODO: 实现获取具体任务结果的逻辑
	return s.rootCauseAnalysisService.GetRootCauseAnalysisResult(taskId)
}

// getExistingSecondaryAggregation 获取现有的二级收敛数据
func (s *RCAService) getExistingSecondaryAggregation(aggrId string) (*models.AlertSecondaryAggregation, error) {
	// TODO: 实现查询现有二级收敛数据的逻辑
	// 查询数据库中是否已存在该聚合ID的二级收敛记录
	return nil, nil
}

// getRCATasksByAggregation 根据聚合ID获取RCA任务列表
func (s *RCAService) getRCATasksByAggregation(aggrId string) ([]*models.RCATask, error) {
	// TODO: 实现根据聚合ID查询RCA任务的逻辑
	// 查询数据库中该聚合ID相关的所有RCA任务
	return nil, nil
}

// ValidateRCAConfig 验证RCA配置
func ValidateRCAConfig(config *RCAConfig) error {
	// TODO: 实现配置验证逻辑
	if !config.SecondaryAggregation.Enabled && !config.RootCauseAnalysis.Enabled {
		return fmt.Errorf("at least one of secondary aggregation or root cause analysis must be enabled")
	}

	if config.SecondaryAggregation.Enabled {
		if config.SecondaryAggregation.AIModelURL == "" {
			return fmt.Errorf("secondary aggregation AI model URL is required")
		}
		if config.SecondaryAggregation.APIKey == "" {
			return fmt.Errorf("secondary aggregation API key is required")
		}
	}

	if config.RootCauseAnalysis.Enabled {
		if config.RootCauseAnalysis.AIModelURL == "" {
			return fmt.Errorf("root cause analysis AI model URL is required")
		}
		if config.RootCauseAnalysis.APIKey == "" {
			return fmt.Errorf("root cause analysis API key is required")
		}
		if config.RootCauseAnalysis.PromptTemplate == "" {
			return fmt.Errorf("root cause analysis prompt template is required")
		}
	}

	return nil
}

// LoadRCAConfigFromJSON 从JSON加载配置
func LoadRCAConfigFromJSON(jsonData []byte) (*RCAConfig, error) {
	var config RCAConfig
	if err := json.Unmarshal(jsonData, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal RCA config: %v", err)
	}

	if err := ValidateRCAConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid RCA config: %v", err)
	}

	return &config, nil
}

// GetDefaultRCAConfig 获取默认配置
func GetDefaultRCAConfig() *RCAConfig {
	return &RCAConfig{
		SecondaryAggregation: SecondaryAggregationConfig{
			Enabled:       true,
			ModelName:     "gpt-4",
			Timeout:       30000, // 30秒
			MaxRetries:    3,
			SkipSSLVerify: false,
		},
		RootCauseAnalysis: RootCauseAnalysisConfig{
			Enabled:       true,
			ModelName:     "gpt-4",
			PromptTemplate: `
Analyze the following alert events for root cause analysis:

Aggregation ID: {{.AggrId}}
Events Count: {{len .Events}}
Secondary Aggregation Groups: {{len .SecondaryGroups}}

Alert Events:
{{range .Events}}
- Rule: {{.RuleName}}
- Severity: {{.Severity}}
- Trigger Time: {{.TriggerTime}}
- Tags: {{.TagsJSON}}
- Annotations: {{.AnnotationsJSON}}
{{end}}

Please provide:
1. Root cause analysis
2. Confidence score (0-1)
3. Recommendations for resolution
4. Impact assessment

Response should be detailed and actionable.`,
			Timeout:       60000, // 60秒
			MaxRetries:    3,
			SkipSSLVerify: false,
			MaxTokens:     4000,
			Temperature:   0.3,
		},
	}
}
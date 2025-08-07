package pd

import (
	"fmt"
	"time"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pd/common"
	"github.com/ccfos/nightingale/v6/pd/root_cause_analysis"
	"github.com/ccfos/nightingale/v6/pd/secondary_aggregation"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/toolkits/pkg/logger"
)

// Coordinator 协调器，负责管理二级收敛和根因分析的整个流程
type Coordinator struct {
	ctx                         *ctx.Context
	secondaryAggregationService *secondary_aggregation.Service
	rootCauseAnalysisService    *root_cause_analysis.Service
}

// Config 协调器配置
type Config struct {
	SecondaryAggregation secondary_aggregation.Config `json:"secondary_aggregation"`
	RootCauseAnalysis    root_cause_analysis.Config   `json:"root_cause_analysis"`
}

// NewCoordinator 创建新的协调器
func NewCoordinator(ctx *ctx.Context, config *Config) (*Coordinator, error) {
	// 创建二级收敛服务
	secondaryAggregationService, err := secondary_aggregation.NewService(ctx, &config.SecondaryAggregation)
	if err != nil {
		return nil, fmt.Errorf("failed to create secondary aggregation service: %v", err)
	}

	// 创建根因分析服务
	rootCauseAnalysisService, err := root_cause_analysis.NewService(ctx, &config.RootCauseAnalysis)
	if err != nil {
		return nil, fmt.Errorf("failed to create root cause analysis service: %v", err)
	}

	return &Coordinator{
		ctx:                         ctx,
		secondaryAggregationService: secondaryAggregationService,
		rootCauseAnalysisService:    rootCauseAnalysisService,
	}, nil
}

// ProcessRequest 处理请求的统一入口
type ProcessRequest struct {
	AggrId int64 `json:"aggr_id"`
}

// ProcessResponse 处理响应
type ProcessResponse struct {
	Success              bool                              `json:"success"`
	TaskId               int64                             `json:"task_id"`
	AggrId               int64                             `json:"aggr_id"`
	SecondaryAggregation *models.AlertSecondaryAggregation `json:"secondary_aggregation"`
	RCATask              *models.RCATask                   `json:"rca_task"`
	Message              string                            `json:"message"`
	ErrorMessage         string                            `json:"error_message"`
	ProcessingTime       int64                             `json:"processing_time"`
}

// Process 处理完整的二级收敛和根因分析流程
func (c *Coordinator) Process(request *ProcessRequest) (*ProcessResponse, error) {
	startTime := time.Now()
	logger.Infof("Starting coordinated process for aggregation: %d", request.AggrId)

	response := &ProcessResponse{
		Success: false,
		AggrId:  request.AggrId,
	}

	// 1. 获取一级收敛数据
	aggregation, err := models.AlertAggregationGet(c.ctx, request.AggrId)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Failed to get aggregation data: %v", err)
		return response, err
	}

	logger.Infof("Found aggregation data for %d, events count: %d", request.AggrId, len(aggregation.EventIdList))

	// 2. 检查是否已经存在二级收敛
	existingSecondaryAggr, err := c.getExistingSecondaryAggregation(request.AggrId)
	if err != nil {
		logger.Warningf("Error checking existing secondary aggregation: %v", err)
	}

	var secondaryAggr *models.AlertSecondaryAggregation

	if existingSecondaryAggr != nil {
		// 使用现有的二级收敛结果
		secondaryAggr = existingSecondaryAggr
		logger.Infof("Using existing secondary aggregation for %d", request.AggrId)
	} else {
		// 3. 执行二级收敛
		logger.Infof("Performing secondary aggregation for %d", request.AggrId)
		secondaryAggr, err = c.secondaryAggregationService.ProcessSecondaryAggregation(request.AggrId, aggregation)
		if err != nil {
			response.ErrorMessage = fmt.Sprintf("Secondary aggregation failed: %v", err)
			return response, err
		}
		logger.Infof("Secondary aggregation completed for %d, secondary_aggr_id: %d", 
			request.AggrId, secondaryAggr.SecondaryAggrId)
	}

	response.SecondaryAggregation = secondaryAggr

	// 4. 执行根因分析
	logger.Infof("Starting root cause analysis for %d", request.AggrId)
	rcaTask, err := c.rootCauseAnalysisService.ProcessRootCauseAnalysis(secondaryAggr)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Root cause analysis failed: %v", err)
		return response, err
	}

	response.RCATask = rcaTask
	response.TaskId = rcaTask.TaskId
	response.Success = true
	response.Message = "Process completed successfully"
	response.ProcessingTime = time.Since(startTime).Milliseconds()

	logger.Infof("Coordinated process completed successfully for %d, task_id: %d, processing_time: %dms", 
		request.AggrId, rcaTask.TaskId, response.ProcessingTime)

	return response, nil
}

// GetStatus 获取处理状态
func (c *Coordinator) GetStatus(aggrId int64) (*StatusResponse, error) {
	response := &StatusResponse{
		Success: false,
		AggrId:  aggrId,
	}

	// 获取二级收敛数据
	secondaryAggr, err := c.getExistingSecondaryAggregation(aggrId)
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

	// 获取相关的RCA任务
	rcaTasks, err := models.GetRCATasksByAggregation(c.ctx, aggrId)
	if err != nil {
		response.ErrorMessage = fmt.Sprintf("Failed to get RCA tasks: %v", err)
		return response, err
	}

	response.RCATasks = rcaTasks

	// 计算整体状态和进度
	if len(rcaTasks) == 0 {
		response.OverallStatus = "pending"
		response.Progress = 50 // 二级收敛已完成
	} else {
		response.OverallStatus, response.Progress = c.calculateOverallStatus(rcaTasks)
	}

	response.Success = true
	return response, nil
}

// StatusResponse 状态响应
type StatusResponse struct {
	Success              bool                              `json:"success"`
	AggrId               int64                             `json:"aggr_id"`
	SecondaryAggregation *models.AlertSecondaryAggregation `json:"secondary_aggregation"`
	RCATasks             []*models.RCATask                 `json:"rca_tasks"`
	OverallStatus        string                            `json:"overall_status"` // pending, processing, completed, failed
	Progress             int                               `json:"progress"`
	ErrorMessage         string                            `json:"error_message"`
}

// TaskResult 任务结果响应
type TaskResult struct {
	Task    *models.RCATask `json:"task"`
	Success bool            `json:"success"`
}

// GetTaskResult 获取任务结果
func (c *Coordinator) GetTaskResult(taskId int64) (*models.RCATask, error) {
	return models.RCATaskGet(c.ctx, taskId)
}

// getExistingSecondaryAggregation 获取现有的二级收敛数据
func (c *Coordinator) getExistingSecondaryAggregation(aggrId int64) (*models.AlertSecondaryAggregation, error) {
	return models.AlertSecondaryAggregationGetByAggrId(c.ctx, aggrId)
}

// calculateOverallStatus 计算整体状态
func (c *Coordinator) calculateOverallStatus(tasks []*models.RCATask) (string, int) {
	if len(tasks) == 0 {
		return "pending", 0
	}

	totalProgress := 0
	hasRunning := false
	hasCompleted := false
	hasFailed := false

	for _, task := range tasks {
		// 由于新的数据模型没有Progress字段，我们根据状态来估算进度
		var taskProgress int
		switch task.Status {
		case 0: // 待处理
			taskProgress = 0
		case 1: // 进行中
			taskProgress = 50
			hasRunning = true
		case 2: // 完成
			taskProgress = 100
			hasCompleted = true
		case 3: // 失败
			taskProgress = 0
			hasFailed = true
		}
		totalProgress += taskProgress
	}

	avgProgress := totalProgress / len(tasks)
	overallProgress := 50 + avgProgress/2 // 二级收敛占50%权重

	var status string
	if hasFailed && !hasRunning {
		status = "failed"
	} else if hasRunning {
		status = "processing"
	} else if hasCompleted {
		status = "completed"
	} else {
		status = "pending"
	}

	return status, overallProgress
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *Config {
	return &Config{
		SecondaryAggregation: secondary_aggregation.Config{
			Enabled: true,
			HTTPClient: common.HTTPClientConfig{
				Timeout:       30000, // 30秒
				MaxRetries:    3,
				SkipSSLVerify: false,
			},
		},
		RootCauseAnalysis: root_cause_analysis.Config{
			Enabled:   true,
			ModelName: "gpt-4",
			HTTPClient: common.HTTPClientConfig{
				Timeout:       60000, // 60秒
				MaxRetries:    3,
				SkipSSLVerify: false,
			},
			PromptTemplate: `
Analyze the following alert events for root cause analysis:

Aggregation ID: {{.AggrId}}
Events Count: {{len .Events}}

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
			MaxTokens:   4000,
			Temperature: 0.3,
		},
	}
}
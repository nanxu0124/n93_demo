package models

import (
	"encoding/json"
	"time"

	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/ccfos/nightingale/v6/pkg/ormx"
)

// AlertAggregation 一级收敛数据结构
type AlertAggregation struct {
	Id          int64    `json:"id" gorm:"primaryKey"`
	AggrId      string   `json:"aggr_id" gorm:"index:idx_aggr_id,unique"`  // 收敛ID
	EventIds    string   `json:"-" gorm:"event_ids"`                       // 收敛事件列表，以逗号分隔
	EventIdList []int64  `json:"event_ids" gorm:"-"`                       // 前端交互用
	RuleId      int64    `json:"rule_id"`                                  // 报警规则ID
	GroupId     int64    `json:"group_id"`                                 // 业务组ID
	Datasource  string   `json:"datasource"`                               // 数据源
	Cluster     string   `json:"cluster"`                                  // 集群
	Status      int      `json:"status"`                                   // 状态: 0-活跃, 1-已恢复
	Severity    int      `json:"severity"`                                 // 严重级别
	Summary     string   `json:"summary"`                                  // 收敛摘要
	CreateAt    int64    `json:"create_at"`
	UpdateAt    int64    `json:"update_at"`
}

// AlertSecondaryAggregation 二级收敛数据结构
type AlertSecondaryAggregation struct {
	Id               int64         `json:"id" gorm:"primaryKey"`
	AggrId           string        `json:"aggr_id" gorm:"index:idx_secondary_aggr_id"`  // 一级收敛ID
	SecondaryAggrId  string        `json:"secondary_aggr_id" gorm:"index:idx_secondary_aggr_id,unique"` // 二级收敛ID
	EventIds         string        `json:"-" gorm:"event_ids"`                          // 二级收敛事件列表
	EventIdList      []int64       `json:"event_ids" gorm:"-"`                          // 前端交互用
	RootCauseAnalysis ormx.JSONObj `json:"root_cause_analysis"`                         // 根因分析结果
	AIAnalysisResult string        `json:"ai_analysis_result"`                          // AI分析结果文本
	ConfidenceScore  float64       `json:"confidence_score"`                            // 置信度分数
	Status           int           `json:"status"`                                      // 状态: 0-分析中, 1-完成, 2-失败
	CreateAt         int64         `json:"create_at"`
	UpdateAt         int64         `json:"update_at"`
}

// RCATask 根因分析任务
type RCATask struct {
	Id               int64         `json:"id" gorm:"primaryKey"`
	TaskId           string        `json:"task_id" gorm:"index:idx_task_id,unique"`     // 任务ID
	AggrId           string        `json:"aggr_id" gorm:"index:idx_rca_aggr_id"`        // 一级收敛ID
	SecondaryAggrId  string        `json:"secondary_aggr_id"`                           // 二级收敛ID（如果有）
	TaskType         string        `json:"task_type"`                                   // 任务类型: secondary_aggregation, root_cause_analysis
	Status           int           `json:"status"`                                      // 状态: 0-待处理, 1-进行中, 2-完成, 3-失败
	Progress         int           `json:"progress"`                                    // 进度百分比
	Result           ormx.JSONObj  `json:"result"`                                      // 任务结果
	ErrorMessage     string        `json:"error_message"`                               // 错误信息
	RequestParams    ormx.JSONObj  `json:"request_params"`                              // 请求参数
	AIModelName      string        `json:"ai_model_name"`                               // 使用的AI模型
	ProcessingTime   int64         `json:"processing_time"`                             // 处理时间（毫秒）
	CreateAt         int64         `json:"create_at"`
	UpdateAt         int64         `json:"update_at"`
	StartAt          int64         `json:"start_at"`
	EndAt            int64         `json:"end_at"`
}

// TableName 表名
func (a *AlertAggregation) TableName() string {
	return "alert_aggregation"
}

func (a *AlertSecondaryAggregation) TableName() string {
	return "alert_secondary_aggregation"
}

func (r *RCATask) TableName() string {
	return "rca_task"
}

// DB2FE 数据库到前端的数据转换
func (a *AlertAggregation) DB2FE() error {
	if a.EventIds != "" {
		if err := json.Unmarshal([]byte(a.EventIds), &a.EventIdList); err != nil {
			return err
		}
	}
	return nil
}

func (a *AlertSecondaryAggregation) DB2FE() error {
	if a.EventIds != "" {
		if err := json.Unmarshal([]byte(a.EventIds), &a.EventIdList); err != nil {
			return err
		}
	}
	return nil
}

// FE2DB 前端到数据库的数据转换
func (a *AlertAggregation) FE2DB() error {
	if len(a.EventIdList) > 0 {
		b, err := json.Marshal(a.EventIdList)
		if err != nil {
			return err
		}
		a.EventIds = string(b)
	}
	return nil
}

func (a *AlertSecondaryAggregation) FE2DB() error {
	if len(a.EventIdList) > 0 {
		b, err := json.Marshal(a.EventIdList)
		if err != nil {
			return err
		}
		a.EventIds = string(b)
	}
	return nil
}

// AlertAggregationGet 根据AggrId获取一级收敛数据
func AlertAggregationGet(ctx *ctx.Context, aggrId string) (*AlertAggregation, error) {
	var aggr AlertAggregation
	err := DB(ctx).Where("aggr_id = ?", aggrId).First(&aggr).Error
	if err != nil {
		return nil, err
	}
	
	if err := aggr.DB2FE(); err != nil {
		return nil, err
	}
	
	return &aggr, nil
}

// AlertSecondaryAggregationCreate 创建二级收敛记录
func AlertSecondaryAggregationCreate(ctx *ctx.Context, secondaryAggr *AlertSecondaryAggregation) error {
	secondaryAggr.CreateAt = time.Now().Unix()
	secondaryAggr.UpdateAt = secondaryAggr.CreateAt
	
	if err := secondaryAggr.FE2DB(); err != nil {
		return err
	}
	
	return DB(ctx).Create(secondaryAggr).Error
}

// RCATaskCreate 创建根因分析任务
func RCATaskCreate(ctx *ctx.Context, task *RCATask) error {
	task.CreateAt = time.Now().Unix()
	task.UpdateAt = task.CreateAt
	return DB(ctx).Create(task).Error
}

// RCATaskGet 根据TaskId获取任务
func RCATaskGet(ctx *ctx.Context, taskId string) (*RCATask, error) {
	var task RCATask
	err := DB(ctx).Where("task_id = ?", taskId).First(&task).Error
	return &task, err
}

// RCATaskUpdate 更新任务状态
func (r *RCATask) Update(ctx *ctx.Context, updates map[string]interface{}) error {
	updates["update_at"] = time.Now().Unix()
	return DB(ctx).Model(r).Where("id = ?", r.Id).Updates(updates).Error
}

// GetEventsByAggregation 根据聚合ID获取相关告警事件
func GetEventsByAggregation(ctx *ctx.Context, aggrId string) ([]*AlertCurEvent, error) {
	// TODO: 实现根据聚合ID获取告警事件的逻辑
	// 1. 从AlertAggregation表获取EventIdList
	// 2. 根据EventIdList查询AlertCurEvent表
	// 3. 返回告警事件列表
	return nil, nil
}
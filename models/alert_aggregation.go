package models

import (
	"encoding/json"
	"time"

	"github.com/ccfos/nightingale/v6/pkg/ctx"
	"github.com/ccfos/nightingale/v6/pkg/ormx"
)

// AlertAggregation 一级收敛
type AlertAggregation struct {
	Id          int64        `json:"id" gorm:"primaryKey"`
	AggrId      int64        `json:"aggr_id" gorm:"index:idx_aggr_id,unique"` // 收敛ID
	EventIds    string       `json:"-" gorm:"event_ids"`                      // 收敛事件列表，以 ,, 分隔
	EventIdList []int64      `json:"event_ids" gorm:"-"`                      // 前端交互用
	RuleNames   ormx.JSONObj `json:"rule_names"`                              // 规则名称及其数量映射，如 {"rule1": 5, "rule2": 3}
	CreateAt    int64        `json:"create_at"`
	UpdateAt    int64        `json:"update_at"`
}

// AlertSecondaryAggregation 二级收敛数据结构
type AlertSecondaryAggregation struct {
	Id              int64   `json:"id" gorm:"primaryKey"`
	AggrId          int64   `json:"aggr_id" gorm:"index:idx_secondary_aggr_id"`                  // 一级收敛ID
	SecondaryAggrId int64   `json:"secondary_aggr_id" gorm:"index:idx_secondary_aggr_id,unique"` // 二级收敛ID
	AggrIds         string  `json:"aggr_ids" gorm:"index:idx_aggr_id,unique"`
	AggrIdList      []int64 `json:"aggr_ids" gorm:"-"`
	EventIds        string  `json:"-" gorm:"event_ids"` // 二级收敛事件列表，以逗号分隔
	EventIdList     []int64 `json:"event_ids" gorm:"-"` // 前端交互用
	ConfidenceScore float64 `json:"confidence_score"`   // 置信度分数
	Status          int     `json:"status"`             // 状态: 0-分析中, 1-完成, 2-失败
	CreateAt        int64   `json:"create_at"`
	UpdateAt        int64   `json:"update_at"`
}

// RCATask 根因分析任务
type RCATask struct {
	Id              int64        `json:"id" gorm:"primaryKey"`
	TaskId          int64        `json:"task_id" gorm:"index:idx_task_id,unique"` // 任务ID
	AggrId          int64        `json:"aggr_id" gorm:"index:idx_rca_aggr_id"`    // 一级收敛ID
	SecondaryAggrId int64        `json:"secondary_aggr_id"`                       // 二级收敛ID
	TaskType        string       `json:"task_type"`                               // 任务类型: secondary_aggregation, root_cause_analysis
	Status          int          `json:"status"`                                  // 状态: 0-待处理, 1-进行中, 2-完成, 3-失败
	Result          ormx.JSONObj `json:"result"`                                  // 任务结果
	ErrorMessage    string       `json:"error_message"`                           // 错误信息
	RequestParams   ormx.JSONObj `json:"request_params"`                          // 请求参数
	AIModelName     string       `json:"ai_model_name"`                           // 使用的AI模型
	ProcessingTime  int64        `json:"processing_time"`                         // 处理时间（毫秒）
	CreateAt        int64        `json:"create_at"`
	UpdateAt        int64        `json:"update_at"`
	StartAt         int64        `json:"start_at"`
	EndAt           int64        `json:"end_at"`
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
	if a.AggrIds != "" {
		if err := json.Unmarshal([]byte(a.AggrIds), &a.AggrIdList); err != nil {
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
	if len(a.AggrIdList) > 0 {
		b, err := json.Marshal(a.AggrIdList)
		if err != nil {
			return err
		}
		a.AggrIds = string(b)
	}
	return nil
}

// AlertAggregationGet 根据AggrId获取一级收敛数据
func AlertAggregationGet(ctx *ctx.Context, aggrId int64) (*AlertAggregation, error) {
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
func RCATaskGet(ctx *ctx.Context, taskId int64) (*RCATask, error) {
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

// AlertAggregationGetsByTimeRange 根据时间范围获取聚合数据
func AlertAggregationGetsByTimeRange(ctx *ctx.Context, startTime, endTime int64) ([]*AlertAggregation, error) {
	var aggregations []*AlertAggregation
	err := DB(ctx).Where("create_at between ? and ?", startTime, endTime).Order("create_at desc").Find(&aggregations).Error
	if err != nil {
		return nil, err
	}

	// 转换数据格式
	for _, aggr := range aggregations {
		if err := aggr.DB2FE(); err != nil {
			return nil, err
		}
	}

	return aggregations, nil
}

// GetRuleNamesByEventIds 根据事件ID列表获取规则名称
func GetRuleNamesByEventIds(ctx *ctx.Context, eventIds []int64) (map[int64]string, error) {
	if len(eventIds) == 0 {
		return make(map[int64]string), nil
	}

	var events []AlertCurEvent
	err := DB(ctx).Select("id, rule_name").Where("id in ?", eventIds).Find(&events).Error
	if err != nil {
		return nil, err
	}

	ruleNames := make(map[int64]string)
	for _, event := range events {
		ruleNames[event.Id] = event.RuleName
	}

	return ruleNames, nil
}

// AlertSecondaryAggregationGetByAggrId 根据聚合ID获取二级收敛数据
func AlertSecondaryAggregationGetByAggrId(ctx *ctx.Context, aggrId int64) (*AlertSecondaryAggregation, error) {
	var secondaryAggr AlertSecondaryAggregation
	err := DB(ctx).Where("aggr_id = ?", aggrId).First(&secondaryAggr).Error
	if err != nil {
		return nil, err
	}

	if err := secondaryAggr.DB2FE(); err != nil {
		return nil, err
	}

	return &secondaryAggr, nil
}

// GetRuleNames 获取规则名称及其数量映射
func (a *AlertAggregation) GetRuleNames() map[string]int {
	if a.RuleNames == nil || len(a.RuleNames) == 0 {
		return make(map[string]int)
	}

	var ruleNames map[string]int
	err := json.Unmarshal([]byte(a.RuleNames), &ruleNames)
	if err != nil {
		// 如果反序列化失败，返回空map
		return make(map[string]int)
	}

	return ruleNames
}

// AlertAggregationUpdate 更新聚合记录
func AlertAggregationUpdate(ctx *ctx.Context, aggr *AlertAggregation) error {
	aggr.UpdateAt = time.Now().Unix()
	return DB(ctx).Save(aggr).Error
}

// GetAggrIds 获取聚合ID列表
func (a *AlertSecondaryAggregation) GetAggrIds() []int64 {
	if len(a.AggrIdList) > 0 {
		return a.AggrIdList
	}
	
	if a.AggrIds != "" {
		var aggrIds []int64
		if err := json.Unmarshal([]byte(a.AggrIds), &aggrIds); err == nil {
			return aggrIds
		}
	}
	
	return []int64{}
}

// SetAggrIds 设置聚合ID列表
func (a *AlertSecondaryAggregation) SetAggrIds(aggrIds []int64) error {
	a.AggrIdList = aggrIds
	if len(aggrIds) > 0 {
		b, err := json.Marshal(aggrIds)
		if err != nil {
			return err
		}
		a.AggrIds = string(b)
	} else {
		a.AggrIds = ""
	}
	return nil
}

// AlertSecondaryAggregationUpdate 更新二级收敛记录
func AlertSecondaryAggregationUpdate(ctx *ctx.Context, secondaryAggr *AlertSecondaryAggregation) error {
	secondaryAggr.UpdateAt = time.Now().Unix()
	if err := secondaryAggr.FE2DB(); err != nil {
		return err
	}
	return DB(ctx).Save(secondaryAggr).Error
}

// GetRCATasksByAggregation 根据聚合ID获取RCA任务列表
func GetRCATasksByAggregation(ctx *ctx.Context, aggrId int64) ([]*RCATask, error) {
	var tasks []*RCATask
	err := DB(ctx).Where("aggr_id = ?", aggrId).Order("create_at desc").Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// GetRCATasksBySecondaryAggregation 根据二级收敛ID获取RCA任务列表
func GetRCATasksBySecondaryAggregation(ctx *ctx.Context, secondaryAggrId int64) ([]*RCATask, error) {
	var tasks []*RCATask
	err := DB(ctx).Where("secondary_aggr_id = ?", secondaryAggrId).Order("create_at desc").Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

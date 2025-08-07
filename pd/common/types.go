package common

import (
	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
)

// Config 通用配置接口
type Config interface {
	Validate() error
}

// Service 通用服务接口
type Service interface {
	Initialize() error
	Close() error
}

// HTTPClientConfig HTTP客户端通用配置
type HTTPClientConfig struct {
	URL           string            `json:"url"`
	Timeout       int               `json:"timeout"`        // 超时时间（毫秒）
	MaxRetries    int               `json:"max_retries"`    // 最大重试次数
	SkipSSLVerify bool              `json:"skip_ssl_verify"`
	Proxy         string            `json:"proxy"`
	Headers       map[string]string `json:"headers"`
}

// AggregationRequest 聚合请求的通用结构
type AggregationRequest struct {
	AggrId              int64              `json:"aggr_id"`
	TargetRuleNames     map[string]int     `json:"target_rule_names"`
	SourceAggrRuleNames map[int64]map[string]int `json:"source_aggr_rule_names"`
	TimeWindow          int64              `json:"time_window"` // 时间窗口（秒）
	Threshold           float64            `json:"threshold"`   // 相似度阈值
}

// AggregationResponse 聚合响应的通用结构
type AggregationResponse struct {
	Success        bool                `json:"success"`
	AggrIdEventMap map[int64][]int64   `json:"aggr_id_event_map"`
	ErrorMessage   string              `json:"error_message"`
	ProcessingTime int64               `json:"processing_time"`
	Confidence     float64             `json:"confidence"`
}

// AnalysisRequest 分析请求的通用结构
type AnalysisRequest struct {
	TaskId          int64                   `json:"task_id"`
	AggrId          int64                   `json:"aggr_id"`
	SecondaryAggrId int64                   `json:"secondary_aggr_id"`
	Events          []*models.AlertCurEvent `json:"events"`
	SystemContext   map[string]interface{}  `json:"system_context"`
	AnalysisDepth   string                  `json:"analysis_depth"` // shallow, deep, comprehensive
}

// AnalysisResponse 分析响应的通用结构
type AnalysisResponse struct {
	Success         bool                   `json:"success"`
	TaskId          int64                  `json:"task_id"`
	Summary         string                 `json:"summary"`
	RootCauses      []RootCause            `json:"root_causes"`
	Recommendations []Recommendation       `json:"recommendations"`
	ConfidenceScore float64                `json:"confidence_score"`
	AnalysisMethod  string                 `json:"analysis_method"`
	ErrorMessage    string                 `json:"error_message"`
	ProcessingTime  int64                  `json:"processing_time"`
	ModelVersion    string                 `json:"model_version"`
}

// RootCause 根因信息
type RootCause struct {
	Id          string          `json:"id"`
	Type        string          `json:"type"`         // infrastructure, application, network, dependency
	Component   string          `json:"component"`    // 组件名称
	Description string          `json:"description"`  // 根因描述
	Evidence    []string        `json:"evidence"`     // 证据列表
	Confidence  float64         `json:"confidence"`   // 置信度
	Impact      string          `json:"impact"`       // 影响范围
	Timeline    []TimelineEvent `json:"timeline"`     // 时间线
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

// APIResponse 通用API响应结构
type APIResponse struct {
	Success      bool        `json:"success"`
	Data         interface{} `json:"data,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
	ErrorCode    string      `json:"error_code,omitempty"`
	Timestamp    int64       `json:"timestamp"`
}

// ServiceContext 服务上下文
type ServiceContext struct {
	Ctx    *ctx.Context
	Config Config
}

// ProcessResult 处理结果
type ProcessResult struct {
	Success      bool        `json:"success"`
	Data         interface{} `json:"data,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
	ProcessTime  int64       `json:"process_time"`
}
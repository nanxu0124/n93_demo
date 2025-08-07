# PD (Processing & Diagnosis) 模块重构说明

## 🎯 重构目标

在原有代码基础上进行优化，将二级收敛和根因分析功能拆分到独立的包中，提高代码的可维护性和扩展性。

## 📁 新的目录结构

```
pd/
├── common/                    # 通用组件和类型定义
│   ├── types.go              # 通用数据结构和接口
│   └── http_client.go        # HTTP客户端工具
├── secondary_aggregation/     # 二级收敛包
│   ├── config.go             # 二级收敛配置
│   └── service.go            # 二级收敛服务实现
├── root_cause_analysis/       # 根因分析包
│   ├── config.go             # 根因分析配置
│   └── service.go            # 根因分析服务实现
├── rca/                      # 向后兼容的包装器
│   └── service.go            # 保持原有API接口
├── coordinator.go            # 统一协调器
└── README.md                # 本文档
```

## 🔧 主要优化点

### 1. **包结构拆分**
- **`common`**: 通用类型、HTTP客户端、工具函数
- **`secondary_aggregation`**: 专门处理二级收敛逻辑
- **`root_cause_analysis`**: 专门处理根因分析逻辑
- **`coordinator`**: 协调和管理整个流程
- **`rca`**: 向后兼容层，保持原有API接口不变

### 2. **数据模型优化** (`models/alert_aggregation.go`)

#### 新增字段
```go
type AlertSecondaryAggregation struct {
    // 新增字段
    AggrIds     string  `json:"aggr_ids" gorm:"index:idx_aggr_id,unique"`
    AggrIdList  []int64 `json:"aggr_ids" gorm:"-"`
    
    // 原有字段保持不变
    EventIds        string  `json:"-" gorm:"event_ids"`
    EventIdList     []int64 `json:"event_ids" gorm:"-"`
    ConfidenceScore float64 `json:"confidence_score"`
    Status          int     `json:"status"`
    // ...
}
```

#### 新增方法
```go
// 获取聚合ID列表
func (a *AlertSecondaryAggregation) GetAggrIds() []int64

// 设置聚合ID列表
func (a *AlertSecondaryAggregation) SetAggrIds(aggrIds []int64) error

// 更新二级收敛记录
func AlertSecondaryAggregationUpdate(ctx *ctx.Context, secondaryAggr *AlertSecondaryAggregation) error

// 根据聚合ID获取RCA任务列表
func GetRCATasksByAggregation(ctx *ctx.Context, aggrId int64) ([]*RCATask, error)
```

### 3. **通用组件抽象** (`pd/common/`)

#### 类型系统
```go
// 通用服务接口
type Service interface {
    Initialize() error
    Close() error
}

// 通用配置接口
type Config interface {
    Validate() error
}

// HTTP客户端配置
type HTTPClientConfig struct {
    URL           string            `json:"url"`
    Timeout       int               `json:"timeout"`
    MaxRetries    int               `json:"max_retries"`
    SkipSSLVerify bool              `json:"skip_ssl_verify"`
    Headers       map[string]string `json:"headers"`
}
```

#### HTTP客户端工具
```go
type HTTPClient struct {
    config *HTTPClientConfig
    client *http.Client
}

// 支持GET/POST请求，自动重试，错误处理
func (h *HTTPClient) Get(endpoint string, params map[string]string) (*APIResponse, error)
func (h *HTTPClient) Post(endpoint string, data interface{}) (*APIResponse, error)
```

### 4. **协调器模式** (`pd/coordinator.go`)

```go
type Coordinator struct {
    ctx                         *ctx.Context
    secondaryAggregationService *secondary_aggregation.Service
    rootCauseAnalysisService    *root_cause_analysis.Service
}

// 统一的处理入口
func (c *Coordinator) Process(request *ProcessRequest) (*ProcessResponse, error)

// 获取处理状态
func (c *Coordinator) GetStatus(aggrId int64) (*StatusResponse, error)

// 获取任务结果
func (c *Coordinator) GetTaskResult(taskId int64) (*models.RCATask, error)
```

### 5. **服务独立性**

#### 二级收敛服务 (`pd/secondary_aggregation/`)
```go
type Service struct {
    ctx        *ctx.Context
    config     *Config
    httpClient *common.HTTPClient
}

// 核心处理方法
func (s *Service) ProcessSecondaryAggregation(aggrId int64, aggregation *models.AlertAggregation) (*models.AlertSecondaryAggregation, error)

// 远程调用接口
func (s *Service) CallRemoteForAggr(targetRuleNames map[string]int, sourceAggrRuleNames map[int64]map[string]int) (map[int64][]int64, error)
```

#### 根因分析服务 (`pd/root_cause_analysis/`)
```go
type Service struct {
    ctx        *ctx.Context
    config     *Config
    httpClient *common.HTTPClient
}

// 核心处理方法
func (s *Service) ProcessRootCauseAnalysis(secondaryAggr *models.AlertSecondaryAggregation) (*models.RCATask, error)

// AI调用接口
func (s *Service) callAIForRootCauseAnalysis(request *AnalysisRequest) (*AnalysisResponse, error)
```

## 🔄 工作流程

### 完整处理流程
1. **接收请求** → `Coordinator.Process()`
2. **获取一级聚合** → `models.AlertAggregationGet()`
3. **检查现有二级收敛** → `getExistingSecondaryAggregation()`
4. **执行二级收敛** → `secondary_aggregation.Service.ProcessSecondaryAggregation()`
5. **执行根因分析** → `root_cause_analysis.Service.ProcessRootCauseAnalysis()`
6. **返回结果** → `ProcessResponse`

### 二级收敛流程
1. **获取目标规则** → `aggregation.GetRuleNames()`
2. **查询历史聚合** → `models.AlertAggregationGetsByTimeRange()`
3. **调用远程服务** → `CallRemoteForAggr()`
4. **构建事件列表** → 合并当前和历史事件
5. **保存二级收敛** → `models.AlertSecondaryAggregationCreate()`

### 根因分析流程
1. **创建RCA任务** → `models.RCATaskCreate()`
2. **异步执行分析** → `go executeRootCauseAnalysis()`
3. **获取事件详情** → `models.AlertCurEventGetByIds()`
4. **调用AI分析** → `callAIForRootCauseAnalysis()`
5. **保存分析结果** → `task.Update()`

## 🛠️ 向后兼容性

### 旧API保持不变
```go
// pd/rca/service.go 中保持原有接口
func NewRCAService(ctx *ctx.Context, config *RCAConfig) (*RCAService, error)
func (s *RCAService) ProcessRCA(aggrId int64) (*RCAResponse, error)
```

### 配置转换
```go
// 自动将旧配置转换为新配置格式
func convertToNewConfig(oldConfig *RCAConfig) *pd.Config
```

## 📊 性能优化

### 1. **并发处理**
- 根因分析采用异步执行 (`go executeRootCauseAnalysis()`)
- 避免阻塞主要流程

### 2. **HTTP客户端优化**
- 连接池复用
- 自动重试机制
- 指数退避策略

### 3. **数据库操作优化**
- 批量查询相关事件
- 索引优化 (AggrId, SecondaryAggrId, TaskId)

### 4. **内存管理**
- JSON数据的延迟解析
- 分离前端展示和数据库存储格式

## 🔧 配置示例

```go
config := &pd.Config{
    SecondaryAggregation: secondary_aggregation.Config{
        Enabled: true,
        HTTPClient: common.HTTPClientConfig{
            URL:           "http://ai-service:8080/api/v1/secondary-aggregation",
            Timeout:       30000,  // 30秒
            MaxRetries:    3,
            SkipSSLVerify: false,
            Headers: map[string]string{
                "Authorization": "Bearer xxx",
                "Content-Type":  "application/json",
            },
        },
    },
    RootCauseAnalysis: root_cause_analysis.Config{
        Enabled:   true,
        ModelName: "gpt-4",
        HTTPClient: common.HTTPClientConfig{
            URL:        "http://ai-service:8080/api/v1/root-cause-analysis",
            Timeout:    60000,  // 60秒
            MaxRetries: 3,
        },
        PromptTemplate: "...", // AI提示词模板
        MaxTokens:      4000,
        Temperature:    0.3,
    },
}
```

## 🚀 使用示例

### 基本使用
```go
// 创建协调器
coordinator, err := pd.NewCoordinator(ctx, config)
if err != nil {
    return err
}

// 处理请求
request := &pd.ProcessRequest{AggrId: 12345}
response, err := coordinator.Process(request)
if err != nil {
    return err
}

// 获取状态
status, err := coordinator.GetStatus(12345)
if err != nil {
    return err
}

// 获取任务结果
task, err := coordinator.GetTaskResult(response.TaskId)
if err != nil {
    return err
}
```

### 向后兼容使用
```go
// 使用原有API (完全兼容)
rcaService, err := rca.NewRCAService(ctx, oldConfig)
if err != nil {
    return err
}

response, err := rcaService.ProcessRCA(12345)
if err != nil {
    return err
}
```

## 🎯 优势总结

1. **模块化设计**: 每个功能模块独立，便于维护和测试
2. **可扩展性**: 新的分析算法可以轻松添加到相应的包中
3. **向后兼容**: 现有代码无需修改即可使用
4. **性能优化**: 异步处理、连接池、重试机制
5. **类型安全**: 强类型约束，减少运行时错误
6. **配置灵活**: 支持细粒度的配置控制
7. **可观测性**: 详细的日志记录和状态跟踪
8. **容错性**: 完善的错误处理和重试策略

这次重构在保持功能完整性的同时，大大提升了代码的组织性和可维护性！
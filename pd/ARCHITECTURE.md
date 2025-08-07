# PD 模块新架构设计

## 🎯 设计目标

移除向后兼容代码，直接使用最新的架构设计，实现清晰的模块化代码结构。

## 🏗️ 核心架构

### 1. **协调器模式 (Coordinator Pattern)**

```
┌─────────────────────┐
│    API Endpoint     │
├─────────────────────┤
│   rca.Service       │  (简化的入口层)
├─────────────────────┤
│  pd.Coordinator     │  (核心协调器)
├─────────────────────┤
│ SecondaryAggregation│  RootCauseAnalysis │
│     Service         │       Service      │
├─────────────────────┼─────────────────────┤
│    common.HTTPClient & types           │
└─────────────────────────────────────────┘
```

### 2. **包职责分离**

#### **`pd/coordinator.go`** - 核心协调器
- **职责**: 管理整个RCA流程
- **功能**:
  - 协调二级收敛和根因分析
  - 管理任务状态
  - 处理错误和重试
  - 提供统一的API接口

```go
type Coordinator struct {
    ctx                         *ctx.Context
    secondaryAggregationService *secondary_aggregation.Service
    rootCauseAnalysisService    *root_cause_analysis.Service
}

// 核心方法
func (c *Coordinator) Process(request *ProcessRequest) (*ProcessResponse, error)
func (c *Coordinator) GetStatus(aggrId int64) (*StatusResponse, error)
func (c *Coordinator) GetTaskResult(taskId int64) (*models.RCATask, error)
```

#### **`pd/secondary_aggregation/`** - 二级收敛包
- **职责**: 处理告警事件的二级收敛
- **功能**:
  - 分析历史聚合数据
  - 调用远程AI服务
  - 生成二级收敛结果
  - 数据持久化

```go
type Service struct {
    ctx        *ctx.Context
    config     *Config
    httpClient *common.HTTPClient
}

func (s *Service) ProcessSecondaryAggregation(aggrId int64, aggregation *models.AlertAggregation) (*models.AlertSecondaryAggregation, error)
```

#### **`pd/root_cause_analysis/`** - 根因分析包
- **职责**: 执行深度根因分析
- **功能**:
  - 基于二级收敛结果分析
  - 调用AI模型进行分析
  - 异步任务执行
  - 结果结构化存储

```go
type Service struct {
    ctx        *ctx.Context
    config     *Config
    httpClient *common.HTTPClient
}

func (s *Service) ProcessRootCauseAnalysis(secondaryAggr *models.AlertSecondaryAggregation) (*models.RCATask, error)
```

#### **`pd/common/`** - 通用组件
- **职责**: 提供通用功能和类型定义
- **功能**:
  - HTTP客户端 (重试、超时、错误处理)
  - 通用数据结构
  - 接口定义

```go
type HTTPClient struct {
    config *HTTPClientConfig
    client *http.Client
}

// 通用接口
type Service interface { Initialize() error; Close() error }
type Config interface { Validate() error }
```

#### **`pd/rca/`** - 简化入口层
- **职责**: 提供简化的API入口
- **功能**:
  - 直接使用Coordinator
  - 提供便捷的接口封装
  - 配置管理

```go
type Service struct {
    coordinator *pd.Coordinator
}

func (s *Service) Process(request *pd.ProcessRequest) (*pd.ProcessResponse, error) {
    return s.coordinator.Process(request)
}
```

## 🔄 完整工作流程

### 1. **请求处理流程**
```
HTTP Request → router.rcaProcess() → rca.Service.Process() → pd.Coordinator.Process()
```

### 2. **二级收敛流程**
```
1. 获取一级聚合数据 (AlertAggregationGet)
2. 查询历史相关聚合 (AlertAggregationGetsByTimeRange) 
3. 构建规则名称映射 (GetRuleNames)
4. 调用远程AI服务 (CallRemoteForAggr)
5. 创建二级收敛记录 (AlertSecondaryAggregationCreate)
```

### 3. **根因分析流程**
```
1. 创建RCA任务 (RCATaskCreate)
2. 异步执行分析 (go executeRootCauseAnalysis)
3. 获取事件详情 (AlertCurEventGetByIds)
4. 调用AI分析 (callAIForRootCauseAnalysis)
5. 保存分析结果 (task.Update)
```

## 📊 数据流设计

### 1. **数据模型关系**
```
AlertAggregation (一级收敛)
     ↓
AlertSecondaryAggregation (二级收敛)
     ↓
RCATask (根因分析任务)
```

### 2. **新增字段优化**
```go
// AlertSecondaryAggregation 增强
type AlertSecondaryAggregation struct {
    AggrIds     string  `json:"aggr_ids"`     // 聚合ID列表 (JSON存储)
    AggrIdList  []int64 `json:"aggr_ids"`     // 前端交互用
    EventIds    string  `json:"-"`            // 事件ID列表 (JSON存储)  
    EventIdList []int64 `json:"event_ids"`    // 前端交互用
    // ... 其他字段
}

// 新增便捷方法
func (a *AlertSecondaryAggregation) GetAggrIds() []int64
func (a *AlertSecondaryAggregation) SetAggrIds(aggrIds []int64) error
```

## 🛠️ API 设计

### 1. **HTTP 接口**
```
POST /api/v1/rca/process     # 触发RCA处理
GET  /api/v1/rca/status      # 获取处理状态  
GET  /api/v1/rca/result      # 获取任务结果
```

### 2. **请求/响应结构**
```go
// 处理请求
type ProcessRequest struct {
    AggrId int64 `json:"aggr_id"`
}

// 处理响应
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
```

## ⚡ 性能特性

### 1. **异步处理**
- 根因分析采用goroutine异步执行
- 避免阻塞主要API响应
- 支持任务状态查询

### 2. **HTTP客户端优化**
- 连接池复用
- 自动重试 (指数退避)
- 超时控制
- 错误分类处理

### 3. **数据库优化**
- 索引设计: `AggrId`, `SecondaryAggrId`, `TaskId`
- 批量查询相关事件
- JSON字段延迟解析

## 🔧 配置管理

### 1. **分层配置**
```go
type Config struct {
    SecondaryAggregation secondary_aggregation.Config `json:"secondary_aggregation"`
    RootCauseAnalysis    root_cause_analysis.Config   `json:"root_cause_analysis"`
}

// 每个服务独立配置
type SecondaryAggregationConfig struct {
    Enabled    bool              `json:"enabled"`
    HTTPClient HTTPClientConfig  `json:"http_client"`
}
```

### 2. **默认配置**
```go
func GetDefaultConfig() *Config {
    return &Config{
        SecondaryAggregation: {
            Enabled: true,
            HTTPClient: {
                Timeout:    30000,  // 30秒
                MaxRetries: 3,
            },
        },
        RootCauseAnalysis: {
            Enabled:   true,
            ModelName: "gpt-4",
            HTTPClient: {
                Timeout: 60000,  // 60秒
            },
        },
    }
}
```

## 🚀 优势总结

### 1. **架构优势**
- **清晰职责**: 每个包职责明确，易于维护
- **松散耦合**: 通过接口和配置实现模块解耦
- **易于测试**: 每个服务可独立测试
- **可扩展性**: 新功能可轻松添加到对应模块

### 2. **开发优势**
- **类型安全**: 强类型约束，减少运行时错误
- **代码复用**: 通用组件可在多个服务间复用
- **清晰接口**: 统一的接口设计，易于理解和使用

### 3. **运维优势**
- **可观测性**: 详细的日志记录和状态跟踪
- **容错性**: 完善的错误处理和重试策略
- **配置灵活**: 支持细粒度的配置控制

## 📝 使用示例

### 1. **基本使用**
```go
// 创建服务
config := rca.GetDefaultConfig()
service, err := rca.NewService(ctx, config)

// 处理请求
request := &pd.ProcessRequest{AggrId: 12345}
response, err := service.Process(request)

// 查询状态
status, err := service.GetStatus(12345)

// 获取结果
result, err := service.GetTaskResult(response.TaskId)
```

### 2. **API调用**
```bash
# 触发RCA处理
curl -X POST /api/v1/rca/process \
  -H "Content-Type: application/json" \
  -d '{"aggr_id": 12345}'

# 查询状态
curl /api/v1/rca/status?aggr_id=12345

# 获取结果
curl /api/v1/rca/result?task_id=67890
```

这个新架构彻底移除了旧的兼容代码，提供了清晰、高效、可维护的RCA解决方案！
# 根因分析 (RCA) 模块

## 概述

根因分析 (Root Cause Analysis, RCA) 模块是夜莺监控系统的扩展功能，旨在通过AI技术对告警事件进行二级收敛和根因分析，帮助运维人员快速定位问题根源并提供解决建议。

## 功能特性

- **二级收敛**: 基于AI算法对一级收敛后的告警事件进行进一步的智能聚合
- **根因分析**: 利用大模型技术分析告警事件，提供根因推断和解决建议
- **异步处理**: 采用异步任务机制，避免阻塞用户操作
- **权限控制**: 继承夜莺系统的权限体系，确保数据安全
- **多模型支持**: 支持不同的AI模型和自定义提示词模板

## 架构组件

### 1. 数据模型 (`models/alert_aggregation.go`)

- `AlertAggregation`: 一级收敛数据模型
- `AlertSecondaryAggregation`: 二级收敛数据模型  
- `RCATask`: 根因分析任务模型

### 2. 核心服务

#### 二级收敛服务 (`secondary_aggregation.go`)
- 负责对一级收敛的告警事件进行AI驱动的二级聚合
- 支持配置相似度阈值和时间窗口
- 提供聚合原因和置信度分析

#### 根因分析服务 (`root_cause_analysis.go`)
- 基于二级收敛结果进行深度的根因分析
- 支持自定义提示词模板
- 提供结构化的分析结果和建议

#### 统一服务入口 (`service.go`)
- 提供统一的RCA处理入口
- 协调二级收敛和根因分析流程
- 管理任务状态和错误处理

### 3. API接口 (`center/router/router_rca.go`)

- `POST /api/v1/rca/process`: 触发RCA分析
- `GET /api/v1/rca/status`: 查询分析状态  
- `GET /api/v1/rca/result`: 获取分析结果
- `GET /api/v1/rca/history`: 查看历史记录

## 使用流程

### 1. 触发RCA分析

当用户点击告警邮件中的RCA链接时，前端会调用RCA处理接口：

```bash
curl -X POST /api/v1/rca/process \
  -H "Content-Type: application/json" \
  -d '{"aggr_id": "aggr_12345"}'
```

### 2. 查询分析状态

```bash
curl -X GET /api/v1/rca/status?aggr_id=aggr_12345
```

### 3. 获取分析结果

```bash
curl -X GET /api/v1/rca/result?task_id=task_67890
```

## 配置说明

### RCA配置结构

```json
{
  "secondary_aggregation": {
    "enabled": true,
    "ai_model_url": "https://api.openai.com/v1/chat/completions",
    "api_key": "your-api-key",
    "model_name": "gpt-4",
    "timeout": 30000,
    "max_retries": 3,
    "skip_ssl_verify": false
  },
  "root_cause_analysis": {
    "enabled": true,
    "ai_model_url": "https://api.openai.com/v1/chat/completions", 
    "api_key": "your-api-key",
    "model_name": "gpt-4",
    "prompt_template": "Analyze the following alert events...",
    "timeout": 60000,
    "max_retries": 3,
    "skip_ssl_verify": false,
    "max_tokens": 4000,
    "temperature": 0.3
  }
}
```

### 环境变量配置

- `RCA_AI_API_KEY`: AI模型API密钥
- `RCA_AI_MODEL_URL`: AI模型服务地址
- `RCA_ENABLE_SECONDARY_AGGREGATION`: 是否启用二级收敛
- `RCA_ENABLE_ROOT_CAUSE_ANALYSIS`: 是否启用根因分析

## 数据库表结构

### alert_aggregation (一级收敛表)
```sql
CREATE TABLE alert_aggregation (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  aggr_id VARCHAR(255) NOT NULL UNIQUE,
  event_ids TEXT,
  rule_id BIGINT,
  group_id BIGINT,
  datasource VARCHAR(255),
  cluster VARCHAR(255),
  status INT DEFAULT 0,
  severity INT,
  summary TEXT,
  create_at BIGINT,
  update_at BIGINT,
  INDEX idx_aggr_id (aggr_id)
);
```

### alert_secondary_aggregation (二级收敛表)
```sql
CREATE TABLE alert_secondary_aggregation (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  aggr_id VARCHAR(255) NOT NULL,
  secondary_aggr_id VARCHAR(255) NOT NULL UNIQUE,
  event_ids TEXT,
  root_cause_analysis JSON,
  ai_analysis_result TEXT,
  confidence_score DECIMAL(5,4),
  status INT DEFAULT 0,
  create_at BIGINT,
  update_at BIGINT,
  INDEX idx_secondary_aggr_id (secondary_aggr_id),
  INDEX idx_aggr_id (aggr_id)
);
```

### rca_task (根因分析任务表)
```sql
CREATE TABLE rca_task (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  task_id VARCHAR(255) NOT NULL UNIQUE,
  aggr_id VARCHAR(255) NOT NULL,
  secondary_aggr_id VARCHAR(255),
  task_type VARCHAR(100),
  status INT DEFAULT 0,
  progress INT DEFAULT 0,
  result JSON,
  error_message TEXT,
  request_params JSON,
  ai_model_name VARCHAR(255),
  processing_time BIGINT,
  create_at BIGINT,
  update_at BIGINT,
  start_at BIGINT,
  end_at BIGINT,
  INDEX idx_task_id (task_id),
  INDEX idx_aggr_id (aggr_id)
);
```

## 扩展开发

### 添加新的AI模型支持

1. 在配置中添加新的模型配置
2. 修改HTTP客户端以支持新的API格式
3. 更新响应解析逻辑

### 自定义分析逻辑

1. 实现新的处理器接口
2. 注册到服务中
3. 更新路由配置

### 集成外部系统

1. 添加新的通知渠道
2. 实现数据导出功能
3. 支持第三方分析工具

## 注意事项

1. **AI模型成本**: 根因分析会调用大模型API，请注意控制成本
2. **数据隐私**: 确保敏感信息不会发送到外部AI服务
3. **性能影响**: 异步处理避免了阻塞，但仍需监控系统资源使用
4. **错误处理**: 完善的错误处理和重试机制确保系统稳定性

## TODO列表

- [ ] 实现具体的AI模型调用逻辑
- [ ] 添加配置管理界面
- [ ] 实现分析结果的可视化展示
- [ ] 添加分析质量评估机制
- [ ] 支持批量RCA处理
- [ ] 实现分析结果的历史趋势分析
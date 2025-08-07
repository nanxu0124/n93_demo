package rca

import (
	"github.com/ccfos/nightingale/v6/pd"
	"github.com/ccfos/nightingale/v6/pkg/ctx"
)

// Service RCA服务 - 直接使用新架构的协调器
type Service struct {
	coordinator *pd.Coordinator
}

// NewService 创建RCA服务
func NewService(ctx *ctx.Context, config *pd.Config) (*Service, error) {
	coordinator, err := pd.NewCoordinator(ctx, config)
	if err != nil {
		return nil, err
	}

	return &Service{
		coordinator: coordinator,
	}, nil
}

// Process 处理RCA请求
func (s *Service) Process(request *pd.ProcessRequest) (*pd.ProcessResponse, error) {
	return s.coordinator.Process(request)
}

// GetStatus 获取处理状态
func (s *Service) GetStatus(aggrId int64) (*pd.StatusResponse, error) {
	return s.coordinator.GetStatus(aggrId)
}

// GetTaskResult 获取任务结果
func (s *Service) GetTaskResult(taskId int64) (*pd.TaskResult, error) {
	task, err := s.coordinator.GetTaskResult(taskId)
	if err != nil {
		return nil, err
	}

	return &pd.TaskResult{
		Task:    task,
		Success: true,
	}, nil
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *pd.Config {
	return pd.GetDefaultConfig()
}
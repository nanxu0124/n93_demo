package router

import (
	"net/http"
	"strconv"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pd"
	"github.com/ccfos/nightingale/v6/pd/rca"
	"github.com/gin-gonic/gin"
	"github.com/toolkits/pkg/ginx"
	"github.com/toolkits/pkg/logger"
)

// RCARequest 根因分析请求
type RCARequest struct {
	AggrId int64 `json:"aggr_id" binding:"required"`
}

// rcaProcess 处理根因分析请求
func (rt *Router) rcaProcess(c *gin.Context) {
	var req RCARequest
	ginx.BindJSON(c, &req)

	// 鉴权
	user := c.MustGet("user").(*models.User)
	if err := rt.validateRCAPermission(c, user, req.AggrId); err != nil {
		logger.Errorf("Permission denied for user %s to access aggr %d: %v",
			user.Username, req.AggrId, err)
		ginx.Bomb(http.StatusForbidden, "Permission denied")
		return
	}

	// 获取RCA服务
	rcaService, err := rt.getRCAService()
	if err != nil {
		logger.Errorf("Failed to get RCA service: %v", err)
		ginx.Bomb(http.StatusInternalServerError, "RCA service unavailable")
		return
	}

	// 创建处理请求
	processRequest := &pd.ProcessRequest{
		AggrId: req.AggrId,
	}

	response, err := rcaService.Process(processRequest)
	if err != nil {
		logger.Errorf("Failed to process RCA for aggr %d: %v", req.AggrId, err)
		ginx.Bomb(http.StatusInternalServerError, "Failed to process RCA")
		return
	}

	logger.Infof("RCA process initiated for aggr %d by user %s, task_id: %d",
		req.AggrId, user.Username, response.TaskId)

	ginx.NewRender(c).Data(response, nil)
}

// rcaStatus 获取根因分析状态
func (rt *Router) rcaStatus(c *gin.Context) {
	aggrIdStr := c.Query("aggr_id")
	if aggrIdStr == "" {
		ginx.Bomb(http.StatusBadRequest, "aggr_id is required")
		return
	}

	aggrId, err := strconv.ParseInt(aggrIdStr, 10, 64)
	if err != nil {
		ginx.Bomb(http.StatusBadRequest, "invalid aggr_id")
		return
	}

	// 鉴权
	user := c.MustGet("user").(*models.User)
	if err := rt.validateRCAPermission(c, user, aggrId); err != nil {
		logger.Errorf("Permission denied for user %s to access aggr %d: %v",
			user.Username, aggrId, err)
		ginx.Bomb(http.StatusForbidden, "Permission denied")
		return
	}

	// 获取RCA服务
	rcaService, err := rt.getRCAService()
	if err != nil {
		logger.Errorf("Failed to get RCA service: %v", err)
		ginx.Bomb(http.StatusInternalServerError, "RCA service unavailable")
		return
	}

	status, err := rcaService.GetStatus(aggrId)
	if err != nil {
		logger.Errorf("Failed to get RCA status for aggr %d: %v", aggrId, err)
		ginx.Bomb(http.StatusInternalServerError, "Failed to get RCA status")
		return
	}

	ginx.NewRender(c).Data(status, nil)
}

// rcaResult 获取根因分析结果
func (rt *Router) rcaResult(c *gin.Context) {
	taskIdStr := c.Query("task_id")
	if taskIdStr == "" {
		ginx.Bomb(http.StatusBadRequest, "task_id is required")
		return
	}

	taskId, err := strconv.ParseInt(taskIdStr, 10, 64)
	if err != nil {
		ginx.Bomb(http.StatusBadRequest, "invalid task_id")
		return
	}

	// 获取RCA服务
	rcaService, err := rt.getRCAService()
	if err != nil {
		logger.Errorf("Failed to get RCA service: %v", err)
		ginx.Bomb(http.StatusInternalServerError, "RCA service unavailable")
		return
	}

	result, err := rcaService.GetTaskResult(taskId)
	if err != nil {
		logger.Errorf("Failed to get RCA result for task %d: %v", taskId, err)
		ginx.Bomb(http.StatusNotFound, "Task not found")
		return
	}

	// 检查权限 - 从任务中获取AggrId进行权限验证
	user := c.MustGet("user").(*models.User)
	if err := rt.validateRCAPermission(c, user, result.Task.AggrId); err != nil {
		logger.Errorf("Permission denied for user %s to access task %d: %v",
			user.Username, taskId, err)
		ginx.Bomb(http.StatusForbidden, "Permission denied")
		return
	}

	ginx.NewRender(c).Data(result, nil)
}

// getRCAService 获取RCA服务实例
func (rt *Router) getRCAService() (*rca.Service, error) {
	// 获取默认配置
	config := rca.GetDefaultConfig()
	
	// 创建RCA服务实例
	return rca.NewService(rt.Ctx, config)
}

// validateRCAPermission 验证RCA权限
func (rt *Router) validateRCAPermission(c *gin.Context, user *models.User, aggrId int64) error {
	// TODO: 实现权限验证逻辑
	// 1. 根据aggrId获取聚合事件的业务组信息
	// 2. 检查用户是否对该业务组有读权限
	// 3. 管理员用户拥有所有权限

	if user.Admin {
		return nil
	}

	// TODO: 实现具体的权限检查逻辑
	// aggregation, err := models.AlertAggregationGet(rt.Ctx, aggrId)
	// if err != nil {
	//     return fmt.Errorf("failed to get aggregation: %v", err)
	// }
	//
	// 检查用户对业务组的权限
	// if !rt.checkUserBusiGroupPermission(user, aggregation.GroupId, "r") {
	//     return fmt.Errorf("user has no permission to access business group %d", aggregation.GroupId)
	// }

	return nil
}
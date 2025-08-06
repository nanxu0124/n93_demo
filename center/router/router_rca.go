package router

import (
	"net/http"
	"strconv"

	"github.com/ccfos/nightingale/v6/models"
	"github.com/ccfos/nightingale/v6/pd/rca"
	"github.com/gin-gonic/gin"
	"github.com/toolkits/pkg/ginx"
	"github.com/toolkits/pkg/logger"
)

// RCARequest 根因分析请求
type RCARequest struct {
	AggrId string `json:"aggr_id" binding:"required"`
}

// RCAStatusRequest 根因分析状态查询请求
type RCAStatusRequest struct {
	AggrId string `form:"aggr_id" binding:"required"`
}

// RCAResultRequest 根因分析结果查询请求
type RCAResultRequest struct {
	TaskId string `form:"task_id" binding:"required"`
}

// rcaProcess 处理根因分析请求
// @Summary 触发根因分析
// @Description 根据聚合ID触发二级收敛和根因分析
// @Tags RCA
// @Accept json
// @Produce json
// @Param body body RCARequest true "聚合ID"
// @Success 200 {object} rca.RCAResponse
// @Failure 400 {object} ginx.Result
// @Failure 500 {object} ginx.Result
// @Router /api/v1/rca/process [post]
func (rt *Router) rcaProcess(c *gin.Context) {
	var req RCARequest
	ginx.BindJSON(c, &req)

	// TODO: 验证用户权限
	// 检查用户是否有权限访问该聚合事件
	user := c.MustGet("user").(*models.User)
	if err := rt.validateRCAPermission(c, user, req.AggrId); err != nil {
		logger.Errorf("Permission denied for user %s to access aggr %s: %v",
			user.Username, req.AggrId, err)
		//ginx.NewRender(c).Forbidden("Permission denied")
		return
	}

	// TODO: 获取RCA服务实例
	rcaService, err := rt.getRCAService()
	if err != nil {
		logger.Errorf("Failed to get RCA service: %v", err)
		//ginx.NewRender(c).InternalServerError("RCA service unavailable")
		return
	}

	// TODO: 执行根因分析
	response, err := rcaService.ProcessRCA(req.AggrId)
	if err != nil {
		logger.Errorf("Failed to process RCA for aggr %s: %v", req.AggrId, err)
		//ginx.NewRender(c).InternalServerError("Failed to process RCA")
		return
	}

	logger.Infof("RCA process initiated for aggr %s by user %s, task_id: %s",
		req.AggrId, user.Username, response.TaskId)

	ginx.NewRender(c).Data(response, nil)
}

// rcaStatus 获取根因分析状态
// @Summary 获取根因分析状态
// @Description 根据聚合ID获取根因分析的执行状态
// @Tags RCA
// @Accept json
// @Produce json
// @Param aggr_id query string true "聚合ID"
// @Success 200 {object} rca.RCAStatusResponse
// @Failure 400 {object} ginx.Result
// @Failure 500 {object} ginx.Result
// @Router /api/v1/rca/status [get]
func (rt *Router) rcaStatus(c *gin.Context) {
	var req RCAStatusRequest
	ginx.BindJSON(c, &req)

	// TODO: 验证用户权限
	user := c.MustGet("user").(*models.User)
	if err := rt.validateRCAPermission(c, user, req.AggrId); err != nil {
		logger.Errorf("Permission denied for user %s to access aggr %s: %v",
			user.Username, req.AggrId, err)
		//ginx.NewRender(c).Forbidden("Permission denied")
		return
	}

	// TODO: 获取RCA服务实例
	rcaService, err := rt.getRCAService()
	if err != nil {
		logger.Errorf("Failed to get RCA service: %v", err)
		//ginx.NewRender(c).InternalServerError("RCA service unavailable")
		return
	}

	// TODO: 获取RCA状态
	response, err := rcaService.GetRCAStatus(req.AggrId)
	if err != nil {
		logger.Errorf("Failed to get RCA status for aggr %s: %v", req.AggrId, err)
		//ginx.NewRender(c).InternalServerError("Failed to get RCA status")
		return
	}

	ginx.NewRender(c).Data(response, nil)
}

// rcaResult 获取根因分析结果
// @Summary 获取根因分析结果
// @Description 根据任务ID获取具体的根因分析结果
// @Tags RCA
// @Accept json
// @Produce json
// @Param task_id query string true "任务ID"
// @Success 200 {object} models.RCATask
// @Failure 400 {object} ginx.Result
// @Failure 404 {object} ginx.Result
// @Failure 500 {object} ginx.Result
// @Router /api/v1/rca/result [get]
func (rt *Router) rcaResult(c *gin.Context) {
	var req RCAResultRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Errorf("Invalid query parameters: %v", err)
		ginx.NewRender(c).BadRequest("Invalid query parameters")
		return
	}

	// TODO: 获取RCA服务实例
	rcaService, err := rt.getRCAService()
	if err != nil {
		logger.Errorf("Failed to get RCA service: %v", err)
		ginx.NewRender(c).InternalServerError("RCA service unavailable")
		return
	}

	// TODO: 获取任务结果
	task, err := rcaService.GetRCAResult(req.TaskId)
	if err != nil {
		logger.Errorf("Failed to get RCA result for task %s: %v", req.TaskId, err)
		ginx.NewRender(c).NotFound("Task not found")
		return
	}

	// TODO: 验证用户权限 - 检查用户是否有权限访问该任务
	user := c.MustGet("user").(*models.User)
	if err := rt.validateRCAPermission(c, user, task.AggrId); err != nil {
		logger.Errorf("Permission denied for user %s to access task %s: %v",
			user.Username, req.TaskId, err)
		ginx.NewRender(c).Forbidden("Permission denied")
		return
	}

	ginx.NewRender(c).Data(task, nil)
}

// rcaHistory 获取RCA历史记录
// @Summary 获取RCA历史记录
// @Description 获取用户有权限访问的RCA历史记录
// @Tags RCA
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Param status query int false "状态过滤"
// @Success 200 {object} ginx.Result
// @Failure 400 {object} ginx.Result
// @Failure 500 {object} ginx.Result
// @Router /api/v1/rca/history [get]
func (rt *Router) rcaHistory(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "-1"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// TODO: 实现获取RCA历史记录的逻辑
	// 1. 获取用户权限范围内的业务组
	// 2. 查询对应的RCA任务
	// 3. 分页返回结果

	user := c.MustGet("user").(*models.User)
	logger.Infof("Getting RCA history for user %s, page: %d, limit: %d, status: %d",
		user.Username, page, limit, status)

	// 暂时返回空列表
	result := gin.H{
		"list":  []interface{}{},
		"total": 0,
		"page":  page,
		"limit": limit,
	}

	ginx.NewRender(c).Data(result, nil)
}

// validateRCAPermission 验证RCA权限
func (rt *Router) validateRCAPermission(c *gin.Context, user *models.User, aggrId string) error {
	// TODO: 实现权限验证逻辑
	// 1. 根据aggrId获取聚合事件的业务组信息
	// 2. 检查用户是否对该业务组有读权限
	// 3. 管理员用户拥有所有权限

	if user.Admin {
		return nil
	}

	// TODO: 查询聚合事件的业务组信息
	// aggregation, err := models.AlertAggregationGet(rt.Ctx, aggrId)
	// if err != nil {
	//     return fmt.Errorf("failed to get aggregation: %v", err)
	// }

	// TODO: 检查用户对业务组的权限
	// if !rt.checkUserBusiGroupPermission(user, aggregation.GroupId, "r") {
	//     return fmt.Errorf("user has no permission to access business group %d", aggregation.GroupId)
	// }

	return nil
}

// getRCAService 获取RCA服务实例
func (rt *Router) getRCAService() (*rca.RCAService, error) {
	// TODO: 实现RCA服务的获取逻辑
	// 1. 从配置中加载RCA配置
	// 2. 创建RCA服务实例
	// 3. 可以考虑做成单例模式

	config := rca.GetDefaultRCAConfig()
	return rca.NewRCAService(rt.Ctx, config), nil
}

// checkUserBusiGroupPermission 检查用户业务组权限
func (rt *Router) checkUserBusiGroupPermission(user *models.User, groupId int64, operation string) bool {
	// TODO: 实现用户业务组权限检查
	// 可以参考现有的权限检查实现
	return true
}

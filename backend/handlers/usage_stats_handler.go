package handlers

import (
	"myai-backend/models"
	"myai-backend/services"
	"myai-backend/utils"

	"github.com/gin-gonic/gin"
)

type UsageStatsHandler struct {
	usageStatsService *services.UsageStatsService
}

func NewUsageStatsHandler(usageStatsService *services.UsageStatsService) *UsageStatsHandler {
	return &UsageStatsHandler{
		usageStatsService: usageStatsService,
	}
}

// GetUsageStats 获取用户使用统计
func (h *UsageStatsHandler) GetUsageStats(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	stats, err := h.usageStatsService.GetOrCreateUsageStats(userID)
	if err != nil {
		utils.InternalError(c, "获取统计数据失败: "+err.Error())
		return
	}

	utils.Success(c, stats, "获取成功")
}

// UpdateUsageStats 更新使用统计
func (h *UsageStatsHandler) UpdateUsageStats(c *gin.Context) {
	var request models.UsageStatsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ValidationError(c, err)
		return
	}

	stats, err := h.usageStatsService.UpdateUsageStats(request.UserID, &request)
	if err != nil {
		utils.InternalError(c, "更新统计数据失败: "+err.Error())
		return
	}

	utils.Success(c, stats, "更新成功")
}

// IncrementChatCount 增加对话次数
func (h *UsageStatsHandler) IncrementChatCount(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	err := h.usageStatsService.IncrementChatCount(userID)
	if err != nil {
		utils.InternalError(c, "增加对话次数失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "增加对话次数成功")
}

// IncrementDietAnalysisCount 增加饮食分析次数
func (h *UsageStatsHandler) IncrementDietAnalysisCount(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	err := h.usageStatsService.IncrementDietAnalysisCount(userID)
	if err != nil {
		utils.InternalError(c, "增加饮食分析次数失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "增加饮食分析次数成功")
}

// IncrementTCMAnalysisCount 增加中医分析次数
func (h *UsageStatsHandler) IncrementTCMAnalysisCount(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	err := h.usageStatsService.IncrementTCMAnalysisCount(userID)
	if err != nil {
		utils.InternalError(c, "增加中医分析次数失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "增加中医分析次数成功")
}

// IncrementExerciseRecords 增加运动记录次数
func (h *UsageStatsHandler) IncrementExerciseRecords(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	err := h.usageStatsService.IncrementExerciseRecords(userID)
	if err != nil {
		utils.InternalError(c, "增加运动记录次数失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "增加运动记录次数成功")
}

// AddChatSession 添加聊天会话
func (h *UsageStatsHandler) AddChatSession(c *gin.Context) {
	userID := c.Query("user_id")
	sessionID := c.Query("session_id")

	if userID == "" || sessionID == "" {
		utils.BadRequest(c, "用户ID和会话ID不能为空")
		return
	}

	err := h.usageStatsService.AddChatSession(userID, sessionID)
	if err != nil {
		utils.InternalError(c, "添加聊天会话失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "添加聊天会话成功")
}

// SyncFromLocal 从本地数据同步
func (h *UsageStatsHandler) SyncFromLocal(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	var localStats map[string]interface{}
	if err := c.ShouldBindJSON(&localStats); err != nil {
		utils.ValidationError(c, err)
		return
	}

	err := h.usageStatsService.SyncFromLocal(userID, localStats)
	if err != nil {
		utils.InternalError(c, "同步本地数据失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "同步本地数据成功")
}

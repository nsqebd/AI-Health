package handlers

import (
	"myai-backend/models"
	"myai-backend/services"
	"net/http"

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
		c.JSON(http.StatusBadRequest, models.GetUsageStatsResponse{
			Success: false,
			Message: "用户ID不能为空",
		})
		return
	}

	stats, err := h.usageStatsService.GetOrCreateUsageStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GetUsageStatsResponse{
			Success: false,
			Message: "获取统计数据失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.GetUsageStatsResponse{
		Success: true,
		Message: "获取成功",
		Data:    stats,
	})
}

// UpdateUsageStats 更新使用统计
func (h *UsageStatsHandler) UpdateUsageStats(c *gin.Context) {
	var request models.UsageStatsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, models.UsageStatsResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	stats, err := h.usageStatsService.UpdateUsageStats(request.UserID, &request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.UsageStatsResponse{
			Success: false,
			Message: "更新统计数据失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.UsageStatsResponse{
		Success: true,
		Message: "更新成功",
		Data:    stats,
	})
}

// IncrementChatCount 增加对话次数
func (h *UsageStatsHandler) IncrementChatCount(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	err := h.usageStatsService.IncrementChatCount(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "增加对话次数失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "增加对话次数成功",
	})
}

// IncrementDietAnalysisCount 增加饮食分析次数
func (h *UsageStatsHandler) IncrementDietAnalysisCount(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	err := h.usageStatsService.IncrementDietAnalysisCount(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "增加饮食分析次数失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "增加饮食分析次数成功",
	})
}

// IncrementTCMAnalysisCount 增加中医分析次数
func (h *UsageStatsHandler) IncrementTCMAnalysisCount(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	err := h.usageStatsService.IncrementTCMAnalysisCount(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "增加中医分析次数失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "增加中医分析次数成功",
	})
}

// IncrementExerciseRecords 增加运动记录次数
func (h *UsageStatsHandler) IncrementExerciseRecords(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	err := h.usageStatsService.IncrementExerciseRecords(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "增加运动记录次数失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "增加运动记录次数成功",
	})
}

// AddChatSession 添加聊天会话
func (h *UsageStatsHandler) AddChatSession(c *gin.Context) {
	userID := c.Query("user_id")
	sessionID := c.Query("session_id")

	if userID == "" || sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID和会话ID不能为空",
		})
		return
	}

	err := h.usageStatsService.AddChatSession(userID, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "添加聊天会话失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "添加聊天会话成功",
	})
}

// SyncFromLocal 从本地数据同步
func (h *UsageStatsHandler) SyncFromLocal(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	var localStats map[string]interface{}
	if err := c.ShouldBindJSON(&localStats); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	err := h.usageStatsService.SyncFromLocal(userID, localStats)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "同步数据失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "同步数据成功",
	})
}

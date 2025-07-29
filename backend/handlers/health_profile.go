package handlers

import (
	"fmt"
	"net/http"

	"myai-backend/models"
	"myai-backend/services"

	"github.com/gin-gonic/gin"
)

// HealthProfileHandler 健康档案处理器
type HealthProfileHandler struct {
	healthProfileService *services.HealthProfileService
	userService          *services.UserService
}

// NewHealthProfileHandler 创建健康档案处理器
func NewHealthProfileHandler(healthProfileService *services.HealthProfileService, userService *services.UserService) *HealthProfileHandler {
	return &HealthProfileHandler{
		healthProfileService: healthProfileService,
		userService:          userService,
	}
}

// GetHealthProfile 获取健康档案
func (h *HealthProfileHandler) GetHealthProfile(c *gin.Context) {
	var req models.GetHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.HealthProfileResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 获取健康档案
	profile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		fmt.Printf("健康档案查询失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, models.HealthProfileResponse{
			Success: false,
			Message: "获取健康档案失败: " + err.Error(),
		})
		return
	}

	if profile == nil {
		c.JSON(http.StatusOK, models.HealthProfileResponse{
			Success: true,
			Message: "健康档案不存在",
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, models.HealthProfileResponse{
		Success: true,
		Message: "获取健康档案成功",
		Data:    profile,
	})
}

// UpdateHealthProfile 更新健康档案
func (h *HealthProfileHandler) UpdateHealthProfile(c *gin.Context) {
	var req models.UpdateHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.HealthProfileResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建更新数据
	updates := make(map[string]interface{})
	if req.HealthGoal != "" {
		updates["health_goal"] = req.HealthGoal
	}
	if req.ExerciseFrequency != "" {
		updates["exercise_frequency"] = req.ExerciseFrequency
	}
	if req.DietPreference != "" {
		updates["diet_preference"] = req.DietPreference
	}
	if req.SleepQuality != "" {
		updates["sleep_quality"] = req.SleepQuality
	}
	if req.StressLevel != "" {
		updates["stress_level"] = req.StressLevel
	}
	if req.Smoking != "" {
		updates["smoking"] = req.Smoking
	}
	if req.Drinking != "" {
		updates["drinking"] = req.Drinking
	}
	if req.WorkType != "" {
		updates["work_type"] = req.WorkType
	}

	// 更新健康档案
	if err := h.healthProfileService.CreateOrUpdateHealthProfile(req.UserID, updates); err != nil {
		c.JSON(http.StatusInternalServerError, models.HealthProfileResponse{
			Success: false,
			Message: "更新健康档案失败: " + err.Error(),
		})
		return
	}

	// 获取更新后的健康档案
	profile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.HealthProfileResponse{
			Success: false,
			Message: "获取更新后的健康档案失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.HealthProfileResponse{
		Success: true,
		Message: "更新健康档案成功",
		Data:    profile,
	})
}

// DeleteHealthProfile 删除健康档案
func (h *HealthProfileHandler) DeleteHealthProfile(c *gin.Context) {
	var req models.GetHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.HealthProfileResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := h.healthProfileService.DeleteHealthProfile(req.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, models.HealthProfileResponse{
			Success: false,
			Message: "删除健康档案失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.HealthProfileResponse{
		Success: true,
		Message: "删除健康档案成功",
	})
}

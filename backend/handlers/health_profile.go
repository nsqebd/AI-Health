package handlers

import (
	"fmt"

	"myai-backend/models"
	"myai-backend/services"
	"myai-backend/utils"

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
		utils.ValidationError(c, err)
		return
	}

	// 获取健康档案
	profile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		fmt.Printf("健康档案查询失败: %v\n", err)
		utils.InternalError(c, "获取健康档案失败: "+err.Error())
		return
	}

	if profile == nil {
		utils.Success(c, nil, "健康档案不存在")
		return
	}

	utils.Success(c, profile, "获取健康档案成功")
}

// UpdateHealthProfile 更新健康档案
func (h *HealthProfileHandler) UpdateHealthProfile(c *gin.Context) {
	var req models.UpdateHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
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
	err := h.healthProfileService.CreateOrUpdateHealthProfile(req.UserID, updates)
	if err != nil {
		fmt.Printf("健康档案更新失败: %v\n", err)
		utils.InternalError(c, "更新健康档案失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "健康档案更新成功")
}

// DeleteHealthProfile 删除健康档案
func (h *HealthProfileHandler) DeleteHealthProfile(c *gin.Context) {
	var req models.GetHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 删除健康档案
	err := h.healthProfileService.DeleteHealthProfile(req.UserID)
	if err != nil {
		fmt.Printf("健康档案删除失败: %v\n", err)
		utils.InternalError(c, "删除健康档案失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "健康档案删除成功")
}

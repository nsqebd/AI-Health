package handlers

import (
	"myai-backend/models"
	"myai-backend/services"
	"myai-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthTagHandler 健康标签处理器
type HealthTagHandler struct {
	healthTagService     *services.HealthTagService
	healthProfileService *services.HealthProfileService
	userService          *services.UserService
}

// NewHealthTagHandler 创建健康标签处理器
func NewHealthTagHandler(healthTagService *services.HealthTagService, healthProfileService *services.HealthProfileService, userService *services.UserService) *HealthTagHandler {
	return &HealthTagHandler{
		healthTagService:     healthTagService,
		healthProfileService: healthProfileService,
		userService:          userService,
	}
}

// GenerateHealthTags 生成健康标签
func (h *HealthTagHandler) GenerateHealthTags(c *gin.Context) {
	var req models.GenerateHealthTagsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 获取用户信息
	user, err := h.userService.GetUserByID(req.UserID)
	if err != nil {
		utils.InternalError(c, "获取用户信息失败: "+err.Error())
		return
	}

	// 获取健康档案
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		utils.InternalError(c, "获取健康档案失败: "+err.Error())
		return
	}

	// 生成健康标签
	tags, err := h.healthTagService.GenerateHealthTags(healthProfile, user)
	if err != nil {
		utils.InternalError(c, "生成健康标签失败: "+err.Error())
		return
	}

	// 保存标签到健康档案
	if healthProfile != nil {
		healthProfile.SetHealthTags(tags)
		err = h.healthProfileService.UpdateHealthProfile(healthProfile)
		if err != nil {
			utils.InternalError(c, "保存健康标签失败: "+err.Error())
			return
		}
	}

	utils.Success(c, tags, "健康标签生成成功")
}

// UpdateHealthTags 更新健康标签
func (h *HealthTagHandler) UpdateHealthTags(c *gin.Context) {
	var req struct {
		UserID     string             `json:"user_id" binding:"required"`
		HealthTags []models.HealthTag `json:"health_tags"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 获取健康档案
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		utils.InternalError(c, "获取健康档案失败: "+err.Error())
		return
	}

	if healthProfile == nil {
		utils.Error(c, http.StatusNotFound, "健康档案不存在")
		return
	}

	// 更新健康标签
	healthProfile.SetHealthTags(req.HealthTags)
	err = h.healthProfileService.UpdateHealthProfile(healthProfile)
	if err != nil {
		utils.InternalError(c, "更新健康标签失败: "+err.Error())
		return
	}

	utils.Success(c, req.HealthTags, "健康标签更新成功")
}

// GetHealthTags 获取健康标签
func (h *HealthTagHandler) GetHealthTags(c *gin.Context) {
	var req models.GetHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 获取健康档案
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		utils.InternalError(c, "获取健康档案失败: "+err.Error())
		return
	}

	if healthProfile == nil {
		utils.Success(c, []models.HealthTag{}, "健康档案不存在")
		return
	}

	// 获取健康标签
	tags := healthProfile.GetHealthTags()
	utils.Success(c, tags, "获取健康标签成功")
}

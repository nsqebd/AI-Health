package handlers

import (
	"myai-backend/models"
	"myai-backend/services"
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
		c.JSON(http.StatusBadRequest, models.GenerateHealthTagsResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 获取用户信息
	user, err := h.userService.GetUserByID(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GenerateHealthTagsResponse{
			Success: false,
			Message: "获取用户信息失败: " + err.Error(),
		})
		return
	}

	// 获取健康档案
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GenerateHealthTagsResponse{
			Success: false,
			Message: "获取健康档案失败: " + err.Error(),
		})
		return
	}

	// 生成健康标签
	tags, err := h.healthTagService.GenerateHealthTags(healthProfile, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GenerateHealthTagsResponse{
			Success: false,
			Message: "生成健康标签失败: " + err.Error(),
		})
		return
	}

	// 保存标签到健康档案
	if healthProfile != nil {
		healthProfile.SetHealthTags(tags)
		err = h.healthProfileService.UpdateHealthProfile(healthProfile)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.GenerateHealthTagsResponse{
				Success: false,
				Message: "保存健康标签失败: " + err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, models.GenerateHealthTagsResponse{
		Success: true,
		Message: "健康标签生成成功",
		Data:    tags,
	})
}

// UpdateHealthTags 更新健康标签
func (h *HealthTagHandler) UpdateHealthTags(c *gin.Context) {
	var req struct {
		UserID     string             `json:"user_id" binding:"required"`
		HealthTags []models.HealthTag `json:"health_tags"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 获取健康档案
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取健康档案失败: " + err.Error(),
		})
		return
	}

	// 如果健康档案不存在，创建一个新的
	if healthProfile == nil {
		healthProfile = &models.HealthProfile{
			UserID: req.UserID,
		}
	}

	// 更新健康标签
	healthProfile.SetHealthTags(req.HealthTags)

	// 保存到数据库
	if healthProfile.ID == "" {
		err = h.healthProfileService.CreateHealthProfile(healthProfile)
	} else {
		err = h.healthProfileService.UpdateHealthProfile(healthProfile)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "保存健康标签失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "健康标签更新成功",
		"data":    req.HealthTags,
	})
}

// GetHealthTags 获取健康标签
func (h *HealthTagHandler) GetHealthTags(c *gin.Context) {
	var req models.GetHealthProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.GenerateHealthTagsResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 获取健康档案
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GenerateHealthTagsResponse{
			Success: false,
			Message: "获取健康档案失败: " + err.Error(),
		})
		return
	}

	if healthProfile == nil {
		c.JSON(http.StatusOK, models.GenerateHealthTagsResponse{
			Success: true,
			Message: "暂无健康标签",
			Data:    []models.HealthTag{},
		})
		return
	}

	tags := healthProfile.GetHealthTags()
	c.JSON(http.StatusOK, models.GenerateHealthTagsResponse{
		Success: true,
		Message: "获取健康标签成功",
		Data:    tags,
	})
}

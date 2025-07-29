package handlers

import (
	"net/http"
	"strconv"

	"myai-backend/models"
	"myai-backend/services"

	"github.com/gin-gonic/gin"
)

// ImageHandler 每日推荐处理器
type ImageHandler struct {
	imageService *services.ImageService
}

// NewImageHandler 创建新的图片处理器
func NewImageHandler(imageService *services.ImageService) *ImageHandler {
	return &ImageHandler{
		imageService: imageService,
	}
}

// GetDailyRecommendations 获取每日推荐
func (h *ImageHandler) GetDailyRecommendations(c *gin.Context) {
	limitStr := c.Query("limit")
	limit := 3 // 默认推荐3个

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	dishes, err := h.imageService.GetDailyRecommendations(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取每日推荐失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    dishes,
	})
}

// CreateDailyRecommendation 创建每日推荐菜品
func (h *ImageHandler) CreateDailyRecommendation(c *gin.Context) {
	var dish models.DailyRecommendation
	if err := c.ShouldBindJSON(&dish); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	err := h.imageService.CreateDailyRecommendation(&dish)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "创建每日推荐菜品失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "每日推荐菜品创建成功",
		"data":    dish,
	})
}

// UpdateDailyRecommendation 更新每日推荐菜品
func (h *ImageHandler) UpdateDailyRecommendation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "无效的菜品ID",
		})
		return
	}

	var dish models.DailyRecommendation
	if err := c.ShouldBindJSON(&dish); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	dish.ID = id
	err = h.imageService.UpdateDailyRecommendation(&dish)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "更新每日推荐菜品失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "每日推荐菜品更新成功",
		"data":    dish,
	})
}

// DeleteDailyRecommendation 删除每日推荐菜品
func (h *ImageHandler) DeleteDailyRecommendation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "无效的菜品ID",
		})
		return
	}

	err = h.imageService.DeleteDailyRecommendation(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "删除每日推荐菜品失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "每日推荐菜品删除成功",
	})
}

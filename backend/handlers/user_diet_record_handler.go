package handlers

import (
	"net/http"

	"myai-backend/services"

	"github.com/gin-gonic/gin"
)

// UserDietRecordHandler 用户饮食记录处理器
type UserDietRecordHandler struct {
	dietRecordService *services.UserDietRecordService
}

// NewUserDietRecordHandler 创建用户饮食记录处理器
func NewUserDietRecordHandler(dietRecordService *services.UserDietRecordService) *UserDietRecordHandler {
	return &UserDietRecordHandler{
		dietRecordService: dietRecordService,
	}
}

// CreateDietRecordRequest 创建饮食记录请求
type CreateDietRecordRequest struct {
	UserID   string   `json:"user_id" binding:"required"`
	MealType string   `json:"meal_type" binding:"required"`
	Dishes   []string `json:"dishes" binding:"required"`
}

// CreateDietRecord 创建饮食记录
func (h *UserDietRecordHandler) CreateDietRecord(c *gin.Context) {
	var req CreateDietRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	err := h.dietRecordService.CreateDietRecord(req.UserID, req.MealType, req.Dishes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "创建饮食记录失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "饮食记录创建成功",
	})
}

// GetRecentDietRecordsRequest 获取最近饮食记录请求
type GetRecentDietRecordsRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Days   int    `json:"days" binding:"required"`
}

// GetRecentDietRecords 获取用户最近饮食记录
func (h *UserDietRecordHandler) GetRecentDietRecords(c *gin.Context) {
	var req GetRecentDietRecordsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	records, err := h.dietRecordService.GetRecentDietRecords(req.UserID, req.Days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取饮食记录失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取饮食记录成功",
		"data":    records,
	})
}

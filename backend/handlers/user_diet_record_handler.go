package handlers

import (
	"myai-backend/services"
	"myai-backend/utils"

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
		utils.ValidationError(c, err)
		return
	}

	err := h.dietRecordService.CreateDietRecord(req.UserID, req.MealType, req.Dishes)
	if err != nil {
		utils.InternalError(c, "创建饮食记录失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "饮食记录创建成功")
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
		utils.ValidationError(c, err)
		return
	}

	records, err := h.dietRecordService.GetRecentDietRecords(req.UserID, req.Days)
	if err != nil {
		utils.InternalError(c, "获取饮食记录失败: "+err.Error())
		return
	}

	utils.Success(c, records, "获取饮食记录成功")
}

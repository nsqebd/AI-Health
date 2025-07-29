package handlers

import (
	"myai-backend/models"
	"myai-backend/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ExerciseVideoHandler 运动视频处理器
type ExerciseVideoHandler struct {
	videoService *services.ExerciseVideoService
}

// NewExerciseVideoHandler 创建新的视频处理器
func NewExerciseVideoHandler(videoService *services.ExerciseVideoService) *ExerciseVideoHandler {
	return &ExerciseVideoHandler{
		videoService: videoService,
	}
}

// UploadVideo 上传视频
func (h *ExerciseVideoHandler) UploadVideo(c *gin.Context) {
	var req models.CreateExerciseVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 直接使用请求体中的用户ID
	if req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	video, err := h.videoService.CreateVideo(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "上传视频失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "视频上传成功",
		"data": gin.H{
			"video_id": video.ID,
		},
	})
}

// GetVideo 获取视频详情
func (h *ExerciseVideoHandler) GetVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "视频ID不能为空",
		})
		return
	}

	video, err := h.videoService.GetVideoByID(videoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "视频不存在: " + err.Error(),
		})
		return
	}

	// 检查用户权限
	userID := c.GetString("user_id")
	if userID != video.UserID {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "无权访问此视频",
		})
		return
	}

	response := models.ExerciseVideoResponse{
		ID:             video.ID,
		UserID:         video.UserID,
		VideoName:      video.VideoName,
		ActionType:     video.ActionType,
		Duration:       video.Duration,
		FileSize:       video.FileSize,
		AnalysisResult: video.AnalysisResult,
		Score:          video.Score,
		SearchCount:    video.SearchCount,
		Status:         video.Status,
		CreatedAt:      video.CreatedAt,
		UpdatedAt:      video.UpdatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
	})
}

// GetVideos 获取用户视频列表
func (h *ExerciseVideoHandler) GetVideos(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	// 获取分页参数
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	videos, total, err := h.videoService.GetVideosByUserID(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取视频列表失败: " + err.Error(),
		})
		return
	}

	// 转换为响应格式
	var responseVideos []models.ExerciseVideoResponse
	for _, video := range videos {
		responseVideo := models.ExerciseVideoResponse{
			ID:             video.ID,
			UserID:         video.UserID,
			VideoName:      video.VideoName,
			ActionType:     video.ActionType,
			Duration:       video.Duration,
			FileSize:       video.FileSize,
			AnalysisResult: video.AnalysisResult,
			Score:          video.Score,
			SearchCount:    video.SearchCount,
			Status:         video.Status,
			CreatedAt:      video.CreatedAt,
			UpdatedAt:      video.UpdatedAt,
		}
		responseVideos = append(responseVideos, responseVideo)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": models.ExerciseVideoListResponse{
			Videos: responseVideos,
			Total:  total,
		},
	})
}

// UpdateVideo 更新视频信息
func (h *ExerciseVideoHandler) UpdateVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "视频ID不能为空",
		})
		return
	}

	var req models.UpdateExerciseVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	err := h.videoService.UpdateVideo(videoID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "更新视频失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "视频更新成功",
	})
}

// DeleteVideo 删除视频
func (h *ExerciseVideoHandler) DeleteVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "视频ID不能为空",
		})
		return
	}

	err := h.videoService.DeleteVideo(videoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "删除视频失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "视频删除成功",
	})
}

// GetPopularActions 获取常用运动类型
func (h *ExerciseVideoHandler) GetPopularActions(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	actions, err := h.videoService.GetPopularActions(userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取常用运动类型失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    actions,
	})
}

// GetVideoStats 获取视频统计信息
func (h *ExerciseVideoHandler) GetVideoStats(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	stats, err := h.videoService.GetVideoStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取统计信息失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

package handlers

import (
	"myai-backend/models"
	"myai-backend/services"
	"myai-backend/utils"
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
		utils.ValidationError(c, err)
		return
	}

	// 直接使用请求体中的用户ID
	if req.UserID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	video, err := h.videoService.CreateVideo(&req)
	if err != nil {
		utils.InternalError(c, "上传视频失败: "+err.Error())
		return
	}

	response := gin.H{
		"video_id": video.ID,
	}
	utils.Success(c, response, "视频上传成功")
}

// GetVideo 获取视频详情
func (h *ExerciseVideoHandler) GetVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		utils.BadRequest(c, "视频ID不能为空")
		return
	}

	video, err := h.videoService.GetVideoByID(videoID)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "视频不存在: "+err.Error())
		return
	}

	// 检查用户权限
	userID := c.GetString("user_id")
	if userID != video.UserID {
		utils.Error(c, http.StatusForbidden, "无权访问此视频")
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
		Status:         video.Status,
		CreatedAt:      video.CreatedAt,
		UpdatedAt:      video.UpdatedAt,
	}

	utils.Success(c, response, "获取视频详情成功")
}

// GetVideos 获取视频列表
func (h *ExerciseVideoHandler) GetVideos(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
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
		utils.InternalError(c, "获取视频列表失败: "+err.Error())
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

	response := models.ExerciseVideoListResponse{
		Videos: responseVideos,
		Total:  total,
	}
	utils.Success(c, response, "获取视频列表成功")
}

// UpdateVideo 更新视频信息
func (h *ExerciseVideoHandler) UpdateVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		utils.BadRequest(c, "视频ID不能为空")
		return
	}

	var req models.UpdateExerciseVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	err := h.videoService.UpdateVideo(videoID, &req)
	if err != nil {
		utils.InternalError(c, "更新视频失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "视频更新成功")
}

// DeleteVideo 删除视频
func (h *ExerciseVideoHandler) DeleteVideo(c *gin.Context) {
	videoID := c.Param("id")
	if videoID == "" {
		utils.BadRequest(c, "视频ID不能为空")
		return
	}

	err := h.videoService.DeleteVideo(videoID)
	if err != nil {
		utils.InternalError(c, "删除视频失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "视频删除成功")
}

// GetPopularActions 获取热门动作类型
func (h *ExerciseVideoHandler) GetPopularActions(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	actions, err := h.videoService.GetPopularActions(userID, limit)
	if err != nil {
		utils.InternalError(c, "获取热门动作失败: "+err.Error())
		return
	}

	utils.Success(c, actions, "获取热门动作成功")
}

// GetVideoStats 获取视频统计信息
func (h *ExerciseVideoHandler) GetVideoStats(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	stats, err := h.videoService.GetVideoStats(userID)
	if err != nil {
		utils.InternalError(c, "获取视频统计失败: "+err.Error())
		return
	}

	utils.Success(c, stats, "获取视频统计成功")
}

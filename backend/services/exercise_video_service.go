package services

import (
	"errors"
	"myai-backend/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ExerciseVideoService 运动视频服务
type ExerciseVideoService struct {
	db *gorm.DB
}

// NewExerciseVideoService 创建新的视频服务
func NewExerciseVideoService(db *gorm.DB) *ExerciseVideoService {
	return &ExerciseVideoService{
		db: db,
	}
}

// CreateVideo 创建视频记录
func (s *ExerciseVideoService) CreateVideo(req *models.CreateExerciseVideoRequest) (*models.ExerciseVideo, error) {
	video := &models.ExerciseVideo{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		VideoData: req.VideoData,
		VideoName: req.VideoName,
		Duration:  req.Duration,
		FileSize:  req.FileSize,
		Status:    "uploaded",
	}

	if err := s.db.Create(video).Error; err != nil {
		return nil, err
	}

	return video, nil
}

// GetVideoByID 根据ID获取视频
func (s *ExerciseVideoService) GetVideoByID(id string) (*models.ExerciseVideo, error) {
	var video models.ExerciseVideo
	if err := s.db.Where("id = ? AND deleted_at IS NULL", id).First(&video).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("视频不存在")
		}
		return nil, err
	}

	// 增加搜索次数
	s.db.Model(&video).UpdateColumn("search_count", gorm.Expr("search_count + 1"))

	return &video, nil
}

// GetVideosByUserID 获取用户的视频列表
func (s *ExerciseVideoService) GetVideosByUserID(userID string, limit, offset int) ([]models.ExerciseVideo, int64, error) {
	var videos []models.ExerciseVideo
	var total int64

	// 获取总数
	if err := s.db.Model(&models.ExerciseVideo{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取视频列表
	if err := s.db.Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&videos).Error; err != nil {
		return nil, 0, err
	}

	return videos, total, nil
}

// UpdateVideo 更新视频信息
func (s *ExerciseVideoService) UpdateVideo(id string, req *models.UpdateExerciseVideoRequest) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if req.ActionType != "" {
		updates["action_type"] = req.ActionType
	}
	if req.AnalysisResult != "" {
		updates["analysis_result"] = req.AnalysisResult
	}
	if req.Score > 0 {
		updates["score"] = req.Score
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	return s.db.Model(&models.ExerciseVideo{}).Where("id = ? AND deleted_at IS NULL", id).Updates(updates).Error
}

// DeleteVideo 删除视频（软删除）
func (s *ExerciseVideoService) DeleteVideo(id string) error {
	return s.db.Model(&models.ExerciseVideo{}).Where("id = ?", id).Update("deleted_at", time.Now()).Error
}

// GetPopularActions 获取用户常用的运动类型
func (s *ExerciseVideoService) GetPopularActions(userID string, limit int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	err := s.db.Model(&models.ExerciseVideo{}).
		Select("action_type, COUNT(*) as count, MAX(created_at) as last_time").
		Where("user_id = ? AND action_type IS NOT NULL AND action_type != '' AND deleted_at IS NULL", userID).
		Group("action_type").
		Order("count DESC").
		Limit(limit).
		Scan(&results).Error

	return results, err
}

// GetVideoStats 获取视频统计信息
func (s *ExerciseVideoService) GetVideoStats(userID string) (map[string]interface{}, error) {
	var stats map[string]interface{}

	// 总视频数
	var totalVideos int64
	s.db.Model(&models.ExerciseVideo{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&totalVideos)

	// 已分析视频数
	var analyzedVideos int64
	s.db.Model(&models.ExerciseVideo{}).Where("user_id = ? AND status = 'analyzed' AND deleted_at IS NULL", userID).Count(&analyzedVideos)

	// 平均评分
	var avgScore float64
	s.db.Model(&models.ExerciseVideo{}).
		Select("AVG(score)").
		Where("user_id = ? AND score > 0 AND deleted_at IS NULL", userID).
		Scan(&avgScore)

	// 总时长
	var totalDuration int64
	s.db.Model(&models.ExerciseVideo{}).
		Select("SUM(duration)").
		Where("user_id = ? AND duration > 0 AND deleted_at IS NULL", userID).
		Scan(&totalDuration)

	stats = map[string]interface{}{
		"total_videos":    totalVideos,
		"analyzed_videos": analyzedVideos,
		"average_score":   avgScore,
		"total_duration":  totalDuration,
		"analysis_rate":   float64(analyzedVideos) / float64(totalVideos) * 100,
	}

	return stats, nil
}

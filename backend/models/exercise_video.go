package models

import (
	"time"
)

// ExerciseVideo 运动视频模型
type ExerciseVideo struct {
	ID             string     `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID         string     `json:"user_id" gorm:"type:varchar(36);not null;index"`
	VideoData      string     `json:"video_data" gorm:"type:longtext;not null"`
	VideoName      string     `json:"video_name" gorm:"type:varchar(200)"`
	ActionType     string     `json:"action_type" gorm:"type:varchar(50);index"`
	Duration       int        `json:"duration" gorm:"type:int"`
	FileSize       int64      `json:"file_size" gorm:"type:bigint"`
	AnalysisResult string     `json:"analysis_result" gorm:"type:longtext"`
	Score          int        `json:"score" gorm:"type:int"`
	SearchCount    int        `json:"search_count" gorm:"type:int;default:1"`
	Status         string     `json:"status" gorm:"type:varchar(20);default:'uploaded';index"`
	CreatedAt      time.Time  `json:"created_at" gorm:"autoCreateTime;index"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt      *time.Time `json:"deleted_at" gorm:"index"`
}

// TableName 指定表名
func (ExerciseVideo) TableName() string {
	return "exercise_videos"
}

// CreateExerciseVideoRequest 创建视频请求
type CreateExerciseVideoRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	VideoData string `json:"video_data" binding:"required"`
	VideoName string `json:"video_name"`
	Duration  int    `json:"duration"`
	FileSize  int64  `json:"file_size"`
}

// UpdateExerciseVideoRequest 更新视频请求
type UpdateExerciseVideoRequest struct {
	ActionType     string `json:"action_type"`
	AnalysisResult string `json:"analysis_result"`
	Score          int    `json:"score"`
	Status         string `json:"status"`
}

// ExerciseVideoResponse 视频响应
type ExerciseVideoResponse struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	VideoName      string    `json:"video_name"`
	ActionType     string    `json:"action_type"`
	Duration       int       `json:"duration"`
	FileSize       int64     `json:"file_size"`
	AnalysisResult string    `json:"analysis_result"`
	Score          int       `json:"score"`
	SearchCount    int       `json:"search_count"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ExerciseVideoListResponse 视频列表响应
type ExerciseVideoListResponse struct {
	Videos []ExerciseVideoResponse `json:"videos"`
	Total  int64                   `json:"total"`
}

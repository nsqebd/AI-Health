package models

import (
	"time"
)

// UsageStats 使用统计模型
type UsageStats struct {
	ID                uint       `json:"id" gorm:"primaryKey"`
	UserID            string     `json:"user_id" gorm:"index;not null"`
	ChatCount         int        `json:"chat_count" gorm:"default:0"`
	DietAnalysisCount int        `json:"diet_analysis_count" gorm:"default:0"`
	TCMAnalysisCount  int        `json:"tcm_analysis_count" gorm:"default:0"`
	ExerciseRecords   int        `json:"exercise_records" gorm:"default:0"`
	LastChatTime      *time.Time `json:"last_chat_time"`
	ChatSessions      string     `json:"chat_sessions" gorm:"type:text"` // JSON格式存储会话ID列表
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// TableName 指定表名
func (UsageStats) TableName() string {
	return "usage_stats"
}

// UsageStatsRequest 使用统计请求
type UsageStatsRequest struct {
	UserID            string `json:"user_id" binding:"required"`
	ChatCount         int    `json:"chat_count"`
	DietAnalysisCount int    `json:"diet_analysis_count"`
	TCMAnalysisCount  int    `json:"tcm_analysis_count"`
	ExerciseRecords   int    `json:"exercise_records"`
	LastChatTime      string `json:"last_chat_time"`
	ChatSessions      string `json:"chat_sessions"`
}

// UsageStatsResponse 使用统计响应
type UsageStatsResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    *UsageStats `json:"data,omitempty"`
}

// GetUsageStatsResponse 获取使用统计响应
type GetUsageStatsResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    *UsageStats `json:"data,omitempty"`
}

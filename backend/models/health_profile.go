package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// HealthTag 健康标签结构
type HealthTag struct {
	ID   int    `json:"id"`
	Icon string `json:"icon"`
	Text string `json:"text"`
	Type string `json:"type"` // success, warning, danger, info, suggestion
}

// HealthProfile 健康档案模型
type HealthProfile struct {
	ID                string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID            string         `json:"user_id" gorm:"not null;type:varchar(36);index"`
	HealthGoal        string         `json:"health_goal" gorm:"type:varchar(50)"`
	ExerciseFrequency string         `json:"exercise_frequency" gorm:"type:varchar(50)"`
	DietPreference    string         `json:"diet_preference" gorm:"type:varchar(50)"`
	SleepQuality      string         `json:"sleep_quality" gorm:"type:varchar(50)"`
	StressLevel       string         `json:"stress_level" gorm:"type:varchar(50)"`
	Smoking           string         `json:"smoking" gorm:"type:varchar(50)"`
	Drinking          string         `json:"drinking" gorm:"type:varchar(50)"`
	WorkType          string         `json:"work_type" gorm:"type:varchar(50)"`
	HealthTags        string         `json:"health_tags" gorm:"type:text"` // JSON格式存储健康标签
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// 关联用户
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// GetHealthTags 获取健康标签列表
func (h *HealthProfile) GetHealthTags() []HealthTag {
	if h.HealthTags == "" {
		return []HealthTag{}
	}

	var tags []HealthTag
	if err := json.Unmarshal([]byte(h.HealthTags), &tags); err != nil {
		return []HealthTag{}
	}
	return tags
}

// SetHealthTags 设置健康标签列表
func (h *HealthProfile) SetHealthTags(tags []HealthTag) error {
	data, err := json.Marshal(tags)
	if err != nil {
		return err
	}
	h.HealthTags = string(data)
	return nil
}

// TableName 指定表名
func (HealthProfile) TableName() string {
	return "health_profiles"
}

// HealthProfileRequest 健康档案请求
type HealthProfileRequest struct {
	UserID            string      `json:"user_id" binding:"required"`
	HealthGoal        string      `json:"health_goal"`
	ExerciseFrequency string      `json:"exercise_frequency"`
	DietPreference    string      `json:"diet_preference"`
	SleepQuality      string      `json:"sleep_quality"`
	StressLevel       string      `json:"stress_level"`
	Smoking           string      `json:"smoking"`
	Drinking          string      `json:"drinking"`
	WorkType          string      `json:"work_type"`
	HealthTags        []HealthTag `json:"health_tags"`
}

// HealthProfileResponse 健康档案响应
type HealthProfileResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    *HealthProfile `json:"data,omitempty"`
}

// GetHealthProfileRequest 获取健康档案请求
type GetHealthProfileRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// UpdateHealthProfileRequest 更新健康档案请求
type UpdateHealthProfileRequest struct {
	UserID            string      `json:"user_id" binding:"required"`
	HealthGoal        string      `json:"health_goal"`
	ExerciseFrequency string      `json:"exercise_frequency"`
	DietPreference    string      `json:"diet_preference"`
	SleepQuality      string      `json:"sleep_quality"`
	StressLevel       string      `json:"stress_level"`
	Smoking           string      `json:"smoking"`
	Drinking          string      `json:"drinking"`
	WorkType          string      `json:"work_type"`
	HealthTags        []HealthTag `json:"health_tags"`
}

// GenerateHealthTagsRequest 生成健康标签请求
type GenerateHealthTagsRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// GenerateHealthTagsResponse 生成健康标签响应
type GenerateHealthTagsResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    []HealthTag `json:"data,omitempty"`
}

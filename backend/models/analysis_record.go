package models

import (
	"time"

	"gorm.io/gorm"
)

// AnalysisRecord 分析记录模型
type AnalysisRecord struct {
	ID           string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID       string         `json:"user_id" gorm:"index;type:varchar(36)"`
	Type         string         `json:"type" gorm:"type:varchar(50)"` // diet, tcm, health_profile, video
	RequestData  string         `json:"request_data" gorm:"type:longtext"`
	ResponseData string         `json:"response_data" gorm:"type:longtext"`
	Status       string         `json:"status" gorm:"type:varchar(20);default:'completed'"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// 关联用户
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// TableName 指定表名
func (AnalysisRecord) TableName() string {
	return "analysis_records"
}

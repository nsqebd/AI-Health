package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	OpenID    string         `json:"open_id" gorm:"uniqueIndex;type:varchar(100)"`
	Nickname  string         `json:"nickname" gorm:"type:varchar(100)"`
	Avatar    string         `json:"avatar" gorm:"type:varchar(500)"`
	Gender    string         `json:"gender" gorm:"type:varchar(10)"`
	Age       int            `json:"age" gorm:"default:0"`
	Height    string         `json:"height" gorm:"type:varchar(20)"`
	Weight    string         `json:"weight" gorm:"type:varchar(20)"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

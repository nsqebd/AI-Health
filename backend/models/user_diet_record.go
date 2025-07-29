package models

import (
	"time"

	"gorm.io/gorm"
)

// UserDietRecord 用户饮食记录模型
type UserDietRecord struct {
	ID        string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID    string         `json:"user_id" gorm:"index;type:varchar(36)"`
	MealType  string         `json:"meal_type" gorm:"type:varchar(20)"` // breakfast, lunch, dinner
	Dishes    string         `json:"dishes" gorm:"type:longtext"`       // JSON格式存储菜品信息
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// 关联用户
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// TableName 指定表名
func (UserDietRecord) TableName() string {
	return "user_diet_records"
}

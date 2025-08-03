package services

import (
	"encoding/json"
	"time"

	"myai-backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserDietRecordService 用户饮食记录服务
type UserDietRecordService struct {
	db *gorm.DB
}

// NewUserDietRecordService 创建用户饮食记录服务
func NewUserDietRecordService(db *gorm.DB) *UserDietRecordService {
	return &UserDietRecordService{
		db: db,
	}
}

// CreateDietRecord 创建饮食记录
func (s *UserDietRecordService) CreateDietRecord(userID, mealType string, dishes []string) error {
	dishesJSON, err := json.Marshal(dishes)
	if err != nil {
		return err
	}

	record := &models.UserDietRecord{
		ID:       uuid.New().String(),
		UserID:   userID,
		MealType: mealType,
		Dishes:   string(dishesJSON),
	}

	return s.db.Create(record).Error
}

// GetRecentDietRecords 获取用户最近三天的饮食记录
func (s *UserDietRecordService) GetRecentDietRecords(userID string, days int) ([]models.UserDietRecord, error) {
	var records []models.UserDietRecord

	// 计算三天前的日期
	threeDaysAgo := time.Now().AddDate(0, 0, -days)

	err := s.db.Where("user_id = ? AND created_at >= ?", userID, threeDaysAgo).
		Order("created_at DESC").
		Find(&records).Error

	return records, err
}

// GetDietRecordsByMealType 根据用餐类型获取饮食记录
func (s *UserDietRecordService) GetDietRecordsByMealType(userID, mealType string, days int) ([]models.UserDietRecord, error) {
	var records []models.UserDietRecord

	// 计算指定天数前的日期
	daysAgo := time.Now().AddDate(0, 0, -days)

	err := s.db.Where("user_id = ? AND meal_type = ? AND created_at >= ?", userID, mealType, daysAgo).
		Order("created_at DESC").
		Find(&records).Error

	return records, err
}

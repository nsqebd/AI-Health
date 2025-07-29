package services

import (
	"time"

	"myai-backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// HealthProfileService 健康档案服务
type HealthProfileService struct {
	db    *gorm.DB
	redis *RedisService
}

// NewHealthProfileService 创建健康档案服务
func NewHealthProfileService(db *gorm.DB, redis *RedisService) *HealthProfileService {
	return &HealthProfileService{
		db:    db,
		redis: redis,
	}
}

// CreateHealthProfile 创建健康档案
func (s *HealthProfileService) CreateHealthProfile(profile *models.HealthProfile) error {
	if profile.ID == "" {
		profile.ID = uuid.New().String()
	}

	profile.CreatedAt = time.Now()
	profile.UpdatedAt = time.Now()

	// 先删除Redis缓存（以防万一）
	cacheKey := "health_profile:" + profile.UserID
	ctx := s.redis.GetContext()
	s.redis.Del(ctx, cacheKey)

	// 创建数据库记录
	if err := s.db.Create(profile).Error; err != nil {
		return err
	}

	// 创建成功后，写入Redis缓存
	s.redis.Set(ctx, cacheKey, profile, 30*time.Minute)

	return nil
}

// GetHealthProfileByUserID 根据用户ID获取健康档案
func (s *HealthProfileService) GetHealthProfileByUserID(userID string) (*models.HealthProfile, error) {
	// 先尝试从Redis获取
	cacheKey := "health_profile:" + userID
	var profile models.HealthProfile

	ctx := s.redis.GetContext()
	if err := s.redis.Get(ctx, cacheKey, &profile); err == nil {
		return &profile, nil
	}

	// Redis没有，从数据库获取
	if err := s.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // 返回nil表示没有找到记录
		}
		return nil, err
	}

	// 缓存到Redis
	s.redis.Set(ctx, cacheKey, profile, 30*time.Minute)

	return &profile, nil
}

// UpdateHealthProfile 更新健康档案
func (s *HealthProfileService) UpdateHealthProfile(profile *models.HealthProfile) error {
	// 先删除Redis缓存
	cacheKey := "health_profile:" + profile.UserID
	ctx := s.redis.GetContext()
	s.redis.Del(ctx, cacheKey)

	// 更新数据库
	profile.UpdatedAt = time.Now()
	if err := s.db.Save(profile).Error; err != nil {
		return err
	}

	// 更新成功后，写入Redis缓存
	s.redis.Set(ctx, cacheKey, profile, 30*time.Minute)

	return nil
}

// CreateOrUpdateHealthProfile 创建或更新健康档案
func (s *HealthProfileService) CreateOrUpdateHealthProfile(userID string, updates map[string]interface{}) error {
	// 先删除Redis缓存
	cacheKey := "health_profile:" + userID
	ctx := s.redis.GetContext()
	s.redis.Del(ctx, cacheKey)

	// 直接从数据库获取现有健康档案（不使用缓存）
	var profile models.HealthProfile
	if err := s.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新的健康档案
			profile = models.HealthProfile{
				ID:     uuid.New().String(),
				UserID: userID,
			}
		} else {
			return err
		}
	}

	// 更新字段
	updated := false
	if healthGoal, ok := updates["health_goal"].(string); ok && healthGoal != "" {
		profile.HealthGoal = healthGoal
		updated = true
	}
	if exerciseFrequency, ok := updates["exercise_frequency"].(string); ok && exerciseFrequency != "" {
		profile.ExerciseFrequency = exerciseFrequency
		updated = true
	}
	if dietPreference, ok := updates["diet_preference"].(string); ok && dietPreference != "" {
		profile.DietPreference = dietPreference
		updated = true
	}
	if sleepQuality, ok := updates["sleep_quality"].(string); ok && sleepQuality != "" {
		profile.SleepQuality = sleepQuality
		updated = true
	}
	if stressLevel, ok := updates["stress_level"].(string); ok && stressLevel != "" {
		profile.StressLevel = stressLevel
		updated = true
	}
	if smoking, ok := updates["smoking"].(string); ok && smoking != "" {
		profile.Smoking = smoking
		updated = true
	}
	if drinking, ok := updates["drinking"].(string); ok && drinking != "" {
		profile.Drinking = drinking
		updated = true
	}
	if workType, ok := updates["work_type"].(string); ok && workType != "" {
		profile.WorkType = workType
		updated = true
	}

	if updated {
		// 更新数据库
		profile.UpdatedAt = time.Now()
		if profile.CreatedAt.IsZero() {
			profile.CreatedAt = time.Now()
			if err := s.db.Create(&profile).Error; err != nil {
				return err
			}
		} else {
			if err := s.db.Save(&profile).Error; err != nil {
				return err
			}
		}

		// 更新成功后，写入Redis缓存
		s.redis.Set(ctx, cacheKey, profile, 30*time.Minute)
	}

	return nil
}

// DeleteHealthProfile 删除健康档案
func (s *HealthProfileService) DeleteHealthProfile(userID string) error {
	// 删除数据库记录
	if err := s.db.Where("user_id = ?", userID).Delete(&models.HealthProfile{}).Error; err != nil {
		return err
	}

	// 删除Redis缓存
	cacheKey := "health_profile:" + userID
	ctx := s.redis.GetContext()
	s.redis.Del(ctx, cacheKey)

	return nil
}

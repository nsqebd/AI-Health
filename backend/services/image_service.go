package services

import (
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"myai-backend/models"

	"gorm.io/gorm"
)

// ImageService 图片资源服务
type ImageService struct {
	db *gorm.DB
}

// NewImageService 创建新的图片服务
func NewImageService(db *gorm.DB) *ImageService {
	return &ImageService{
		db: db,
	}
}

// GetDailyRecommendations 获取每日推荐菜品（随机选择健康指数较高的菜品）
func (s *ImageService) GetDailyRecommendations(limit int) ([]models.DailyRecommendation, error) {
	if limit <= 0 {
		limit = 3 // 默认推荐3个菜品
	}

	var dishes []models.DailyRecommendation
	// 随机选择健康指数大于80的菜品
	if err := s.db.Where("health_score >= ?", 80).
		Order("RAND()").
		Limit(limit).
		Find(&dishes).Error; err != nil {
		return nil, fmt.Errorf("获取每日推荐失败: %v", err)
	}

	// 如果健康指数高的菜品不够，补充其他菜品
	if len(dishes) < limit {
		var additionalDishes []models.DailyRecommendation
		existingIDs := make([]int, len(dishes))
		for i, dish := range dishes {
			existingIDs[i] = dish.ID
		}

		if err := s.db.Where("id NOT IN ?", existingIDs).
			Order("RAND()").
			Limit(limit - len(dishes)).
			Find(&additionalDishes).Error; err != nil {
			return nil, fmt.Errorf("获取补充推荐失败: %v", err)
		}

		dishes = append(dishes, additionalDishes...)
	}

	return dishes, nil
}

// CreateDailyRecommendation 创建每日推荐菜品
func (s *ImageService) CreateDailyRecommendation(dish *models.DailyRecommendation) error {
	if err := s.db.Create(dish).Error; err != nil {
		return fmt.Errorf("创建每日推荐菜品失败: %v", err)
	}
	return nil
}

// UpdateDailyRecommendation 更新每日推荐菜品
func (s *ImageService) UpdateDailyRecommendation(dish *models.DailyRecommendation) error {
	if err := s.db.Save(dish).Error; err != nil {
		return fmt.Errorf("更新每日推荐菜品失败: %v", err)
	}
	return nil
}

// DeleteDailyRecommendation 删除每日推荐菜品
func (s *ImageService) DeleteDailyRecommendation(id int) error {
	if err := s.db.Delete(&models.DailyRecommendation{}, id).Error; err != nil {
		return fmt.Errorf("删除每日推荐菜品失败: %v", err)
	}
	return nil
}

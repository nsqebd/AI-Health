package services

import (
	"time"

	"myai-backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db    *gorm.DB
	redis *RedisService
}

// NewUserService 创建用户服务
func NewUserService(db *gorm.DB, redis *RedisService) *UserService {
	return &UserService{
		db:    db,
		redis: redis,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(user *models.User) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}

	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	return s.db.Create(user).Error
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id string) (*models.User, error) {
	// 先尝试从Redis获取
	cacheKey := "user:" + id
	var user models.User

	ctx := s.redis.GetContext()
	if err := s.redis.Get(ctx, cacheKey, &user); err == nil {
		return &user, nil
	}

	// Redis没有，从数据库获取
	if err := s.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	// 缓存到Redis
	s.redis.Set(ctx, cacheKey, user, 30*time.Minute)

	return &user, nil
}

// GetUserByOpenID 根据OpenID获取用户
func (s *UserService) GetUserByOpenID(openID string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("open_id = ?", openID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(user *models.User) error {
	user.UpdatedAt = time.Now()

	// 更新数据库
	if err := s.db.Save(user).Error; err != nil {
		return err
	}

	// 删除Redis缓存
	cacheKey := "user:" + user.ID
	ctx := s.redis.GetContext()
	s.redis.Del(ctx, cacheKey)

	return nil
}

// CreateOrUpdateUser 创建或更新用户
func (s *UserService) CreateOrUpdateUser(user *models.User) error {
	existingUser, err := s.GetUserByOpenID(user.OpenID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 用户不存在，创建新用户
			return s.CreateUser(user)
		}
		return err
	}

	// 用户存在，更新信息
	user.ID = existingUser.ID
	user.CreatedAt = existingUser.CreatedAt
	return s.UpdateUser(user)
}

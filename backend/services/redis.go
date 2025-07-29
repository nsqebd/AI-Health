package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"myai-backend/config"

	"github.com/redis/go-redis/v9"
)

// RedisService Redis服务
type RedisService struct {
	client *redis.Client
}

// NewRedisService 创建Redis服务
func NewRedisService() (*RedisService, error) {
	// 加载配置
	redisConfig := config.LoadRedisConfig()

	// 连接Redis
	client, err := config.ConnectRedis(redisConfig)
	if err != nil {
		return nil, err
	}

	log.Println("Redis服务初始化完成")

	return &RedisService{client: client}, nil
}

// Set 设置缓存
func (s *RedisService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, key, data, expiration).Err()
}

// Get 获取缓存
func (s *RedisService) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := s.client.Get(ctx, key).Result()
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(data), dest)
}

// Del 删除缓存
func (s *RedisService) Del(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

// DelPattern 根据模式删除缓存
func (s *RedisService) DelPattern(ctx context.Context, pattern string) error {
	// 获取匹配的键
	matchedKeys, err := s.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	// 如果有匹配的键，删除它们
	if len(matchedKeys) > 0 {
		return s.client.Del(ctx, matchedKeys...).Err()
	}

	return nil
}

// Exists 检查键是否存在
func (s *RedisService) Exists(ctx context.Context, key string) (bool, error) {
	result, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// GetContext 获取Redis上下文
func (s *RedisService) GetContext() context.Context {
	return context.Background()
}

// Close 关闭Redis连接
func (s *RedisService) Close() error {
	return s.client.Close()
}

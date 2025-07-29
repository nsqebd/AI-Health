package services

import (
	"time"

	"myai-backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ChatService 聊天服务
type ChatService struct {
	db    *gorm.DB
	redis *RedisService
}

// NewChatService 创建聊天服务
func NewChatService(db *gorm.DB, redis *RedisService) *ChatService {
	return &ChatService{
		db:    db,
		redis: redis,
	}
}

// CreateSession 创建聊天会话
func (s *ChatService) CreateSession(session *models.ChatSession) error {
	if session.ID == "" {
		session.ID = uuid.New().String()
	}

	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()

	return s.db.Create(session).Error
}

// GetSessionsByUser 获取用户的会话列表
func (s *ChatService) GetSessionsByUser(userID string, limit, offset int) ([]models.ChatSession, int64, error) {
	var sessions []models.ChatSession
	var total int64

	// 获取总数
	if err := s.db.Model(&models.ChatSession{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取会话列表
	if err := s.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&sessions).Error; err != nil {
		return nil, 0, err
	}

	return sessions, total, nil
}

// GetLatestActiveSession 获取用户最新的活跃会话（1小时内有对话的会话）
func (s *ChatService) GetLatestActiveSession(userID string) (*models.ChatSession, error) {
	var session models.ChatSession

	// 计算1小时前的时间
	oneHourAgo := time.Now().Add(-1 * time.Hour)

	// 查找1小时内有更新的会话
	if err := s.db.Where("user_id = ? AND updated_at > ?", userID, oneHourAgo).
		Order("updated_at DESC").
		First(&session).Error; err != nil {
		return nil, err
	}

	return &session, nil
}

// IsSessionActive 检查会话是否在1小时内活跃
func (s *ChatService) IsSessionActive(sessionID, userID string) (bool, error) {
	var session models.ChatSession

	// 计算1小时前的时间
	oneHourAgo := time.Now().Add(-1 * time.Hour)

	// 检查会话是否存在且在1小时内有更新
	if err := s.db.Where("id = ? AND user_id = ? AND updated_at > ?", sessionID, userID, oneHourAgo).
		First(&session).Error; err != nil {
		return false, err
	}

	return true, nil
}

// GetSessionByID 根据ID获取会话
func (s *ChatService) GetSessionByID(sessionID, userID string) (*models.ChatSession, error) {
	var session models.ChatSession
	if err := s.db.Where("id = ? AND user_id = ?", sessionID, userID).First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateSession 更新会话
func (s *ChatService) UpdateSession(session *models.ChatSession) error {
	session.UpdatedAt = time.Now()
	return s.db.Save(session).Error
}

// CreateMessage 创建消息
func (s *ChatService) CreateMessage(message *models.ChatMessage) error {
	if message.ID == "" {
		message.ID = uuid.New().String()
	}

	message.CreatedAt = time.Now()
	message.UpdatedAt = time.Now()

	// 创建消息
	if err := s.db.Create(message).Error; err != nil {
		return err
	}

	// 更新会话的更新时间
	session := &models.ChatSession{ID: message.SessionID}
	if err := s.db.Model(session).Update("updated_at", time.Now()).Error; err != nil {
		return err
	}

	return nil
}

// GetMessagesBySession 获取会话的消息列表
func (s *ChatService) GetMessagesBySession(sessionID, userID string, limit, offset int) ([]models.ChatMessage, int64, error) {
	var messages []models.ChatMessage
	var total int64

	// 获取总数
	if err := s.db.Model(&models.ChatMessage{}).
		Where("session_id = ? AND user_id = ?", sessionID, userID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取消息列表
	if err := s.db.Where("session_id = ? AND user_id = ?", sessionID, userID).
		Order("created_at ASC").
		Limit(limit).
		Offset(offset).
		Find(&messages).Error; err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// DeleteSession 删除会话
func (s *ChatService) DeleteSession(sessionID, userID string) error {
	// 首先验证会话是否属于该用户
	session, err := s.GetSessionByID(sessionID, userID)
	if err != nil {
		return err
	}

	// 删除会话下的所有消息
	if err := s.db.Where("session_id = ? AND user_id = ?", sessionID, userID).Delete(&models.ChatMessage{}).Error; err != nil {
		return err
	}

	// 删除会话
	return s.db.Delete(session).Error
}

// HasUserHistory 检查用户是否有历史聊天记录
func (s *ChatService) HasUserHistory(userID string) (bool, error) {
	var count int64
	err := s.db.Model(&models.ChatMessage{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// DeleteMessage 删除消息
func (s *ChatService) DeleteMessage(messageID string) error {
	return s.db.Where("id = ?", messageID).Delete(&models.ChatMessage{}).Error
}

// UpdateMessage 更新消息
func (s *ChatService) UpdateMessage(message *models.ChatMessage) error {
	message.UpdatedAt = time.Now()
	return s.db.Save(message).Error
}

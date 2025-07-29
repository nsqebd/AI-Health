package models

import (
	"time"

	"gorm.io/gorm"
)

// ChatSession 聊天会话数据库模型
type ChatSession struct {
	ID        string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	UserID    string         `json:"user_id" gorm:"index;type:varchar(36)"`
	Title     string         `json:"title" gorm:"type:varchar(200)"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// ChatMessage 聊天消息数据库模型
type ChatMessage struct {
	ID        string         `json:"id" gorm:"primaryKey;type:varchar(36)"`
	SessionID string         `json:"session_id" gorm:"index;type:varchar(36)"`
	UserID    string         `json:"user_id" gorm:"index;type:varchar(36)"`
	Content   string         `json:"content" gorm:"type:longtext"`
	Sender    string         `json:"sender" gorm:"type:varchar(20)"` // "user" 或 "ai"
	Type      string         `json:"type" gorm:"type:varchar(20)"`   // "text", "image", "voice" 等
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// ChatSessionRequest 创建会话请求
type ChatSessionRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Title  string `json:"title"`
}

// ChatSessionResponse 创建会话响应
type ChatSessionResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    *ChatSession `json:"data,omitempty"`
}

// CreateSessionRequest 创建会话请求
type CreateSessionRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Title  string `json:"title"`
}

// CreateSessionResponse 创建会话响应
type CreateSessionResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    *ChatSession `json:"data,omitempty"`
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
	Message   string `json:"message" binding:"required"`
}

// AIResponse AI响应内容
type AIResponse struct {
	Content string `json:"content"`
	Type    string `json:"type"`
}

// MessageData 消息数据
type MessageData struct {
	AIResponse *AIResponse `json:"ai_response"`
}

// SendMessageResponse 发送消息响应
type SendMessageResponse struct {
	Success     bool         `json:"success"`
	Message     string       `json:"message"`
	Data        *MessageData `json:"data,omitempty"`
	SessionID   string       `json:"session_id"`
	InfoUpdated bool         `json:"info_updated"` // 是否有信息更新
}

// GetSessionsRequest 获取会话列表请求
type GetSessionsRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

// GetSessionsResponse 获取会话列表响应
type GetSessionsResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Data    []ChatSession `json:"data"`
	Total   int           `json:"total"`
}

// GetMessagesRequest 获取消息列表请求
type GetMessagesRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

// GetMessagesResponse 获取消息列表响应
type GetMessagesResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Data    []ChatMessage `json:"data"`
	Total   int           `json:"total"`
}

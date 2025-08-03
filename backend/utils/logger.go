package utils

import (
	"fmt"
	"log"
	"time"
)

// Logger 简单日志工具
type Logger struct {
	prefix string
}

// NewLogger 创建日志器
func NewLogger(prefix string) *Logger {
	return &Logger{prefix: prefix}
}

// Info 信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	log.Printf("[INFO][%s] %s", l.prefix, fmt.Sprintf(format, args...))
}

// Error 错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	log.Printf("[ERROR][%s] %s", l.prefix, fmt.Sprintf(format, args...))
}

// Debug 调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	log.Printf("[DEBUG][%s] %s", l.prefix, fmt.Sprintf(format, args...))
}

// LogRequest 记录请求日志
func (l *Logger) LogRequest(method, path, userID string, duration time.Duration) {
	l.Info("请求: %s %s 用户: %s 耗时: %v", method, path, userID, duration)
}

// LogError 记录错误日志
func (l *Logger) LogError(operation string, err error, userID string) {
	l.Error("操作: %s 用户: %s 错误: %v", operation, userID, err)
}

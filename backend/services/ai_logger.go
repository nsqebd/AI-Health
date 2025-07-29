package services

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// AILogger AI日志服务
type AILogger struct {
	logDir string
}

// NewAILogger 创建新的AI日志服务
func NewAILogger() *AILogger {
	return &AILogger{
		logDir: "logs",
	}
}

// LogAICall 记录AI调用日志
func (l *AILogger) LogAICall(log *AICallLog) {
	// 确保日志目录存在
	if err := os.MkdirAll(l.logDir, 0755); err != nil {
		fmt.Printf("创建日志目录失败: %v\n", err)
		return
	}

	// 生成日志文件名（按日期和服务类型）
	logFile := fmt.Sprintf("%s/ai_calls_%s_%s.log",
		l.logDir,
		time.Now().Format("2006-01-02"),
		log.ServiceType)

	// 序列化日志
	logData, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		fmt.Printf("序列化日志失败: %v\n", err)
		return
	}

	// 写入文件
	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("打开日志文件失败: %v\n", err)
		return
	}
	defer file.Close()

	// 写入日志条目
	logEntry := fmt.Sprintf("=== AI调用日志 ===\n时间: %s\n请求ID: %s\n用户ID: %s\n服务类型: %s\n状态: %s\n%s\n\n",
		log.Timestamp.Format("2006-01-02 15:04:05"),
		log.RequestID,
		log.UserID,
		log.ServiceType,
		log.Status,
		string(logData))

	if _, err := file.WriteString(logEntry); err != nil {
		fmt.Printf("写入日志失败: %v\n", err)
	}
}

// LogAIError 记录AI错误日志
func (l *AILogger) LogAIError(serviceType, userID, prompt, aiResponse string, err error) {
	log := &AICallLog{
		Timestamp:   time.Now(),
		RequestID:   fmt.Sprintf("error_%d", time.Now().UnixNano()),
		UserID:      userID,
		ServiceType: serviceType,
		Request: map[string]interface{}{
			"prompt": prompt,
		},
		Response: aiResponse,
		Error:    err.Error(),
		Status:   "error",
		Duration: 0,
	}

	l.LogAICall(log)
}

// LogChatError 记录聊天错误日志
func (l *AILogger) LogChatError(userID, sessionID, userMessage string, context []string, isFirstTimeUser bool, userProfile map[string]interface{}, err error) {
	log := &AICallLog{
		Timestamp:   time.Now(),
		RequestID:   fmt.Sprintf("chat_error_%d", time.Now().UnixNano()),
		UserID:      userID,
		ServiceType: "chat",
		Request: map[string]interface{}{
			"user_message":  userMessage,
			"session_id":    sessionID,
			"context":       context,
			"is_first_time": isFirstTimeUser,
			"user_profile":  userProfile,
		},
		Response: "",
		Error:    err.Error(),
		Status:   "error",
		Duration: 0,
	}

	l.LogAICall(log)
}

// GetLogFiles 获取日志文件列表
func (l *AILogger) GetLogFiles() ([]string, error) {
	files, err := os.ReadDir(l.logDir)
	if err != nil {
		return nil, err
	}

	var logFiles []string
	for _, file := range files {
		if !file.IsDir() && len(file.Name()) > 4 && file.Name()[len(file.Name())-4:] == ".log" {
			logFiles = append(logFiles, file.Name())
		}
	}

	return logFiles, nil
}

// ReadLogFile 读取指定日志文件内容
func (l *AILogger) ReadLogFile(filename string) (string, error) {
	filePath := fmt.Sprintf("%s/%s", l.logDir, filename)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// CleanOldLogs 清理旧日志文件（保留最近7天）
func (l *AILogger) CleanOldLogs() error {
	files, err := os.ReadDir(l.logDir)
	if err != nil {
		return err
	}

	cutoffTime := time.Now().AddDate(0, 0, -7) // 7天前

	for _, file := range files {
		if !file.IsDir() && len(file.Name()) > 4 && file.Name()[len(file.Name())-4:] == ".log" {
			info, err := file.Info()
			if err != nil {
				continue
			}

			if info.ModTime().Before(cutoffTime) {
				filePath := fmt.Sprintf("%s/%s", l.logDir, file.Name())
				if err := os.Remove(filePath); err != nil {
					fmt.Printf("删除旧日志文件失败: %s, 错误: %v\n", file.Name(), err)
				} else {
					fmt.Printf("已删除旧日志文件: %s\n", file.Name())
				}
			}
		}
	}

	return nil
}

package services

import (
	"encoding/json"
	"myai-backend/models"
	"time"

	"gorm.io/gorm"
)

type UsageStatsService struct {
	db *gorm.DB
}

func NewUsageStatsService(db *gorm.DB) *UsageStatsService {
	return &UsageStatsService{db: db}
}

// GetOrCreateUsageStats 获取或创建用户的使用统计
func (s *UsageStatsService) GetOrCreateUsageStats(userID string) (*models.UsageStats, error) {
	var stats models.UsageStats

	// 查找现有记录
	err := s.db.Where("user_id = ?", userID).First(&stats).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新记录
			stats = models.UsageStats{
				UserID:            userID,
				ChatCount:         0,
				DietAnalysisCount: 0,
				TCMAnalysisCount:  0,
				ExerciseRecords:   0,
				LastChatTime:      nil,
				ChatSessions:      "[]",
			}
			err = s.db.Create(&stats).Error
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	return &stats, nil
}

// UpdateUsageStats 更新使用统计
func (s *UsageStatsService) UpdateUsageStats(userID string, request *models.UsageStatsRequest) (*models.UsageStats, error) {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return nil, err
	}

	// 解析最后对话时间
	var lastChatTime *time.Time
	if request.LastChatTime != "" {
		parsedTime, err := time.Parse(time.RFC3339, request.LastChatTime)
		if err == nil {
			lastChatTime = &parsedTime
		}
	}

	// 更新统计数据
	stats.ChatCount = request.ChatCount
	stats.DietAnalysisCount = request.DietAnalysisCount
	stats.TCMAnalysisCount = request.TCMAnalysisCount
	stats.ExerciseRecords = request.ExerciseRecords
	stats.LastChatTime = lastChatTime
	stats.ChatSessions = request.ChatSessions

	// 保存到数据库
	err = s.db.Save(stats).Error
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// IncrementChatCount 增加对话次数
func (s *UsageStatsService) IncrementChatCount(userID string) error {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return err
	}

	stats.ChatCount++
	now := time.Now()
	stats.LastChatTime = &now

	return s.db.Save(stats).Error
}

// IncrementDietAnalysisCount 增加饮食分析次数
func (s *UsageStatsService) IncrementDietAnalysisCount(userID string) error {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return err
	}

	stats.DietAnalysisCount++

	return s.db.Save(stats).Error
}

// IncrementTCMAnalysisCount 增加中医分析次数
func (s *UsageStatsService) IncrementTCMAnalysisCount(userID string) error {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return err
	}

	stats.TCMAnalysisCount++

	return s.db.Save(stats).Error
}

// IncrementExerciseRecords 增加运动记录次数
func (s *UsageStatsService) IncrementExerciseRecords(userID string) error {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return err
	}

	stats.ExerciseRecords++

	return s.db.Save(stats).Error
}

// AddChatSession 添加聊天会话
func (s *UsageStatsService) AddChatSession(userID, sessionID string) error {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return err
	}

	// 解析现有会话列表
	var sessions []string
	if stats.ChatSessions != "" {
		err = json.Unmarshal([]byte(stats.ChatSessions), &sessions)
		if err != nil {
			sessions = []string{}
		}
	}

	// 检查会话是否已存在
	sessionExists := false
	for _, session := range sessions {
		if session == sessionID {
			sessionExists = true
			break
		}
	}

	// 如果会话不存在，添加并增加对话次数
	if !sessionExists {
		sessions = append(sessions, sessionID)
		sessionsJSON, err := json.Marshal(sessions)
		if err != nil {
			return err
		}

		stats.ChatSessions = string(sessionsJSON)
		stats.ChatCount++
		now := time.Now()
		stats.LastChatTime = &now

		return s.db.Save(stats).Error
	}

	return nil
}

// SyncFromLocal 从本地数据同步到数据库
func (s *UsageStatsService) SyncFromLocal(userID string, localStats map[string]interface{}) error {
	stats, err := s.GetOrCreateUsageStats(userID)
	if err != nil {
		return err
	}

	// 更新统计数据
	if chatCount, ok := localStats["chatCount"].(float64); ok {
		stats.ChatCount = int(chatCount)
	}
	if dietCount, ok := localStats["dietAnalysisCount"].(float64); ok {
		stats.DietAnalysisCount = int(dietCount)
	}
	if tcmCount, ok := localStats["tcmAnalysisCount"].(float64); ok {
		stats.TCMAnalysisCount = int(tcmCount)
	}
	if exerciseCount, ok := localStats["exerciseRecords"].(float64); ok {
		stats.ExerciseRecords = int(exerciseCount)
	}
	if lastChatTime, ok := localStats["lastChatTime"].(float64); ok {
		unixTime := time.Unix(int64(lastChatTime/1000), 0)
		stats.LastChatTime = &unixTime
	}
	if chatSessions, ok := localStats["chatSessions"].([]interface{}); ok {
		sessionsJSON, err := json.Marshal(chatSessions)
		if err == nil {
			stats.ChatSessions = string(sessionsJSON)
		}
	}

	return s.db.Save(stats).Error
}

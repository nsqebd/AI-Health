package services

import (
	"encoding/json"
	"fmt"
	"time"

	"myai-backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AnalysisService 分析记录服务
type AnalysisService struct {
	db    *gorm.DB
	redis *RedisService
}

// NewAnalysisService 创建分析记录服务
func NewAnalysisService(db *gorm.DB, redis *RedisService) *AnalysisService {
	return &AnalysisService{
		db:    db,
		redis: redis,
	}
}

// CreateAnalysisRecord 创建分析记录（先写数据库，再写缓存）
func (s *AnalysisService) CreateAnalysisRecord(record *models.AnalysisRecord) error {
	if record.ID == "" {
		record.ID = uuid.New().String()
	}

	record.CreatedAt = time.Now()
	record.UpdatedAt = time.Now()

	// 1. 先写数据库
	err := s.db.Create(record).Error
	if err != nil {
		return err
	}

	// 2. 再写缓存
	go s.cacheAnalysisRecord(record)

	return nil
}

// cacheAnalysisRecord 缓存分析记录
func (s *AnalysisService) cacheAnalysisRecord(record *models.AnalysisRecord) {
	ctx := s.redis.GetContext()

	// 缓存单个记录
	recordKey := fmt.Sprintf("analysis_record:%s", record.ID)
	s.redis.Set(ctx, recordKey, record, 24*time.Hour)

	// 更新用户记录列表缓存
	s.updateUserRecordsCache(record.UserID, record.Type)
}

// updateUserRecordsCache 更新用户记录列表缓存
func (s *AnalysisService) updateUserRecordsCache(userID, analysisType string) {
	ctx := s.redis.GetContext()

	// 删除用户记录列表缓存，下次读取时会重新从数据库加载
	// 使用模式匹配删除所有相关的缓存键
	if analysisType != "" {
		pattern := fmt.Sprintf("user_analysis_records:%s:%s*", userID, analysisType)
		s.redis.DelPattern(ctx, pattern)
	} else {
		pattern := fmt.Sprintf("user_analysis_records:%s*", userID)
		s.redis.DelPattern(ctx, pattern)
	}
}

// GetAnalysisRecordsByUser 根据用户ID获取分析记录（先读缓存，缓存没有再读数据库）
func (s *AnalysisService) GetAnalysisRecordsByUser(userID string, limit, offset int) ([]models.AnalysisRecord, int64, error) {
	ctx := s.redis.GetContext()
	cacheKey := fmt.Sprintf("user_analysis_records:%s:%d:%d", userID, limit, offset)

	// 1. 先读缓存
	var result struct {
		Records []models.AnalysisRecord `json:"records"`
		Total   int64                   `json:"total"`
	}
	err := s.redis.Get(ctx, cacheKey, &result)
	if err == nil {
		return result.Records, result.Total, nil
	}

	// 2. 缓存没有，从数据库读取
	var records []models.AnalysisRecord
	var total int64

	// 获取总数（过滤已删除的记录）
	if err := s.db.Model(&models.AnalysisRecord{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取记录（过滤已删除的记录）
	if err := s.db.Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	// 3. 写入缓存
	go s.cacheUserRecords(userID, "", limit, offset, records, total)

	return records, total, nil
}

// GetAnalysisRecordsByType 根据类型获取分析记录（先读缓存，缓存没有再读数据库）
func (s *AnalysisService) GetAnalysisRecordsByType(userID, analysisType string, limit, offset int) ([]models.AnalysisRecord, int64, error) {
	ctx := s.redis.GetContext()
	cacheKey := fmt.Sprintf("user_analysis_records:%s:%s:%d:%d", userID, analysisType, limit, offset)

	// 1. 先读缓存
	var result struct {
		Records []models.AnalysisRecord `json:"records"`
		Total   int64                   `json:"total"`
	}
	err := s.redis.Get(ctx, cacheKey, &result)
	if err == nil {
		return result.Records, result.Total, nil
	}

	// 2. 缓存没有，从数据库读取
	var records []models.AnalysisRecord
	var total int64

	// 获取总数（过滤已删除的记录）
	if err := s.db.Model(&models.AnalysisRecord{}).
		Where("user_id = ? AND type = ? AND deleted_at IS NULL", userID, analysisType).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取记录（过滤已删除的记录）
	if err := s.db.Where("user_id = ? AND type = ? AND deleted_at IS NULL", userID, analysisType).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	// 3. 写入缓存
	go s.cacheUserRecords(userID, analysisType, limit, offset, records, total)

	return records, total, nil
}

// cacheUserRecords 缓存用户记录列表
func (s *AnalysisService) cacheUserRecords(userID, analysisType string, limit, offset int, records []models.AnalysisRecord, total int64) {
	ctx := s.redis.GetContext()

	var cacheKey string
	if analysisType != "" {
		cacheKey = fmt.Sprintf("user_analysis_records:%s:%s:%d:%d", userID, analysisType, limit, offset)
	} else {
		cacheKey = fmt.Sprintf("user_analysis_records:%s:%d:%d", userID, limit, offset)
	}

	result := struct {
		Records []models.AnalysisRecord `json:"records"`
		Total   int64                   `json:"total"`
	}{
		Records: records,
		Total:   total,
	}

	// 缓存1小时
	s.redis.Set(ctx, cacheKey, result, time.Hour)
}

// GetAnalysisRecordByID 根据ID获取单个分析记录（先读缓存，缓存没有再读数据库）
func (s *AnalysisService) GetAnalysisRecordByID(recordID string) (*models.AnalysisRecord, error) {
	ctx := s.redis.GetContext()

	// 1. 先读缓存
	recordKey := fmt.Sprintf("analysis_record:%s", recordID)
	var record models.AnalysisRecord
	err := s.redis.Get(ctx, recordKey, &record)
	if err == nil {
		return &record, nil
	}

	// 2. 缓存没有，从数据库读取（过滤已删除的记录）
	err = s.db.Where("id = ? AND deleted_at IS NULL", recordID).First(&record).Error
	if err != nil {
		return nil, err
	}

	// 3. 写入缓存
	go s.cacheAnalysisRecord(&record)

	return &record, nil
}

// SaveAnalysisRecord 保存分析记录（包含请求和响应数据）
func (s *AnalysisService) SaveAnalysisRecord(userID, analysisType string, requestData, responseData interface{}) error {
	// 序列化请求数据
	requestJSON, err := json.Marshal(requestData)
	if err != nil {
		return err
	}

	// 序列化响应数据
	responseJSON, err := json.Marshal(responseData)
	if err != nil {
		return err
	}

	record := &models.AnalysisRecord{
		UserID:       userID,
		Type:         analysisType,
		RequestData:  string(requestJSON),
		ResponseData: string(responseJSON),
		Status:       "completed",
	}

	return s.CreateAnalysisRecord(record)
}

// DeleteAnalysisRecord 删除分析记录（先删数据库，再删缓存）
func (s *AnalysisService) DeleteAnalysisRecord(recordID string) error {
	// 1. 先删除数据库
	err := s.db.Where("id = ?", recordID).Delete(&models.AnalysisRecord{}).Error
	if err != nil {
		return err
	}

	// 2. 再删除缓存
	go s.deleteAnalysisRecordCache(recordID)

	return nil
}

// deleteAnalysisRecordCache 删除分析记录缓存
func (s *AnalysisService) deleteAnalysisRecordCache(recordID string) {
	ctx := s.redis.GetContext()

	// 删除单个记录缓存
	recordKey := fmt.Sprintf("analysis_record:%s", recordID)
	s.redis.Del(ctx, recordKey)

	// 删除所有用户记录列表缓存（因为无法确定具体用户ID，所以清除所有相关缓存）
	// 这里使用通配符删除所有用户记录缓存
	pattern := "user_analysis_records:*"
	s.redis.DelPattern(ctx, pattern)
}

// DeleteUserAnalysisRecords 删除用户所有分析记录
func (s *AnalysisService) DeleteUserAnalysisRecords(userID string) error {
	// 1. 先删除数据库
	err := s.db.Where("user_id = ?", userID).Delete(&models.AnalysisRecord{}).Error
	if err != nil {
		return err
	}

	// 2. 再删除缓存
	go s.ClearUserCache(userID)

	return nil
}

// ClearUserCache 清除用户相关缓存
func (s *AnalysisService) ClearUserCache(userID string) {
	ctx := s.redis.GetContext()

	// 清除用户所有分析记录缓存
	pattern := fmt.Sprintf("user_analysis_records:%s*", userID)
	s.redis.Del(ctx, pattern)
}

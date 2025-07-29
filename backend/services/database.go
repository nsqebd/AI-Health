package services

import (
	"log"

	"myai-backend/config"
	"myai-backend/models"

	"gorm.io/gorm"
)

// DatabaseService 数据库服务
type DatabaseService struct {
	DB *gorm.DB
}

// NewDatabaseService 创建数据库服务
func NewDatabaseService() (*DatabaseService, error) {
	// 加载配置
	dbConfig := config.LoadDatabaseConfig()

	// 连接数据库
	db, err := config.ConnectDatabase(dbConfig)
	if err != nil {
		return nil, err
	}

	// 自动迁移
	err = db.AutoMigrate(
		&models.User{},
		&models.AnalysisRecord{},
		&models.ChatSession{},
		&models.ChatMessage{},
		&models.ExerciseVideo{},
	)
	if err != nil {
		return nil, err
	}

	log.Println("数据库迁移完成")

	return &DatabaseService{DB: db}, nil
}

// Close 关闭数据库连接
func (s *DatabaseService) Close() error {
	sqlDB, err := s.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

package routes

import (
	"myai-backend/handlers"
	"myai-backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes 设置路由
func SetupRoutes(r *gin.Engine, db *gorm.DB, aiService *services.AIService, userService *services.UserService, analysisService *services.AnalysisService, chatService *services.ChatService, healthProfileService *services.HealthProfileService, imageService *services.ImageService) {
	// 创建处理器
	chatHandler := handlers.NewChatHandler(aiService, chatService, userService, healthProfileService)
	userDietRecordService := services.NewUserDietRecordService(db)
	aiServicesHandler := handlers.NewAIServicesHandler(aiService, analysisService, userService, userDietRecordService)
	userHandler := handlers.NewUserHandler(userService)
	healthProfileHandler := handlers.NewHealthProfileHandler(healthProfileService, userService)
	imageHandler := handlers.NewImageHandler(imageService)
	userDietRecordHandler := handlers.NewUserDietRecordHandler(userDietRecordService)

	// 创建健康标签服务
	healthTagService := services.NewHealthTagService(aiService)
	healthTagHandler := handlers.NewHealthTagHandler(healthTagService, healthProfileService, userService)

	// 创建使用统计服务
	usageStatsService := services.NewUsageStatsService(db)
	usageStatsHandler := handlers.NewUsageStatsHandler(usageStatsService)

	// 创建视频服务
	videoService := services.NewExerciseVideoService(db)
	videoHandler := handlers.NewExerciseVideoHandler(videoService)

	// 创建AI连接池处理器
	aiPoolHandler := handlers.NewAIPoolHandler(aiService)

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 健康检查
		v1.GET("/health", chatHandler.HealthCheck)

		// 用户相关路由
		user := v1.Group("/user")
		{
			user.POST("/register", userHandler.Register)
			user.POST("/get", userHandler.GetUser)
			user.POST("/update", userHandler.UpdateUser)
			user.POST("/update-nickname", userHandler.UpdateNickname)
		}

		// 用户饮食记录相关路由
		dietRecords := v1.Group("/diet-records")
		{
			dietRecords.POST("/create", userDietRecordHandler.CreateDietRecord)
			dietRecords.POST("/recent", userDietRecordHandler.GetRecentDietRecords)
		}

		// 健康档案相关路由
		healthProfile := v1.Group("/health-profile")
		{
			healthProfile.POST("/get", healthProfileHandler.GetHealthProfile)
			healthProfile.POST("/update", healthProfileHandler.UpdateHealthProfile)
			healthProfile.DELETE("/delete", healthProfileHandler.DeleteHealthProfile)
		}

		// 健康标签相关路由
		healthTags := v1.Group("/health-tags")
		{
			healthTags.POST("/generate", healthTagHandler.GenerateHealthTags)
			healthTags.POST("/update", healthTagHandler.UpdateHealthTags)
			healthTags.POST("/get", healthTagHandler.GetHealthTags)
		}

		// 使用统计相关路由
		usageStats := v1.Group("/usage-stats")
		{
			usageStats.GET("/get", usageStatsHandler.GetUsageStats)
			usageStats.POST("/update", usageStatsHandler.UpdateUsageStats)
			usageStats.POST("/increment-chat", usageStatsHandler.IncrementChatCount)
			usageStats.POST("/increment-diet", usageStatsHandler.IncrementDietAnalysisCount)
			usageStats.POST("/increment-tcm", usageStatsHandler.IncrementTCMAnalysisCount)
			usageStats.POST("/increment-exercise", usageStatsHandler.IncrementExerciseRecords)
			usageStats.POST("/add-session", usageStatsHandler.AddChatSession)
			usageStats.POST("/sync", usageStatsHandler.SyncFromLocal)
		}

		// 聊天相关路由
		chat := v1.Group("/chat")
		{
			// 会话管理
			chat.POST("/sessions", chatHandler.CreateSession)
			chat.GET("/sessions", chatHandler.GetSessions)
			chat.GET("/sessions/active", chatHandler.GetActiveSession) // 获取活跃会话
			chat.DELETE("/sessions", chatHandler.DeleteSession)

			// 消息管理
			chat.POST("/messages", chatHandler.SendMessage)
			chat.POST("/messages/stream", chatHandler.SendMessageStream) // 流式消息
			chat.GET("/messages", chatHandler.GetMessages)
		}

		// AI服务相关路由
		ai := v1.Group("/ai")
		{
			ai.POST("/analyze-diet", aiServicesHandler.AnalyzeDiet)
			ai.POST("/analyze-tcm", aiServicesHandler.AnalyzeTCM)
			ai.POST("/analyze-health-profile", aiServicesHandler.AnalyzeHealthProfile)
			ai.POST("/analyze-video", aiServicesHandler.AnalyzeVideo)
			ai.POST("/smart-recommendation", aiServicesHandler.SmartRecommendation)
		}

		// 分析记录相关路由
		analysis := v1.Group("/analysis")
		{
			analysis.POST("/save", aiServicesHandler.SaveAnalysisRecord)
			analysis.GET("/records", aiServicesHandler.GetAnalysisRecords)
			analysis.DELETE("/records/:id", aiServicesHandler.DeleteAnalysisRecord)
			analysis.DELETE("/records", aiServicesHandler.ClearUserAnalysisRecords)
		}

		// 运动视频相关路由
		videos := v1.Group("/videos")
		{
			videos.POST("/upload", videoHandler.UploadVideo)
			videos.GET("/list", videoHandler.GetVideos)
			videos.GET("/:id", videoHandler.GetVideo)
			videos.PUT("/:id", videoHandler.UpdateVideo)
			videos.DELETE("/:id", videoHandler.DeleteVideo)
			videos.GET("/popular-actions", videoHandler.GetPopularActions)
			videos.GET("/stats", videoHandler.GetVideoStats)
		}

		// 每日推荐相关路由
		dishes := v1.Group("/dishes")
		{
			dishes.GET("/recommendations", imageHandler.GetDailyRecommendations)
			dishes.POST("/recommendations", imageHandler.CreateDailyRecommendation)
			dishes.PUT("/recommendations/:id", imageHandler.UpdateDailyRecommendation)
			dishes.DELETE("/recommendations/:id", imageHandler.DeleteDailyRecommendation)
		}

		// AI连接池监控路由
		pool := v1.Group("/pool")
		{
			pool.GET("/stats", aiPoolHandler.GetPoolStats)
			pool.GET("/timeout-stats", aiPoolHandler.GetTimeoutStats)
			pool.GET("/timeout-health", aiPoolHandler.GetTimeoutHealth)
			pool.GET("/health", aiPoolHandler.HealthCheck)
		}
	}
}

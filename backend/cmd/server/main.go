package main

import (
	"log"
	"net/http"
	"os"

	"myai-backend/config"
	"myai-backend/middleware"
	"myai-backend/routes"
	"myai-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 设置全局panic恢复
	defer func() {
		if r := recover(); r != nil {
			log.Printf("程序发生panic: %v", r)
			log.Println("程序将继续运行...")
		}
	}()

	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env文件，使用系统环境变量")
	}

	// 初始化数据库服务
	dbService, err := services.NewDatabaseService()
	if err != nil {
		log.Fatal("数据库初始化失败:", err)
	}
	defer dbService.Close()

	// 初始化Redis服务
	redisService, err := services.NewRedisService()
	if err != nil {
		log.Fatal("Redis初始化失败:", err)
	}
	defer redisService.Close()

	// 加载AI配置
	aiConfig := config.NewAIConfig()

	// 初始化业务服务
	userService := services.NewUserService(dbService.DB, redisService)
	analysisService := services.NewAnalysisService(dbService.DB, redisService)
	chatService := services.NewChatService(dbService.DB, redisService)
	healthProfileService := services.NewHealthProfileService(dbService.DB, redisService)
	aiService := services.NewAIService(aiConfig)
	imageService := services.NewImageService(dbService.DB)

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin引擎
	r := gin.Default()

	// 添加中间件
	r.Use(middleware.Recovery()) // 添加panic恢复中间件
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.PerformanceMonitor())

	// 设置路由，传入服务实例
	routes.SetupRoutes(r, dbService.DB, aiService, userService, analysisService, chatService, healthProfileService, imageService)

	// 添加根路径处理
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "MyAI Backend API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	// 启动服务器
	port := ":" + getEnv("PORT", "9000")
	log.Printf("服务器启动在端口 %s", port)
	log.Printf("API文档: http://localhost%s/api/v1/health", port)

	if err := r.Run("0.0.0.0" + port); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

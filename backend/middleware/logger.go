package middleware

import (
	"time"

	"myai-backend/utils"

	"github.com/gin-gonic/gin"
)

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	logger := utils.NewLogger("HTTP")

	return func(c *gin.Context) {
		start := time.Now()

		// 获取用户ID（如果有的话）
		userID := "anonymous"
		if user, exists := c.Get("user_id"); exists {
			if id, ok := user.(string); ok {
				userID = id
			}
		}

		// 处理请求
		c.Next()

		// 记录请求信息
		duration := time.Since(start)
		logger.LogRequest(c.Request.Method, c.Request.URL.Path, userID, duration)
	}
}

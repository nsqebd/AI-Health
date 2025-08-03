package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

// PerformanceMonitor 性能监控中间件
func PerformanceMonitor() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 处理请求
		c.Next()

		// 计算耗时
		duration := time.Since(start)

		// 记录慢请求（超过1秒的请求）
		if duration > time.Second {
			c.Header("X-Response-Time", duration.String())
			// 可以在这里添加慢请求日志记录
		}

		// 为所有请求添加响应时间头
		c.Header("X-Response-Time", duration.String())
	}
}

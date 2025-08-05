package handlers

import (
	"myai-backend/services"
	"myai-backend/utils"

	"github.com/gin-gonic/gin"
)

// AIPoolHandler AI连接池处理器
type AIPoolHandler struct {
	aiService *services.AIService
}

// NewAIPoolHandler 创建AI连接池处理器
func NewAIPoolHandler(aiService *services.AIService) *AIPoolHandler {
	return &AIPoolHandler{
		aiService: aiService,
	}
}

// GetPoolStats 获取连接池统计信息
func (h *AIPoolHandler) GetPoolStats(c *gin.Context) {
	stats := h.aiService.GetPoolStats()

	response := gin.H{
		"pool_stats": stats,
		"status":     "success",
	}

	utils.Success(c, response, "获取连接池统计成功")
}

// GetPoolStatus 获取连接池状态
func (h *AIPoolHandler) GetPoolStatus(c *gin.Context) {
	stats := h.aiService.GetPoolStats()

	// 计算连接池健康状态
	healthStatus := "healthy"
	if stats.CurrentLoad > 0.8 {
		healthStatus = "warning"
	}
	if stats.CurrentLoad > 0.95 {
		healthStatus = "critical"
	}

	response := gin.H{
		"health_status":            healthStatus,
		"current_load":             stats.CurrentLoad,
		"peak_load":                stats.PeakLoad,
		"total_requests":           stats.TotalRequests,
		"success_rate":             float64(stats.SuccessfulRequests) / float64(stats.TotalRequests) * 100,
		"average_response_time_ms": stats.AverageResponseTime.Milliseconds(),
	}

	utils.Success(c, response, "获取连接池状态成功")
}

// ResetPoolStats 重置连接池统计信息
func (h *AIPoolHandler) ResetPoolStats(c *gin.Context) {
	// 这里可以添加重置统计信息的逻辑
	// 目前连接池会自动重置，这里只是提供一个接口

	response := gin.H{
		"message": "统计信息将在下次监控周期重置",
		"status":  "success",
	}

	utils.Success(c, response, "重置统计信息请求已接收")
}

// GetPoolConfig 获取连接池配置
func (h *AIPoolHandler) GetPoolConfig(c *gin.Context) {
	// 返回连接池的配置信息
	config := gin.H{
		"max_connections":            50,
		"max_concurrent_requests":    20,
		"connection_timeout_seconds": 30,
		"request_timeout_seconds":    120,
		"rate_limit_per_second":      10.0,
		"burst_limit":                20,
	}

	utils.Success(c, config, "获取连接池配置成功")
}

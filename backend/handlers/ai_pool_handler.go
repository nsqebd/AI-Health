package handlers

import (
	"net/http"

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
	utils.Success(c, stats, "连接池统计信息")
}

// GetTimeoutStats 获取超时统计信息
func (h *AIPoolHandler) GetTimeoutStats(c *gin.Context) {
	stats := h.aiService.GetTimeoutStats()
	utils.Success(c, stats, "超时统计信息")
}

// GetTimeoutHealth 获取超时健康状态
func (h *AIPoolHandler) GetTimeoutHealth(c *gin.Context) {
	health := h.aiService.GetTimeoutHealth()
	utils.Success(c, health, "超时健康状态")
}

// HealthCheck 健康检查
func (h *AIPoolHandler) HealthCheck(c *gin.Context) {
	poolStats := h.aiService.GetPoolStats()
	timeoutHealth := h.aiService.GetTimeoutHealth()

	// 检查连接池状态
	isHealthy := true
	issues := []string{}

	if poolStats.CurrentLoad > 0.8 {
		isHealthy = false
		issues = append(issues, "连接池负载过高")
	}

	if poolStats.FailedRequests > 0 && float64(poolStats.FailedRequests)/float64(poolStats.TotalRequests) > 0.1 {
		isHealthy = false
		issues = append(issues, "失败率过高")
	}

	// 检查超时状态
	for service, status := range timeoutHealth {
		if status != "healthy" {
			isHealthy = false
			issues = append(issues, service+"服务超时异常")
		}
	}

	response := map[string]interface{}{
		"healthy": isHealthy,
		"issues":  issues,
		"pool_stats": map[string]interface{}{
			"current_load":          poolStats.CurrentLoad,
			"total_requests":        poolStats.TotalRequests,
			"successful_requests":   poolStats.SuccessfulRequests,
			"failed_requests":       poolStats.FailedRequests,
			"average_response_time": poolStats.AverageResponseTime.String(),
		},
		"timeout_health": timeoutHealth,
	}

	if isHealthy {
		utils.Success(c, response, "AI服务健康")
	} else {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"success": false,
			"message": "AI服务异常",
			"data":    response,
		})
	}
}

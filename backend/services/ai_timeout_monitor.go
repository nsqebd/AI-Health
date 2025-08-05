package services

import (
	"fmt"
	"sync"
	"time"
)

// TimeoutMonitor AI超时监控器
type TimeoutMonitor struct {
	timeoutStats map[string]*TimeoutStats
	mutex        sync.RWMutex
	alertChan    chan TimeoutAlert
}

// TimeoutStats 超时统计
type TimeoutStats struct {
	TotalRequests       int64         `json:"total_requests"`
	TimeoutRequests     int64         `json:"timeout_requests"`
	TimeoutRate         float64       `json:"timeout_rate"`
	AverageResponseTime time.Duration `json:"average_response_time"`
	LastTimeout         time.Time     `json:"last_timeout"`
	LastReset           time.Time     `json:"last_reset"`
}

// TimeoutAlert 超时告警
type TimeoutAlert struct {
	ServiceType string    `json:"service_type"`
	TimeoutRate float64   `json:"timeout_rate"`
	Message     string    `json:"message"`
	Timestamp   time.Time `json:"timestamp"`
	Severity    string    `json:"severity"` // warning, critical
}

// NewTimeoutMonitor 创建超时监控器
func NewTimeoutMonitor() *TimeoutMonitor {
	monitor := &TimeoutMonitor{
		timeoutStats: make(map[string]*TimeoutStats),
		alertChan:    make(chan TimeoutAlert, 100),
	}

	// 启动监控协程
	go monitor.monitorLoop()

	return monitor
}

// RecordRequest 记录请求
func (m *TimeoutMonitor) RecordRequest(serviceType string, duration time.Duration, isTimeout bool) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	stats, exists := m.timeoutStats[serviceType]
	if !exists {
		stats = &TimeoutStats{
			LastReset: time.Now(),
		}
		m.timeoutStats[serviceType] = stats
	}

	stats.TotalRequests++
	if isTimeout {
		stats.TimeoutRequests++
		stats.LastTimeout = time.Now()
	}

	// 计算超时率
	if stats.TotalRequests > 0 {
		stats.TimeoutRate = float64(stats.TimeoutRequests) / float64(stats.TotalRequests) * 100
	}

	// 更新平均响应时间
	if stats.TotalRequests == 1 {
		stats.AverageResponseTime = duration
	} else {
		stats.AverageResponseTime = (stats.AverageResponseTime*time.Duration(stats.TotalRequests-1) + duration) / time.Duration(stats.TotalRequests)
	}

	// 检查是否需要告警
	m.checkAlert(serviceType, stats)
}

// checkAlert 检查是否需要告警
func (m *TimeoutMonitor) checkAlert(serviceType string, stats *TimeoutStats) {
	var alert *TimeoutAlert

	// 超时率告警
	if stats.TimeoutRate > 20.0 && stats.TotalRequests >= 10 {
		alert = &TimeoutAlert{
			ServiceType: serviceType,
			TimeoutRate: stats.TimeoutRate,
			Message:     fmt.Sprintf("超时率过高: %.2f%%", stats.TimeoutRate),
			Timestamp:   time.Now(),
			Severity:    "warning",
		}
	}

	if stats.TimeoutRate > 50.0 && stats.TotalRequests >= 5 {
		alert = &TimeoutAlert{
			ServiceType: serviceType,
			TimeoutRate: stats.TimeoutRate,
			Message:     fmt.Sprintf("超时率严重: %.2f%%", stats.TimeoutRate),
			Timestamp:   time.Now(),
			Severity:    "critical",
		}
	}

	// 平均响应时间告警
	if stats.AverageResponseTime > 30*time.Second && stats.TotalRequests >= 10 {
		alert = &TimeoutAlert{
			ServiceType: serviceType,
			TimeoutRate: stats.TimeoutRate,
			Message:     fmt.Sprintf("平均响应时间过长: %v", stats.AverageResponseTime),
			Timestamp:   time.Now(),
			Severity:    "warning",
		}
	}

	if alert != nil {
		select {
		case m.alertChan <- *alert:
		default:
			// 告警通道已满，记录日志
			fmt.Printf("告警通道已满，丢弃告警: %+v\n", alert)
		}
	}
}

// GetStats 获取统计信息
func (m *TimeoutMonitor) GetStats() map[string]*TimeoutStats {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := make(map[string]*TimeoutStats)
	for k, v := range m.timeoutStats {
		statsCopy := *v
		stats[k] = &statsCopy
	}

	return stats
}

// GetAlertChannel 获取告警通道
func (m *TimeoutMonitor) GetAlertChannel() <-chan TimeoutAlert {
	return m.alertChan
}

// ResetStats 重置统计信息
func (m *TimeoutMonitor) ResetStats(serviceType string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if stats, exists := m.timeoutStats[serviceType]; exists {
		stats.TotalRequests = 0
		stats.TimeoutRequests = 0
		stats.TimeoutRate = 0
		stats.AverageResponseTime = 0
		stats.LastReset = time.Now()
	}
}

// monitorLoop 监控循环
func (m *TimeoutMonitor) monitorLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.cleanupOldStats()
		case alert := <-m.alertChan:
			m.handleAlert(alert)
		}
	}
}

// cleanupOldStats 清理旧统计信息
func (m *TimeoutMonitor) cleanupOldStats() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	cutoff := time.Now().Add(-24 * time.Hour) // 保留24小时的数据

	for serviceType, stats := range m.timeoutStats {
		if stats.LastReset.Before(cutoff) {
			delete(m.timeoutStats, serviceType)
		}
	}
}

// handleAlert 处理告警
func (m *TimeoutMonitor) handleAlert(alert TimeoutAlert) {
	// 记录告警日志
	fmt.Printf("[%s] %s: %s (超时率: %.2f%%)\n",
		alert.Severity,
		alert.ServiceType,
		alert.Message,
		alert.TimeoutRate)

	// 这里可以添加更多告警处理逻辑
	// 比如发送邮件、短信、钉钉通知等
}

// GetHealthStatus 获取健康状态
func (m *TimeoutMonitor) GetHealthStatus() map[string]string {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	status := make(map[string]string)

	for serviceType, stats := range m.timeoutStats {
		if stats.TotalRequests < 5 {
			status[serviceType] = "insufficient_data"
		} else if stats.TimeoutRate > 50.0 {
			status[serviceType] = "critical"
		} else if stats.TimeoutRate > 20.0 {
			status[serviceType] = "warning"
		} else {
			status[serviceType] = "healthy"
		}
	}

	return status
}

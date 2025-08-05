package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// AIConnectionPool AI连接池管理器
type AIConnectionPool struct {
	// 连接池配置
	maxConnections    int           // 最大连接数
	maxConcurrentReqs int           // 最大并发请求数
	connectionTimeout time.Duration // 连接超时时间
	requestTimeout    time.Duration // 请求超时时间

	// 连接池状态
	activeConnections int // 当前活跃连接数
	waitingRequests   int // 等待中的请求数

	// 并发控制
	semaphore   chan struct{} // 信号量控制并发
	rateLimiter *rate.Limiter // 速率限制器

	// 连接池
	connections     chan *AIConnection // 连接池
	connectionMutex sync.RWMutex       // 连接池锁

	// 统计信息
	stats      *PoolStats
	statsMutex sync.RWMutex

	// 上下文控制
	ctx    context.Context
	cancel context.CancelFunc
}

// AIConnection AI连接
type AIConnection struct {
	ID        string
	CreatedAt time.Time
	LastUsed  time.Time
	IsActive  bool
	Config    *AIConfig
}

// AIConfig AI连接配置
type AIConfig struct {
	BaseURL     string
	APIKey      string
	Model       string
	MaxTokens   int
	Temperature float64
}

// PoolStats 连接池统计信息
type PoolStats struct {
	TotalRequests       int64         `json:"total_requests"`
	SuccessfulRequests  int64         `json:"successful_requests"`
	FailedRequests      int64         `json:"failed_requests"`
	AverageResponseTime time.Duration `json:"average_response_time"`
	CurrentLoad         float64       `json:"current_load"`
	PeakLoad            float64       `json:"peak_load"`
	LastReset           time.Time     `json:"last_reset"`
}

// PoolConfig 连接池配置
type PoolConfig struct {
	MaxConnections    int           `json:"max_connections"`
	MaxConcurrentReqs int           `json:"max_concurrent_requests"`
	ConnectionTimeout time.Duration `json:"connection_timeout"`
	RequestTimeout    time.Duration `json:"request_timeout"`
	RateLimit         float64       `json:"rate_limit"`  // 每秒请求数
	BurstLimit        int           `json:"burst_limit"` // 突发请求数
}

// NewAIConnectionPool 创建新的AI连接池
func NewAIConnectionPool(config PoolConfig) *AIConnectionPool {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &AIConnectionPool{
		maxConnections:    config.MaxConnections,
		maxConcurrentReqs: config.MaxConcurrentReqs,
		connectionTimeout: config.ConnectionTimeout,
		requestTimeout:    config.RequestTimeout,
		semaphore:         make(chan struct{}, config.MaxConcurrentReqs),
		rateLimiter:       rate.NewLimiter(rate.Limit(config.RateLimit), config.BurstLimit),
		connections:       make(chan *AIConnection, config.MaxConnections),
		stats: &PoolStats{
			LastReset: time.Now(),
		},
		ctx:    ctx,
		cancel: cancel,
	}

	// 启动连接池监控
	go pool.monitor()

	return pool
}

// AcquireConnection 获取连接
func (p *AIConnectionPool) AcquireConnection(config *AIConfig) (*AIConnection, error) {
	// 检查速率限制
	if !p.rateLimiter.Allow() {
		return nil, fmt.Errorf("rate limit exceeded")
	}

	// 获取信号量
	select {
	case p.semaphore <- struct{}{}:
		// 成功获取信号量
	case <-time.After(p.connectionTimeout):
		return nil, fmt.Errorf("timeout waiting for available connection")
	case <-p.ctx.Done():
		return nil, fmt.Errorf("connection pool is closed")
	}

	// 尝试从连接池获取连接
	select {
	case conn := <-p.connections:
		// 检查连接是否有效
		if conn.IsActive && time.Since(conn.LastUsed) < p.connectionTimeout {
			conn.LastUsed = time.Now()
			return conn, nil
		}
		// 连接无效，减少计数并创建新连接
		p.connectionMutex.Lock()
		p.activeConnections--
		p.connectionMutex.Unlock()
		return p.createConnection(config)
	default:
		// 连接池为空，检查是否可以创建新连接
		p.connectionMutex.RLock()
		canCreate := p.activeConnections < p.maxConnections
		p.connectionMutex.RUnlock()

		if canCreate {
			return p.createConnection(config)
		}

		// 等待可用连接
		select {
		case conn := <-p.connections:
			conn.LastUsed = time.Now()
			return conn, nil
		case <-time.After(p.connectionTimeout):
			// 释放信号量
			<-p.semaphore
			return nil, fmt.Errorf("timeout waiting for connection")
		case <-p.ctx.Done():
			// 释放信号量
			<-p.semaphore
			return nil, fmt.Errorf("connection pool is closed")
		}
	}
}

// ReleaseConnection 释放连接回连接池
func (p *AIConnectionPool) ReleaseConnection(conn *AIConnection) {
	if conn == nil {
		return
	}

	// 更新连接状态
	conn.LastUsed = time.Now()

	// 尝试将连接放回连接池
	select {
	case p.connections <- conn:
		// 成功放回连接池
	default:
		// 连接池已满，关闭连接
		p.closeConnection(conn)
	}

	// 释放信号量
	<-p.semaphore
}

// createConnection 创建新连接
func (p *AIConnectionPool) createConnection(config *AIConfig) (*AIConnection, error) {
	p.connectionMutex.Lock()
	defer p.connectionMutex.Unlock()

	if p.activeConnections >= p.maxConnections {
		return nil, fmt.Errorf("maximum connections reached")
	}

	conn := &AIConnection{
		ID:        generateConnectionID(),
		CreatedAt: time.Now(),
		LastUsed:  time.Now(),
		IsActive:  true,
		Config:    config,
	}

	p.activeConnections++
	return conn, nil
}

// closeConnection 关闭连接
func (p *AIConnectionPool) closeConnection(conn *AIConnection) {
	p.connectionMutex.Lock()
	defer p.connectionMutex.Unlock()

	if conn.IsActive {
		conn.IsActive = false
		p.activeConnections--
	}
}

// monitor 连接池监控
func (p *AIConnectionPool) monitor() {
	ticker := time.NewTicker(10 * time.Second) // 更频繁的监控，每10秒检查一次
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.cleanupIdleConnections()
			p.updateStats()
		case <-p.ctx.Done():
			return
		}
	}
}

// cleanupIdleConnections 清理空闲连接
func (p *AIConnectionPool) cleanupIdleConnections() {
	// 使用非阻塞方式清理，避免死锁
	cleanedCount := 0
	maxCleanup := 10 // 每次最多清理10个连接，避免过度清理

	for cleanedCount < maxCleanup {
		select {
		case conn := <-p.connections:
			if time.Since(conn.LastUsed) > p.connectionTimeout {
				// 连接超时，关闭它
				p.closeConnection(conn)
				cleanedCount++
			} else {
				// 连接仍然有效，放回连接池
				select {
				case p.connections <- conn:
					// 成功放回
				default:
					// 连接池已满，关闭连接
					p.closeConnection(conn)
					cleanedCount++
				}
			}
		default:
			// 没有更多连接需要清理
			return
		}
	}
}

// updateStats 更新统计信息
func (p *AIConnectionPool) updateStats() {
	p.statsMutex.Lock()
	defer p.statsMutex.Unlock()

	// 计算当前负载
	p.stats.CurrentLoad = float64(p.activeConnections) / float64(p.maxConnections)
	if p.stats.CurrentLoad > p.stats.PeakLoad {
		p.stats.PeakLoad = p.stats.CurrentLoad
	}
}

// GetStats 获取统计信息
func (p *AIConnectionPool) GetStats() *PoolStats {
	p.statsMutex.RLock()
	defer p.statsMutex.RUnlock()

	stats := *p.stats
	return &stats
}

// RecordRequest 记录请求统计
func (p *AIConnectionPool) RecordRequest(success bool, duration time.Duration) {
	p.statsMutex.Lock()
	defer p.statsMutex.Unlock()

	p.stats.TotalRequests++
	if success {
		p.stats.SuccessfulRequests++
	} else {
		p.stats.FailedRequests++
	}

	// 更新平均响应时间
	if p.stats.TotalRequests == 1 {
		p.stats.AverageResponseTime = duration
	} else {
		p.stats.AverageResponseTime = (p.stats.AverageResponseTime*time.Duration(p.stats.TotalRequests-1) + duration) / time.Duration(p.stats.TotalRequests)
	}
}

// Close 关闭连接池
func (p *AIConnectionPool) Close() {
	p.cancel()

	// 清理所有连接
	p.connectionMutex.Lock()
	defer p.connectionMutex.Unlock()

	for {
		select {
		case conn := <-p.connections:
			p.closeConnection(conn)
		default:
			return
		}
	}
}

// generateConnectionID 生成连接ID
func generateConnectionID() string {
	return fmt.Sprintf("conn_%d", time.Now().UnixNano())
}

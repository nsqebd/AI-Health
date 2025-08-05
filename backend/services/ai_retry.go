package services

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// RetryConfig 重试配置
type RetryConfig struct {
	MaxRetries      int           // 最大重试次数
	InitialDelay    time.Duration // 初始延迟时间
	MaxDelay        time.Duration // 最大延迟时间
	BackoffFactor   float64       // 退避因子
	RetryableErrors []int         // 可重试的HTTP状态码
}

// DefaultRetryConfig 默认重试配置
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries:      3,
		InitialDelay:    1 * time.Second,
		MaxDelay:        30 * time.Second,
		BackoffFactor:   2.0,
		RetryableErrors: []int{408, 429, 500, 502, 503, 504},
	}
}

// RetryableError 可重试的错误
type RetryableError struct {
	Message string
	Err     error
}

func (e *RetryableError) Error() string {
	return fmt.Sprintf("retryable error: %s - %v", e.Message, e.Err)
}

// IsRetryableError 判断是否为可重试错误
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为网络超时错误
	if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
		return true
	}

	// 检查是否为连接错误
	if netErr, ok := err.(interface{ Temporary() bool }); ok && netErr.Temporary() {
		return true
	}

	// 检查是否为重试错误
	if _, ok := err.(*RetryableError); ok {
		return true
	}

	return false
}

// RetryWithBackoff 带退避的重试机制
func RetryWithBackoff(ctx context.Context, config *RetryConfig, operation func() error) error {
	var lastErr error
	delay := config.InitialDelay

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// 检查上下文是否已取消
		select {
		case <-ctx.Done():
			return fmt.Errorf("operation cancelled: %v", ctx.Err())
		default:
		}

		// 执行操作
		err := operation()
		if err == nil {
			return nil // 成功，不需要重试
		}

		lastErr = err

		// 如果不是可重试错误，直接返回
		if !IsRetryableError(err) {
			return err
		}

		// 如果是最后一次尝试，返回错误
		if attempt == config.MaxRetries {
			return fmt.Errorf("max retries exceeded: %v", err)
		}

		// 等待延迟时间
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return fmt.Errorf("operation cancelled during retry: %v", ctx.Err())
		}

		// 计算下次延迟时间（指数退避）
		delay = time.Duration(float64(delay) * config.BackoffFactor)
		if delay > config.MaxDelay {
			delay = config.MaxDelay
		}
	}

	return lastErr
}

// RetryableHTTPRequest 可重试的HTTP请求
func RetryableHTTPRequest(ctx context.Context, client *http.Client, req *http.Request, config *RetryConfig) (*http.Response, error) {
	var resp *http.Response

	err := RetryWithBackoff(ctx, config, func() error {
		var err error
		resp, err = client.Do(req)
		if err != nil {
			return err
		}

		// 检查HTTP状态码是否可重试
		for _, retryableCode := range config.RetryableErrors {
			if resp.StatusCode == retryableCode {
				resp.Body.Close()
				return &RetryableError{
					Message: fmt.Sprintf("HTTP %d", resp.StatusCode),
					Err:     fmt.Errorf("server error: %d", resp.StatusCode),
				}
			}
		}

		return nil
	})

	return resp, err
}

// CreateRetryableContext 创建带超时的重试上下文
func CreateRetryableContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}

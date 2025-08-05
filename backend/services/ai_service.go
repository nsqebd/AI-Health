package services

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"myai-backend/config"
	"myai-backend/utils"
)

// AIService AI服务
type AIService struct {
	config  *config.AIConfig
	client  *http.Client      // HTTP客户端
	pool    *AIConnectionPool // AI连接池
	monitor *TimeoutMonitor   // 超时监控器
}

// NewAIService 创建AI服务
func NewAIService(cfg *config.AIConfig) *AIService {
	// 创建统一的HTTP客户端
	client := &http.Client{
		Timeout: 300 * time.Second, // 统一使用300秒超时，支持视频分析
		Transport: &http.Transport{
			MaxIdleConns:        200,               // 增加最大空闲连接数
			MaxIdleConnsPerHost: 20,                // 增加每个主机的最大空闲连接数
			IdleConnTimeout:     120 * time.Second, // 增加空闲连接超时时间
			TLSHandshakeTimeout: 15 * time.Second,  // 增加TLS握手超时
			DisableCompression:  false,             // 启用压缩
		},
	}

	// 创建AI连接池
	poolConfig := PoolConfig{
		MaxConnections:    50,                // 减少最大连接数，避免资源浪费
		MaxConcurrentReqs: 20,                // 减少最大并发请求数，提高稳定性
		ConnectionTimeout: 30 * time.Second,  // 减少连接超时时间，快速失败
		RequestTimeout:    120 * time.Second, // 减少请求超时时间
		RateLimit:         10.0,              // 减少每秒请求数，避免API限制
		BurstLimit:        20,                // 减少突发请求数
	}

	pool := NewAIConnectionPool(poolConfig)
	monitor := NewTimeoutMonitor()

	return &AIService{
		config:  cfg,
		client:  client,
		pool:    pool,
		monitor: monitor,
	}
}

// OpenAI兼容的请求结构
type OpenAIRequest struct {
	Model       string          `json:"model"`
	Messages    []OpenAIMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

// OpenAI兼容的消息结构
type OpenAIMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"` // 可以是字符串或数组
}

// OpenAI兼容的响应结构
type OpenAIResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// AI调用日志结构
type AICallLog struct {
	Timestamp   time.Time              `json:"timestamp"`
	RequestID   string                 `json:"request_id"`
	UserID      string                 `json:"user_id,omitempty"`
	ServiceType string                 `json:"service_type"`
	Request     map[string]interface{} `json:"request"`
	Response    string                 `json:"response"`
	Error       string                 `json:"error,omitempty"`
	Duration    int64                  `json:"duration_ms"`
	Status      string                 `json:"status"`
}

// GenerateResponse 生成AI响应（使用OpenAI兼容接口）
func (s *AIService) GenerateResponse(userMessage string, context []string, mediaData string) (string, error) {
	startTime := time.Now()
	requestID := generateRequestID()

	// 创建日志记录
	log := &AICallLog{
		Timestamp:   startTime,
		RequestID:   requestID,
		ServiceType: "general",
		Status:      "processing",
	}

	// 记录请求信息
	log.Request = map[string]interface{}{
		"user_message": userMessage,
		"context":      context,
		"has_media":    mediaData != "",
		"model":        s.config.Model,
		"max_tokens":   s.config.MaxTokens,
		"temperature":  s.config.Temperature,
	}

	// 验证媒体数据
	if mediaData != "" {
		if err := s.validateMediaData(mediaData); err != nil {
			log.Error = fmt.Sprintf("媒体数据验证失败: %v", err)
			log.Status = "error"
			log.Duration = time.Since(startTime).Milliseconds()
			s.writeAILog(log)
			return "", fmt.Errorf("媒体数据验证失败: %v", err)
		}
	}

	// 从连接池获取连接
	connConfig := &AIConfig{
		BaseURL:     s.config.BaseURL,
		APIKey:      s.config.APIKey,
		Model:       s.config.Model,
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
	}

	conn, err := s.pool.AcquireConnection(connConfig)
	if err != nil {
		log.Error = fmt.Sprintf("获取连接失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		s.pool.RecordRequest(false, time.Since(startTime))
		return "", fmt.Errorf("获取连接失败: %v", err)
	}
	defer s.pool.ReleaseConnection(conn)

	// 构建消息列表
	var messages []OpenAIMessage

	// 添加系统消息
	messages = append(messages, OpenAIMessage{
		Role:    "system",
		Content: "你是一个专业的AI助手，请根据用户的问题和提供的图片信息进行回答。",
	})

	// 添加上下文消息
	for _, msg := range context {
		messages = append(messages, OpenAIMessage{
			Role:    "user",
			Content: msg,
		})
	}

	// 构建当前用户消息
	var contentItems []interface{}

	// 如果有媒体数据，添加媒体
	if mediaData != "" {
		// 判断是图片还是视频
		if strings.Contains(mediaData, "data:video/") || strings.Contains(mediaData, ".mp4") || strings.Contains(mediaData, ".mov") {
			// 视频数据
			cleanData := mediaData
			if !strings.HasPrefix(mediaData, "data:video/") {
				cleanData = "data:video/mp4;base64," + mediaData
			}

			contentItems = append(contentItems, map[string]interface{}{
				"type": "video_url",
				"video_url": map[string]string{
					"url": cleanData,
				},
			})
		} else {
			// 图片数据
			cleanData := mediaData
			if !strings.HasPrefix(mediaData, "data:image/") {
				cleanData = "data:image/jpeg;base64," + mediaData
			}

			contentItems = append(contentItems, map[string]interface{}{
				"type": "image_url",
				"image_url": map[string]string{
					"url": cleanData,
				},
			})
		}
	}

	// 添加文本内容
	contentItems = append(contentItems, map[string]interface{}{
		"type": "text",
		"text": userMessage,
	})

	// 如果有媒体，使用数组格式；否则使用字符串格式
	var userContent interface{}
	if mediaData != "" {
		userContent = contentItems
	} else {
		userContent = userMessage
	}

	messages = append(messages, OpenAIMessage{
		Role:    "user",
		Content: userContent,
	})

	// 构建请求
	request := OpenAIRequest{
		Model:       s.config.Model,
		Messages:    messages,
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
		Stream:      false, // 默认非流式请求
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Error = fmt.Sprintf("序列化请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.config.BaseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Error = fmt.Sprintf("创建请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	// 创建重试配置
	retryConfig := DefaultRetryConfig()

	// 创建带超时的上下文
	ctx, cancel := CreateRetryableContext(180 * time.Second)
	defer cancel()

	// 使用重试机制发送请求
	resp, err := RetryableHTTPRequest(ctx, s.client, req, retryConfig)
	if err != nil {
		log.Error = fmt.Sprintf("发送请求失败（已重试）: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		s.pool.RecordRequest(false, time.Since(startTime))
		s.monitor.RecordRequest("general", time.Since(startTime), true)
		return "", fmt.Errorf("发送请求失败（已重试）: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error = fmt.Sprintf("读取响应失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 记录响应信息
	log.Response = string(body)

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		log.Error = fmt.Sprintf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var openaiResp OpenAIResponse
	if err := json.Unmarshal(body, &openaiResp); err != nil {
		log.Error = fmt.Sprintf("解析响应失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 提取AI响应
	if len(openaiResp.Choices) == 0 {
		log.Error = "AI响应为空"
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("AI响应为空")
	}

	aiResponse := openaiResp.Choices[0].Message.Content

	// 记录成功状态
	log.Status = "success"
	log.Duration = time.Since(startTime).Milliseconds()
	s.writeAILog(log)

	// 记录连接池统计
	s.pool.RecordRequest(true, time.Since(startTime))

	// 记录超时监控统计
	s.monitor.RecordRequest("general", time.Since(startTime), false)

	return aiResponse, nil
}

// GenerateVideoAnalysisResponse 视频分析的AI响应（使用统一模型）
func (s *AIService) GenerateVideoAnalysisResponse(userMessage string, context []string, videoData string) (string, error) {
	startTime := time.Now()
	requestID := generateRequestID()

	// 创建日志记录
	log := &AICallLog{
		Timestamp:   startTime,
		RequestID:   requestID,
		ServiceType: "video_analysis",
		Status:      "processing",
	}

	// 记录请求信息
	log.Request = map[string]interface{}{
		"user_message": userMessage,
		"context":      context,
		"has_video":    videoData != "",
		"model":        s.config.Model, // 使用统一配置的模型
		"max_tokens":   s.config.MaxTokens,
		"temperature":  s.config.Temperature,
	}

	// 验证视频数据
	if videoData != "" {
		if err := s.validateVideoData(videoData); err != nil {
			log.Error = fmt.Sprintf("视频数据验证失败: %v", err)
			log.Status = "error"
			log.Duration = time.Since(startTime).Milliseconds()
			s.writeAILog(log)
			return "", fmt.Errorf("视频数据验证失败: %v", err)
		}
	}

	// 构建系统提示词
	promptTemplates := utils.NewPromptTemplates()
	systemPrompt := promptTemplates.VideoAnalysisSystemPrompt()

	// 构建消息列表
	var messages []OpenAIMessage

	// 添加系统消息
	messages = append(messages, OpenAIMessage{
		Role:    "system",
		Content: systemPrompt,
	})

	// 添加上下文消息
	for _, msg := range context {
		messages = append(messages, OpenAIMessage{
			Role:    "user",
			Content: msg,
		})
	}

	// 构建当前用户消息
	var contentItems []interface{}

	// 添加视频或图片数据
	if videoData != "" {
		// 确保数据格式正确
		cleanData := videoData

		// 如果已经是完整的data URL，直接使用
		if strings.HasPrefix(videoData, "data:video/") || strings.HasPrefix(videoData, "data:image/") {
			cleanData = videoData
		} else {
			// 判断是图片还是视频，并添加相应的前缀
			if strings.Contains(videoData, "data:video/") || strings.Contains(videoData, ".mp4") || strings.Contains(videoData, ".mov") || strings.Contains(videoData, ".avi") {
				cleanData = "data:video/mp4;base64," + videoData
			} else {
				cleanData = "data:image/jpeg;base64," + videoData
			}
		}

		// 根据数据类型添加相应的内容
		if strings.Contains(cleanData, "data:video/") {
			contentItems = append(contentItems, map[string]interface{}{
				"type": "video_url",
				"video_url": map[string]string{
					"url": cleanData,
				},
			})
		} else {
			contentItems = append(contentItems, map[string]interface{}{
				"type": "image_url",
				"image_url": map[string]string{
					"url": cleanData,
				},
			})
		}
	}

	// 添加文本内容
	contentItems = append(contentItems, map[string]interface{}{
		"type": "text",
		"text": userMessage,
	})

	// 使用数组格式包含媒体和文本
	var userContent interface{}
	if videoData != "" {
		userContent = contentItems
	} else {
		userContent = userMessage
	}

	messages = append(messages, OpenAIMessage{
		Role:    "user",
		Content: userContent,
	})

	// 构建请求（使用统一配置的模型）
	request := OpenAIRequest{
		Model:       s.config.Model, // 使用统一配置的模型
		Messages:    messages,
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
		Stream:      false, // 使用非流式输出，避免长回答失控
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Error = fmt.Sprintf("序列化请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.config.BaseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Error = fmt.Sprintf("创建请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		log.Error = fmt.Sprintf("发送请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error = fmt.Sprintf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error = fmt.Sprintf("读取响应失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 解析响应
	var openaiResp OpenAIResponse
	if err := json.Unmarshal(body, &openaiResp); err != nil {
		log.Error = fmt.Sprintf("解析响应失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 提取AI响应
	if len(openaiResp.Choices) == 0 {
		log.Error = "AI响应为空"
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("AI响应为空")
	}

	aiResponse := openaiResp.Choices[0].Message.Content

	// 检查是否成功获取响应
	if aiResponse == "" {
		log.Error = "AI响应为空"
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("AI响应为空")
	}

	// 记录响应信息
	log.Response = aiResponse

	// 记录成功状态
	log.Status = "success"
	log.Duration = time.Since(startTime).Milliseconds()
	s.writeAILog(log)

	return aiResponse, nil
}

// GenerateResponseWithUserContext 根据用户状态生成AI响应
func (s *AIService) GenerateResponseWithUserContext(userMessage string, context []string, isFirstTimeUser bool, userProfile map[string]interface{}) (string, error) {
	startTime := time.Now()
	requestID := generateRequestID()

	// 创建日志记录
	log := &AICallLog{
		Timestamp:   startTime,
		RequestID:   requestID,
		ServiceType: "chat_with_context",
		Status:      "processing",
	}

	// 记录请求信息
	log.Request = map[string]interface{}{
		"user_message":  userMessage,
		"context":       context,
		"is_first_time": isFirstTimeUser,
		"user_profile":  userProfile,
		"model":         s.config.Model,
		"max_tokens":    s.config.MaxTokens,
		"temperature":   s.config.Temperature,
	}

	// 构建系统提示词，根据用户状态调整
	var systemPrompt string
	promptTemplates := utils.NewPromptTemplates()

	if isFirstTimeUser {
		systemPrompt = promptTemplates.ChatFirstTimeUserPrompt()
	} else {
		// 老用户，构建个性化提示词
		userInfo := ""
		if userProfile != nil {
			if name, ok := userProfile["nickname"].(string); ok && name != "" {
				userInfo += fmt.Sprintf("用户昵称：%s\n", name)
			}
			if age, ok := userProfile["age"].(int); ok && age > 0 {
				userInfo += fmt.Sprintf("年龄：%d岁\n", age)
			}
			if gender, ok := userProfile["gender"].(string); ok && gender != "" {
				userInfo += fmt.Sprintf("性别：%s\n", gender)
			}
			if height, ok := userProfile["height"].(string); ok && height != "" {
				userInfo += fmt.Sprintf("身高：%s\n", height)
			}
			if weight, ok := userProfile["weight"].(string); ok && weight != "" {
				userInfo += fmt.Sprintf("体重：%s\n", weight)
			}
			if diet, ok := userProfile["dietPreference"].(string); ok && diet != "" {
				userInfo += fmt.Sprintf("饮食偏好：%s\n", diet)
			}
		}

		systemPrompt = promptTemplates.ChatReturningUserPrompt(userInfo)
	}

	// 构建消息列表
	var messages []OpenAIMessage

	// 添加系统消息
	messages = append(messages, OpenAIMessage{
		Role:    "system",
		Content: systemPrompt,
	})

	// 添加上下文消息
	for _, msg := range context {
		messages = append(messages, OpenAIMessage{
			Role:    "user",
			Content: msg,
		})
	}

	// 添加当前用户消息
	messages = append(messages, OpenAIMessage{
		Role:    "user",
		Content: userMessage,
	})

	// 构建请求
	request := OpenAIRequest{
		Model:       s.config.Model,
		Messages:    messages,
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
		Stream:      false, // 默认非流式请求
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Error = fmt.Sprintf("序列化请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.config.BaseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Error = fmt.Sprintf("创建请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		log.Error = fmt.Sprintf("发送请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error = fmt.Sprintf("读取响应失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 记录响应信息
	log.Response = string(body)

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		log.Error = fmt.Sprintf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var openaiResp OpenAIResponse
	if err := json.Unmarshal(body, &openaiResp); err != nil {
		log.Error = fmt.Sprintf("解析响应失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 从多模态响应中提取文本
	if len(openaiResp.Choices) > 0 && len(openaiResp.Choices[0].Message.Content) > 0 {
		aiResponse := openaiResp.Choices[0].Message.Content

		// 记录成功状态
		log.Status = "success"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)

		return aiResponse, nil
	}

	log.Error = "响应中没有找到文本内容"
	log.Status = "error"
	log.Duration = time.Since(startTime).Milliseconds()
	s.writeAILog(log)
	return "", fmt.Errorf("响应中没有找到文本内容")
}

// GenerateStreamResponse 生成流式AI响应
func (s *AIService) GenerateStreamResponse(userMessage string, context []string, isFirstTimeUser bool, userProfile map[string]interface{}, responseChan chan<- string) error {
	startTime := time.Now()
	requestID := generateRequestID()

	// 创建日志记录
	log := &AICallLog{
		Timestamp:   startTime,
		RequestID:   requestID,
		ServiceType: "chat_stream",
		Status:      "processing",
	}

	// 记录请求信息
	log.Request = map[string]interface{}{
		"user_message":  userMessage,
		"context":       context,
		"is_first_time": isFirstTimeUser,
		"user_profile":  userProfile,
		"model":         s.config.Model,
		"max_tokens":    s.config.MaxTokens,
		"temperature":   s.config.Temperature,
	}

	// 构建系统提示词，根据用户状态调整
	var systemPrompt string
	promptTemplates := utils.NewPromptTemplates()

	if isFirstTimeUser {
		systemPrompt = promptTemplates.ChatFirstTimeUserPrompt()
	} else {
		// 老用户，构建个性化提示词
		userInfo := ""
		if userProfile != nil {
			if name, ok := userProfile["nickname"].(string); ok && name != "" {
				userInfo += fmt.Sprintf("用户昵称：%s\n", name)
			}
			if age, ok := userProfile["age"].(int); ok && age > 0 {
				userInfo += fmt.Sprintf("年龄：%d岁\n", age)
			}
			if gender, ok := userProfile["gender"].(string); ok && gender != "" {
				userInfo += fmt.Sprintf("性别：%s\n", gender)
			}
			if height, ok := userProfile["height"].(string); ok && height != "" {
				userInfo += fmt.Sprintf("身高：%s\n", height)
			}
			if weight, ok := userProfile["weight"].(string); ok && weight != "" {
				userInfo += fmt.Sprintf("体重：%s\n", weight)
			}
			if diet, ok := userProfile["dietPreference"].(string); ok && diet != "" {
				userInfo += fmt.Sprintf("饮食偏好：%s\n", diet)
			}
		}

		systemPrompt = promptTemplates.ChatReturningUserPrompt(userInfo)
	}

	// 构建消息列表
	var messages []OpenAIMessage

	// 添加系统消息
	messages = append(messages, OpenAIMessage{
		Role:    "system",
		Content: systemPrompt,
	})

	// 添加上下文消息
	for _, msg := range context {
		messages = append(messages, OpenAIMessage{
			Role:    "user",
			Content: msg,
		})
	}

	// 添加当前用户消息
	messages = append(messages, OpenAIMessage{
		Role:    "user",
		Content: userMessage,
	})

	// 构建流式请求
	request := OpenAIRequest{
		Model:       s.config.Model,
		Messages:    messages,
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
		Stream:      true,
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Error = fmt.Sprintf("序列化请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.config.BaseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Error = fmt.Sprintf("创建请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		log.Error = fmt.Sprintf("发送请求失败: %v", err)
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error = fmt.Sprintf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 读取流式响应
	reader := bufio.NewReader(resp.Body)
	var fullResponse strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Error = fmt.Sprintf("读取响应失败: %v", err)
			log.Status = "error"
			log.Duration = time.Since(startTime).Milliseconds()
			s.writeAILog(log)
			return fmt.Errorf("读取响应失败: %v", err)
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 检查是否是数据行
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")

			// 检查是否是结束标记
			if data == "[DONE]" {
				break
			}

			// 解析JSON数据
			var streamData struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}

			if err := json.Unmarshal([]byte(data), &streamData); err != nil {
				continue // 忽略解析错误的数据
			}

			// 提取内容并发送
			if len(streamData.Choices) > 0 && streamData.Choices[0].Delta.Content != "" {
				content := streamData.Choices[0].Delta.Content
				responseChan <- content
				fullResponse.WriteString(content)
			}
		}
	}

	// 记录成功状态
	log.Status = "success"
	log.Duration = time.Since(startTime).Milliseconds()
	log.Response = fullResponse.String()
	s.writeAILog(log)

	return nil
}

// writeAILog 异步写入AI调用日志
func (s *AIService) writeAILog(log *AICallLog) {
	// 异步写入日志，避免阻塞主流程
	go func() {
		// 添加panic恢复
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("writeAILog panic recovered: %v\n", r)
			}
		}()
		// 确保日志目录存在
		logDir := "logs"
		if err := os.MkdirAll(logDir, 0755); err != nil {
			fmt.Printf("创建日志目录失败: %v\n", err)
			return
		}

		// 生成日志文件名（按日期）
		logFile := fmt.Sprintf("%s/ai_calls_%s.log", logDir, time.Now().Format("2006-01-02"))

		// 创建简化的日志记录，不包含具体的请求和响应内容
		simpleLog := map[string]interface{}{
			"timestamp":    log.Timestamp.Format("2006-01-02 15:04:05"),
			"request_id":   log.RequestID,
			"user_id":      log.UserID,
			"service_type": log.ServiceType,
			"status":       log.Status,
			"duration_ms":  log.Duration,
			"error":        log.Error,
			"request_info": map[string]interface{}{
				"has_media":   log.Request["has_media"],
				"model":       log.Request["model"],
				"max_tokens":  log.Request["max_tokens"],
				"temperature": log.Request["temperature"],
				"context_len": func() int {
					if context, ok := log.Request["context"].([]string); ok {
						return len(context)
					}
					return 0
				}(),
			},
			"response_info": map[string]interface{}{
				"response_length": len(log.Response),
				"has_response":    log.Response != "",
			},
		}

		// 序列化简化日志
		logData, err := json.MarshalIndent(simpleLog, "", "  ")
		if err != nil {
			fmt.Printf("序列化日志失败: %v\n", err)
			return
		}

		// 写入文件
		file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Printf("打开日志文件失败: %v\n", err)
			return
		}
		defer file.Close()

		// 写入日志条目
		logEntry := fmt.Sprintf("=== AI调用日志 ===\n%s\n\n", string(logData))

		if _, err := file.WriteString(logEntry); err != nil {
			fmt.Printf("写入日志失败: %v\n", err)
		}
	}()

	// 在控制台只显示简要信息（同步，避免日志丢失）
	if log.Status == "success" {
		fmt.Printf("✅ AI调用成功 - 请求ID: %s, 服务类型: %s, 耗时: %dms\n",
			log.RequestID, log.ServiceType, log.Duration)
	} else {
		fmt.Printf("❌ AI调用失败 - 请求ID: %s, 服务类型: %s, 错误: %s\n",
			log.RequestID, log.ServiceType, log.Error)
	}
}

// WriteErrorLog 写入错误日志
func (s *AIService) WriteErrorLog(log *AICallLog) {
	s.writeAILog(log)
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	return fmt.Sprintf("req_%d_%d", time.Now().Unix(), time.Now().UnixNano()%1000000)
}

// validateImageData 验证图片数据
func (s *AIService) validateMediaData(mediaData string) error {
	// 检查媒体数据是否为空
	if len(mediaData) == 0 {
		return fmt.Errorf("媒体数据为空")
	}

	// 检查媒体数据长度（50MB限制，视频可能较大）
	if len(mediaData) > 50*1024*1024 {
		return fmt.Errorf("媒体数据过大，超过50MB限制")
	}

	// 判断是图片还是视频
	if strings.Contains(mediaData, "data:video/") || strings.Contains(mediaData, ".mp4") || strings.Contains(mediaData, ".mov") {
		// 视频数据验证
		return s.validateVideoData(mediaData)
	} else {
		// 图片数据验证
		return s.validateImageData(mediaData)
	}
}

func (s *AIService) validateImageData(imageData string) error {
	// 检查Base64编码是否有效
	if len(imageData) == 0 {
		return fmt.Errorf("图片数据为空")
	}

	// 检查Base64编码长度（10MB限制）
	if len(imageData) > 10*1024*1024 {
		return fmt.Errorf("图片数据过大，超过10MB限制")
	}

	// 移除可能的数据URL前缀
	cleanData := imageData
	if strings.HasPrefix(imageData, "data:image/") {
		parts := strings.Split(imageData, ",")
		if len(parts) == 2 {
			cleanData = parts[1]
		}
	}

	// 尝试解码Base64验证格式
	_, err := base64.StdEncoding.DecodeString(cleanData)
	if err != nil {
		return fmt.Errorf("Base64编码格式无效: %v", err)
	}

	return nil
}

// validateVideoData 验证视频数据
func (s *AIService) validateVideoData(videoData string) error {
	if videoData == "" {
		return fmt.Errorf("视频数据为空")
	}

	// 检查数据长度
	if len(videoData) < 100 {
		return fmt.Errorf("视频数据长度不足")
	}

	// 如果是data URL格式，提取Base64部分
	cleanData := videoData
	if strings.HasPrefix(videoData, "data:video/") {
		parts := strings.Split(videoData, ",")
		if len(parts) == 2 {
			cleanData = parts[1]
		} else {
			return fmt.Errorf("视频data URL格式不正确")
		}
	}

	// 检查是否是Base64编码
	if !s.isValidBase64(cleanData) {
		return fmt.Errorf("视频数据不是有效的Base64编码")
	}

	// 检查数据大小（限制在50MB以内）
	if len(cleanData) > 50*1024*1024 {
		return fmt.Errorf("视频数据过大，请上传小于50MB的视频")
	}

	return nil
}

// isValidBase64 检查字符串是否为有效的Base64编码
func (s *AIService) isValidBase64(str string) bool {
	// 检查Base64字符集
	base64Chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="
	for _, char := range str {
		if !strings.ContainsRune(base64Chars, char) {
			return false
		}
	}

	// 检查长度是否为4的倍数
	if len(str)%4 != 0 {
		return false
	}

	return true
}

// GetPoolStats 获取连接池统计信息
func (s *AIService) GetPoolStats() *PoolStats {
	if s.pool != nil {
		return s.pool.GetStats()
	}
	return &PoolStats{}
}

// GetTimeoutStats 获取超时统计信息
func (s *AIService) GetTimeoutStats() map[string]*TimeoutStats {
	if s.monitor != nil {
		return s.monitor.GetStats()
	}
	return make(map[string]*TimeoutStats)
}

// GetTimeoutHealth 获取超时健康状态
func (s *AIService) GetTimeoutHealth() map[string]string {
	if s.monitor != nil {
		return s.monitor.GetHealthStatus()
	}
	return make(map[string]string)
}

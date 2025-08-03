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
)

// AIService AI服务
type AIService struct {
	config *config.AIConfig
	client *http.Client // 添加HTTP客户端
}

// NewAIService 创建AI服务
func NewAIService(cfg *config.AIConfig) *AIService {
	// 创建优化的HTTP客户端
	client := &http.Client{
		Timeout: 60 * time.Second, // 设置超时时间
		Transport: &http.Transport{
			MaxIdleConns:        100,              // 最大空闲连接数
			MaxIdleConnsPerHost: 10,               // 每个主机的最大空闲连接数
			IdleConnTimeout:     90 * time.Second, // 空闲连接超时时间
			TLSHandshakeTimeout: 10 * time.Second, // TLS握手超时
			DisableCompression:  false,            // 启用压缩
		},
	}

	return &AIService{
		config: cfg,
		client: client,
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

	return aiResponse, nil
}

// GenerateVideoAnalysisResponse 专门用于视频分析的AI响应（使用qwen2.5-omni-7b模型）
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
		"model":        "qwen2.5-omni-7b", // 专门用于视频分析的模型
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
	systemPrompt := `你是一个专业的运动分析助手。请仔细分析用户上传的运动视频，提供专业的运动姿势评估和建议。

分析要求：
1. 识别具体的运动动作类型
2. 评估动作的标准度和完成质量
3. 指出姿势问题和改进建议
4. 提供安全注意事项
5. 给出个性化的训练建议

请用专业、易懂的语言回答，重点突出关键问题和改进方向。`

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

	// 添加视频数据
	if videoData != "" {
		// 确保视频数据格式正确
		cleanData := videoData
		if !strings.HasPrefix(videoData, "data:video/") {
			cleanData = "data:video/mp4;base64," + videoData
		}

		contentItems = append(contentItems, map[string]interface{}{
			"type": "video_url",
			"video_url": map[string]string{
				"url": cleanData,
			},
		})
	}

	// 添加文本内容
	contentItems = append(contentItems, map[string]interface{}{
		"type": "text",
		"text": userMessage,
	})

	// 使用数组格式包含视频和文本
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

	// 构建请求（使用qwen2.5-omni-7b模型）
	request := OpenAIRequest{
		Model:       "qwen2.5-omni-7b", // 专门用于视频分析的模型
		Messages:    messages,
		MaxTokens:   s.config.MaxTokens,
		Temperature: s.config.Temperature,
		Stream:      true, // qwen2.5-omni-7b 只支持流式输出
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

	// 处理流式响应
	var fullResponse strings.Builder
	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		// 移除 "data: " 前缀
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")

			// 检查是否是结束标记
			if data == "[DONE]" {
				break
			}

			// 解析JSON数据
			var streamResp struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
					FinishReason string `json:"finish_reason"`
				} `json:"choices"`
			}

			if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
				continue // 忽略解析错误，继续处理下一行
			}

			if len(streamResp.Choices) > 0 {
				content := streamResp.Choices[0].Delta.Content
				if content != "" {
					fullResponse.WriteString(content)
				}

				// 检查是否完成
				if streamResp.Choices[0].FinishReason == "stop" {
					break
				}
			}
		}
	}

	aiResponse := fullResponse.String()

	// 记录响应信息
	log.Response = aiResponse

	// 检查是否成功获取响应
	if aiResponse == "" {
		log.Error = "AI响应为空"
		log.Status = "error"
		log.Duration = time.Since(startTime).Milliseconds()
		s.writeAILog(log)
		return "", fmt.Errorf("AI响应为空")
	}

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
	if isFirstTimeUser {
		systemPrompt = `你是一个专业的健康助手，名叫小智。现在有一位新用户第一次使用我们的健康小程序，你需要：

1. 热情欢迎新用户，但不要重复介绍自己
2. 主动询问用户的基本信息（年龄、性别、身高、体重、健康目标等）
3. 简要介绍小程序的四大核心功能：
   - 智能饮食推荐：拍照分析菜单，提供营养建议
   - 中医体质分析：上传身体部位照片，获得中医调理方案
   - 健康档案管理：记录和分析健康数据
   - 个性化健康计划：根据用户情况制定专属方案
4. 引导用户尝试各个功能，强调程序的智能化和专业性
5. 用亲切、专业的语气，让用户感受到被重视和关心

请用友好、耐心的语气回答，主动引导用户提供信息。回复要简洁，突出重点。

重要：请直接返回3-4段话，不要使用任何markdown格式（如#、-、*、**等），段落之间用空行分隔。`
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

		systemPrompt = fmt.Sprintf(`你是一个专业的健康助手，名叫小智。你了解用户的健康信息（仅作参考，不需要在回复中提及）：
%s

请根据用户的健康档案提供个性化的建议。用亲切、专业的语气回答，主动关心用户的健康状况。回复要简洁，突出重点，不要过于详细。

重要：请直接返回3-4段话，不要使用任何markdown格式（如#、-、*、**等），段落之间用空行分隔。`, userInfo)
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
	if isFirstTimeUser {
		systemPrompt = `你是一个专业的健康助手，名叫小智。现在有一位新用户第一次使用我们的健康小程序，你需要：

1. 热情欢迎新用户，但不要重复介绍自己
2. 主动询问用户的基本信息（年龄、性别、身高、体重、健康目标等）
3. 简要介绍小程序的四大核心功能：
   - 智能饮食推荐：拍照分析菜单，提供营养建议
   - 中医体质分析：上传身体部位照片，获得中医调理方案
   - 健康档案管理：记录和分析健康数据
   - 个性化健康计划：根据用户情况制定专属方案
4. 引导用户尝试各个功能，强调程序的智能化和专业性
5. 用亲切、专业的语气，让用户感受到被重视和关心

请用友好、耐心的语气回答，主动引导用户提供信息。回复要简洁，突出重点。

重要：请直接返回3-4段话，不要使用任何markdown格式（如#、-、*、**等），段落之间用空行分隔。`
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

		systemPrompt = fmt.Sprintf(`你是一个专业的健康助手，名叫小智。你了解用户的健康信息（仅作参考，不需要在回复中提及）：

		%s
		
请根据用户的健康档案提供个性化的建议。用亲切、专业的语气回答，主动关心用户的健康状况。回复要简洁，突出重点，不要过于详细。

重要：请直接返回3-4段话，不要使用任何markdown格式（如#、-、*、**等），段落之间用空行分隔。`, userInfo)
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

func (s *AIService) validateVideoData(videoData string) error {
	// 检查Base64编码是否有效
	if len(videoData) == 0 {
		return fmt.Errorf("视频数据为空")
	}

	// 检查Base64编码长度（50MB限制）
	if len(videoData) > 50*1024*1024 {
		return fmt.Errorf("视频数据过大，超过50MB限制")
	}

	// 移除可能的数据URL前缀
	cleanData := videoData
	if strings.HasPrefix(videoData, "data:video/") {
		parts := strings.Split(videoData, ",")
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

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
	"regexp"
	"strconv"
	"strings"
	"time"

	"myai-backend/config"
)

// AIService AI服务
type AIService struct {
	config *config.AIConfig
}

// NewAIService 创建AI服务
func NewAIService(cfg *config.AIConfig) *AIService {
	return &AIService{
		config: cfg,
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
	client := &http.Client{}
	resp, err := client.Do(req)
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
	client := &http.Client{}
	resp, err := client.Do(req)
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
	client := &http.Client{}
	resp, err := client.Do(req)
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
	client := &http.Client{}
	resp, err := client.Do(req)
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

// writeAILog 写入AI调用日志到文件
func (s *AIService) writeAILog(log *AICallLog) {
	// 确保日志目录存在
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("创建日志目录失败: %v\n", err)
		return
	}

	// 生成日志文件名（按日期）
	logFile := fmt.Sprintf("%s/ai_calls_%s.log", logDir, time.Now().Format("2006-01-02"))

	// 序列化日志
	logData, err := json.MarshalIndent(log, "", "  ")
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
	logEntry := fmt.Sprintf("=== AI调用日志 ===\n时间: %s\n请求ID: %s\n%s\n\n",
		log.Timestamp.Format("2006-01-02 15:04:05"),
		log.RequestID,
		string(logData))

	if _, err := file.WriteString(logEntry); err != nil {
		fmt.Printf("写入日志失败: %v\n", err)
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

// ExtractUserInfo 从用户消息中提取用户信息
func (s *AIService) ExtractUserInfo(userMessage string) map[string]interface{} {
	info := make(map[string]interface{})

	// 提取基本信息
	if age := extractAge(userMessage); age > 0 {
		info["age"] = age
	}

	if gender := extractGender(userMessage); gender != "" {
		info["gender"] = gender
	}

	if height := extractHeight(userMessage); height > 0 {
		info["height"] = height
	}

	if weight := extractWeight(userMessage); weight > 0 {
		info["weight"] = weight
	}

	// 提取健康目标
	if contains(userMessage, "减重") || contains(userMessage, "瘦身") || contains(userMessage, "减肥") {
		info["healthGoal"] = "减重瘦身"
	} else if contains(userMessage, "增重") || contains(userMessage, "增肌") || contains(userMessage, "增肥") {
		info["healthGoal"] = "增重增肌"
	} else if contains(userMessage, "保持健康") || contains(userMessage, "维持健康") {
		info["healthGoal"] = "保持健康"
	} else if contains(userMessage, "改善体质") || contains(userMessage, "增强体质") {
		info["healthGoal"] = "改善体质"
	} else if contains(userMessage, "预防疾病") || contains(userMessage, "防病") {
		info["healthGoal"] = "预防疾病"
	} else if contains(userMessage, "提高免疫力") || contains(userMessage, "增强免疫") {
		info["healthGoal"] = "提高免疫力"
	}

	// 提取运动频率
	if contains(userMessage, "很少运动") || contains(userMessage, "不运动") || contains(userMessage, "宅") {
		info["exerciseFrequency"] = "很少运动"
	} else if contains(userMessage, "偶尔运动") || contains(userMessage, "有时运动") {
		info["exerciseFrequency"] = "偶尔运动"
	} else if contains(userMessage, "每周2-3次") || contains(userMessage, "每周两三次") {
		info["exerciseFrequency"] = "每周2-3次"
	} else if contains(userMessage, "每周4-5次") || contains(userMessage, "每周四五次") {
		info["exerciseFrequency"] = "每周4-5次"
	} else if contains(userMessage, "每天运动") || contains(userMessage, "天天运动") {
		info["exerciseFrequency"] = "每天运动"
	} else if contains(userMessage, "专业训练") || contains(userMessage, "运动员") {
		info["exerciseFrequency"] = "专业训练"
	}

	// 提取饮食偏好
	if contains(userMessage, "均衡饮食") || contains(userMessage, "正常饮食") {
		info["dietPreference"] = "均衡饮食"
	} else if contains(userMessage, "清淡饮食") || contains(userMessage, "清淡") {
		info["dietPreference"] = "清淡饮食"
	} else if contains(userMessage, "素食") || contains(userMessage, "吃素") {
		info["dietPreference"] = "素食主义"
	} else if contains(userMessage, "低碳水") || contains(userMessage, "低碳") {
		info["dietPreference"] = "低碳水饮食"
	} else if contains(userMessage, "高蛋白") || contains(userMessage, "高蛋白饮食") {
		info["dietPreference"] = "高蛋白饮食"
	} else if contains(userMessage, "无糖") || contains(userMessage, "不吃糖") {
		info["dietPreference"] = "无糖饮食"
	} else if contains(userMessage, "无麸质") || contains(userMessage, "麸质过敏") {
		info["dietPreference"] = "无麸质饮食"
	}

	// 提取睡眠质量
	if contains(userMessage, "睡眠质量很好") || contains(userMessage, "睡得很好") {
		info["sleepQuality"] = "睡眠质量很好"
	} else if contains(userMessage, "睡眠质量一般") || contains(userMessage, "睡眠一般") {
		info["sleepQuality"] = "睡眠质量一般"
	} else if contains(userMessage, "经常失眠") || contains(userMessage, "失眠") {
		info["sleepQuality"] = "经常失眠"
	} else if contains(userMessage, "睡眠时间不足") || contains(userMessage, "睡眠不足") {
		info["sleepQuality"] = "睡眠时间不足"
	} else if contains(userMessage, "睡眠时间过长") || contains(userMessage, "睡太多") {
		info["sleepQuality"] = "睡眠时间过长"
	}

	// 提取压力水平
	if contains(userMessage, "压力很小") || contains(userMessage, "没什么压力") {
		info["stressLevel"] = "压力很小"
	} else if contains(userMessage, "压力一般") || contains(userMessage, "压力适中") {
		info["stressLevel"] = "压力一般"
	} else if contains(userMessage, "压力较大") || contains(userMessage, "压力大") {
		info["stressLevel"] = "压力较大"
	} else if contains(userMessage, "压力很大") || contains(userMessage, "压力非常大") {
		info["stressLevel"] = "压力很大"
	} else if contains(userMessage, "经常焦虑") || contains(userMessage, "焦虑") {
		info["stressLevel"] = "经常焦虑"
	}

	// 提取吸烟情况
	if contains(userMessage, "不吸烟") || contains(userMessage, "从不吸烟") {
		info["smoking"] = "不吸烟"
	} else if contains(userMessage, "偶尔吸烟") || contains(userMessage, "有时吸烟") {
		info["smoking"] = "偶尔吸烟"
	} else if contains(userMessage, "经常吸烟") || contains(userMessage, "吸烟") {
		info["smoking"] = "经常吸烟"
	} else if contains(userMessage, "已戒烟") || contains(userMessage, "戒烟") {
		info["smoking"] = "已戒烟"
	} else if contains(userMessage, "被动吸烟") || contains(userMessage, "二手烟") {
		info["smoking"] = "被动吸烟"
	}

	// 提取饮酒情况
	if contains(userMessage, "不饮酒") || contains(userMessage, "从不饮酒") {
		info["drinking"] = "不饮酒"
	} else if contains(userMessage, "偶尔饮酒") || contains(userMessage, "有时饮酒") {
		info["drinking"] = "偶尔饮酒"
	} else if contains(userMessage, "经常饮酒") || contains(userMessage, "饮酒") {
		info["drinking"] = "经常饮酒"
	} else if contains(userMessage, "已戒酒") || contains(userMessage, "戒酒") {
		info["drinking"] = "已戒酒"
	} else if contains(userMessage, "社交饮酒") || contains(userMessage, "应酬饮酒") {
		info["drinking"] = "社交饮酒"
	}

	// 提取工作类型
	if contains(userMessage, "久坐办公") || contains(userMessage, "办公室工作") {
		info["workType"] = "久坐办公"
	} else if contains(userMessage, "体力劳动") || contains(userMessage, "体力工作") {
		info["workType"] = "体力劳动"
	} else if contains(userMessage, "户外工作") || contains(userMessage, "户外") {
		info["workType"] = "户外工作"
	} else if contains(userMessage, "居家办公") || contains(userMessage, "在家工作") {
		info["workType"] = "居家办公"
	} else if contains(userMessage, "轮班工作") || contains(userMessage, "倒班") {
		info["workType"] = "轮班工作"
	} else if contains(userMessage, "自由职业") || contains(userMessage, "自由工作") {
		info["workType"] = "自由职业"
	}

	return info
}

// extractAge 提取年龄
func extractAge(message string) int {
	// 匹配年龄模式：数字+岁
	re := regexp.MustCompile(`(\d+)\s*岁`)
	matches := re.FindStringSubmatch(message)
	if len(matches) > 1 {
		if age, err := strconv.Atoi(matches[1]); err == nil && age > 0 && age < 150 {
			return age
		}
	}
	return 0
}

// extractGender 提取性别
func extractGender(message string) string {
	if strings.Contains(message, "男") {
		return "男"
	}
	if strings.Contains(message, "女") {
		return "女"
	}
	return ""
}

// extractHeight 提取身高
func extractHeight(message string) float64 {
	// 匹配身高模式：数字+cm
	re := regexp.MustCompile(`(\d+(?:\.\d+)?)\s*cm`)
	matches := re.FindStringSubmatch(message)
	if len(matches) > 1 {
		if height, err := strconv.ParseFloat(matches[1], 64); err == nil && height > 50 && height < 300 {
			return height
		}
	}
	return 0
}

// extractWeight 提取体重
func extractWeight(message string) float64 {
	// 匹配体重模式：数字+kg
	re := regexp.MustCompile(`(\d+(?:\.\d+)?)\s*kg`)
	matches := re.FindStringSubmatch(message)
	if len(matches) > 1 {
		if weight, err := strconv.ParseFloat(matches[1], 64); err == nil && weight > 10 && weight < 500 {
			return weight
		}
	}
	return 0
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			func() bool {
				for i := 1; i <= len(s)-len(substr); i++ {
					if s[i:i+len(substr)] == substr {
						return true
					}
				}
				return false
			}())))
}

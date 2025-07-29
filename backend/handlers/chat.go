package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"myai-backend/models"
	"myai-backend/services"

	"github.com/gin-gonic/gin"
)

// ChatHandler 聊天处理器
type ChatHandler struct {
	aiService            *services.AIService
	chatService          *services.ChatService
	userService          *services.UserService
	healthProfileService *services.HealthProfileService
	infoExtractor        *services.InfoExtractor
}

// NewChatHandler 创建新的聊天处理器
func NewChatHandler(aiService *services.AIService, chatService *services.ChatService, userService *services.UserService, healthProfileService *services.HealthProfileService) *ChatHandler {
	return &ChatHandler{
		aiService:            aiService,
		chatService:          chatService,
		userService:          userService,
		healthProfileService: healthProfileService,
		infoExtractor:        services.NewInfoExtractor(aiService),
	}
}

// HealthCheck 健康检查
func (h *ChatHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"message":   "服务运行正常",
		"timestamp": time.Now().Unix(),
	})
}

// CreateSession 创建聊天会话
func (h *ChatHandler) CreateSession(c *gin.Context) {
	var req models.CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.CreateSessionResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 创建会话对象
	session := &models.ChatSession{
		UserID: req.UserID,
		Title:  req.Title,
	}

	// 保存到数据库
	if err := h.chatService.CreateSession(session); err != nil {
		c.JSON(http.StatusInternalServerError, models.CreateSessionResponse{
			Success: false,
			Message: "创建会话失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.CreateSessionResponse{
		Success: true,
		Message: "会话创建成功",
		Data:    session,
	})
}

// SendMessage 发送消息
func (h *ChatHandler) SendMessage(c *gin.Context) {
	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.SendMessageResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 保存用户消息到数据库
	userMessage := &models.ChatMessage{
		SessionID: req.SessionID,
		UserID:    req.UserID,
		Content:   req.Message,
		Sender:    "user",
		Type:      "text",
	}

	if err := h.chatService.CreateMessage(userMessage); err != nil {
		c.JSON(http.StatusInternalServerError, models.SendMessageResponse{
			Success: false,
			Message: "保存用户消息失败: " + err.Error(),
		})
		return
	}

	// 检测用户状态
	isFirstTimeUser, userProfile := h.detectUserStatus(req.UserID)

	// 使用信息提取器实时提取用户信息
	extractedInfo := h.infoExtractor.ExtractInfo(req.Message)

	// 添加详细的调试信息
	fmt.Printf("=== 信息提取开始 ===\n")
	fmt.Printf("用户消息: %s\n", req.Message)
	fmt.Printf("提取的信息: %+v\n", extractedInfo)

	// 详细输出每个字段的提取结果
	if extractedInfo.Height != "" {
		fmt.Printf("✓ 提取到身高: %s\n", extractedInfo.Height)
	}
	if extractedInfo.Weight != "" {
		fmt.Printf("✓ 提取到体重: %s\n", extractedInfo.Weight)
	}
	if extractedInfo.Age != "" {
		fmt.Printf("✓ 提取到年龄: %s\n", extractedInfo.Age)
	}
	if extractedInfo.Gender != "" {
		fmt.Printf("✓ 提取到性别: %s\n", extractedInfo.Gender)
	}
	if extractedInfo.ExerciseFrequency != "" {
		fmt.Printf("✓ 提取到运动频率: %s\n", extractedInfo.ExerciseFrequency)
	}
	if extractedInfo.DietPreference != "" {
		fmt.Printf("✓ 提取到饮食偏好: %s\n", extractedInfo.DietPreference)
	}
	if extractedInfo.SleepQuality != "" {
		fmt.Printf("✓ 提取到睡眠质量: %s\n", extractedInfo.SleepQuality)
	}
	if extractedInfo.StressLevel != "" {
		fmt.Printf("✓ 提取到压力水平: %s\n", extractedInfo.StressLevel)
	}
	if extractedInfo.Smoking != "" {
		fmt.Printf("✓ 提取到吸烟情况: %s\n", extractedInfo.Smoking)
	}
	if extractedInfo.Drinking != "" {
		fmt.Printf("✓ 提取到饮酒情况: %s\n", extractedInfo.Drinking)
	}
	if extractedInfo.WorkType != "" {
		fmt.Printf("✓ 提取到工作类型: %s\n", extractedInfo.WorkType)
	}
	if extractedInfo.HealthGoal != "" {
		fmt.Printf("✓ 提取到健康目标: %s\n", extractedInfo.HealthGoal)
	}
	fmt.Printf("=== 信息提取结束 ===\n")

	// 将提取的信息转换为map格式
	newUserInfo := h.convertExtractedInfoToMap(extractedInfo)

	// 记录是否有信息更新
	hasInfoUpdate := len(newUserInfo) > 0

	fmt.Printf("转换后的用户信息: %+v\n", newUserInfo)
	fmt.Printf("是否有信息更新: %v\n", hasInfoUpdate)

	// 如果提取到新信息，更新用户档案
	if hasInfoUpdate {
		h.updateUserProfile(req.UserID, newUserInfo)
		// 更新当前会话的用户档案信息
		userProfile = h.mergeUserProfile(userProfile, newUserInfo)
	}

	// 获取聊天历史作为上下文
	context := h.getChatContext(req.SessionID, req.UserID)

	// 调用AI服务生成响应（使用新的上下文感知方法）
	aiResponseText, err := h.aiService.GenerateResponseWithUserContext(req.Message, context, isFirstTimeUser, userProfile)
	if err != nil {
		// 记录AI调用失败日志
		h.logChatError(req.UserID, req.SessionID, req.Message, context, isFirstTimeUser, userProfile, err)

		// 如果AI服务失败，返回错误信息而不是默认回复
		c.JSON(http.StatusInternalServerError, models.SendMessageResponse{
			Success: false,
			Message: "AI服务调用失败: " + err.Error(),
		})
		return
	}

	// 保存AI响应到数据库
	aiMessage := &models.ChatMessage{
		SessionID: req.SessionID,
		UserID:    req.UserID,
		Content:   aiResponseText,
		Sender:    "ai",
		Type:      "text",
	}

	if err := h.chatService.CreateMessage(aiMessage); err != nil {
		c.JSON(http.StatusInternalServerError, models.SendMessageResponse{
			Success: false,
			Message: "保存AI响应失败: " + err.Error(),
		})
		return
	}

	aiResponse := &models.AIResponse{
		Content: aiResponseText,
		Type:    "text",
	}

	c.JSON(http.StatusOK, models.SendMessageResponse{
		Success:   true,
		Message:   "消息发送成功",
		Data:      &models.MessageData{AIResponse: aiResponse},
		SessionID: req.SessionID,
		// 添加信息更新状态
		InfoUpdated: hasInfoUpdate,
	})
}

// SendMessageStream 流式发送消息
func (h *ChatHandler) SendMessageStream(c *gin.Context) {
	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.SendMessageResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 设置响应头，支持微信小程序
	c.Header("Content-Type", "application/json")
	c.Header("Cache-Control", "no-cache")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Content-Type")

	// 保存用户消息到数据库
	userMessage := &models.ChatMessage{
		SessionID: req.SessionID,
		UserID:    req.UserID,
		Content:   req.Message,
		Sender:    "user",
		Type:      "text",
	}

	if err := h.chatService.CreateMessage(userMessage); err != nil {
		c.JSON(http.StatusInternalServerError, models.SendMessageResponse{
			Success: false,
			Message: "保存用户消息失败: " + err.Error(),
		})
		return
	}

	// 检测用户状态
	isFirstTimeUser, userProfile := h.detectUserStatus(req.UserID)

	// 使用信息提取器实时提取用户信息
	extractedInfo := h.infoExtractor.ExtractInfo(req.Message)

	// 将提取的信息转换为map格式
	newUserInfo := h.convertExtractedInfoToMap(extractedInfo)

	// 如果提取到新信息，更新用户档案
	if len(newUserInfo) > 0 {
		h.updateUserProfile(req.UserID, newUserInfo)
		userProfile = h.mergeUserProfile(userProfile, newUserInfo)
	}

	// 获取聊天历史作为上下文
	context := h.getChatContext(req.SessionID, req.UserID)

	// 创建AI响应消息记录
	aiMessage := &models.ChatMessage{
		SessionID: req.SessionID,
		UserID:    req.UserID,
		Content:   "", // 初始为空，后续更新
		Sender:    "ai",
		Type:      "text",
	}

	// 保存空的AI消息到数据库
	if err := h.chatService.CreateMessage(aiMessage); err != nil {
		c.JSON(http.StatusInternalServerError, models.SendMessageResponse{
			Success: false,
			Message: "创建AI消息记录失败: " + err.Error(),
		})
		return
	}

	// 调用AI服务生成流式响应
	responseChan := make(chan string)
	errorChan := make(chan error)
	doneChan := make(chan bool)

	// 在goroutine中调用AI服务
	go func() {
		defer close(responseChan)
		defer close(errorChan)
		defer close(doneChan)

		err := h.aiService.GenerateStreamResponse(
			req.Message,
			context,
			isFirstTimeUser,
			userProfile,
			responseChan,
		)

		if err != nil {
			errorChan <- err
		} else {
			doneChan <- true
		}
	}()

	// 收集完整的响应内容和流式数据
	var fullResponse strings.Builder
	var streamData []string

	// 监听流式响应
	for {
		select {
		case chunk := <-responseChan:
			// 收集数据块
			streamData = append(streamData, chunk)
			fullResponse.WriteString(chunk)

		case err := <-errorChan:
			// 删除空的AI消息记录
			h.chatService.DeleteMessage(aiMessage.ID)
			c.JSON(http.StatusInternalServerError, models.SendMessageResponse{
				Success: false,
				Message: "AI服务调用失败: " + err.Error(),
			})
			return

		case <-doneChan:
			// 更新AI消息的完整内容
			aiMessage.Content = fullResponse.String()
			if err := h.chatService.UpdateMessage(aiMessage); err != nil {
				fmt.Printf("更新AI消息失败: %v\n", err)
			}

			// 返回流式数据
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "回复生成完成",
				"data": gin.H{
					"stream_data":   streamData,
					"full_content":  fullResponse.String(),
					"session_id":    req.SessionID,
					"ai_message_id": aiMessage.ID,
				},
			})
			return

		case <-time.After(30 * time.Second):
			// 超时处理
			h.chatService.DeleteMessage(aiMessage.ID)
			c.JSON(http.StatusRequestTimeout, gin.H{
				"success": false,
				"message": "请求超时",
			})
			return
		}
	}
}

// logChatError 记录聊天错误日志
func (h *ChatHandler) logChatError(userID, sessionID, userMessage string, context []string, isFirstTimeUser bool, userProfile map[string]interface{}, err error) {
	// 创建错误日志记录
	log := &services.AICallLog{
		Timestamp:   time.Now(),
		RequestID:   fmt.Sprintf("chat_error_%d", time.Now().UnixNano()),
		UserID:      userID,
		ServiceType: "chat",
		Request: map[string]interface{}{
			"user_message":  userMessage,
			"session_id":    sessionID,
			"context":       context,
			"is_first_time": isFirstTimeUser,
			"user_profile":  userProfile,
		},
		Response: "",
		Error:    err.Error(),
		Status:   "error",
		Duration: 0,
	}

	// 写入错误日志
	h.aiService.WriteErrorLog(log)
}

// detectUserStatus 检测用户状态
func (h *ChatHandler) detectUserStatus(userID string) (bool, map[string]interface{}) {
	// 检查用户是否有历史聊天记录
	hasHistory, err := h.chatService.HasUserHistory(userID)
	if err != nil {
		// 如果查询失败，默认当作新用户
		return true, nil
	}

	// 如果没有历史记录，认为是新用户
	if !hasHistory {
		return true, nil
	}

	// 获取用户档案信息
	userProfile := h.getUserProfile(userID)
	return false, userProfile
}

// getUserProfile 获取用户档案信息
func (h *ChatHandler) getUserProfile(userID string) map[string]interface{} {
	profile := make(map[string]interface{})

	// 尝试从用户服务获取用户基本信息
	user, err := h.userService.GetUserByID(userID)
	if err == nil && user != nil {
		profile["nickname"] = user.Nickname
		profile["age"] = user.Age
		profile["gender"] = user.Gender
		profile["height"] = user.Height
		profile["weight"] = user.Weight
	}

	// 尝试从健康档案服务获取健康档案信息
	healthProfile, err := h.healthProfileService.GetHealthProfileByUserID(userID)
	if err == nil && healthProfile != nil {
		profile["healthGoal"] = healthProfile.HealthGoal
		profile["exerciseFrequency"] = healthProfile.ExerciseFrequency
		profile["dietPreference"] = healthProfile.DietPreference
		profile["sleepQuality"] = healthProfile.SleepQuality
		profile["stressLevel"] = healthProfile.StressLevel
		profile["smoking"] = healthProfile.Smoking
		profile["drinking"] = healthProfile.Drinking
		profile["workType"] = healthProfile.WorkType
	}

	return profile
}

// updateUserProfile 更新用户档案
func (h *ChatHandler) updateUserProfile(userID string, newInfo map[string]interface{}) {
	fmt.Printf("开始更新用户档案，用户ID: %s\n", userID)
	fmt.Printf("新信息: %+v\n", newInfo)

	// 分离基本信息和健康档案信息
	userUpdates := make(map[string]interface{})
	healthUpdates := make(map[string]interface{})

	// 基本信息字段
	if age, ok := newInfo["age"].(int); ok && age > 0 {
		userUpdates["age"] = age
		fmt.Printf("更新年龄: %d\n", age)
	}
	if gender, ok := newInfo["gender"].(string); ok && gender != "" {
		userUpdates["gender"] = gender
		fmt.Printf("更新性别: %s\n", gender)
	}
	if height, ok := newInfo["height"].(string); ok && height != "" {
		userUpdates["height"] = height
		fmt.Printf("更新身高: %s\n", height)
	}
	if weight, ok := newInfo["weight"].(string); ok && weight != "" {
		userUpdates["weight"] = weight
		fmt.Printf("更新体重: %s\n", weight)
	}

	// 健康档案字段
	if healthGoal, ok := newInfo["healthGoal"].(string); ok && healthGoal != "" {
		healthUpdates["health_goal"] = healthGoal
		fmt.Printf("更新健康目标: %s\n", healthGoal)
	}
	if exerciseFrequency, ok := newInfo["exerciseFrequency"].(string); ok && exerciseFrequency != "" {
		healthUpdates["exercise_frequency"] = exerciseFrequency
		fmt.Printf("更新运动频率: %s\n", exerciseFrequency)
	}
	if dietPreference, ok := newInfo["dietPreference"].(string); ok && dietPreference != "" {
		healthUpdates["diet_preference"] = dietPreference
		fmt.Printf("更新饮食偏好: %s\n", dietPreference)
	}
	if sleepQuality, ok := newInfo["sleepQuality"].(string); ok && sleepQuality != "" {
		healthUpdates["sleep_quality"] = sleepQuality
		fmt.Printf("更新睡眠质量: %s\n", sleepQuality)
	}
	if stressLevel, ok := newInfo["stressLevel"].(string); ok && stressLevel != "" {
		healthUpdates["stress_level"] = stressLevel
		fmt.Printf("更新压力水平: %s\n", stressLevel)
	}
	if smoking, ok := newInfo["smoking"].(string); ok && smoking != "" {
		healthUpdates["smoking"] = smoking
		fmt.Printf("更新吸烟情况: %s\n", smoking)
	}
	if drinking, ok := newInfo["drinking"].(string); ok && drinking != "" {
		healthUpdates["drinking"] = drinking
		fmt.Printf("更新饮酒情况: %s\n", drinking)
	}
	if workType, ok := newInfo["workType"].(string); ok && workType != "" {
		healthUpdates["work_type"] = workType
		fmt.Printf("更新工作类型: %s\n", workType)
	}

	// 更新用户基本信息

	// 更新用户基本信息
	if len(userUpdates) > 0 {
		user, err := h.userService.GetUserByID(userID)
		if err != nil {
			// 如果用户不存在，创建新用户
			user = &models.User{
				ID:     userID,
				OpenID: userID, // 使用userID作为默认的open_id
			}
		}

		// 更新用户字段
		if age, ok := userUpdates["age"].(int); ok {
			user.Age = age
		}
		if gender, ok := userUpdates["gender"].(string); ok {
			user.Gender = gender
		}
		if height, ok := userUpdates["height"].(string); ok {
			user.Height = height
		}
		if weight, ok := userUpdates["weight"].(string); ok {
			user.Weight = weight
		}

		if user.ID == "" {
			// 新用户，创建
			h.userService.CreateUser(user)
		} else {
			// 现有用户，更新
			h.userService.UpdateUser(user)
		}
	}

	// 更新健康档案
	if len(healthUpdates) > 0 {
		h.healthProfileService.CreateOrUpdateHealthProfile(userID, healthUpdates)
	}
}

// mergeUserProfile 合并用户档案信息
func (h *ChatHandler) mergeUserProfile(existing, new map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})

	// 复制现有信息
	for k, v := range existing {
		merged[k] = v
	}

	// 用新信息覆盖
	for k, v := range new {
		merged[k] = v
	}

	return merged
}

// getChatContext 获取聊天上下文
func (h *ChatHandler) getChatContext(sessionID, userID string) []string {
	// 获取最近的几条消息作为上下文
	messages, _, err := h.chatService.GetMessagesBySession(sessionID, userID, 5, 0)
	if err != nil {
		return []string{}
	}

	context := make([]string, 0, len(messages))
	for _, msg := range messages {
		context = append(context, msg.Content)
	}

	return context
}

// GetSessions 获取会话列表
func (h *ChatHandler) GetSessions(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, models.GetSessionsResponse{
			Success: false,
			Message: "用户ID不能为空",
		})
		return
	}

	// 从数据库查询会话列表
	limit := 20
	offset := 0
	sessions, total, err := h.chatService.GetSessionsByUser(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GetSessionsResponse{
			Success: false,
			Message: "获取会话列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.GetSessionsResponse{
		Success: true,
		Message: "获取会话列表成功",
		Data:    sessions,
		Total:   int(total),
	})
}

// GetActiveSession 获取活跃会话（1小时内有对话的会话）
func (h *ChatHandler) GetActiveSession(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	// 获取用户的活跃会话
	session, err := h.chatService.GetLatestActiveSession(userID)
	if err != nil {
		// 如果没有活跃会话，返回空数据
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "没有活跃会话",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取活跃会话成功",
		"data":    session,
	})
}

// GetMessages 获取消息列表
func (h *ChatHandler) GetMessages(c *gin.Context) {
	sessionID := c.Query("session_id")
	userID := c.Query("user_id")

	if sessionID == "" || userID == "" {
		c.JSON(http.StatusBadRequest, models.GetMessagesResponse{
			Success: false,
			Message: "会话ID和用户ID不能为空",
		})
		return
	}

	// 从数据库查询消息列表
	limit := 50
	offset := 0
	messages, total, err := h.chatService.GetMessagesBySession(sessionID, userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.GetMessagesResponse{
			Success: false,
			Message: "获取消息列表失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.GetMessagesResponse{
		Success: true,
		Message: "获取消息列表成功",
		Data:    messages,
		Total:   int(total),
	})
}

// DeleteSessionRequest 删除会话请求
type DeleteSessionRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
}

// DeleteSession 删除会话
func (h *ChatHandler) DeleteSession(c *gin.Context) {
	var req DeleteSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := h.chatService.DeleteSession(req.SessionID, req.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "删除会话失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "会话删除成功",
	})
}

// convertExtractedInfoToMap 将提取的信息转换为map格式
func (h *ChatHandler) convertExtractedInfoToMap(info *services.ExtractedInfo) map[string]interface{} {
	result := make(map[string]interface{})

	// 基本信息
	if info.Height != "" {
		result["height"] = info.Height
	}
	if info.Weight != "" {
		result["weight"] = info.Weight
	}
	if info.Age != "" {
		if age := atoi(info.Age); age > 0 {
			result["age"] = age
		}
	}
	if info.Gender != "" {
		result["gender"] = info.Gender
	}

	// 健康档案信息
	if info.HealthGoal != "" {
		result["healthGoal"] = info.HealthGoal
	}
	if info.ExerciseFrequency != "" {
		result["exerciseFrequency"] = info.ExerciseFrequency
	}
	if info.DietPreference != "" {
		result["dietPreference"] = info.DietPreference
	}
	if info.SleepQuality != "" {
		result["sleepQuality"] = info.SleepQuality
	}
	if info.StressLevel != "" {
		result["stressLevel"] = info.StressLevel
	}
	if info.Smoking != "" {
		result["smoking"] = info.Smoking
	}
	if info.Drinking != "" {
		result["drinking"] = info.Drinking
	}
	if info.WorkType != "" {
		result["workType"] = info.WorkType
	}

	return result
}

// atoi 字符串转整数
func atoi(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

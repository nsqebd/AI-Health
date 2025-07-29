package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode"
)

// InfoExtractor 信息提取器
type InfoExtractor struct {
	aiService *AIService
}

// NewInfoExtractor 创建新的信息提取器
func NewInfoExtractor(aiService *AIService) *InfoExtractor {
	return &InfoExtractor{
		aiService: aiService,
	}
}

// Close 关闭资源
func (ie *InfoExtractor) Close() {
	// 不需要关闭任何资源
}

// ExtractedInfo 提取的信息结构
type ExtractedInfo struct {
	// 基本信息
	Height string `json:"height"`
	Weight string `json:"weight"`
	Age    string `json:"age"`
	Gender string `json:"gender"`

	// 生活习惯
	ExerciseFrequency string `json:"exercise_frequency"`
	DietPreference    string `json:"diet_preference"`
	SleepQuality      string `json:"sleep_quality"`
	StressLevel       string `json:"stress_level"`
	Smoking           string `json:"smoking"`
	Drinking          string `json:"drinking"`
	WorkType          string `json:"work_type"`

	// 健康目标
	HealthGoal string `json:"health_goal"`
}

// ExtractInfo 从用户消息中提取信息（使用大模型）
func (ie *InfoExtractor) ExtractInfo(message string) *ExtractedInfo {
	// 如果消息太短，可能没有有用信息
	if len(strings.TrimSpace(message)) < 5 {
		return &ExtractedInfo{}
	}

	// 构建提取信息的提示词
	prompt := ie.buildExtractionPrompt(message)

	// 调用大模型提取信息
	response, err := ie.aiService.ExtractUserInfoWithAI(prompt)
	if err != nil {
		fmt.Printf("AI信息提取失败: %v，使用备用方法\n", err)
		return ie.extractInfoFallback(message)
	}

	// 解析AI返回的JSON
	info := ie.parseAIResponse(response)
	return info
}

// buildExtractionPrompt 构建信息提取的提示词
func (ie *InfoExtractor) buildExtractionPrompt(message string) string {
	return fmt.Sprintf(`请从以下用户消息中提取健康相关信息，并以JSON格式返回。如果某个信息不存在，请返回空字符串。

需要提取的信息字段：
- height: 身高（如：170cm）
- weight: 体重（如：65kg）
- age: 年龄（如：25）
- gender: 性别（男/女）
- exercise_frequency: 运动频率（很少运动/偶尔运动/每周2-3次/每周4-5次/每天运动/专业训练）
- diet_preference: 饮食偏好（均衡饮食/清淡饮食/素食主义/低碳水饮食/高蛋白饮食/无糖饮食/无麸质饮食）
- sleep_quality: 睡眠质量（睡眠质量很好/睡眠质量一般/经常失眠/睡眠时间不足/睡眠时间过长）
- stress_level: 压力水平（压力很小/压力一般/压力较大/压力很大/经常焦虑）
- smoking: 吸烟情况（不吸烟/偶尔吸烟/经常吸烟/已戒烟/被动吸烟）
- drinking: 饮酒情况（不饮酒/偶尔饮酒/经常饮酒/已戒酒/社交饮酒）
- work_type: 工作类型（久坐办公/体力劳动/户外工作/居家办公/轮班工作/自由职业）
- health_goal: 健康目标（保持健康/减重瘦身/增重增肌/改善体质/预防疾病/提高免疫力）

用户消息：%s

请只返回JSON格式的数据，不要包含任何其他文字。`, message)
}

// ExtractUserInfoWithAI 使用AI提取用户信息
func (s *AIService) ExtractUserInfoWithAI(prompt string) (string, error) {
	// 构建消息列表
	messages := []OpenAIMessage{
		{
			Role:    "system",
			Content: "你是一个专业的信息提取助手。请严格按照要求提取信息并以JSON格式返回。",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	// 构建请求
	request := OpenAIRequest{
		Model:       s.config.Model,
		Messages:    messages,
		MaxTokens:   500,
		Temperature: 0.1, // 使用较低的温度以获得更稳定的输出
	}

	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.config.BaseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var openaiResp OpenAIResponse
	if err := json.Unmarshal(body, &openaiResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 提取AI响应
	if len(openaiResp.Choices) == 0 {
		return "", fmt.Errorf("AI响应为空")
	}

	return openaiResp.Choices[0].Message.Content, nil
}

// parseAIResponse 解析AI返回的JSON响应
func (ie *InfoExtractor) parseAIResponse(response string) *ExtractedInfo {
	info := &ExtractedInfo{}

	// 清理响应文本，提取JSON部分
	jsonStr := ie.extractJSONFromResponse(response)

	// 解析JSON
	if err := json.Unmarshal([]byte(jsonStr), info); err != nil {
		fmt.Printf("解析AI响应JSON失败: %v，响应内容: %s\n", err, response)
		return &ExtractedInfo{}
	}

	return info
}

// extractJSONFromResponse 从AI响应中提取JSON部分
func (ie *InfoExtractor) extractJSONFromResponse(response string) string {
	// 尝试找到JSON开始和结束的位置
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")

	if start != -1 && end != -1 && end > start {
		return response[start : end+1]
	}

	// 如果没有找到完整的JSON，返回原始响应
	return response
}

// extractInfoFallback 备用信息提取方法（当AI提取失败时使用）
func (ie *InfoExtractor) extractInfoFallback(message string) *ExtractedInfo {
	info := &ExtractedInfo{}

	// 转换为小写并去除标点符号
	cleanMessage := ie.cleanText(message)

	// 使用简单的正则表达式提取基本信息
	info.Height = ie.extractHeight(cleanMessage)
	info.Weight = ie.extractWeight(cleanMessage)
	info.Age = ie.extractAge(cleanMessage)
	info.Gender = ie.extractGender(cleanMessage)

	return info
}

// cleanText 清理文本
func (ie *InfoExtractor) cleanText(text string) string {
	// 转换为小写
	text = strings.ToLower(text)

	// 去除标点符号，保留数字和中文
	var result strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Han, r) {
			result.WriteRune(r)
		} else {
			result.WriteRune(' ')
		}
	}

	return result.String()
}

// extractHeight 提取身高
func (ie *InfoExtractor) extractHeight(text string) string {
	patterns := []string{
		`身高(\d{2,3})cm`,
		`(\d{2,3})cm高`,
		`(\d{2,3})厘米`,
		`身高(\d{2,3})`,
		`(\d{2,3})公分`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(text)
		if len(matches) > 1 {
			return matches[1] + "cm"
		}
	}

	return ""
}

// extractWeight 提取体重
func (ie *InfoExtractor) extractWeight(text string) string {
	patterns := []string{
		`体重(\d{2,3})kg`,
		`(\d{2,3})kg重`,
		`(\d{2,3})公斤`,
		`体重(\d{2,3})`,
		`(\d{2,3})斤`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(text)
		if len(matches) > 1 {
			weight := matches[1]
			if strings.Contains(pattern, "斤") {
				return weight + "斤"
			}
			return weight + "kg"
		}
	}

	return ""
}

// extractAge 提取年龄
func (ie *InfoExtractor) extractAge(text string) string {
	patterns := []string{
		`(\d{1,2})岁`,
		`年龄(\d{1,2})`,
		`(\d{1,2})岁`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(text)
		if len(matches) > 1 {
			age := matches[1]
			if ageNum := atoi(age); ageNum >= 1 && ageNum <= 120 {
				return age
			}
		}
	}

	return ""
}

// extractGender 提取性别
func (ie *InfoExtractor) extractGender(text string) string {
	if strings.Contains(text, "男") || strings.Contains(text, "男性") {
		return "男"
	}
	if strings.Contains(text, "女") || strings.Contains(text, "女性") {
		return "女"
	}
	return ""
}

// atoi 字符串转整数
func atoi(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

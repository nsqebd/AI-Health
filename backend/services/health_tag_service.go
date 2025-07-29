package services

import (
	"encoding/json"
	"myai-backend/models"
	"strconv"
	"strings"
)

// HealthTagService 健康标签服务
type HealthTagService struct {
	aiService *AIService
}

// NewHealthTagService 创建健康标签服务
func NewHealthTagService(aiService *AIService) *HealthTagService {
	return &HealthTagService{
		aiService: aiService,
	}
}

// GenerateHealthTags 生成健康标签
func (s *HealthTagService) GenerateHealthTags(healthProfile *models.HealthProfile, userInfo *models.User) ([]models.HealthTag, error) {
	// 构建AI提示词
	prompt := s.buildHealthTagPrompt(healthProfile, userInfo)

	// 调用AI服务生成标签
	aiResponse, err := s.aiService.GenerateResponse(prompt, []string{}, "")
	if err != nil {
		// AI调用失败，使用规则-based生成
		return s.generateRuleBasedTags(healthProfile, userInfo), nil
	}

	// 解析AI响应
	tags := s.parseHealthTagsResponse(aiResponse)
	if len(tags) > 0 {
		return tags, nil
	}

	// 如果AI解析失败，使用规则-based生成
	return s.generateRuleBasedTags(healthProfile, userInfo), nil
}

// buildHealthTagPrompt 构建健康标签生成提示词
func (s *HealthTagService) buildHealthTagPrompt(healthProfile *models.HealthProfile, userInfo *models.User) string {
	prompt := "你是一个专业的健康管理师。请根据用户的健康档案信息，生成个性化的健康标签。\n\n"

	// 添加用户基础信息
	if userInfo != nil {
		if userInfo.Age > 0 {
			prompt += "年龄：" + strconv.Itoa(userInfo.Age) + "岁\n"
		}
		if userInfo.Gender != "" {
			prompt += "性别：" + userInfo.Gender + "\n"
		}
		if userInfo.Height != "" {
			prompt += "身高：" + userInfo.Height + "cm\n"
		}
		if userInfo.Weight != "" {
			prompt += "体重：" + userInfo.Weight + "kg\n"
		}
	}

	// 添加健康档案信息
	if healthProfile != nil {
		if healthProfile.HealthGoal != "" {
			prompt += "健康目标：" + healthProfile.HealthGoal + "\n"
		}
		if healthProfile.ExerciseFrequency != "" {
			prompt += "运动频率：" + healthProfile.ExerciseFrequency + "\n"
		}
		if healthProfile.DietPreference != "" {
			prompt += "饮食偏好：" + healthProfile.DietPreference + "\n"
		}
		if healthProfile.SleepQuality != "" {
			prompt += "睡眠质量：" + healthProfile.SleepQuality + "\n"
		}
		if healthProfile.StressLevel != "" {
			prompt += "压力水平：" + healthProfile.StressLevel + "\n"
		}
		if healthProfile.Smoking != "" {
			prompt += "吸烟情况：" + healthProfile.Smoking + "\n"
		}
		if healthProfile.Drinking != "" {
			prompt += "饮酒情况：" + healthProfile.Drinking + "\n"
		}
		if healthProfile.WorkType != "" {
			prompt += "工作类型：" + healthProfile.WorkType + "\n"
		}
	}

	prompt += `请生成8-12个个性化的健康标签，每个标签包含：
1. id: 唯一标识符（数字）
2. icon: 表情符号图标
3. text: 标签文本（2-4个字，最多6个字）
4. type: 标签类型（success-成功/正常, warning-警告, danger-危险, info-信息, suggestion-建议）

请用JSON格式返回，格式如下：
[
  {
    "id": 1,
    "icon": "✅",
    "text": "BMI正常",
    "type": "success"
  },
  {
    "id": 2,
    "icon": "💪",
    "text": "运动达人",
    "type": "success"
  }
]

标签要求：
- 标签文本必须简短，2-4个字最佳，最多不超过6个字
- 基于用户的具体情况生成
- 包含健康状态评估
- 提供个性化建议
- 涵盖饮食、运动、生活习惯等方面
- 使用积极正面的语言
- 避免冗长描述，保持简洁明了`

	return prompt
}

// parseHealthTagsResponse 解析AI响应的健康标签
func (s *HealthTagService) parseHealthTagsResponse(aiResponse string) []models.HealthTag {
	// 提取JSON部分
	jsonStr := s.extractJSONFromResponse(aiResponse)
	if jsonStr == "" {
		return []models.HealthTag{}
	}

	// 解析JSON
	var tags []models.HealthTag
	if err := json.Unmarshal([]byte(jsonStr), &tags); err != nil {
		return []models.HealthTag{}
	}

	// 验证标签格式
	validTags := []models.HealthTag{}
	for _, tag := range tags {
		if tag.Text != "" && tag.Type != "" {
			validTags = append(validTags, tag)
		}
	}

	return validTags
}

// extractJSONFromResponse 从AI响应中提取JSON部分
func (s *HealthTagService) extractJSONFromResponse(response string) string {
	// 查找JSON开始和结束的位置
	start := strings.Index(response, "[")
	if start == -1 {
		return ""
	}

	// 从开始位置找到匹配的结束括号
	braceCount := 0
	end := start
	for i := start; i < len(response); i++ {
		if response[i] == '[' {
			braceCount++
		} else if response[i] == ']' {
			braceCount--
			if braceCount == 0 {
				end = i + 1
				break
			}
		}
	}

	if end > start {
		return response[start:end]
	}

	return ""
}

// generateRuleBasedTags 规则-based生成健康标签
func (s *HealthTagService) generateRuleBasedTags(healthProfile *models.HealthProfile, userInfo *models.User) []models.HealthTag {
	tags := []models.HealthTag{}
	tagID := 1

	// BMI相关标签
	if userInfo != nil && userInfo.Height != "" && userInfo.Weight != "" {
		height, _ := strconv.ParseFloat(userInfo.Height, 64)
		weight, _ := strconv.ParseFloat(userInfo.Weight, 64)
		if height > 0 && weight > 0 {
			heightInMeters := height / 100.0
			bmi := weight / (heightInMeters * heightInMeters)

			if bmi < 18.5 {
				tags = append(tags, models.HealthTag{ID: tagID, Icon: "⚠️", Text: "体重偏轻", Type: "warning"})
				tagID++

				tags = append(tags, models.HealthTag{ID: tagID, Icon: "🍖", Text: "建议增重", Type: "suggestion"})
				tagID++
			} else if bmi >= 28 {
				tags = append(tags, models.HealthTag{ID: tagID, Icon: "🚨", Text: "肥胖风险", Type: "danger"})
				tagID++
				tags = append(tags, models.HealthTag{ID: tagID, Icon: "🏃‍♂️", Text: "需要减重", Type: "suggestion"})
				tagID++
			} else if bmi >= 24 {
				tags = append(tags, models.HealthTag{ID: tagID, Icon: "⚡", Text: "体重超标", Type: "warning"})
				tagID++
				tags = append(tags, models.HealthTag{ID: tagID, Icon: "🥗", Text: "控制饮食", Type: "suggestion"})
				tagID++
			} else {
				tags = append(tags, models.HealthTag{ID: tagID, Icon: "✅", Text: "BMI正常", Type: "success"})
				tagID++
			}
		}
	}

	// 年龄相关标签
	if userInfo != nil && userInfo.Age > 0 {
		if userInfo.Age < 18 {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🌱", Text: "青少年", Type: "info"})
			tagID++
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "📚", Text: "成长发育期", Type: "info"})
			tagID++
		} else if userInfo.Age >= 60 {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "👴", Text: "老年群体", Type: "info"})
			tagID++
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "💪", Text: "注意骨质", Type: "suggestion"})
			tagID++
		} else if userInfo.Age >= 40 {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🎯", Text: "中年养护", Type: "info"})
			tagID++
		} else {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🔥", Text: "青年活力", Type: "success"})
			tagID++
		}
	}

	// 运动相关标签
	if healthProfile != nil && healthProfile.ExerciseFrequency != "" {
		if strings.Contains(healthProfile.ExerciseFrequency, "每天") || strings.Contains(healthProfile.ExerciseFrequency, "频繁") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🏆", Text: "运动达人", Type: "success"})
			tagID++
		} else if strings.Contains(healthProfile.ExerciseFrequency, "偶尔") || strings.Contains(healthProfile.ExerciseFrequency, "很少") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "😴", Text: "运动不足", Type: "warning"})
			tagID++
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "⏰", Text: "增加运动", Type: "suggestion"})
			tagID++
		}
	}

	// 饮食相关标签
	if healthProfile != nil && healthProfile.DietPreference != "" {
		if strings.Contains(healthProfile.DietPreference, "素食") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🥬", Text: "素食主义", Type: "info"})
			tagID++
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🥩", Text: "注意蛋白质", Type: "suggestion"})
			tagID++
		} else if strings.Contains(healthProfile.DietPreference, "清淡") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🌿", Text: "清淡饮食", Type: "success"})
			tagID++
		} else if strings.Contains(healthProfile.DietPreference, "重口味") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🌶️", Text: "口味偏重", Type: "warning"})
			tagID++
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "🧂", Text: "减少盐分", Type: "suggestion"})
			tagID++
		}
	}

	// 健康目标相关标签
	if healthProfile != nil && healthProfile.HealthGoal != "" {
		if strings.Contains(healthProfile.HealthGoal, "减肥") || strings.Contains(healthProfile.HealthGoal, "减重") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "📉", Text: "减重", Type: "info"})
			tagID++
		} else if strings.Contains(healthProfile.HealthGoal, "增肌") || strings.Contains(healthProfile.HealthGoal, "健身") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "💪", Text: "增肌", Type: "info"})
			tagID++
		} else if strings.Contains(healthProfile.HealthGoal, "保持") {
			tags = append(tags, models.HealthTag{ID: tagID, Icon: "⚖️", Text: "维持现状", Type: "success"})
			tagID++
		}
	}

	// 添加通用健康标签
	generalTags := []models.HealthTag{
		{ID: tagID, Icon: "💧", Text: "多喝水", Type: "suggestion"},
		{ID: tagID + 1, Icon: "😴", Text: "保证睡眠", Type: "suggestion"},
		{ID: tagID + 2, Icon: "🧘‍♀️", Text: "心理健康", Type: "info"},
		{ID: tagID + 3, Icon: "🍎", Text: "均衡营养", Type: "suggestion"},
	}

	tags = append(tags, generalTags...)

	// 限制标签数量，最多返回12个
	if len(tags) > 12 {
		tags = tags[:12]
	}

	return tags
}

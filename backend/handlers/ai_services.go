package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"myai-backend/models"
	"myai-backend/services"
	"myai-backend/utils"

	"github.com/gin-gonic/gin"
)

// AIServicesHandler AI服务处理器
type AIServicesHandler struct {
	aiService         *services.AIService
	analysisService   *services.AnalysisService
	userService       *services.UserService
	dietRecordService *services.UserDietRecordService
	jsonParser        *utils.JSONParser
}

// NewAIServicesHandler 创建新的AI服务处理器
func NewAIServicesHandler(aiService *services.AIService, analysisService *services.AnalysisService, userService *services.UserService, dietRecordService *services.UserDietRecordService) *AIServicesHandler {
	return &AIServicesHandler{
		aiService:         aiService,
		analysisService:   analysisService,
		userService:       userService,
		dietRecordService: dietRecordService,
		jsonParser:        utils.NewJSONParser(),
	}
}

// logAIError 记录AI调用错误日志
func (h *AIServicesHandler) logAIError(serviceType, userID, prompt, aiResponse string, err error) {
	// 创建错误日志记录
	log := &services.AICallLog{
		Timestamp:   time.Now(),
		RequestID:   fmt.Sprintf("error_%d", time.Now().UnixNano()),
		UserID:      userID,
		ServiceType: serviceType,
		Request: map[string]interface{}{
			"prompt": prompt,
		},
		Response: aiResponse,
		Error:    err.Error(),
		Status:   "error",
		Duration: 0,
	}

	// 写入错误日志
	h.aiService.WriteErrorLog(log)
}

// AnalyzeDiet 饮食分析
func (h *AIServicesHandler) AnalyzeDiet(c *gin.Context) {
	var req models.DietAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.DietAnalysisResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建AI提示词
	prompt := h.buildDietAnalysisPrompt(req)

	// 获取图片数据
	imageData := ""
	if req.ImageData != "" {
		imageData = req.ImageData
	} else if req.ImageURL != "" {
		// 如果有图片URL，可以在这里下载并转换为base64
		// 暂时使用URL作为图片数据
		imageData = req.ImageURL
	}

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, imageData)
	if err != nil {
		// 记录AI调用失败日志
		h.logAIError("diet_analysis", req.UserID, prompt, "", err)
		c.JSON(http.StatusInternalServerError, models.DietAnalysisResponse{
			Success: false,
			Message: "AI分析失败: " + err.Error(),
		})
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseDietAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 记录AI解析失败日志
		h.logAIError("diet_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		c.JSON(http.StatusInternalServerError, models.DietAnalysisResponse{
			Success: false,
			Message: "AI分析结果解析失败，请重试",
		})
		return
	}

	// 保存分析记录到数据库
	response := models.DietAnalysisResponse{
		Success: true,
		Message: "饮食分析完成",
		Data:    analysisData,
	}

	// 异步保存分析记录
	go func() {
		h.analysisService.SaveAnalysisRecord(req.UserID, "diet", req, response)

		// 如果是菜品分析模式，记录饮食记录
		if req.AnalysisMode == "dishes" && analysisData != nil && len(analysisData.Recommendations) > 0 {
			// 提取菜品名称
			var dishes []string
			for _, rec := range analysisData.Recommendations {
				if rec.Name != "" {
					dishes = append(dishes, rec.Name)
				}
			}

			// 记录饮食记录
			if len(dishes) > 0 {
				h.dietRecordService.CreateDietRecord(req.UserID, req.MealType, dishes)
			}
		}
	}()

	c.JSON(http.StatusOK, response)
}

// AnalyzeTCM 中医分析
func (h *AIServicesHandler) AnalyzeTCM(c *gin.Context) {
	var req models.TCMAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.TCMAnalysisResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建AI提示词
	prompt := h.buildTCMAnalysisPrompt(req)

	// 获取图片数据
	imageData := ""
	if req.ImageData != "" {
		imageData = req.ImageData
	} else if req.ImageURL != "" {
		// 如果有图片URL，可以在这里下载并转换为base64
		// 暂时使用URL作为图片数据
		imageData = req.ImageURL
	}

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, imageData)
	if err != nil {
		// 记录AI调用失败日志
		h.logAIError("tcm_analysis", req.UserID, prompt, "", err)
		c.JSON(http.StatusInternalServerError, models.TCMAnalysisResponse{
			Success: false,
			Message: "AI分析失败: " + err.Error(),
		})
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseTCMAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 记录AI解析失败日志
		h.logAIError("tcm_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		c.JSON(http.StatusInternalServerError, models.TCMAnalysisResponse{
			Success: false,
			Message: "AI分析结果解析失败，请重试",
		})
		return
	}

	// 保存分析记录到数据库
	response := models.TCMAnalysisResponse{
		Success: true,
		Message: "中医分析完成",
		Data:    analysisData,
	}

	// 异步保存分析记录
	go func() {
		h.analysisService.SaveAnalysisRecord(req.UserID, "tcm", req, response)
	}()

	c.JSON(http.StatusOK, response)
}

// AnalyzeHealthProfile 健康档案分析
func (h *AIServicesHandler) AnalyzeHealthProfile(c *gin.Context) {
	var req models.HealthProfileAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.HealthProfileAnalysisResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建AI提示词
	prompt := h.buildHealthProfileAnalysisPrompt(req)

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, "")
	if err != nil {
		// 记录AI调用失败日志
		h.logAIError("health_profile_analysis", req.UserID, prompt, "", err)
		c.JSON(http.StatusInternalServerError, models.HealthProfileAnalysisResponse{
			Success: false,
			Message: "AI分析失败: " + err.Error(),
		})
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseHealthProfileAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 记录AI解析失败日志
		h.logAIError("health_profile_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		c.JSON(http.StatusInternalServerError, models.HealthProfileAnalysisResponse{
			Success: false,
			Message: "AI分析结果解析失败，请重试",
		})
		return
	}

	// 保存分析记录到数据库
	response := models.HealthProfileAnalysisResponse{
		Success: true,
		Message: "健康档案分析完成",
		Data:    analysisData,
	}

	// 异步保存分析记录
	go func() {
		h.analysisService.SaveAnalysisRecord(req.UserID, "health_profile", req, response)
	}()

	c.JSON(http.StatusOK, response)
}

// buildDietAnalysisPrompt 构建饮食分析提示词（改进版）
func (h *AIServicesHandler) buildDietAnalysisPrompt(req models.DietAnalysisRequest) string {
	prompt := "你是一个专业的营养师和健康饮食专家。请根据以下信息提供饮食分析和建议：\n\n"

	// 添加用餐类型信息
	mealTypeMap := map[string]string{
		"breakfast": "早餐",
		"lunch":     "午餐",
		"dinner":    "晚餐",
	}
	mealType := mealTypeMap[req.MealType]
	prompt += "用餐类型：" + mealType + "\n"

	// 添加分析模式信息
	switch req.AnalysisMode {
	case "menu":
		prompt += "分析模式：菜单分析（用户拍摄菜单，需要推荐健康搭配）\n"
	case "dishes":
		prompt += "分析模式：菜品分析（用户拍摄已点菜品，需要分析营养信息和推荐指数）\n"
	}

	if req.ImageData != "" || req.ImageURL != "" {
		switch req.AnalysisMode {
		case "menu":
			prompt += "用户上传了菜单图片，请分析菜单中的菜品并推荐健康搭配。\n"
		case "dishes":
			prompt += "用户上传了已点菜品图片，请分析每道菜的营养信息和推荐指数。\n"
		}
	}

	// 获取用户健康信息
	userInfo, _ := h.userService.GetUserByID(req.UserID)
	if userInfo != nil {
		prompt += "用户健康信息：\n"
		if userInfo.Height != "" {
			prompt += "- 身高：" + userInfo.Height + "\n"
		}
		if userInfo.Weight != "" {
			prompt += "- 体重：" + userInfo.Weight + "\n"
		}
		if userInfo.Age > 0 {
			prompt += "- 年龄：" + strconv.Itoa(userInfo.Age) + "岁\n"
		}
		if userInfo.Gender != "" {
			prompt += "- 性别：" + userInfo.Gender + "\n"
		}
	}

	if req.DietGoal != "" {
		prompt += "饮食目标：" + req.DietGoal + "\n"
	}

	if req.Allergies != "" {
		prompt += "过敏信息：" + req.Allergies + "\n"
	}

	switch req.AnalysisMode {
	case "menu":
		prompt += `请提供以下分析（菜单分析模式）：
1. 推荐3道健康菜品，包含菜品名称、类型、推荐理由、卡路里、健康评分
2. 营养分析：总卡路里、蛋白质、碳水化合物、脂肪、膳食纤维
3. 健康评分（0-100分）
4. 3条健康饮食建议

	**严格要求：你必须只返回纯JSON数据，不能有任何偏差！具体要求：
	1. 只返回JSON，不能有任何解释文字
	2. 不能使用markdown代码块
	3. 不能使用中文标点符号（，：""等）
	4. 数字后不能有单位（如45g改为45）
	5. nutrition字段必须包含fiber字段，不能遗漏
	6. fiber字段表示膳食纤维，单位为克，不能省略
	7. 字符串值不能是嵌套JSON格式
	8. 必须使用英文双引号和逗号
	9. 不能有任何注释或说明
	10. tips数组每个元素不超过20个字
	11. 绝对禁止重复文本和冗长描述
	12. 严格按照以下格式：

	**警告：如果返回markdown代码块将被直接拒绝！**
	
	正确格式：**

	{
  "recommendations": [
    {
      "id": 1,
      "name": "菜品名称",
      "type": "荤菜/素菜/汤类/主食",
      "reason": "推荐理由",
      "calories": 200,
      "health_score": 85,
      "ingredients": ["食材1", "食材2"]
    }
  ],
  "nutrition": {
    "total_calories": 800,
    "protein": 45,
    "carbs": 60,
    "fat": 25,
    "fiber": 12
  },
  "health_score": 85,
  "tips": ["建议1", "建议2", "建议3"]
}`
	case "dishes":
		prompt += `请提供以下分析（菜品分析模式）：
1. 分析每道菜的营养信息：热量、蛋白质、碳水化合物、脂肪
2. 为每道菜计算推荐指数（0-100分），考虑用户健康情况和用餐类型
3. 提供每道菜的推荐理由
4. 基于当前用餐情况，推荐下一餐的菜系搭配
5. 3条健康饮食建议

	**严格要求：你必须只返回纯JSON数据，不能有任何偏差！具体要求：
	1. 只返回JSON，不能有任何解释文字
	2. 不能使用markdown代码块
	3. 不能使用中文标点符号（，：""等）
	4. 数字后不能有单位（如45g改为45）
	5. nutrition字段必须包含fiber字段，不能遗漏
	6. fiber字段表示膳食纤维，单位为克，不能省略
	7. 字符串值不能是嵌套JSON格式
	8. 必须使用英文双引号和逗号
	9. 不能有任何注释或说明
	10. tips数组每个元素不超过20个字
	11. 绝对禁止重复文本和冗长描述
	12. 严格按照以下格式：

	**警告：如果返回markdown代码块将被直接拒绝！**
	
	正确格式：**

	{
  "dish_analysis": [
    {
      "id": 1,
      "name": "菜品名称",
      "calories": 200,
      "protein": 15,
      "carbs": 20,
      "fat": 8,
      "recommendation_score": 85,
      "recommendation_level": "excellent",
      "recommendation_reason": "富含蛋白质 适合增肌"
    }
  ],
  "next_meal_recommendation": "下一餐推荐：建议选择清淡的蔬菜类菜品，补充膳食纤维",
  "nutrition": {
    "total_calories": 800,
    "protein": 45,
    "carbs": 60,
    "fat": 25,
    "fiber": 12
  },
  "health_score": 85,
  "tips": ["建议1", "建议2", "建议3"]
}`
	}

	return prompt
}

// buildTCMAnalysisPrompt 构建中医分析提示词（改进版）
func (h *AIServicesHandler) buildTCMAnalysisPrompt(req models.TCMAnalysisRequest) string {
	prompt := "你是一个经验丰富的中医师，精通中医理论和体质辨识。请根据以下信息进行中医分析：\n\n"

	if req.BodyPart != "" {
		prompt += "身体部位：" + req.BodyPart + "\n"
	}

	if req.ImageData != "" || req.ImageURL != "" {
		prompt += "用户上传了身体部位图片，请分析图片特征。\n"
	}

	if req.Symptoms != "" {
		prompt += "症状描述：" + req.Symptoms + "\n"
	}

	if req.Age > 0 {
		prompt += "年龄：" + strconv.Itoa(req.Age) + "岁\n"
	}

	if req.Gender != "" {
		prompt += "性别：" + req.Gender + "\n"
	}

	prompt += `请提供以下详细分析：
1. 体质类型和详细描述（包含体质特征、易患疾病、调理重点）
2. 身体分析（基于图片和症状，包含具体表现、病因分析、调理方向）
3. 推荐3-4种中药，包含名称、分类、性味、功效、用法、注意事项
4. 3-4条具体健康建议（包含饮食、运动、作息等方面）
5. 详细的生活方式建议（包含日常调理方法）

**警告：如果返回任何markdown代码块或重复文本，将被直接拒绝！**
**只能返回简洁的JSON，每个字段内容不超过100字！**
**绝对禁止使用代码块标记！**
**必须直接返回JSON对象，不能有任何包装！**
**严格要求：**
1. 只返回JSON，不能有解释文字
2. 绝对不能使用markdown代码块标记
3. 不能使用代码块符号
4. 不能使用代码块标记
5. 体质描述：不超过100字
6. 身体分析：不超过100字
7. 功效描述：不超过80字
8. 用法描述：不超过80字

**正确格式：**

{
  "constitution_type": "体质类型",
  "constitution_desc": "体质描述",
  "body_analysis": "身体分析",
  "herb_recommendations": [
    {
      "name": "中药名称",
      "category": "分类",
      "properties": "性味",
      "effects": "功效",
      "usage": "用法",
      "precautions": ["注意事项1", "注意事项2"]
    }
  ],
  "health_tips": ["建议1", "建议2", "建议3"],
  "lifestyle_advice": "生活方式建议"
}`

	return prompt
}

// buildHealthProfileAnalysisPrompt 构建健康档案分析提示词（改进版）
func (h *AIServicesHandler) buildHealthProfileAnalysisPrompt(req models.HealthProfileAnalysisRequest) string {
	prompt := "你是一个专业的健康管理师和营养师。请根据以下健康档案信息提供全面的健康分析和建议：\n\n"

	if req.Height > 0 && req.Weight > 0 {
		bmi := req.Weight / ((req.Height / 100) * (req.Height / 100))
		prompt += "身高：" + strconv.FormatFloat(req.Height, 'f', 0, 64) + "cm\n"
		prompt += "体重：" + strconv.FormatFloat(req.Weight, 'f', 0, 64) + "kg\n"
		prompt += "BMI：" + strconv.FormatFloat(bmi, 'f', 1, 64) + "\n"
	}

	if req.Age > 0 {
		prompt += "年龄：" + strconv.Itoa(req.Age) + "岁\n"
	}

	if req.Gender != "" {
		prompt += "性别：" + req.Gender + "\n"
	}

	if req.HealthGoal != "" {
		prompt += "健康目标：" + req.HealthGoal + "\n"
	}

	if req.ExerciseFrequency != "" {
		prompt += "运动频率：" + req.ExerciseFrequency + "\n"
	}

	if req.DietPreference != "" {
		prompt += "饮食偏好：" + req.DietPreference + "\n"
	}

	if req.MedicalHistory != "" {
		prompt += "病史：" + req.MedicalHistory + "\n"
	}

	if req.Allergies != "" {
		prompt += "过敏史：" + req.Allergies + "\n"
	}

	prompt += `请提供以下分析：
1. 健康评分（0-100分）和等级描述
2. BMI分析和理想体重建议
3. 营养建议：每日卡路里、饮水量、营养素目标、推荐食物、避免食物
4. 运动计划：频率、时长、推荐运动类型、运动建议、注意事项
5. 生活方式建议（5-8条）
6. 健康目标设定（3-5个）
7. 风险因素识别（3-5个）
8. 个性化建议（5-8条）

**重要：请严格按照以下JSON格式返回，使用英文双引号，不要添加任何其他文本、解释、注释或说明。只返回JSON数据，不要包含markdown代码块标记。不要添加任何注释。不要包含代码块标记。不要包含任何额外的解释文本：**

{
  "health_score": 85,
  "score_level": "良好",
  "score_description": "描述",
  "bmi_analysis": {
    "bmi": 22.5,
    "bmi_status": "正常",
    "bmi_status_desc": "描述",
    "ideal_weight": 65.0
  },
  "nutrition_advice": {
    "daily_calories": 2000,
    "daily_water": 2000,
    "protein_target": 150,
    "carbs_target": 250,
    "fat_target": 67,
    "recommended_foods": ["食物1", "食物2"],
    "foods_to_avoid": ["食物1", "食物2"]
  },
  "exercise_plan": {
    "weekly_frequency": "3-5次",
    "daily_duration": "30-60分钟",
    "recommended_types": ["运动1", "运动2"],
    "exercise_tips": ["建议1", "建议2"],
    "precautions": ["注意1", "注意2"]
  },
  "lifestyle_tips": ["建议1", "建议2"],
  "health_goals": [
    {
      "goal": "目标1",
      "description": "描述",
      "timeline": "时间",
      "priority": "优先级"
    }
  ],
  "risk_factors": ["风险1", "风险2"],
  "recommendations": ["建议1", "建议2"]
}`

	return prompt
}

// parseDietAnalysisResponse 解析饮食分析AI响应（改进版）
func (h *AIServicesHandler) parseDietAnalysisResponse(aiResponse string, _ models.DietAnalysisRequest) *models.DietAnalysisData {
	// 添加详细的错误日志
	fmt.Printf("开始解析饮食分析响应，原始响应长度: %d\n", len(aiResponse))

	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("JSON提取失败: %v, 原始响应: %s\n", err, aiResponse[:min(200, len(aiResponse))])
		return nil
	}

	fmt.Printf("提取的JSON: %s\n", jsonStr[:min(200, len(jsonStr))])

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("JSON解析失败: %v\n", err)
		return nil
	}

	// 提取数据
	recommendations := h.parseDietRecommendations(aiData)
	if len(recommendations) == 0 {
		fmt.Printf("没有有效的推荐数据\n")
		return nil
	}

	nutrition := h.parseNutritionInfo(aiData)
	healthScore := getFloat(aiData, "health_score", 0)
	if healthScore == 0 {
		fmt.Printf("健康评分无效\n")
		return nil
	}

	// 解析菜品分析数据（菜品分析模式）
	var dishAnalysis []models.DishAnalysis
	if dishAnalysisData, ok := aiData["dish_analysis"].([]interface{}); ok {
		for i, dish := range dishAnalysisData {
			if dishMap, ok := dish.(map[string]interface{}); ok {
				dishItem := models.DishAnalysis{
					ID:                   i + 1,
					Name:                 getString(dishMap, "name", ""),
					Calories:             int(getFloat(dishMap, "calories", 0)),
					Protein:              int(getFloat(dishMap, "protein", 0)),
					Carbs:                int(getFloat(dishMap, "carbs", 0)),
					Fat:                  int(getFloat(dishMap, "fat", 0)),
					RecommendationScore:  int(getFloat(dishMap, "recommendation_score", 0)),
					RecommendationLevel:  getString(dishMap, "recommendation_level", ""),
					RecommendationReason: getString(dishMap, "recommendation_reason", ""),
				}
				dishAnalysis = append(dishAnalysis, dishItem)
			}
		}
	}

	// 解析下一餐推荐
	nextMealRecommendation := getString(aiData, "next_meal_recommendation", "")

	// 安全解析tips数组
	var tips []string
	if tipsData, ok := aiData["tips"]; ok {
		if tipsArray, ok := tipsData.([]interface{}); ok {
			tips = h.parseStringArray(tipsArray)
		}
	}

	return &models.DietAnalysisData{
		Recommendations:        recommendations,
		DishAnalysis:           dishAnalysis,
		NextMealRecommendation: nextMealRecommendation,
		Nutrition:              nutrition,
		HealthScore:            int(healthScore),
		Tips:                   tips,
		AnalysisTime:           time.Now(),
	}
}

// getString 安全获取字符串值
func getString(m map[string]interface{}, key, defaultValue string) string {
	if value, ok := m[key].(string); ok {
		return value
	}
	return defaultValue
}

// parseTCMAnalysisResponse 解析中医分析AI响应（改进版）
func (h *AIServicesHandler) parseTCMAnalysisResponse(aiResponse string, _ models.TCMAnalysisRequest) *models.TCMAnalysisData {
	// 添加详细的错误日志
	fmt.Printf("开始解析中医分析响应，原始响应长度: %d\n", len(aiResponse))

	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("JSON提取失败: %v, 原始响应: %s\n", err, aiResponse[:min(200, len(aiResponse))])
		return nil
	}

	fmt.Printf("提取的JSON: %s\n", jsonStr[:min(200, len(jsonStr))])

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("JSON解析失败: %v\n", err)
		return nil
	}

	// 提取数据 - 使用更宽容的方式
	constitutionType := getString(aiData, "constitution_type", "")
	if constitutionType == "" {
		// 尝试其他可能的字段名
		constitutionType = getString(aiData, "constitutionType", "")
		if constitutionType == "" {
			constitutionType = getString(aiData, "体质类型", "")
			if constitutionType == "" {
				// 不返回默认值，直接返回nil表示解析失败
				fmt.Printf("体质类型解析失败\n")
				return nil
			}
		}
	}

	constitutionDesc := getString(aiData, "constitution_desc", "")
	if constitutionDesc == "" {
		constitutionDesc = getString(aiData, "constitutionDesc", "")
		if constitutionDesc == "" {
			constitutionDesc = getString(aiData, "体质描述", "")
			if constitutionDesc == "" {
				// 不返回默认值，直接返回nil表示解析失败
				fmt.Printf("体质描述解析失败\n")
				return nil
			}
		}
	}

	bodyAnalysis := getString(aiData, "body_analysis", "")
	if bodyAnalysis == "" {
		bodyAnalysis = getString(aiData, "bodyAnalysis", "")
		if bodyAnalysis == "" {
			bodyAnalysis = getString(aiData, "身体分析", "")
		}
	}

	herbRecommendations := h.parseHerbRecommendations(aiData)

	// 安全解析health_tips数组
	var healthTips []string
	if tipsData, ok := aiData["health_tips"]; ok {
		if tipsArray, ok := tipsData.([]interface{}); ok {
			healthTips = h.parseStringArray(tipsArray)
		}
	}
	// 如果health_tips为空，尝试其他字段名
	if len(healthTips) == 0 {
		if tipsData, ok := aiData["healthTips"]; ok {
			if tipsArray, ok := tipsData.([]interface{}); ok {
				healthTips = h.parseStringArray(tipsArray)
			}
		}
	}
	// 如果还是为空，尝试tips字段
	if len(healthTips) == 0 {
		if tipsData, ok := aiData["tips"]; ok {
			if tipsArray, ok := tipsData.([]interface{}); ok {
				healthTips = h.parseStringArray(tipsArray)
			}
		}
	}

	lifestyleAdvice := getString(aiData, "lifestyle_advice", "")
	if lifestyleAdvice == "" {
		lifestyleAdvice = getString(aiData, "lifestyleAdvice", "")
		if lifestyleAdvice == "" {
			lifestyleAdvice = getString(aiData, "生活方式建议", "")
		}
	}

	fmt.Printf("解析结果: constitution_type=%s, health_tips_count=%d\n", constitutionType, len(healthTips))

	return &models.TCMAnalysisData{
		ConstitutionType:    constitutionType,
		ConstitutionDesc:    constitutionDesc,
		BodyAnalysis:        bodyAnalysis,
		HerbRecommendations: herbRecommendations,
		HealthTips:          healthTips,
		LifestyleAdvice:     lifestyleAdvice,
		AnalysisTime:        time.Now(),
	}
}

// parseHealthProfileAnalysisResponse 解析健康档案分析响应
func (h *AIServicesHandler) parseHealthProfileAnalysisResponse(aiResponse string, _ models.HealthProfileAnalysisRequest) *models.HealthProfileAnalysisData {
	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("健康档案分析JSON提取失败: %v, 原始响应: %s\n", err, aiResponse[:min(200, len(aiResponse))])
		return nil
	}

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("健康档案分析JSON解析失败: %v\n", err)
		return nil
	}

	// 提取健康评分
	healthScore := getFloat(aiData, "health_score", 0)
	if healthScore == 0 {
		fmt.Printf("健康评分解析失败\n")
		return nil
	}

	scoreLevel := getString(aiData, "score_level", "")
	if scoreLevel == "" {
		fmt.Printf("评分等级解析失败\n")
		return nil
	}

	scoreDescription := getString(aiData, "score_description", "")

	// 解析BMI分析
	bmiAnalysis := models.BMIAnalysis{}
	if bmiData, ok := aiData["bmi_analysis"].(map[string]interface{}); ok {
		bmiAnalysis.BMI = getFloat(bmiData, "bmi", 0)
		bmiAnalysis.BMIStatus = getString(bmiData, "bmi_status", "")
		bmiAnalysis.BMIStatusDesc = getString(bmiData, "bmi_status_desc", "")
		bmiAnalysis.IdealWeight = getFloat(bmiData, "ideal_weight", 0)
	}

	// 解析营养建议
	nutritionAdvice := models.NutritionAdvice{}
	if nutritionData, ok := aiData["nutrition_advice"].(map[string]interface{}); ok {
		nutritionAdvice.DailyCalories = int(getFloat(nutritionData, "daily_calories", 0))
		nutritionAdvice.DailyWater = int(getFloat(nutritionData, "daily_water", 0))
		nutritionAdvice.ProteinTarget = int(getFloat(nutritionData, "protein_target", 0))
		nutritionAdvice.CarbsTarget = int(getFloat(nutritionData, "carbs_target", 0))
		nutritionAdvice.FatTarget = int(getFloat(nutritionData, "fat_target", 0))

		if recommendedFoods, ok := nutritionData["recommended_foods"].([]interface{}); ok {
			nutritionAdvice.RecommendedFoods = h.parseStringArray(recommendedFoods)
		}
		if foodsToAvoid, ok := nutritionData["foods_to_avoid"].([]interface{}); ok {
			nutritionAdvice.FoodsToAvoid = h.parseStringArray(foodsToAvoid)
		}
	}

	// 解析运动计划
	exercisePlan := models.ExercisePlan{}
	if exerciseData, ok := aiData["exercise_plan"].(map[string]interface{}); ok {
		exercisePlan.WeeklyFrequency = getString(exerciseData, "weekly_frequency", "")
		exercisePlan.DailyDuration = getString(exerciseData, "daily_duration", "")

		if recommendedTypes, ok := exerciseData["recommended_types"].([]interface{}); ok {
			exercisePlan.RecommendedTypes = h.parseStringArray(recommendedTypes)
		}
		if exerciseTips, ok := exerciseData["exercise_tips"].([]interface{}); ok {
			exercisePlan.ExerciseTips = h.parseStringArray(exerciseTips)
		}
		if precautions, ok := exerciseData["precautions"].([]interface{}); ok {
			exercisePlan.Precautions = h.parseStringArray(precautions)
		}
	}

	// 解析生活方式建议
	var lifestyleTips []string
	if tipsData, ok := aiData["lifestyle_tips"].([]interface{}); ok {
		lifestyleTips = h.parseStringArray(tipsData)
	}

	// 解析健康目标
	var healthGoals []models.HealthGoal
	if goalsData, ok := aiData["health_goals"].([]interface{}); ok {
		for _, goalData := range goalsData {
			if goalMap, ok := goalData.(map[string]interface{}); ok {
				goal := models.HealthGoal{
					Goal:        getString(goalMap, "goal", ""),
					Description: getString(goalMap, "description", ""),
					Timeline:    getString(goalMap, "timeline", ""),
					Priority:    getString(goalMap, "priority", ""),
				}
				healthGoals = append(healthGoals, goal)
			}
		}
	}

	// 解析风险因素
	var riskFactors []string
	if riskData, ok := aiData["risk_factors"].([]interface{}); ok {
		riskFactors = h.parseStringArray(riskData)
	}

	// 解析建议
	var recommendations []string
	if recData, ok := aiData["recommendations"].([]interface{}); ok {
		recommendations = h.parseStringArray(recData)
	}

	return &models.HealthProfileAnalysisData{
		HealthScore:      int(healthScore),
		ScoreLevel:       scoreLevel,
		ScoreDescription: scoreDescription,
		BMIAnalysis:      bmiAnalysis,
		NutritionAdvice:  nutritionAdvice,
		ExercisePlan:     exercisePlan,
		LifestyleTips:    lifestyleTips,
		HealthGoals:      healthGoals,
		RiskFactors:      riskFactors,
		Recommendations:  recommendations,
		AnalysisTime:     time.Now(),
	}
}

// AnalyzeVideo 视频分析
func (h *AIServicesHandler) AnalyzeVideo(c *gin.Context) {
	var req models.VideoAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.VideoAnalysisResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建AI提示词
	prompt := h.buildVideoAnalysisPrompt(req)

	// 获取图片或视频数据
	mediaData := ""
	if req.ImageData != "" {
		mediaData = req.ImageData
	} else if req.VideoData != "" {
		mediaData = req.VideoData
	} else if req.VideoURL != "" {
		mediaData = req.VideoURL
	}

	// 验证是否有媒体数据
	if mediaData == "" {
		c.JSON(http.StatusBadRequest, models.VideoAnalysisResponse{
			Success: false,
			Message: "请上传运动图片或视频进行分析",
		})
		return
	}

	// 根据媒体类型选择不同的AI方法
	var aiResponse string
	var err error

	isVideo := req.VideoData != "" || req.VideoURL != ""

	if isVideo {
		// 视频分析使用专门的视频分析模型
		aiResponse, err = h.aiService.GenerateVideoAnalysisResponse(prompt, []string{}, mediaData)
	} else {
		// 图片分析使用默认模型
		aiResponse, err = h.aiService.GenerateResponse(prompt, []string{}, mediaData)
	}
	if err != nil {
		// 记录AI调用失败日志
		h.logAIError("video_analysis", req.UserID, prompt, "", err)
		c.JSON(http.StatusInternalServerError, models.VideoAnalysisResponse{
			Success: false,
			Message: "AI分析失败: " + err.Error(),
		})
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseVideoAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 记录AI解析失败日志
		h.logAIError("video_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		c.JSON(http.StatusInternalServerError, models.VideoAnalysisResponse{
			Success: false,
			Message: "AI分析结果解析失败，请重试",
		})
		return
	}

	// 返回分析结果
	response := models.VideoAnalysisResponse{
		Success: true,
		Message: "视频分析完成",
		Data:    analysisData,
	}

	c.JSON(http.StatusOK, response)
}

// buildVideoAnalysisPrompt 构建视频/图片分析提示词（改进版）
func (h *AIServicesHandler) buildVideoAnalysisPrompt(req models.VideoAnalysisRequest) string {
	prompt := "你是一个专业的运动教练和姿势分析专家。请根据以下信息分析运动视频或图片：\n\n"

	isImage := req.ImageData != ""
	isVideo := req.VideoData != "" || req.VideoURL != ""

	if isVideo {
		prompt += "用户上传了运动视频，请仔细分析视频中的运动姿势和动作标准度，必须识别出具体的运动动作。请观察整个运动过程，分析动作的连贯性和标准度。\n"
	}

	if isImage {
		prompt += "用户上传了运动图片，请仔细分析图片中的运动姿势和动作标准度，必须识别出具体的运动动作。如果图片中没有明显的运动动作，请说明需要拍摄运动姿势的图片。\n"
	}

	if req.AnalysisType != "" {
		prompt += "分析类型：" + req.AnalysisType + "\n"
	}

	if req.Description != "" {
		prompt += "描述：" + req.Description + "\n"
	}

	prompt += `请提供以下分析：
1. 首先识别并明确说明这是什么运动动作（如：平板支撑、深蹲、俯卧撑、引体向上、跑步、瑜伽等）
2. 整体运动评分（0-100分）和等级
3. 详细的姿势分析
4. 具体的动作改进建议
5. 安全注意事项
6. 个性化的训练计划建议

**严格要求：你必须只返回纯JSON数据，不能有任何偏差！具体要求：
1. 只返回JSON，不能有任何解释文字
2. 不能使用markdown代码块
3. 不能使用中文标点符号（，：""等）
4. 字符串值不能是嵌套JSON格式
5. 必须使用英文双引号和逗号
6. 不能有任何注释或说明
7. 所有字符串字段内容不超过30个字
8. 数组元素每个不超过20个字
9. 绝对禁止重复文本和冗长描述
10. 严格按照以下格式：

**警告：如果返回markdown代码块将被直接拒绝！**
**警告：不要使用任何代码块标记！**
**警告：所有字符串必须简短，不超过30个字！**
**警告：exercise_plan中不要包含过多细节！**
**警告：movement_tips必须简短，每条不超过20字！**
**警告：不要使用任何中文标点符号！**
**警告：不要在字符串中使用"但"、"且"、"或"等连接词！**
**警告：必须包含exercise_plan字段，不能遗漏！**

正确格式：**

{
  "action_name": "平板支撑",
  "overall_score": 85,
  "score_level": "良好",
  "analysis_result": "整体表现不错，但有几个地方需要改进",
  "posture_analysis": [
    {
      "time_point": "起始姿势",
      "posture_type": "起始姿势",
      "score": 90,
      "issues": ["手臂位置稍微偏高"],
      "suggestions": ["建议手臂位置降低2-3厘米"]
    }
  ],
  "movement_tips": ["保持呼吸均匀", "控制动作速度"],
  "safety_warnings": ["注意保护关节", "避免负重过大"],
  "exercise_plan": {
    "duration": "20分钟",
    "frequency": "每周3次",
    "tips": ["循序渐进增加重量", "注意热身"],
    "alternatives": ["哑铃卧推", "俯卧撑"],
    "equipment": ["杠铃", "卧推凳"]
  }
}`

	// 如果是图片，添加特殊说明
	if isImage {
		prompt += "\n\n注意：由于是图片分析，请专注于当前姿势的静态分析，不需要区分时间点。"
	}

	return prompt
}

// parseVideoAnalysisResponse 解析视频分析响应
func (h *AIServicesHandler) parseVideoAnalysisResponse(aiResponse string, _ models.VideoAnalysisRequest) *models.VideoAnalysisData {
	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("视频分析JSON提取失败: %v\n", err)
		return nil // 解析失败，返回nil
	}

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("视频分析JSON解析失败: %v\n", err)
		return nil // JSON解析失败，返回nil
	}

	// 提取数据
	actionName := getString(aiData, "action_name", "")
	if actionName == "" {
		fmt.Printf("动作名称解析失败\n")
		return nil // 动作名称无效，返回nil
	}

	overallScore := getFloat(aiData, "overall_score", 0)
	if overallScore == 0 {
		fmt.Printf("整体评分解析失败\n")
		return nil // 评分无效，返回nil
	}

	scoreLevel := getString(aiData, "score_level", "")
	analysisResult := getString(aiData, "analysis_result", "")

	// 解析姿势分析
	var postureAnalysis []models.PostureAnalysis
	if postureData, ok := aiData["posture_analysis"].([]interface{}); ok {
		postureAnalysis = h.parsePostureAnalysisArray(postureData)
	}

	// 解析动作建议
	var movementTips []string
	if tipsData, ok := aiData["movement_tips"].([]interface{}); ok {
		movementTips = h.parseStringArray(tipsData)
	}

	// 解析安全警告
	var safetyWarnings []string
	if warningsData, ok := aiData["safety_warnings"].([]interface{}); ok {
		safetyWarnings = h.parseStringArray(warningsData)
	}

	// 解析训练计划
	var exercisePlan models.VideoExercisePlan
	if planData, ok := aiData["exercise_plan"].(map[string]interface{}); ok {
		exercisePlan = h.parseExercisePlan(planData)
	} else {
		// 如果没有训练计划数据，返回nil表示解析失败
		fmt.Printf("训练计划数据缺失\n")
		return nil
	}

	return &models.VideoAnalysisData{
		ActionName:      actionName,
		OverallScore:    int(overallScore),
		ScoreLevel:      scoreLevel,
		AnalysisResult:  analysisResult,
		PostureAnalysis: postureAnalysis,
		MovementTips:    movementTips,
		SafetyWarnings:  safetyWarnings,
		ExercisePlan:    exercisePlan,
		AnalysisTime:    time.Now(),
	}
}

// extractJSONFromResponse 从AI响应中提取JSON部分（改进版）
func (h *AIServicesHandler) extractJSONFromResponse(response string) string {
	// 1. 首先尝试从markdown代码块中提取JSON（优先处理）
	jsonStr := h.extractJSONFromMarkdown(response)
	if jsonStr != "" {
		return jsonStr
	}

	// 2. 尝试直接解析整个响应
	if h.isValidJSON(response) {
		return response
	}

	// 3. 查找JSON开始和结束的位置（改进版）
	start := strings.Index(response, "{")
	if start == -1 {
		// 尝试查找其他可能的JSON开始标记
		start = strings.Index(response, "[")
		if start == -1 {
			return ""
		}
	}

	// 4. 从开始位置找到匹配的结束括号
	braceCount := 0
	bracketType := response[start]
	end := start

	for i := start; i < len(response); i++ {
		if response[i] == bracketType {
			braceCount++
		} else if (bracketType == '{' && response[i] == '}') ||
			(bracketType == '[' && response[i] == ']') {
			braceCount--
			if braceCount == 0 {
				end = i + 1
				break
			}
		}
	}

	if end > start {
		jsonStr := response[start:end]
		// 验证提取的JSON是否有效
		if h.isValidJSON(jsonStr) {
			return jsonStr
		}
	}

	// 5. 尝试使用正则表达式提取JSON
	jsonStr = h.extractJSONWithRegex(response)
	if jsonStr != "" {
		return jsonStr
	}

	return ""
}

// isValidJSON 验证字符串是否为有效的JSON
func (h *AIServicesHandler) isValidJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}

// extractJSONFromMarkdown 从markdown代码块中提取JSON
func (h *AIServicesHandler) extractJSONFromMarkdown(response string) string {
	// 查找 ```json 或 ``` 代码块
	patterns := []string{
		"(?s)```json\\s*\\n(.*?)\\n```",
		"(?s)```\\s*\\n(.*?)\\n```",
		"`(.*?)`",
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(response)
		if len(matches) > 1 {
			jsonStr := strings.TrimSpace(matches[1])

			// 处理转义的引号
			jsonStr = strings.ReplaceAll(jsonStr, `\"`, `"`)
			jsonStr = strings.ReplaceAll(jsonStr, `\\`, `\`)

			if h.isValidJSON(jsonStr) {
				return jsonStr
			}
		}
	}

	return ""
}

// extractJSONWithRegex 使用正则表达式提取JSON
func (h *AIServicesHandler) extractJSONWithRegex(response string) string {
	// 匹配JSON对象的正则表达式（改进版）
	jsonPattern := `\{[^{}]*(?:\{[^{}]*\}[^{}]*)*\}`
	re := regexp.MustCompile(jsonPattern)
	matches := re.FindAllString(response, -1)

	for _, match := range matches {
		if h.isValidJSON(match) {
			return match
		}
	}

	// 如果上面的方法失败，尝试更简单的方法
	start := strings.Index(response, "{")
	if start != -1 {
		braceCount := 0
		for i := start; i < len(response); i++ {
			if response[i] == '{' {
				braceCount++
			} else if response[i] == '}' {
				braceCount--
				if braceCount == 0 {
					jsonStr := response[start : i+1]
					if h.isValidJSON(jsonStr) {
						return jsonStr
					}
					break
				}
			}
		}
	}

	return ""
}

// parsePostureAnalysisArray 解析姿势分析数组
func (h *AIServicesHandler) parsePostureAnalysisArray(postures []interface{}) []models.PostureAnalysis {
	var result []models.PostureAnalysis

	for i, posture := range postures {
		if postureMap, ok := posture.(map[string]interface{}); ok {
			analysis := models.PostureAnalysis{
				TimePoint:   getString(postureMap, "time_point", fmt.Sprintf("第%d段", i+1)),
				PostureType: getString(postureMap, "posture_type", "姿势分析"),
				Score:       int(getFloat(postureMap, "score", 85)),
			}

			// 解析问题列表
			if issues, ok := postureMap["issues"].([]interface{}); ok {
				analysis.Issues = h.parseStringArray(issues)
			}

			// 解析建议列表
			if suggestions, ok := postureMap["suggestions"].([]interface{}); ok {
				analysis.Suggestions = h.parseStringArray(suggestions)
			}

			result = append(result, analysis)
		}
	}

	return result
}

// parseStringArray 解析字符串数组
func (h *AIServicesHandler) parseStringArray(items []interface{}) []string {
	var result []string
	for _, item := range items {
		if itemStr, ok := item.(string); ok {
			result = append(result, itemStr)
		}
	}
	return result
}

// parseExercisePlan 解析训练计划
func (h *AIServicesHandler) parseExercisePlan(plan map[string]interface{}) models.VideoExercisePlan {
	exercisePlan := models.VideoExercisePlan{}

	if plan != nil {
		if duration, ok := plan["duration"].(string); ok {
			exercisePlan.Duration = duration
		}

		if frequency, ok := plan["frequency"].(string); ok {
			exercisePlan.Frequency = frequency
		}

		// 解析训练建议
		if tips, ok := plan["tips"].([]interface{}); ok {
			exercisePlan.Tips = h.parseStringArray(tips)
		}

		// 解析替代动作
		if alternatives, ok := plan["alternatives"].([]interface{}); ok {
			exercisePlan.Alternatives = h.parseStringArray(alternatives)
		}

		// 解析需要的器材
		if equipment, ok := plan["equipment"].([]interface{}); ok {
			exercisePlan.Equipment = h.parseStringArray(equipment)
		}
	}

	return exercisePlan
}

// getFloat 安全获取浮点数值
func getFloat(m map[string]interface{}, key string, defaultValue float64) float64 {
	if value, ok := m[key].(float64); ok {
		return value
	}
	return defaultValue
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SaveAnalysisRecord 保存分析记录
func (h *AIServicesHandler) SaveAnalysisRecord(c *gin.Context) {
	var req struct {
		UserID       string `json:"user_id" binding:"required"`
		Type         string `json:"type" binding:"required"`
		RequestData  string `json:"request_data"`
		ResponseData string `json:"response_data"`
		Status       string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 创建分析记录
	record := &models.AnalysisRecord{
		UserID:       req.UserID,
		Type:         req.Type,
		RequestData:  req.RequestData,
		ResponseData: req.ResponseData,
		Status:       req.Status,
	}

	if record.Status == "" {
		record.Status = "completed"
	}

	// 保存到数据库
	err := h.analysisService.CreateAnalysisRecord(record)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "保存分析记录失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "分析记录保存成功",
		"data":    record,
	})
}

// GetAnalysisRecords 获取用户的分析记录
func (h *AIServicesHandler) GetAnalysisRecords(c *gin.Context) {
	userID := c.Query("user_id")
	analysisType := c.Query("type")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	var records []models.AnalysisRecord
	var total int64

	if analysisType != "" {
		// 根据类型获取记录
		records, total, err = h.analysisService.GetAnalysisRecordsByType(userID, analysisType, limit, offset)
	} else {
		// 获取所有记录
		records, total, err = h.analysisService.GetAnalysisRecordsByUser(userID, limit, offset)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取分析记录失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取分析记录成功",
		"data": gin.H{
			"records": records,
			"total":   total,
			"limit":   limit,
			"offset":  offset,
		},
	})
}

// DeleteAnalysisRecord 删除分析记录
func (h *AIServicesHandler) DeleteAnalysisRecord(c *gin.Context) {
	recordID := c.Param("id")
	if recordID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "记录ID不能为空",
		})
		return
	}

	// 删除记录（先删数据库，再删缓存）
	err := h.analysisService.DeleteAnalysisRecord(recordID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "删除分析记录失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "分析记录删除成功",
	})
}

// ClearUserAnalysisRecords 清除用户所有分析记录
func (h *AIServicesHandler) ClearUserAnalysisRecords(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "用户ID不能为空",
		})
		return
	}

	// 删除用户所有分析记录
	err := h.analysisService.DeleteUserAnalysisRecords(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "清除分析记录失败: " + err.Error(),
		})
		return
	}

	// 清除用户缓存
	h.analysisService.ClearUserCache(userID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "用户分析记录清除成功",
	})
}

// parseDietRecommendations 解析饮食推荐数据
func (h *AIServicesHandler) parseDietRecommendations(aiData map[string]interface{}) []models.DietRecommendation {
	var recommendations []models.DietRecommendation

	// 尝试从dish_analysis字段解析（菜品分析模式）
	if dishAnalysis, ok := aiData["dish_analysis"].([]interface{}); ok {
		for i, dish := range dishAnalysis {
			if dishMap, ok := dish.(map[string]interface{}); ok {
				recommendation := models.DietRecommendation{
					ID:     i + 1,
					Name:   getString(dishMap, "name", ""),
					Type:   getString(dishMap, "type", ""),
					Reason: getString(dishMap, "recommendation_reason", ""),
				}

				// 解析数值
				if calories, ok := dishMap["calories"].(float64); ok {
					recommendation.Calories = int(calories)
				}
				if healthScore, ok := dishMap["recommendation_score"].(float64); ok {
					recommendation.HealthScore = int(healthScore)
				}

				recommendations = append(recommendations, recommendation)
			}
		}
		return recommendations
	}

	// 尝试从recommendations字段解析（传统推荐模式）
	if recs, ok := aiData["recommendations"].([]interface{}); ok {
		for i, rec := range recs {
			if recMap, ok := rec.(map[string]interface{}); ok {
				recommendation := models.DietRecommendation{
					ID:     i + 1,
					Name:   getString(recMap, "name", ""),
					Type:   getString(recMap, "type", ""),
					Reason: getString(recMap, "reason", ""),
				}

				// 解析数值
				if calories, ok := recMap["calories"].(float64); ok {
					recommendation.Calories = int(calories)
				}
				if healthScore, ok := recMap["health_score"].(float64); ok {
					recommendation.HealthScore = int(healthScore)
				}

				// 解析食材列表
				if ingredients, ok := recMap["ingredients"].([]interface{}); ok {
					for _, ing := range ingredients {
						if ingStr, ok := ing.(string); ok {
							recommendation.Ingredients = append(recommendation.Ingredients, ingStr)
						}
					}
				}

				recommendations = append(recommendations, recommendation)
			}
		}
	}
	return recommendations
}

// parseNutritionInfo 解析营养信息
func (h *AIServicesHandler) parseNutritionInfo(aiData map[string]interface{}) models.NutritionInfo {
	nutrition := models.NutritionInfo{}
	if nutritionData, ok := aiData["nutrition"].(map[string]interface{}); ok {
		if totalCalories, ok := nutritionData["total_calories"].(float64); ok {
			nutrition.TotalCalories = int(totalCalories)
		}
		if protein, ok := nutritionData["protein"].(float64); ok {
			nutrition.Protein = int(protein)
		}
		if carbs, ok := nutritionData["carbs"].(float64); ok {
			nutrition.Carbs = int(carbs)
		}
		if fat, ok := nutritionData["fat"].(float64); ok {
			nutrition.Fat = int(fat)
		}
		// 兼容fiber和fibers两种字段名
		if fiber, ok := nutritionData["fiber"].(float64); ok {
			nutrition.Fiber = int(fiber)
		} else if fibers, ok := nutritionData["fibers"].(float64); ok {
			nutrition.Fiber = int(fibers)
		}
	}
	return nutrition
}

// parseHerbRecommendations 解析中药推荐数据
func (h *AIServicesHandler) parseHerbRecommendations(aiData map[string]interface{}) []models.HerbRecommendation {
	var herbRecommendations []models.HerbRecommendation
	if herbs, ok := aiData["herb_recommendations"].([]interface{}); ok {
		for _, herb := range herbs {
			if herbMap, ok := herb.(map[string]interface{}); ok {
				herbRec := models.HerbRecommendation{
					Name:       getString(herbMap, "name", ""),
					Category:   getString(herbMap, "category", ""),
					Properties: getString(herbMap, "properties", ""),
					Effects:    getString(herbMap, "effects", ""),
					Usage:      getString(herbMap, "usage", ""),
				}

				// 解析注意事项
				if precautions, ok := herbMap["precautions"].([]interface{}); ok {
					for _, prec := range precautions {
						if precStr, ok := prec.(string); ok {
							herbRec.Precautions = append(herbRec.Precautions, precStr)
						}
					}
				}

				herbRecommendations = append(herbRecommendations, herbRec)
			}
		}
	}
	return herbRecommendations
}

// SmartRecommendation 智能推荐
func (h *AIServicesHandler) SmartRecommendation(c *gin.Context) {
	var req models.SmartRecommendationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.SmartRecommendationResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 获取用户最近三天的饮食记录
	dietRecords, err := h.dietRecordService.GetRecentDietRecords(req.UserID, 3)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.SmartRecommendationResponse{
			Success: false,
			Message: "获取饮食记录失败: " + err.Error(),
		})
		return
	}

	// 构建AI提示词
	prompt := h.buildSmartRecommendationPrompt(req, dietRecords)

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, "")
	if err != nil {
		// 记录AI调用失败日志
		h.logAIError("smart_recommendation", req.UserID, prompt, "", err)
		c.JSON(http.StatusInternalServerError, models.SmartRecommendationResponse{
			Success: false,
			Message: "AI推荐失败: " + err.Error(),
		})
		return
	}

	// 解析AI响应并生成结构化数据
	recommendationData := h.parseSmartRecommendationResponse(aiResponse, req)
	if recommendationData == nil {
		// 记录AI解析失败日志
		h.logAIError("smart_recommendation", req.UserID, prompt, aiResponse, fmt.Errorf("AI推荐结果解析失败"))
		c.JSON(http.StatusInternalServerError, models.SmartRecommendationResponse{
			Success: false,
			Message: "AI推荐结果解析失败，请重试",
		})
		return
	}

	// 保存推荐记录到数据库
	response := models.SmartRecommendationResponse{
		Success: true,
		Message: "智能推荐完成",
		Data:    recommendationData,
	}

	// 异步保存分析记录
	go func() {
		h.analysisService.SaveAnalysisRecord(req.UserID, "smart_recommendation", req, response)
	}()

	c.JSON(http.StatusOK, response)
}

// buildSmartRecommendationPrompt 构建智能推荐提示词
func (h *AIServicesHandler) buildSmartRecommendationPrompt(req models.SmartRecommendationRequest, dietRecords []models.UserDietRecord) string {
	prompt := "你是一个专业的营养师和健康饮食专家。请根据用户的饮食历史记录，提供个性化的饮食推荐。\n\n"

	// 获取用户基本信息
	userInfo, _ := h.userService.GetUserByID(req.UserID)
	if userInfo != nil {
		prompt += "用户基本信息：\n"
		if userInfo.Height != "" {
			prompt += "- 身高：" + userInfo.Height + "\n"
		}
		if userInfo.Weight != "" {
			prompt += "- 体重：" + userInfo.Weight + "\n"
		}
		if userInfo.Age > 0 {
			prompt += "- 年龄：" + strconv.Itoa(userInfo.Age) + "岁\n"
		}
		if userInfo.Gender != "" {
			prompt += "- 性别：" + userInfo.Gender + "\n"
		}
		prompt += "\n"
	}

	// 添加推荐类型信息
	switch req.RecommendType {
	case "next_meal":
		mealTypeMap := map[string]string{
			"breakfast": "早餐",
			"lunch":     "午餐",
			"dinner":    "晚餐",
		}
		mealType := mealTypeMap[req.MealType]
		prompt += "推荐类型：下一餐推荐（" + mealType + "）\n"
	case "next_day":
		prompt += "推荐类型：明日推荐\n"
	case "weekly":
		prompt += "推荐类型：本周推荐\n"
	}

	// 分析用户饮食记录
	if len(dietRecords) > 0 {
		prompt += "\n用户近期饮食记录：\n"
		for i, record := range dietRecords {
			if i >= 5 { // 只显示最近5条记录
				break
			}

			// 解析菜品信息
			var dishes []string
			if err := json.Unmarshal([]byte(record.Dishes), &dishes); err == nil {
				prompt += fmt.Sprintf("- %s (%s): ", record.CreatedAt.Format("01-02 15:04"), record.MealType)

				// 添加菜品信息
				for j, dish := range dishes {
					if j > 0 {
						prompt += "、"
					}
					prompt += dish
				}
				prompt += "\n"
			}
		}
	} else {
		prompt += "\n用户暂无饮食记录，将提供通用健康推荐。\n"
	}

	prompt += `\n请根据以上信息，提供个性化的饮食推荐。要求：

1. 推荐3-5道健康菜品，包含菜品名称、类型、推荐理由、卡路里、健康评分
2. 营养分析：总卡路里、蛋白质、碳水化合物、脂肪、膳食纤维
3. 健康评分（0-100分）
4. 3-5条个性化健康建议

**严格要求：你必须只返回纯JSON数据，不能有任何偏差！具体要求：
1. 只返回JSON，不能有任何解释文字
2. 绝对不能使用markdown代码块（不要用代码块包围）
3. 不能有任何多余的空格或换行
4. 必须严格按照以下JSON格式返回：

{
  "recommendations": [
    {
      "id": 1,
      "name": "菜品名称",
      "type": "菜品类型",
      "reason": "推荐理由",
      "calories": 卡路里数值,
      "health_score": 健康评分
    }
  ],
  "nutrition": {
    "total_calories": 总卡路里,
    "protein": 蛋白质,
    "carbs": 碳水化合物,
    "fat": 脂肪,
    "fiber": 膳食纤维
  },
  "health_score": 整体健康评分,
  "tips": ["建议1", "建议2", "建议3"]
}`

	return prompt
}

// parseSmartRecommendationResponse 解析智能推荐响应
func (h *AIServicesHandler) parseSmartRecommendationResponse(aiResponse string, _ models.SmartRecommendationRequest) *models.SmartRecommendationData {
	// 提取JSON
	jsonStr := h.extractJSONFromResponse(aiResponse)
	if jsonStr == "" {
		return nil
	}

	// 验证JSON格式
	if !h.isValidJSON(jsonStr) {
		// 尝试修复常见的JSON错误
		jsonStr = h.fixCommonJSONErrors(jsonStr)
		if !h.isValidJSON(jsonStr) {
			return nil
		}
	}

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("JSON解析失败: %v\n", err)
		return nil
	}

	// 构建推荐数据
	recommendationData := &models.SmartRecommendationData{
		AnalysisTime: time.Now(),
	}

	// 解析推荐菜品
	if _, ok := aiData["recommendations"].([]interface{}); ok {
		recommendationData.Recommendations = h.parseDietRecommendations(aiData)
	}

	// 解析营养信息
	if _, ok := aiData["nutrition"].(map[string]interface{}); ok {
		recommendationData.Nutrition = h.parseNutritionInfo(aiData)
	}

	// 解析健康评分
	if healthScore, ok := aiData["health_score"].(float64); ok {
		recommendationData.HealthScore = int(healthScore)
	} else if healthScore, ok := aiData["health_score"].(int); ok {
		recommendationData.HealthScore = healthScore
	}

	// 解析健康建议
	if tips, ok := aiData["tips"].([]interface{}); ok {
		recommendationData.Tips = h.parseStringArray(tips)
	}

	return recommendationData
}

// fixCommonJSONErrors 修复常见的JSON错误
func (h *AIServicesHandler) fixCommonJSONErrors(jsonStr string) string {
	// 修复数字后面跟着单位的情况，如 "40g" -> "40" 或 "40g" -> "\"40g\""
	// 匹配模式：数字后面跟着字母
	re := regexp.MustCompile(`(\d+)([a-zA-Z]+)`)
	jsonStr = re.ReplaceAllString(jsonStr, `"$1$2"`)

	// 修复其他常见的JSON错误
	// 1. 修复缺少引号的键名
	re = regexp.MustCompile(`([{,])\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*:`)
	jsonStr = re.ReplaceAllString(jsonStr, `$1"$2":`)

	// 2. 修复缺少引号的值（如果值不是数字、布尔值或null）
	re = regexp.MustCompile(`:\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*([,}])`)
	jsonStr = re.ReplaceAllString(jsonStr, `:"$1"$2`)

	return jsonStr
}

package handlers

import (
	"encoding/json"
	"fmt"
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
	promptTemplates   *utils.PromptTemplates
}

// NewAIServicesHandler 创建新的AI服务处理器
func NewAIServicesHandler(aiService *services.AIService, analysisService *services.AnalysisService, userService *services.UserService, dietRecordService *services.UserDietRecordService) *AIServicesHandler {
	return &AIServicesHandler{
		aiService:         aiService,
		analysisService:   analysisService,
		userService:       userService,
		dietRecordService: dietRecordService,
		jsonParser:        utils.NewJSONParser(),
		promptTemplates:   utils.NewPromptTemplates(),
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

// AnalyzeDiet 饮食分析（优化版）
func (h *AIServicesHandler) AnalyzeDiet(c *gin.Context) {
	var req models.DietAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 构建AI提示词
	prompt := h.buildDietAnalysisPrompt(req)

	// 获取图片数据
	imageData := ""
	if req.ImageData != "" {
		imageData = req.ImageData
	} else if req.ImageURL != "" {
		imageData = req.ImageURL
	}

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, imageData)
	if err != nil {
		// 异步记录AI调用失败日志
		go h.logAIError("diet_analysis", req.UserID, prompt, "", err)
		utils.InternalError(c, "AI分析失败: "+err.Error())
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseDietAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 异步记录AI解析失败日志
		go h.logAIError("diet_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		utils.InternalError(c, "AI分析结果解析失败，请重试")
		return
	}

	// 异步保存分析记录
	go func() {
		// 将请求和响应数据转换为JSON字符串
		requestJSON, _ := json.Marshal(req)
		responseJSON, _ := json.Marshal(analysisData)

		record := &models.AnalysisRecord{
			UserID:       req.UserID,
			Type:         "diet",
			RequestData:  string(requestJSON),
			ResponseData: string(responseJSON),
			CreatedAt:    time.Now(),
		}
		h.analysisService.CreateAnalysisRecord(record)
	}()

	utils.Success(c, analysisData, "饮食分析完成")
}

// AnalyzeTCM 中医分析
func (h *AIServicesHandler) AnalyzeTCM(c *gin.Context) {
	var req models.TCMAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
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
		// 异步记录AI调用失败日志
		go h.logAIError("tcm_analysis", req.UserID, prompt, "", err)
		utils.InternalError(c, "AI分析失败: "+err.Error())
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseTCMAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 异步记录AI解析失败日志
		go h.logAIError("tcm_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		utils.InternalError(c, "AI分析结果解析失败，请重试")
		return
	}

	// 添加调试信息
	fmt.Printf("中医分析成功: 体质类型=%s, 描述长度=%d\n", analysisData.ConstitutionType, len(analysisData.ConstitutionDesc))

	// 异步保存分析记录
	go func() {
		// 将请求和响应数据转换为JSON字符串
		requestJSON, _ := json.Marshal(req)
		responseJSON, _ := json.Marshal(analysisData)

		record := &models.AnalysisRecord{
			UserID:       req.UserID,
			Type:         "tcm",
			RequestData:  string(requestJSON),
			ResponseData: string(responseJSON),
			CreatedAt:    time.Now(),
		}
		h.analysisService.CreateAnalysisRecord(record)
	}()

	utils.Success(c, analysisData, "中医分析完成")
}

// AnalyzeHealthProfile 健康档案分析
func (h *AIServicesHandler) AnalyzeHealthProfile(c *gin.Context) {
	var req models.HealthProfileAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 构建AI提示词
	prompt := h.buildHealthProfileAnalysisPrompt(req)

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, "")
	if err != nil {
		// 异步记录AI调用失败日志
		go h.logAIError("health_profile_analysis", req.UserID, prompt, "", err)
		utils.InternalError(c, "AI分析失败: "+err.Error())
		return
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseHealthProfileAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 异步记录AI解析失败日志
		go h.logAIError("health_profile_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		utils.InternalError(c, "AI分析结果解析失败，请重试")
		return
	}

	// 异步保存分析记录
	go func() {
		// 将请求和响应数据转换为JSON字符串
		requestJSON, _ := json.Marshal(req)
		responseJSON, _ := json.Marshal(analysisData)

		record := &models.AnalysisRecord{
			UserID:       req.UserID,
			Type:         "health_profile",
			RequestData:  string(requestJSON),
			ResponseData: string(responseJSON),
			CreatedAt:    time.Now(),
		}
		h.analysisService.CreateAnalysisRecord(record)
	}()

	utils.Success(c, analysisData, "健康档案分析完成")
}

// buildDietAnalysisPrompt 构建饮食分析提示词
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

	// 根据分析模式添加相应的提示词模板
	switch req.AnalysisMode {
	case "menu":
		prompt += h.promptTemplates.DietAnalysisMenuPrompt()
	case "dishes":
		prompt += h.promptTemplates.DietAnalysisDishesPrompt()
	}

	return prompt
}

// buildTCMAnalysisPrompt 构建中医分析提示词
func (h *AIServicesHandler) buildTCMAnalysisPrompt(req models.TCMAnalysisRequest) string {
	prompt := "你是一个经验丰富的中医师，精通中医理论和体质辨识。请根据以下信息进行中医分析：\n\n"

	if req.BodyPart != "" {
		prompt += "身体部位：" + req.BodyPart + "\n"
	}

	if req.ImageData != "" || req.ImageURL != "" {
		prompt += "用户上传了身体部位图片，请分析图片特征并结合症状进行综合判断。\n"
		prompt += "注意：即使图片分析有困难，也要基于其他信息提供基本的中医分析。\n"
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

	prompt += h.promptTemplates.TCMAnalysisPrompt()

	return prompt
}

// buildHealthProfileAnalysisPrompt 构建健康档案分析提示词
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

	prompt += h.promptTemplates.HealthProfileAnalysisPrompt()

	return prompt
}

// parseDietAnalysisResponse 解析饮食分析AI响应（改进版）
func (h *AIServicesHandler) parseDietAnalysisResponse(aiResponse string, req models.DietAnalysisRequest) *models.DietAnalysisData {
	fmt.Printf("开始解析饮食分析AI响应...\n")
	fmt.Printf("AI原始响应长度: %d\n", len(aiResponse))

	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("饮食分析JSON提取失败: %v\n", err)
		fmt.Printf("AI原始响应: %s\n", aiResponse)
		// 如果JSON提取失败，返回默认数据而不是nil
		return h.createDefaultDietAnalysisData(req)
	}

	fmt.Printf("提取的JSON数据: %s\n", jsonStr)

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("饮食分析JSON解析失败: %v\n", err)
		fmt.Printf("JSON字符串: %s\n", jsonStr)
		// 如果JSON解析失败，返回默认数据而不是nil
		return h.createDefaultDietAnalysisData(req)
	}

	fmt.Printf("解析的AI数据结构: %+v\n", aiData)

	// 提取数据
	recommendations := h.parseDietRecommendations(aiData)
	nutrition := h.parseNutritionInfo(aiData)
	fmt.Printf("解析的营养信息: %+v\n", nutrition)
	healthScore := getFloat(aiData, "health_score", 0)

	// 如果健康评分为0，设置默认值
	if healthScore == 0 {
		healthScore = 75.0 // 设置默认健康评分
		fmt.Printf("饮食分析：健康评分无效，使用默认值75\n")
	} else {
		fmt.Printf("饮食分析：健康评分 = %.0f\n", healthScore)
	}

	// 如果没有推荐数据，生成更合适的默认推荐
	if len(recommendations) == 0 {
		fmt.Printf("饮食分析：没有有效的推荐数据，生成默认推荐\n")
		recommendations = h.createDefaultRecommendations(req.MealType)
	}

	// 解析菜品分析数据（菜品分析模式）
	var dishAnalysis []models.DishAnalysis
	if dishAnalysisData, ok := aiData["dish_analysis"].([]interface{}); ok {
		fmt.Printf("找到菜品分析数据，共%d个菜品\n", len(dishAnalysisData))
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
				fmt.Printf("菜品分析%d: %s, 热量=%d, 推荐分数=%d\n", i+1, dishItem.Name, dishItem.Calories, dishItem.RecommendationScore)
			}
		}
	} else {
		fmt.Printf("未找到菜品分析数据\n")
	}

	// 解析下一餐推荐
	nextMealRecommendation := getString(aiData, "next_meal_recommendation", "")
	if nextMealRecommendation == "" {
		fmt.Printf("未找到下一餐推荐，使用默认值\n")
		nextMealRecommendation = "建议下一餐选择清淡的蔬菜类菜品"
	} else {
		fmt.Printf("解析到下一餐推荐: %s\n", nextMealRecommendation)
	}

	// 安全解析tips数组
	var tips []string
	if tipsData, ok := aiData["tips"]; ok {
		if tipsArray, ok := tipsData.([]interface{}); ok {
			tips = h.parseStringArray(tipsArray)
			fmt.Printf("解析到%d条健康建议\n", len(tips))
			for i, tip := range tips {
				fmt.Printf("  建议%d: %s\n", i+1, tip)
			}
		} else {
			fmt.Printf("tips字段格式错误，不是数组\n")
		}
	} else {
		fmt.Printf("未找到tips字段\n")
	}

	// 如果没有tips，提供默认建议
	if len(tips) == 0 {
		fmt.Printf("没有健康建议，使用默认建议\n")
		tips = []string{
			"建议多喝水，保持身体水分",
			"增加蔬菜水果摄入，补充维生素",
			"控制盐分和油脂摄入，保持饮食清淡",
			"规律作息，保证充足睡眠",
		}
	}

	fmt.Printf("最终解析结果: 推荐菜品=%d个, 菜品分析=%d个, 健康建议=%d条, 下一餐推荐=%s\n",
		len(recommendations), len(dishAnalysis), len(tips), nextMealRecommendation)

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

// createDefaultDietAnalysisData 创建默认的饮食分析数据
func (h *AIServicesHandler) createDefaultDietAnalysisData(req models.DietAnalysisRequest) *models.DietAnalysisData {
	// 根据用餐类型提供个性化的默认建议
	var tips []string
	var nextMealRecommendation string

	switch req.MealType {
	case "breakfast":
		tips = []string{
			"早餐营养均衡，建议搭配水果",
			"蛋白质摄入充足，有助于上午精力充沛",
			"注意补充维生素C，增强免疫力",
		}
		nextMealRecommendation = "建议午餐选择富含蛋白质的菜品，如瘦肉、鱼类，搭配绿叶蔬菜"
	case "lunch":
		tips = []string{
			"午餐营养搭配合理，注意细嚼慢咽",
			"蔬菜摄入良好，有助于消化",
			"建议下午适当运动，促进新陈代谢",
		}
		nextMealRecommendation = "建议晚餐选择清淡易消化的菜品，如蒸蛋羹、小米粥，避免油腻"
	case "dinner":
		tips = []string{
			"晚餐营养适中，避免过量进食",
			"蛋白质摄入合理，有助于夜间修复",
			"建议饭后散步，促进消化",
		}
		nextMealRecommendation = "建议明天早餐选择富含碳水化合物的食物，如燕麦粥、全麦面包"
	default:
		tips = []string{
			"建议多喝水，保持身体水分",
			"增加蔬菜水果摄入，补充维生素",
			"控制盐分和油脂摄入，保持饮食清淡",
		}
		nextMealRecommendation = "建议下一餐选择清淡的蔬菜类菜品"
	}

	return &models.DietAnalysisData{
		Recommendations:        h.createDefaultRecommendations(req.MealType),
		DishAnalysis:           []models.DishAnalysis{},
		NextMealRecommendation: nextMealRecommendation,
		Nutrition: models.NutritionInfo{
			TotalCalories: 600,
			Protein:       25,
			Carbs:         80,
			Fat:           15,
			Fiber:         8,
		},
		HealthScore:  75,
		Tips:         tips,
		AnalysisTime: time.Now(),
	}
}

// getString 安全获取字符串值
func getString(m map[string]interface{}, key, defaultValue string) string {
	if value, ok := m[key].(string); ok {
		return value
	}
	return defaultValue
}

// createDefaultRecommendations 根据用餐类型创建默认推荐
func (h *AIServicesHandler) createDefaultRecommendations(mealType string) []models.DietRecommendation {
	var recommendations []models.DietRecommendation

	switch mealType {
	case "breakfast":
		recommendations = []models.DietRecommendation{
			{
				ID:          1,
				Name:        "燕麦粥",
				Type:        "主食",
				Reason:      "富含膳食纤维，有助于消化",
				Calories:    150,
				Protein:     5,
				Carbs:       25,
				Fat:         3,
				HealthScore: 90,
				Ingredients: []string{"燕麦", "牛奶", "蜂蜜"},
			},
			{
				ID:          2,
				Name:        "水煮蛋",
				Type:        "蛋白质",
				Reason:      "优质蛋白质来源，营养丰富",
				Calories:    70,
				Protein:     6,
				Carbs:       1,
				Fat:         5,
				HealthScore: 85,
				Ingredients: []string{"鸡蛋"},
			},
			{
				ID:          3,
				Name:        "新鲜水果",
				Type:        "维生素",
				Reason:      "补充维生素和矿物质",
				Calories:    80,
				Protein:     1,
				Carbs:       20,
				Fat:         0,
				HealthScore: 95,
				Ingredients: []string{"苹果", "香蕉"},
			},
		}
	case "lunch":
		recommendations = []models.DietRecommendation{
			{
				ID:          1,
				Name:        "清蒸鲈鱼",
				Type:        "荤菜",
				Reason:      "富含优质蛋白质，脂肪含量低",
				Calories:    200,
				Protein:     25,
				Carbs:       5,
				Fat:         8,
				HealthScore: 85,
				Ingredients: []string{"鲈鱼", "姜丝", "葱丝"},
			},
			{
				ID:          2,
				Name:        "西兰花",
				Type:        "蔬菜",
				Reason:      "富含维生素C和膳食纤维",
				Calories:    55,
				Protein:     4,
				Carbs:       10,
				Fat:         1,
				HealthScore: 95,
				Ingredients: []string{"西兰花", "蒜末"},
			},
			{
				ID:          3,
				Name:        "糙米饭",
				Type:        "主食",
				Reason:      "富含B族维生素和膳食纤维",
				Calories:    110,
				Protein:     2,
				Carbs:       25,
				Fat:         1,
				HealthScore: 80,
				Ingredients: []string{"糙米"},
			},
		}
	case "dinner":
		recommendations = []models.DietRecommendation{
			{
				ID:          1,
				Name:        "蒸蛋羹",
				Type:        "蛋白质",
				Reason:      "易消化，营养丰富",
				Calories:    120,
				Protein:     8,
				Carbs:       2,
				Fat:         8,
				HealthScore: 88,
				Ingredients: []string{"鸡蛋", "葱花"},
			},
			{
				ID:          2,
				Name:        "清炒小白菜",
				Type:        "蔬菜",
				Reason:      "富含维生素和矿物质",
				Calories:    45,
				Protein:     3,
				Carbs:       8,
				Fat:         1,
				HealthScore: 92,
				Ingredients: []string{"小白菜", "蒜末"},
			},
			{
				ID:          3,
				Name:        "小米粥",
				Type:        "主食",
				Reason:      "养胃易消化，适合晚餐",
				Calories:    100,
				Protein:     3,
				Carbs:       20,
				Fat:         1,
				HealthScore: 85,
				Ingredients: []string{"小米", "红枣"},
			},
		}
	default:
		recommendations = []models.DietRecommendation{
			{
				ID:          1,
				Name:        "健康饮食建议",
				Type:        "建议",
				Reason:      "基于您的饮食情况提供的健康建议",
				Calories:    200,
				Protein:     10,
				Carbs:       30,
				Fat:         5,
				HealthScore: 75,
				Ingredients: []string{},
			},
		}
	}

	return recommendations
}

// parseTCMAnalysisResponse 解析中医分析AI响应（改进版）
func (h *AIServicesHandler) parseTCMAnalysisResponse(aiResponse string, _ models.TCMAnalysisRequest) *models.TCMAnalysisData {
	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("中医分析JSON提取失败: %v\n", err)
		return nil
	}

	fmt.Printf("中医分析提取的JSON: %s\n", jsonStr)

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("中医分析JSON解析失败: %v\n", err)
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
				constitutionType = getString(aiData, "type", "")
				if constitutionType == "" {
					// 如果还是没有找到，使用默认值
					constitutionType = "未识别体质类型"
					fmt.Printf("中医分析：体质类型未找到，使用默认值\n")
				}
			}
		}
	}

	constitutionDesc := getString(aiData, "constitution_desc", "")
	if constitutionDesc == "" {
		constitutionDesc = getString(aiData, "constitutionDesc", "")
		if constitutionDesc == "" {
			constitutionDesc = getString(aiData, "体质描述", "")
			if constitutionDesc == "" {
				constitutionDesc = getString(aiData, "description", "")
				if constitutionDesc == "" {
					constitutionDesc = getString(aiData, "desc", "")
					if constitutionDesc == "" {
						// 如果还是没有找到，使用默认值
						constitutionDesc = "请提供更多症状信息以获得更准确的分析"
						fmt.Printf("中医分析：体质描述未找到，使用默认值\n")
					}
				}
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
	// 如果还是为空，尝试lifestyle_suggestions字段
	if len(healthTips) == 0 {
		if lifestyleData, ok := aiData["lifestyle_suggestions"]; ok {
			if lifestyleStr, ok := lifestyleData.(string); ok && lifestyleStr != "" {
				healthTips = []string{lifestyleStr}
			}
		}
	}
	// 如果还是为空，提供默认的调理建议
	if len(healthTips) == 0 {
		healthTips = []string{
			"保持规律作息，早睡早起",
			"适量运动，增强体质",
			"饮食清淡，避免辛辣刺激",
			"保持心情愉悦，避免过度劳累",
		}
		fmt.Printf("中医分析：使用默认调理建议\n")
	}

	lifestyleAdvice := getString(aiData, "lifestyle_advice", "")
	if lifestyleAdvice == "" {
		lifestyleAdvice = getString(aiData, "lifestyleAdvice", "")
		if lifestyleAdvice == "" {
			lifestyleAdvice = getString(aiData, "生活方式建议", "")
		}
	}

	fmt.Printf("中医分析解析完成: 体质类型=%s, 健康建议数量=%d\n", constitutionType, len(healthTips))

	// 确保至少有一些基本数据
	if constitutionType == "未识别体质类型" && constitutionDesc == "请提供更多症状信息以获得更准确的分析" {
		// 如果都是默认值，尝试从AI响应中提取一些有用的信息
		if len(aiResponse) > 100 {
			// 从原始响应中提取一些信息作为体质描述
			constitutionDesc = "基于您提供的信息，建议您咨询专业中医师进行详细诊断。"
		}
	}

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
		fmt.Printf("健康档案分析JSON提取失败: %v\n", err)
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
		fmt.Printf("健康档案分析：健康评分解析失败\n")
		return nil
	}

	scoreLevel := getString(aiData, "score_level", "")
	if scoreLevel == "" {
		fmt.Printf("健康档案分析：评分等级解析失败\n")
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

// AnalyzeVideo 视频/图片分析（改进版）
func (h *AIServicesHandler) AnalyzeVideo(c *gin.Context) {
	var req models.VideoAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	// 添加调试信息
	fmt.Printf("收到视频分析请求: UserID=%s, 分析类型=%s\n", req.UserID, req.AnalysisType)

	// 构建AI提示词
	prompt := h.buildVideoAnalysisPrompt(req)

	// 获取图片或视频数据
	mediaData := ""
	isVideo := false

	if req.ImageData != "" {
		mediaData = req.ImageData
		isVideo = false
		fmt.Printf("使用图片数据进行分析\n")
	} else if req.VideoData != "" {
		mediaData = req.VideoData
		isVideo = true
		fmt.Printf("使用视频数据进行分析\n")
	} else if req.VideoURL != "" {
		mediaData = req.VideoURL
		isVideo = true
		fmt.Printf("使用视频URL进行分析\n")
	}

	// 验证是否有媒体数据
	if mediaData == "" {
		utils.BadRequest(c, "请上传运动图片或视频进行分析")
		return
	}

	// 根据媒体类型选择不同的AI方法
	var aiResponse string
	var err error

	if isVideo {
		// 视频分析使用统一模型
		fmt.Printf("调用视频分析API（使用统一模型）\n")
		aiResponse, err = h.aiService.GenerateVideoAnalysisResponse(prompt, []string{}, mediaData)
	} else {
		// 图片分析使用统一模型
		fmt.Printf("调用图片分析API（使用统一模型）\n")
		aiResponse, err = h.aiService.GenerateResponse(prompt, []string{}, mediaData)
	}

	if err != nil {
		// 异步记录AI调用失败日志
		go h.logAIError("video_analysis", req.UserID, prompt, "", err)
		fmt.Printf("AI分析失败: %v\n", err)
		utils.InternalError(c, "AI分析失败: "+err.Error())
		return
	}

	// 添加调试信息
	fmt.Printf("AI响应长度: %d\n", len(aiResponse))
	if len(aiResponse) > 0 {
		fmt.Printf("AI响应前100字符: %s\n", aiResponse[:min(100, len(aiResponse))])
	}

	// 解析AI响应并生成结构化数据
	analysisData := h.parseVideoAnalysisResponse(aiResponse, req)
	if analysisData == nil {
		// 异步记录AI解析失败日志
		go h.logAIError("video_analysis", req.UserID, prompt, aiResponse, fmt.Errorf("AI分析结果解析失败"))
		fmt.Printf("AI分析结果解析失败\n")
		utils.InternalError(c, "AI分析结果解析失败，请重试")
		return
	}

	// 添加调试信息
	fmt.Printf("视频分析成功: 动作名称=%s, 评分=%d\n", analysisData.ActionName, analysisData.OverallScore)

	// 异步保存分析记录
	go func() {
		// 将请求和响应数据转换为JSON字符串
		requestJSON, _ := json.Marshal(req)
		responseJSON, _ := json.Marshal(analysisData)

		record := &models.AnalysisRecord{
			UserID:       req.UserID,
			Type:         "video",
			RequestData:  string(requestJSON),
			ResponseData: string(responseJSON),
			CreatedAt:    time.Now(),
		}
		h.analysisService.CreateAnalysisRecord(record)
	}()

	utils.Success(c, analysisData, "视频分析完成")
}

// buildVideoAnalysisPrompt 构建视频/图片分析提示词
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

	prompt += h.promptTemplates.VideoAnalysisPrompt()

	// 如果是图片，添加特殊说明
	if isImage {
		prompt += "\n\n注意：由于是图片分析，请专注于当前姿势的静态分析，不需要区分时间点。"
	}

	return prompt
}

// parseVideoAnalysisResponse 解析视频分析响应（改进版）
func (h *AIServicesHandler) parseVideoAnalysisResponse(aiResponse string, _ models.VideoAnalysisRequest) *models.VideoAnalysisData {
	// 添加调试信息
	fmt.Printf("开始解析视频分析响应，响应长度: %d\n", len(aiResponse))
	fmt.Printf("AI响应内容: %s\n", aiResponse[:min(500, len(aiResponse))])

	// 尝试从AI响应中提取JSON数据
	jsonStr, err := h.jsonParser.ExtractJSONFromResponse(aiResponse)
	if err != nil {
		fmt.Printf("视频分析JSON提取失败: %v\n", err)
		fmt.Printf("原始响应: %s\n", aiResponse)

		// 如果JSON提取失败，尝试手动解析响应
		return h.parseVideoAnalysisFromText(aiResponse)
	}

	fmt.Printf("视频分析提取的JSON: %s\n", jsonStr)

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("视频分析JSON解析失败: %v\n", err)
		// 尝试修复JSON格式
		fixedJSON := h.fixCommonJSONErrors(jsonStr)
		if err := json.Unmarshal([]byte(fixedJSON), &aiData); err != nil {
			fmt.Printf("修复后JSON仍然解析失败: %v\n", err)
			// 如果JSON解析完全失败，尝试从文本中解析
			return h.parseVideoAnalysisFromText(aiResponse)
		}
		fmt.Printf("JSON修复成功，继续解析\n")
	}

	// 提取数据
	actionName := getString(aiData, "action_name", "")
	if actionName == "" {
		// 尝试其他可能的字段名
		actionName = getString(aiData, "actionName", "")
		if actionName == "" {
			actionName = getString(aiData, "运动动作", "")
			if actionName == "" {
				actionName = getString(aiData, "exercise_name", "")
				if actionName == "" {
					// 如果还是没有找到，使用默认值
					actionName = "运动动作分析"
					fmt.Printf("视频分析：动作名称未找到，使用默认值\n")
				}
			}
		}
	}

	overallScore := getFloat(aiData, "overall_score", 0)
	if overallScore == 0 {
		overallScore = getFloat(aiData, "overallScore", 0)
		if overallScore == 0 {
			overallScore = getFloat(aiData, "score", 0)
			if overallScore == 0 {
				// 如果还是没有找到，使用默认值
				overallScore = 75.0
				fmt.Printf("视频分析：整体评分未找到，使用默认值75分\n")
			}
		}
	}

	scoreLevel := getString(aiData, "score_level", "")
	if scoreLevel == "" {
		scoreLevel = getString(aiData, "scoreLevel", "")
		if scoreLevel == "" {
			scoreLevel = "良好"
		}
	}

	analysisResult := getString(aiData, "analysis_result", "")
	if analysisResult == "" {
		analysisResult = getString(aiData, "analysisResult", "")
		if analysisResult == "" {
			analysisResult = getString(aiData, "result", "")
			if analysisResult == "" {
				analysisResult = "运动姿势分析完成，建议注意动作标准性。"
			}
		}
	}

	// 解析姿势分析
	var postureAnalysis []models.PostureAnalysis
	if postureData, ok := aiData["posture_analysis"].([]interface{}); ok {
		postureAnalysis = h.parsePostureAnalysisArray(postureData)
	} else if postureData, ok := aiData["postureAnalysis"].([]interface{}); ok {
		postureAnalysis = h.parsePostureAnalysisArray(postureData)
	}

	// 解析动作建议
	var movementTips []string
	if tipsData, ok := aiData["movement_tips"].([]interface{}); ok {
		movementTips = h.parseStringArray(tipsData)
	} else if tipsData, ok := aiData["movementTips"].([]interface{}); ok {
		movementTips = h.parseStringArray(tipsData)
	} else if tipsData, ok := aiData["tips"].([]interface{}); ok {
		movementTips = h.parseStringArray(tipsData)
	}

	// 解析安全警告
	var safetyWarnings []string
	if warningsData, ok := aiData["safety_warnings"].([]interface{}); ok {
		safetyWarnings = h.parseStringArray(warningsData)
	} else if warningsData, ok := aiData["safetyWarnings"].([]interface{}); ok {
		safetyWarnings = h.parseStringArray(warningsData)
	} else if warningsData, ok := aiData["warnings"].([]interface{}); ok {
		safetyWarnings = h.parseStringArray(warningsData)
	}

	// 解析训练计划
	var exercisePlan models.VideoExercisePlan
	if planData, ok := aiData["exercise_plan"].(map[string]interface{}); ok {
		exercisePlan = h.parseExercisePlan(planData)
	} else if planData, ok := aiData["exercisePlan"].(map[string]interface{}); ok {
		exercisePlan = h.parseExercisePlan(planData)
	} else if planData, ok := aiData["plan"].(map[string]interface{}); ok {
		exercisePlan = h.parseExercisePlan(planData)
	} else {
		// 如果没有训练计划数据，使用默认值
		exercisePlan = models.VideoExercisePlan{
			Duration:     "30分钟",
			Frequency:    "每周3-4次",
			Tips:         []string{"循序渐进", "注意安全", "保持正确姿势"},
			Alternatives: []string{"步行", "游泳", "瑜伽"},
			Equipment:    []string{"无特殊要求"},
		}
		fmt.Printf("视频分析：训练计划数据缺失，使用默认值\n")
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

// parseVideoAnalysisFromText 从文本响应中解析视频分析结果（备用方案）
func (h *AIServicesHandler) parseVideoAnalysisFromText(aiResponse string) *models.VideoAnalysisData {
	fmt.Printf("使用文本解析备用方案\n")

	// 从文本中提取关键信息
	actionName := "运动动作分析"
	analysisResult := aiResponse
	if len(analysisResult) > 200 {
		analysisResult = analysisResult[:200] + "..."
	}

	// 根据响应内容判断评分
	overallScore := 75.0
	scoreLevel := "良好"

	if strings.Contains(strings.ToLower(aiResponse), "优秀") || strings.Contains(strings.ToLower(aiResponse), "很好") {
		overallScore = 90.0
		scoreLevel = "优秀"
	} else if strings.Contains(strings.ToLower(aiResponse), "良好") || strings.Contains(strings.ToLower(aiResponse), "不错") {
		overallScore = 80.0
		scoreLevel = "良好"
	} else if strings.Contains(strings.ToLower(aiResponse), "一般") || strings.Contains(strings.ToLower(aiResponse), "需要改进") {
		overallScore = 60.0
		scoreLevel = "一般"
	} else if strings.Contains(strings.ToLower(aiResponse), "差") || strings.Contains(strings.ToLower(aiResponse), "问题") {
		overallScore = 40.0
		scoreLevel = "需要改进"
	}

	// 提取动作名称
	if strings.Contains(aiResponse, "深蹲") {
		actionName = "深蹲"
	} else if strings.Contains(aiResponse, "俯卧撑") {
		actionName = "俯卧撑"
	} else if strings.Contains(aiResponse, "平板支撑") {
		actionName = "平板支撑"
	} else if strings.Contains(aiResponse, "跑步") {
		actionName = "跑步"
	} else if strings.Contains(aiResponse, "瑜伽") {
		actionName = "瑜伽"
	} else if strings.Contains(aiResponse, "举重") {
		actionName = "举重"
	}

	// 生成默认的建议
	movementTips := []string{"保持正确姿势", "注意呼吸节奏", "循序渐进训练"}
	safetyWarnings := []string{"如有不适请立即停止", "建议在专业指导下进行"}

	return &models.VideoAnalysisData{
		ActionName:      actionName,
		OverallScore:    int(overallScore),
		ScoreLevel:      scoreLevel,
		AnalysisResult:  analysisResult,
		PostureAnalysis: []models.PostureAnalysis{},
		MovementTips:    movementTips,
		SafetyWarnings:  safetyWarnings,
		ExercisePlan: models.VideoExercisePlan{
			Duration:     "30分钟",
			Frequency:    "每周3-4次",
			Tips:         []string{"循序渐进", "注意安全", "保持正确姿势"},
			Alternatives: []string{"步行", "游泳", "瑜伽"},
			Equipment:    []string{"无特殊要求"},
		},
		AnalysisTime: time.Now(),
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
		// 解析训练时长
		if duration, ok := plan["duration"].(string); ok {
			exercisePlan.Duration = duration
		} else if duration, ok := plan["Duration"].(string); ok {
			exercisePlan.Duration = duration
		} else {
			exercisePlan.Duration = "30分钟"
		}

		// 解析训练频率
		if frequency, ok := plan["frequency"].(string); ok {
			exercisePlan.Frequency = frequency
		} else if frequency, ok := plan["Frequency"].(string); ok {
			exercisePlan.Frequency = frequency
		} else {
			exercisePlan.Frequency = "每周3-4次"
		}

		// 解析训练建议
		if tips, ok := plan["tips"].([]interface{}); ok {
			exercisePlan.Tips = h.parseStringArray(tips)
		} else if tips, ok := plan["Tips"].([]interface{}); ok {
			exercisePlan.Tips = h.parseStringArray(tips)
		} else if tips, ok := plan["recommendations"].([]interface{}); ok {
			exercisePlan.Tips = h.parseStringArray(tips)
		} else {
			exercisePlan.Tips = []string{"循序渐进", "注意安全", "保持正确姿势"}
		}

		// 解析替代动作
		if alternatives, ok := plan["alternatives"].([]interface{}); ok {
			exercisePlan.Alternatives = h.parseStringArray(alternatives)
		} else if alternatives, ok := plan["Alternatives"].([]interface{}); ok {
			exercisePlan.Alternatives = h.parseStringArray(alternatives)
		} else {
			exercisePlan.Alternatives = []string{"步行", "游泳", "瑜伽"}
		}

		// 解析需要的器材
		if equipment, ok := plan["equipment"].([]interface{}); ok {
			exercisePlan.Equipment = h.parseStringArray(equipment)
		} else if equipment, ok := plan["Equipment"].([]interface{}); ok {
			exercisePlan.Equipment = h.parseStringArray(equipment)
		} else {
			exercisePlan.Equipment = []string{"无特殊要求"}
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
		utils.ValidationError(c, err)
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
		utils.InternalError(c, "保存分析记录失败: "+err.Error())
		return
	}

	utils.Success(c, record, "分析记录保存成功")
}

// GetAnalysisRecords 获取用户的分析记录
func (h *AIServicesHandler) GetAnalysisRecords(c *gin.Context) {
	userID := c.Query("user_id")
	analysisType := c.Query("type")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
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
		utils.InternalError(c, "获取分析记录失败: "+err.Error())
		return
	}

	response := gin.H{
		"records": records,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	}
	utils.Success(c, response, "获取分析记录成功")
}

// DeleteAnalysisRecord 删除分析记录
func (h *AIServicesHandler) DeleteAnalysisRecord(c *gin.Context) {
	recordID := c.Param("id")
	if recordID == "" {
		utils.BadRequest(c, "记录ID不能为空")
		return
	}

	err := h.analysisService.DeleteAnalysisRecord(recordID)
	if err != nil {
		utils.InternalError(c, "删除分析记录失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "分析记录删除成功")
}

// ClearUserAnalysisRecords 清空用户分析记录
func (h *AIServicesHandler) ClearUserAnalysisRecords(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	err := h.analysisService.DeleteUserAnalysisRecords(userID)
	if err != nil {
		utils.InternalError(c, "清空分析记录失败: "+err.Error())
		return
	}

	utils.Success(c, nil, "用户分析记录清空成功")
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

				// 解析数值 - 确保解析所有营养数据
				if calories, ok := recMap["calories"].(float64); ok {
					recommendation.Calories = int(calories)
				}
				if protein, ok := recMap["protein"].(float64); ok {
					recommendation.Protein = int(protein)
				}
				if carbs, ok := recMap["carbs"].(float64); ok {
					recommendation.Carbs = int(carbs)
				}
				if fat, ok := recMap["fat"].(float64); ok {
					recommendation.Fat = int(fat)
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

	// 添加调试日志
	if len(recommendations) > 0 {
		fmt.Printf("解析到%d个推荐菜品:\n", len(recommendations))
		for i, rec := range recommendations {
			fmt.Printf("  菜品%d: %s, 热量=%d, 蛋白质=%d, 碳水=%d, 脂肪=%d, 健康评分=%d\n",
				i+1, rec.Name, rec.Calories, rec.Protein, rec.Carbs, rec.Fat, rec.HealthScore)
		}
	} else {
		fmt.Printf("未解析到任何推荐菜品\n")
	}

	return recommendations
}

// parseNutritionInfo 解析营养信息
func (h *AIServicesHandler) parseNutritionInfo(aiData map[string]interface{}) models.NutritionInfo {
	nutrition := models.NutritionInfo{}

	// 尝试从nutrition字段获取数据
	if nutritionData, ok := aiData["nutrition"].(map[string]interface{}); ok {
		nutrition.TotalCalories = int(getFloat(nutritionData, "total_calories", 0))
		nutrition.Protein = int(getFloat(nutritionData, "protein", 0))
		nutrition.Carbs = int(getFloat(nutritionData, "carbs", 0))
		nutrition.Fat = int(getFloat(nutritionData, "fat", 0))
		// 兼容fiber和fibers两种字段名
		if fiber := getFloat(nutritionData, "fiber", 0); fiber > 0 {
			nutrition.Fiber = int(fiber)
		} else if fibers := getFloat(nutritionData, "fibers", 0); fibers > 0 {
			nutrition.Fiber = int(fibers)
		}
	} else {
		// 如果nutrition字段不存在，尝试从根级别获取营养数据
		nutrition.TotalCalories = int(getFloat(aiData, "total_calories", 0))
		nutrition.Protein = int(getFloat(aiData, "protein", 0))
		nutrition.Carbs = int(getFloat(aiData, "carbs", 0))
		nutrition.Fat = int(getFloat(aiData, "fat", 0))
		if fiber := getFloat(aiData, "fiber", 0); fiber > 0 {
			nutrition.Fiber = int(fiber)
		} else if fibers := getFloat(aiData, "fibers", 0); fibers > 0 {
			nutrition.Fiber = int(fibers)
		}
	}

	// 如果营养数据为0或不存在，从推荐菜品中计算总营养
	if nutrition.TotalCalories == 0 && nutrition.Protein == 0 && nutrition.Carbs == 0 && nutrition.Fat == 0 {
		fmt.Printf("营养数据为空，从推荐菜品中计算...\n")

		// 首先尝试从recommendations字段计算
		if recommendations, ok := aiData["recommendations"].([]interface{}); ok {
			fmt.Printf("找到%d个推荐菜品，开始计算营养...\n", len(recommendations))
			for i, rec := range recommendations {
				if recMap, ok := rec.(map[string]interface{}); ok {
					calories := int(getFloat(recMap, "calories", 0))
					protein := int(getFloat(recMap, "protein", 0))
					carbs := int(getFloat(recMap, "carbs", 0))
					fat := int(getFloat(recMap, "fat", 0))

					nutrition.TotalCalories += calories
					nutrition.Protein += protein
					nutrition.Carbs += carbs
					nutrition.Fat += fat

					fmt.Printf("菜品%d: 热量=%d, 蛋白质=%d, 碳水=%d, 脂肪=%d\n",
						i+1, calories, protein, carbs, fat)
				}
			}
		}

		// 如果还是没有数据，尝试从dish_analysis字段计算
		if nutrition.TotalCalories == 0 && nutrition.Protein == 0 && nutrition.Carbs == 0 && nutrition.Fat == 0 {
			if dishAnalysis, ok := aiData["dish_analysis"].([]interface{}); ok {
				fmt.Printf("找到%d个菜品分析，开始计算营养...\n", len(dishAnalysis))
				for i, dish := range dishAnalysis {
					if dishMap, ok := dish.(map[string]interface{}); ok {
						calories := int(getFloat(dishMap, "calories", 0))
						protein := int(getFloat(dishMap, "protein", 0))
						carbs := int(getFloat(dishMap, "carbs", 0))
						fat := int(getFloat(dishMap, "fat", 0))

						nutrition.TotalCalories += calories
						nutrition.Protein += protein
						nutrition.Carbs += carbs
						nutrition.Fat += fat

						fmt.Printf("菜品分析%d: 热量=%d, 蛋白质=%d, 碳水=%d, 脂肪=%d\n",
							i+1, calories, protein, carbs, fat)
					}
				}
			}
		}
	}

	// 如果营养数据仍然为0，设置合理的默认值（但这种情况应该很少见）
	if nutrition.TotalCalories == 0 {
		nutrition.TotalCalories = 600 // 默认热量
		fmt.Printf("营养计算失败，使用默认热量: %d\n", nutrition.TotalCalories)
	}
	if nutrition.Protein == 0 {
		nutrition.Protein = 25 // 默认蛋白质
		fmt.Printf("营养计算失败，使用默认蛋白质: %d\n", nutrition.Protein)
	}
	if nutrition.Carbs == 0 {
		nutrition.Carbs = 80 // 默认碳水化合物
		fmt.Printf("营养计算失败，使用默认碳水: %d\n", nutrition.Carbs)
	}
	if nutrition.Fat == 0 {
		nutrition.Fat = 15 // 默认脂肪
		fmt.Printf("营养计算失败，使用默认脂肪: %d\n", nutrition.Fat)
	}
	if nutrition.Fiber == 0 {
		nutrition.Fiber = 8 // 默认膳食纤维
		fmt.Printf("营养计算失败，使用默认膳食纤维: %d\n", nutrition.Fiber)
	}

	fmt.Printf("最终营养计算结果: 热量=%d, 蛋白质=%d, 碳水=%d, 脂肪=%d, 膳食纤维=%d\n",
		nutrition.TotalCalories, nutrition.Protein, nutrition.Carbs, nutrition.Fat, nutrition.Fiber)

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
		utils.ValidationError(c, err)
		return
	}

	// 获取用户最近三天的饮食记录
	dietRecords, err := h.dietRecordService.GetRecentDietRecords(req.UserID, 3)
	if err != nil {
		utils.InternalError(c, "获取饮食记录失败: "+err.Error())
		return
	}

	// 构建AI提示词
	prompt := h.buildSmartRecommendationPrompt(req, dietRecords)

	// 调用AI服务
	aiResponse, err := h.aiService.GenerateResponse(prompt, []string{}, "")
	if err != nil {
		// 异步记录AI调用失败日志
		go h.logAIError("smart_recommendation", req.UserID, prompt, "", err)
		utils.InternalError(c, "AI推荐失败: "+err.Error())
		return
	}

	// 解析AI响应并生成结构化数据
	recommendationData := h.parseSmartRecommendationResponse(aiResponse, req)
	if recommendationData == nil {
		// 异步记录AI解析失败日志
		go h.logAIError("smart_recommendation", req.UserID, prompt, aiResponse, fmt.Errorf("AI推荐结果解析失败"))
		utils.InternalError(c, "AI推荐结果解析失败，请重试")
		return
	}

	// 异步保存分析记录
	go func() {
		// 将请求和响应数据转换为JSON字符串
		requestJSON, _ := json.Marshal(req)
		responseJSON, _ := json.Marshal(recommendationData)

		record := &models.AnalysisRecord{
			UserID:       req.UserID,
			Type:         "smart_recommendation",
			RequestData:  string(requestJSON),
			ResponseData: string(responseJSON),
			CreatedAt:    time.Now(),
		}
		h.analysisService.CreateAnalysisRecord(record)
	}()

	utils.Success(c, recommendationData, "智能推荐完成")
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

	prompt += h.promptTemplates.SmartRecommendationPrompt()

	return prompt
}

// parseSmartRecommendationResponse 解析智能推荐响应
func (h *AIServicesHandler) parseSmartRecommendationResponse(aiResponse string, req models.SmartRecommendationRequest) *models.SmartRecommendationData {
	fmt.Printf("开始解析智能推荐AI响应...\n")
	fmt.Printf("AI原始响应长度: %d\n", len(aiResponse))

	// 提取JSON
	jsonStr := h.extractJSONFromResponse(aiResponse)
	if jsonStr == "" {
		fmt.Printf("智能推荐：无法提取JSON数据\n")
		fmt.Printf("AI原始响应: %s\n", aiResponse)
		return nil
	}

	fmt.Printf("提取的JSON数据: %s\n", jsonStr)

	// 验证JSON格式
	if !h.isValidJSON(jsonStr) {
		// 尝试修复常见的JSON错误
		jsonStr = h.fixCommonJSONErrors(jsonStr)
		if !h.isValidJSON(jsonStr) {
			fmt.Printf("智能推荐：JSON格式修复失败\n")
			return nil
		}
	}

	// 解析JSON
	var aiData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &aiData); err != nil {
		fmt.Printf("智能推荐JSON解析失败: %v\n", err)
		fmt.Printf("JSON字符串: %s\n", jsonStr)
		return nil
	}

	fmt.Printf("智能推荐解析的AI数据: %+v\n", aiData)

	// 构建推荐数据
	recommendationData := &models.SmartRecommendationData{
		AnalysisTime: time.Now(),
	}

	// 解析推荐菜品
	if _, ok := aiData["recommendations"].([]interface{}); ok {
		recommendationData.Recommendations = h.parseDietRecommendations(aiData)
		fmt.Printf("智能推荐：解析到%d个推荐菜品\n", len(recommendationData.Recommendations))
	} else {
		fmt.Printf("智能推荐：未找到recommendations字段\n")
	}

	// 解析营养信息
	if _, ok := aiData["nutrition"].(map[string]interface{}); ok {
		recommendationData.Nutrition = h.parseNutritionInfo(aiData)
		fmt.Printf("智能推荐：解析营养信息成功\n")
	} else {
		fmt.Printf("智能推荐：未找到nutrition字段，尝试从推荐菜品计算\n")
		// 如果没有nutrition字段，尝试从推荐菜品计算
		recommendationData.Nutrition = h.parseNutritionInfo(aiData)
	}

	// 解析健康评分
	if healthScore, ok := aiData["health_score"].(float64); ok {
		recommendationData.HealthScore = int(healthScore)
		fmt.Printf("智能推荐：健康评分 = %d\n", recommendationData.HealthScore)
	} else if healthScore, ok := aiData["health_score"].(int); ok {
		recommendationData.HealthScore = healthScore
		fmt.Printf("智能推荐：健康评分 = %d\n", recommendationData.HealthScore)
	} else {
		// 如果没有健康评分，根据推荐菜品计算
		if len(recommendationData.Recommendations) > 0 {
			totalScore := 0
			for _, rec := range recommendationData.Recommendations {
				totalScore += rec.HealthScore
			}
			recommendationData.HealthScore = totalScore / len(recommendationData.Recommendations)
			fmt.Printf("智能推荐：计算健康评分 = %d\n", recommendationData.HealthScore)
		} else {
			recommendationData.HealthScore = 75
			fmt.Printf("智能推荐：使用默认健康评分 = %d\n", recommendationData.HealthScore)
		}
	}

	// 解析健康建议
	if tips, ok := aiData["tips"].([]interface{}); ok {
		recommendationData.Tips = h.parseStringArray(tips)
		fmt.Printf("智能推荐：解析到%d条健康建议\n", len(recommendationData.Tips))
		for i, tip := range recommendationData.Tips {
			fmt.Printf("  建议%d: %s\n", i+1, tip)
		}
	} else {
		// 如果没有健康建议，提供默认建议
		recommendationData.Tips = []string{
			"建议多喝水，保持身体水分",
			"增加蔬菜水果摄入，补充维生素",
			"控制盐分和油脂摄入，保持饮食清淡",
		}
		fmt.Printf("智能推荐：使用默认健康建议\n")
	}

	// 解析下一餐推荐
	nextMealRecommendation := getString(aiData, "next_meal_recommendation", "")
	if nextMealRecommendation == "" {
		fmt.Printf("智能推荐：未找到下一餐推荐，使用默认值\n")
		// 根据推荐类型提供默认建议
		switch req.RecommendType {
		case "next_meal":
			nextMealRecommendation = "建议下一餐选择清淡的蔬菜类菜品"
		case "next_day":
			nextMealRecommendation = "建议明天选择营养均衡的菜品搭配"
		case "weekly":
			nextMealRecommendation = "建议本周保持多样化的饮食搭配"
		default:
			nextMealRecommendation = "建议下一餐选择清淡的蔬菜类菜品"
		}
	} else {
		fmt.Printf("智能推荐：解析到下一餐推荐: %s\n", nextMealRecommendation)
	}
	recommendationData.NextMealRecommendation = nextMealRecommendation

	fmt.Printf("智能推荐最终结果: 推荐菜品=%d个, 营养信息=%+v, 健康评分=%d, 健康建议=%d条, 下一餐推荐=%s\n",
		len(recommendationData.Recommendations),
		recommendationData.Nutrition,
		recommendationData.HealthScore,
		len(recommendationData.Tips),
		recommendationData.NextMealRecommendation)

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

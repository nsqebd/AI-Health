package models

import (
	"time"
)

// DietAnalysisRequest 饮食分析请求
type DietAnalysisRequest struct {
	UserID       string `json:"user_id" binding:"required"`
	ImageURL     string `json:"image_url,omitempty"`              // 图片URL（可选）
	ImageData    string `json:"image_data,omitempty"`             // Base64图片数据（可选）
	MealType     string `json:"meal_type" binding:"required"`     // 用餐类型：breakfast, lunch, dinner
	AnalysisMode string `json:"analysis_mode" binding:"required"` // 分析模式：menu, dishes
	DietGoal     string `json:"diet_goal,omitempty"`              // 饮食目标
	Allergies    string `json:"allergies,omitempty"`              // 过敏信息
}

// DietAnalysisResponse 饮食分析响应
type DietAnalysisResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    *DietAnalysisData `json:"data,omitempty"`
}

// DietAnalysisData 饮食分析数据
type DietAnalysisData struct {
	Recommendations        []DietRecommendation `json:"recommendations,omitempty"`          // 菜单分析结果
	DishAnalysis           []DishAnalysis       `json:"dish_analysis,omitempty"`            // 菜品分析结果
	NextMealRecommendation string               `json:"next_meal_recommendation,omitempty"` // 下一餐推荐
	Nutrition              NutritionInfo        `json:"nutrition"`
	HealthScore            int                  `json:"health_score"`
	Tips                   []string             `json:"tips"`
	AnalysisTime           time.Time            `json:"analysis_time"`
}

// DietRecommendation 饮食推荐
type DietRecommendation struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Reason      string   `json:"reason"`
	Calories    int      `json:"calories"`
	Protein     int      `json:"protein,omitempty"` // 蛋白质(g)
	Carbs       int      `json:"carbs,omitempty"`   // 碳水化合物(g)
	Fat         int      `json:"fat,omitempty"`     // 脂肪(g)
	HealthScore int      `json:"health_score"`
	Image       string   `json:"image,omitempty"`
	Ingredients []string `json:"ingredients,omitempty"`
}

// NutritionInfo 营养信息
type NutritionInfo struct {
	TotalCalories int `json:"total_calories"`
	Protein       int `json:"protein"`
	Carbs         int `json:"carbs"`
	Fat           int `json:"fat"`
	Fiber         int `json:"fiber"`
}

// DishAnalysis 菜品分析
type DishAnalysis struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	Image                string `json:"image,omitempty"`
	Calories             int    `json:"calories"`
	Protein              int    `json:"protein"`
	Carbs                int    `json:"carbs"`
	Fat                  int    `json:"fat"`
	RecommendationScore  int    `json:"recommendation_score"`  // 推荐指数 0-100
	RecommendationLevel  string `json:"recommendation_level"`  // 推荐等级：excellent, good, fair, poor
	RecommendationReason string `json:"recommendation_reason"` // 推荐理由
}

// TCMAnalysisRequest 中医分析请求
type TCMAnalysisRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	BodyPart  string `json:"body_part"`            // 身体部位（可选，默认为general）
	ImageURL  string `json:"image_url,omitempty"`  // 图片URL（可选）
	ImageData string `json:"image_data,omitempty"` // Base64图片数据（可选）
	Symptoms  string `json:"symptoms,omitempty"`   // 症状描述
	Age       int    `json:"age,omitempty"`        // 年龄
	Gender    string `json:"gender,omitempty"`     // 性别
}

// TCMAnalysisResponse 中医分析响应
type TCMAnalysisResponse struct {
	Success bool             `json:"success"`
	Message string           `json:"message"`
	Data    *TCMAnalysisData `json:"data,omitempty"`
}

// TCMAnalysisData 中医分析数据
type TCMAnalysisData struct {
	ConstitutionType    string               `json:"constitution_type"`    // 体质类型
	ConstitutionDesc    string               `json:"constitution_desc"`    // 体质描述
	BodyAnalysis        string               `json:"body_analysis"`        // 身体分析
	HerbRecommendations []HerbRecommendation `json:"herb_recommendations"` // 中药推荐
	HealthTips          []string             `json:"health_tips"`          // 健康建议
	LifestyleAdvice     string               `json:"lifestyle_advice"`     // 生活方式建议
	AnalysisTime        time.Time            `json:"analysis_time"`
}

// HerbRecommendation 中药推荐
type HerbRecommendation struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Properties  string   `json:"properties"`  // 性味
	Effects     string   `json:"effects"`     // 功效
	Usage       string   `json:"usage"`       // 用法
	Precautions []string `json:"precautions"` // 注意事项
}

// HealthProfileAnalysisRequest 健康档案分析请求
type HealthProfileAnalysisRequest struct {
	UserID            string  `json:"user_id" binding:"required"`
	Height            float64 `json:"height,omitempty"`             // 身高(cm)
	Weight            float64 `json:"weight,omitempty"`             // 体重(kg)
	Age               int     `json:"age,omitempty"`                // 年龄
	Gender            string  `json:"gender,omitempty"`             // 性别
	HealthGoal        string  `json:"health_goal,omitempty"`        // 健康目标
	ExerciseFrequency string  `json:"exercise_frequency,omitempty"` // 运动频率
	DietPreference    string  `json:"diet_preference,omitempty"`    // 饮食偏好
	MedicalHistory    string  `json:"medical_history,omitempty"`    // 病史
	Allergies         string  `json:"allergies,omitempty"`          // 过敏史
}

// HealthProfileAnalysisResponse 健康档案分析响应
type HealthProfileAnalysisResponse struct {
	Success bool                       `json:"success"`
	Message string                     `json:"message"`
	Data    *HealthProfileAnalysisData `json:"data,omitempty"`
}

// HealthProfileAnalysisData 健康档案分析数据
type HealthProfileAnalysisData struct {
	HealthScore      int             `json:"health_score"`
	ScoreLevel       string          `json:"score_level"`
	ScoreDescription string          `json:"score_description"`
	BMIAnalysis      BMIAnalysis     `json:"bmi_analysis"`
	NutritionAdvice  NutritionAdvice `json:"nutrition_advice"`
	ExercisePlan     ExercisePlan    `json:"exercise_plan"`
	LifestyleTips    []string        `json:"lifestyle_tips"`
	HealthGoals      []HealthGoal    `json:"health_goals"`
	RiskFactors      []string        `json:"risk_factors"`
	Recommendations  []string        `json:"recommendations"`
	AnalysisTime     time.Time       `json:"analysis_time"`
}

// BMIAnalysis BMI分析
type BMIAnalysis struct {
	BMI           float64 `json:"bmi"`
	BMIStatus     string  `json:"bmi_status"`
	BMIStatusDesc string  `json:"bmi_status_desc"`
	IdealWeight   float64 `json:"ideal_weight"`
	WeightToLose  float64 `json:"weight_to_lose,omitempty"`
	WeightToGain  float64 `json:"weight_to_gain,omitempty"`
}

// NutritionAdvice 营养建议
type NutritionAdvice struct {
	DailyCalories    int      `json:"daily_calories"`
	DailyWater       int      `json:"daily_water"`
	ProteinTarget    int      `json:"protein_target"`
	CarbsTarget      int      `json:"carbs_target"`
	FatTarget        int      `json:"fat_target"`
	RecommendedFoods []string `json:"recommended_foods"`
	FoodsToAvoid     []string `json:"foods_to_avoid"`
}

// ExercisePlan 运动计划
type ExercisePlan struct {
	WeeklyFrequency  string   `json:"weekly_frequency"`
	DailyDuration    string   `json:"daily_duration"`
	RecommendedTypes []string `json:"recommended_types"`
	ExerciseTips     []string `json:"exercise_tips"`
	Precautions      []string `json:"precautions"`
}

// HealthGoal 健康目标
type HealthGoal struct {
	Goal        string `json:"goal"`
	Description string `json:"description"`
	Timeline    string `json:"timeline"`
	Priority    string `json:"priority"`
}

// VideoAnalysisRequest 视频分析请求
type VideoAnalysisRequest struct {
	UserID       string `json:"user_id" binding:"required"`
	VideoURL     string `json:"video_url,omitempty"`     // 视频URL（可选）
	VideoData    string `json:"video_data,omitempty"`    // Base64视频数据（可选）
	ImageData    string `json:"image_data,omitempty"`    // Base64图片数据（可选）
	AnalysisType string `json:"analysis_type,omitempty"` // 分析类型：运动姿势、动作标准度等
	Description  string `json:"description,omitempty"`   // 视频/图片描述
}

// VideoAnalysisResponse 视频分析响应
type VideoAnalysisResponse struct {
	Success bool               `json:"success"`
	Message string             `json:"message"`
	Data    *VideoAnalysisData `json:"data,omitempty"`
}

// VideoAnalysisData 视频分析数据
type VideoAnalysisData struct {
	ActionName      string            `json:"action_name"`      // 动作名称
	OverallScore    int               `json:"overall_score"`    // 整体评分
	ScoreLevel      string            `json:"score_level"`      // 评分等级
	AnalysisResult  string            `json:"analysis_result"`  // 分析结果描述
	PostureAnalysis []PostureAnalysis `json:"posture_analysis"` // 姿势分析
	MovementTips    []string          `json:"movement_tips"`    // 动作建议
	SafetyWarnings  []string          `json:"safety_warnings"`  // 安全警告
	ExercisePlan    VideoExercisePlan `json:"exercise_plan"`    // 训练计划
	AnalysisTime    time.Time         `json:"analysis_time"`
}

// PostureAnalysis 姿势分析
type PostureAnalysis struct {
	TimePoint   string   `json:"time_point"`   // 时间点
	PostureType string   `json:"posture_type"` // 姿势类型
	Score       int      `json:"score"`        // 评分
	Issues      []string `json:"issues"`       // 问题
	Suggestions []string `json:"suggestions"`  // 建议
}

// VideoExercisePlan 视频训练计划
type VideoExercisePlan struct {
	Duration     string   `json:"duration"`     // 训练时长
	Frequency    string   `json:"frequency"`    // 训练频率
	Tips         []string `json:"tips"`         // 训练建议
	Alternatives []string `json:"alternatives"` // 替代动作
	Equipment    []string `json:"equipment"`    // 需要的器材
}

// DailyRecommendation 每日推荐菜品
type DailyRecommendation struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"type:varchar(100);not null"`
	Description string    `json:"description,omitempty"`
	Calories    int       `json:"calories" gorm:"not null"`
	Protein     float64   `json:"protein" gorm:"type:decimal(5,2);not null"`
	Carbs       float64   `json:"carbs" gorm:"type:decimal(5,2);not null"`
	Fat         float64   `json:"fat" gorm:"type:decimal(5,2);not null"`
	HealthScore int       `json:"health_score" gorm:"not null"`             // 健康指数 0-100
	ImageData   string    `json:"image_data" gorm:"type:longtext;not null"` // Base64编码的图片数据
	Category    string    `json:"category,omitempty" gorm:"type:varchar(50)"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SmartRecommendationRequest 智能推荐请求
type SmartRecommendationRequest struct {
	UserID        string `json:"user_id" binding:"required"`
	RecommendType string `json:"recommend_type" binding:"required"` // next_meal, next_day, weekly
	MealType      string `json:"meal_type,omitempty"`               // breakfast, lunch, dinner (用于next_meal)
}

// SmartRecommendationResponse 智能推荐响应
type SmartRecommendationResponse struct {
	Success bool                     `json:"success"`
	Message string                   `json:"message"`
	Data    *SmartRecommendationData `json:"data,omitempty"`
}

// SmartRecommendationData 智能推荐数据
type SmartRecommendationData struct {
	Recommendations        []DietRecommendation `json:"recommendations"`          // 推荐菜品列表
	Nutrition              NutritionInfo        `json:"nutrition"`                // 营养信息
	HealthScore            int                  `json:"health_score"`             // 健康评分
	Tips                   []string             `json:"tips"`                     // 健康建议
	NextMealRecommendation string               `json:"next_meal_recommendation"` // 下一餐推荐
	AnalysisTime           time.Time            `json:"analysis_time"`
}

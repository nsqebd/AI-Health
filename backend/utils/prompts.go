package utils

// PromptTemplates AI提示词模板
type PromptTemplates struct{}

// NewPromptTemplates 创建提示词模板实例
func NewPromptTemplates() *PromptTemplates {
	return &PromptTemplates{}
}

// DietAnalysisMenuPrompt 饮食分析-菜单模式提示词
func (p *PromptTemplates) DietAnalysisMenuPrompt() string {
	return `请提供以下分析（菜单分析模式）：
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
}

// DietAnalysisDishesPrompt 饮食分析-菜品模式提示词
func (p *PromptTemplates) DietAnalysisDishesPrompt() string {
	return `请提供以下分析（菜品分析模式）：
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

// TCMAnalysisPrompt 中医分析提示词
func (p *PromptTemplates) TCMAnalysisPrompt() string {
	return `请提供以下详细分析：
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
}

// HealthProfileAnalysisPrompt 健康档案分析提示词
func (p *PromptTemplates) HealthProfileAnalysisPrompt() string {
	return `请根据以上健康档案信息，提供以下详细分析：

1. **健康评估**：基于BMI、年龄、性别等因素的综合健康评分（0-100分）
2. **风险分析**：识别潜在的健康风险和需要注意的问题
3. **个性化建议**：
   - 饮食建议（3-4条具体建议）
   - 运动建议（3-4条具体建议）
   - 生活方式建议（3-4条具体建议）
4. **健康目标达成建议**：针对用户的健康目标提供具体可行的建议
5. **营养补充建议**：如有需要，推荐合适的营养补充方案

**严格要求：**
1. 只返回JSON格式，不能有任何解释文字
2. 不能使用markdown代码块标记
3. 每个建议不超过50字
4. 评分必须是0-100之间的整数
5. 所有文本内容简洁明了，避免冗长描述

**正确格式：**

{
  "health_score": 85,
  "risk_analysis": "风险分析内容",
  "diet_advice": ["饮食建议1", "饮食建议2", "饮食建议3"],
  "exercise_advice": ["运动建议1", "运动建议2", "运动建议3"],
  "lifestyle_advice": ["生活方式建议1", "生活方式建议2", "生活方式建议3"],
  "goal_achievement": "健康目标达成建议",
  "nutrition_supplement": "营养补充建议"
}`
}

// VideoAnalysisPrompt 视频分析提示词
func (p *PromptTemplates) VideoAnalysisPrompt() string {
	return `请根据上传的运动视频，提供以下详细分析：

1. **姿势分析**：识别视频中的运动姿势，分析每个姿势的正确性和改进建议
2. **运动强度评估**：评估运动的强度和难度等级
3. **安全性分析**：识别潜在的安全风险和注意事项
4. **个性化建议**：基于用户的身体状况提供个性化的运动建议
5. **运动计划推荐**：推荐适合的运动计划和训练频率

**严格要求：**
1. 只返回JSON格式，不能有任何解释文字
2. 不能使用markdown代码块标记
3. 每个建议不超过50字
4. 评分必须是0-100之间的整数
5. 所有文本内容简洁明了，避免冗长描述

**正确格式：**

{
  "posture_analysis": [
    {
      "id": 1,
      "posture_name": "姿势名称",
      "correctness_score": 85,
      "analysis": "姿势分析",
      "improvement_suggestions": ["建议1", "建议2"]
    }
  ],
  "intensity_level": "运动强度等级",
  "safety_analysis": "安全性分析",
  "personalized_advice": ["个性化建议1", "个性化建议2", "个性化建议3"],
  "exercise_plan": {
    "frequency": "训练频率",
    "duration": "训练时长",
    "intensity": "训练强度",
    "recommendations": ["计划建议1", "计划建议2"]
  }
}`
}

// SmartRecommendationPrompt 智能推荐提示词
func (p *PromptTemplates) SmartRecommendationPrompt() string {
	return `请根据用户的饮食记录和健康档案，提供以下智能推荐：

1. **饮食模式分析**：分析用户的饮食习惯和营养摄入情况
2. **营养缺口识别**：识别用户可能存在的营养不足
3. **个性化推荐**：
   - 推荐3-5种适合的食物或菜品
   - 推荐2-3种需要减少或避免的食物
   - 推荐1-2种营养补充方案
4. **健康建议**：提供3-4条具体的健康改善建议
5. **长期规划**：提供1-2条长期健康管理建议

**严格要求：**
1. 只返回JSON格式，不能有任何解释文字
2. 不能使用markdown代码块标记
3. 每个建议不超过50字
4. 推荐的食物要具体明确
5. 所有文本内容简洁明了，避免冗长描述

**正确格式：**

{
  "diet_pattern_analysis": "饮食模式分析",
  "nutrition_gaps": ["营养缺口1", "营养缺口2"],
  "recommended_foods": ["推荐食物1", "推荐食物2", "推荐食物3"],
  "foods_to_avoid": ["避免食物1", "避免食物2"],
  "supplement_recommendations": ["补充方案1", "补充方案2"],
  "health_advice": ["健康建议1", "健康建议2", "健康建议3"],
  "long_term_planning": ["长期规划1", "长期规划2"]
}`
}

// CommonJSONRequirements 通用JSON格式要求
func (p *PromptTemplates) CommonJSONRequirements() string {
	return `**严格要求：你必须只返回纯JSON数据，不能有任何偏差！具体要求：
1. 只返回JSON，不能有任何解释文字
2. 不能使用markdown代码块
3. 不能使用中文标点符号（，：""等）
4. 数字后不能有单位（如45g改为45）
5. 字符串值不能是嵌套JSON格式
6. 必须使用英文双引号和逗号
7. 不能有任何注释或说明
8. 绝对禁止重复文本和冗长描述

**警告：如果返回markdown代码块将被直接拒绝！**`
}

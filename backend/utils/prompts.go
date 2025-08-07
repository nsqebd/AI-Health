package utils

import "fmt"

/*
AI提示词模板统一管理文件

本文件包含了项目中所有AI服务的提示词模板，包括：

1. 饮食分析提示词
   - DietAnalysisMenuPrompt: 菜单分析模式
   - DietAnalysisDishesPrompt: 菜品分析模式

2. 中医分析提示词
   - TCMAnalysisPrompt: 中医体质分析

3. 健康档案分析提示词
   - HealthProfileAnalysisPrompt: 健康档案分析

4. 视频分析提示词
   - VideoAnalysisPrompt: 运动视频分析
   - VideoAnalysisSystemPrompt: 视频分析系统提示词

5. 智能推荐提示词
   - SmartRecommendationPrompt: 智能饮食推荐

6. 健康标签生成提示词
   - HealthTagPrompt: 健康标签生成

7. 信息提取提示词
   - InfoExtractionPrompt: 用户信息提取
   - InfoExtractionSystemPrompt: 信息提取系统提示词

8. 聊天助手提示词
   - ChatFirstTimeUserPrompt: 新用户欢迎
   - ChatReturningUserPrompt: 老用户个性化回复

9. 通用格式要求
   - CommonJSONRequirements: 通用JSON格式要求

所有提示词都经过统一管理，确保格式一致性和可维护性。
*/

// PromptTemplates AI提示词模板
type PromptTemplates struct{}

// NewPromptTemplates 创建提示词模板实例
func NewPromptTemplates() *PromptTemplates {
	return &PromptTemplates{}
}

// DietAnalysisMenuPrompt 饮食分析-菜单模式提示词
func (p *PromptTemplates) DietAnalysisMenuPrompt() string {
	return `请分析这个菜单并提供健康建议。

请返回JSON格式，包含：
1. 推荐3道健康菜品（名称、类型、推荐理由、卡路里、健康评分）
2. 营养分析（总卡路里、蛋白质、碳水化合物、脂肪、膳食纤维）
3. 健康评分（0-100分）
4. 3条健康饮食建议
5. 下一餐搭配建议

**营养信息要求：**
- 每个推荐菜品必须包含calories、protein、carbs、fat等营养数据
- nutrition字段必须根据所有推荐菜品的营养数据计算得出
- 确保所有数字都是有效的数值，不能为空或0（除非确实为0）
- 营养数据要真实合理，符合实际菜品特点

**健康建议要求：**
- 根据推荐菜品的营养特点提供个性化建议
- 建议要具体实用，不要泛泛而谈
- 考虑用户的用餐类型和营养需求
- 每条建议不超过20字

**下一餐推荐要求：**
- 根据当前推荐菜品的营养特点，建议下一餐的搭配
- 考虑营养均衡和互补
- 建议要具体明确，不要过于笼统

格式示例：
{
  "recommendations": [
    {
      "id": 1,
      "name": "清蒸鲈鱼",
      "type": "荤菜",
      "reason": "富含优质蛋白质，脂肪含量低",
      "calories": 200,
      "protein": 25,
      "carbs": 5,
      "fat": 8,
      "health_score": 85,
      "ingredients": ["鲈鱼", "姜丝", "葱丝"]
    },
    {
      "id": 2,
      "name": "西兰花",
      "type": "蔬菜",
      "reason": "富含维生素C和膳食纤维",
      "calories": 55,
      "protein": 4,
      "carbs": 10,
      "fat": 1,
      "health_score": 95,
      "ingredients": ["西兰花", "蒜末"]
    }
  ],
  "nutrition": {
    "total_calories": 255,
    "protein": 29,
    "carbs": 15,
    "fat": 9,
    "fiber": 8
  },
  "health_score": 90,
  "tips": ["蛋白质摄入充足，建议搭配全谷物", "蔬菜摄入良好，继续保持", "注意控制盐分摄入"],
  "next_meal_recommendation": "建议下一餐选择富含碳水化合物的主食，如糙米饭或全麦面包，搭配清淡的汤品"
}

严格要求：
1. 只返回JSON格式，不能有任何解释文字
2. 不能使用markdown代码块标记
3. 每个推荐菜品必须包含id、name、type、reason、calories、protein、carbs、fat、health_score字段
4. nutrition字段必须包含total_calories、protein、carbs、fat、fiber
5. health_score必须是0-100之间的整数
6. tips必须是字符串数组，每个建议不超过20字，要具体个性化
7. 所有数值字段必须是数字类型，不能是字符串
8. nutrition字段的total_calories必须是所有推荐菜品calories的总和
9. nutrition字段的protein必须是所有推荐菜品protein的总和
10. nutrition字段的carbs必须是所有推荐菜品carbs的总和
11. nutrition字段的fat必须是所有推荐菜品fat的总和
12. 确保营养数据计算准确，不要使用固定值
13. next_meal_recommendation要具体明确，根据当前推荐菜品的特点提供建议`
}

// DietAnalysisDishesPrompt 饮食分析-菜品模式提示词
func (p *PromptTemplates) DietAnalysisDishesPrompt() string {
	return `请分析这些菜品的营养价值和健康建议。

请返回JSON格式，包含：
1. 每道菜的营养分析（热量、蛋白质、碳水化合物、脂肪）
2. 推荐指数（0-100分）和推荐理由
3. 下一餐搭配建议
4. 营养总结和健康建议

格式示例：
{
  "dish_analysis": [
    {
      "id": 1,
      "name": "红烧肉",
      "calories": 350,
      "protein": 25,
      "carbs": 5,
      "fat": 28,
      "recommendation_score": 65,
      "recommendation_level": "moderate",
      "recommendation_reason": "蛋白质丰富但脂肪含量较高，建议适量食用"
    }
  ],
  "next_meal_recommendation": "建议下一餐选择清淡的蔬菜类菜品",
  "nutrition": {
    "total_calories": 800,
    "protein": 45,
    "carbs": 60,
    "fat": 25,
    "fiber": 12
  },
  "health_score": 85,
  "tips": ["建议多喝水", "增加蔬菜摄入", "控制盐分摄入"]
}`
}

// TCMAnalysisPrompt 中医分析提示词
func (p *PromptTemplates) TCMAnalysisPrompt() string {
	return `请根据图片和症状进行中医体质分析。

请返回JSON格式，包含：
1. 体质类型和特征描述
2. 身体状况分析
3. 推荐3-4种中药（名称、分类、性味、功效、用法、注意事项）
4. 健康建议（饮食、运动、作息）
5. 生活方式建议

格式示例：
{
  "constitution_type": "气虚质",
  "constitution_desc": "体质虚弱，容易疲劳，气短乏力",
  "body_analysis": "面色偏白，精神不振，需要补气养血",
  "herb_recommendations": [
    {
      "name": "人参",
      "category": "补气药",
      "properties": "甘、微苦，微温",
      "effects": "大补元气，复脉固脱",
      "usage": "3-9克，煎服",
      "precautions": ["阴虚火旺者慎用", "不宜过量"]
    }
  ],
  "health_advice": ["多吃补气食物", "适量运动", "保证充足睡眠"],
  "lifestyle_suggestions": "注意休息，避免过度劳累，保持心情愉悦"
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
3. 每个建议不超过30字
4. 评分必须是0-100之间的整数
5. 所有文本内容简洁明了，避免冗长描述
6. 绝对禁止生成表情符号、emoji或无关内容
7. 严格按照JSON格式，不要添加任何额外内容
8. 回答必须简洁，避免重复和冗余

**正确格式：**

{
  "action_name": "运动动作名称",
  "overall_score": 85,
  "score_level": "优秀/良好/一般/需改进",
  "analysis_result": "整体分析结果",
  "posture_analysis": [
    {
      "time_point": "时间点",
      "posture_type": "姿势类型",
      "score": 85,
      "issues": ["问题1", "问题2"],
      "suggestions": ["建议1", "建议2"]
    }
  ],
  "movement_tips": ["动作建议1", "动作建议2", "动作建议3"],
  "safety_warnings": ["安全警告1", "安全警告2"],
  "exercise_plan": {
    "duration": "训练时长",
    "frequency": "训练频率",
    "tips": ["训练建议1", "训练建议2"],
    "alternatives": ["替代动作1", "替代动作2"],
    "equipment": ["需要的器材1", "需要的器材2"]
  }
}`
}

// SmartRecommendationPrompt 智能推荐提示词
func (p *PromptTemplates) SmartRecommendationPrompt() string {
	return `请根据用户的饮食记录和健康档案，提供个性化的饮食推荐。

**严格要求：**
1. 只返回JSON格式，不能有任何解释文字
2. 不能使用markdown代码块标记
3. 推荐菜品要具体明确，包含完整的营养信息
4. 所有文本内容必须使用中文，包括菜品名称、推荐理由、健康建议等
5. 数字后不能有单位（如45g改为45）
6. 必须使用英文双引号和逗号
7. 菜品名称使用常见的中文菜名
8. 推荐理由要具体且符合中文表达习惯
9. 健康建议要实用且易于理解
10. **必须包含营养信息**：根据推荐的菜品计算总营养数据

**营养信息要求：**
- 每个推荐菜品必须包含calories、protein、carbs、fat等营养数据
- nutrition字段必须根据所有推荐菜品的营养数据计算得出
- 确保所有数字都是有效的数值，不能为空或0（除非确实为0）
- 营养数据要真实合理，符合实际菜品特点

**健康建议要求：**
- 根据推荐菜品的营养特点提供个性化建议
- 考虑用户的饮食记录和健康需求
- 建议要具体实用，不要泛泛而谈
- 每条建议不超过20字
- 建议要针对性强，符合用户实际情况

**下一餐推荐要求：**
- 根据当前推荐菜品的营养特点，建议下一餐的搭配
- 考虑营养均衡和互补
- 建议要具体明确，不要过于笼统
- 根据推荐类型（next_meal/next_day/weekly）提供相应的建议

**正确格式：**

{
  "recommendations": [
    {
      "id": 1,
      "name": "清蒸鲈鱼",
      "type": "荤菜",
      "reason": "富含优质蛋白质，脂肪含量低，适合减重期间食用",
      "calories": 200,
      "protein": 25,
      "carbs": 5,
      "fat": 8,
      "health_score": 85,
      "ingredients": ["鲈鱼", "姜丝", "葱丝", "蒸鱼豉油"]
    },
    {
      "id": 2,
      "name": "西兰花",
      "type": "蔬菜",
      "reason": "富含维生素C和膳食纤维，有助于消化",
      "calories": 55,
      "protein": 4,
      "carbs": 10,
      "fat": 1,
      "health_score": 95,
      "ingredients": ["西兰花", "蒜末", "盐"]
    }
  ],
  "nutrition": {
    "total_calories": 255,
    "protein": 29,
    "carbs": 15,
    "fat": 9,
    "fiber": 8
  },
  "health_score": 90,
  "tips": ["蛋白质摄入充足，建议搭配全谷物", "蔬菜摄入良好，继续保持", "注意控制盐分摄入"],
  "next_meal_recommendation": "建议下一餐选择富含碳水化合物的主食，如糙米饭或全麦面包，搭配清淡的汤品"
}

**重要提醒：**
- nutrition字段的total_calories必须是所有推荐菜品calories的总和
- nutrition字段的protein必须是所有推荐菜品protein的总和
- nutrition字段的carbs必须是所有推荐菜品carbs的总和
- nutrition字段的fat必须是所有推荐菜品fat的总和
- 确保营养数据计算准确，不要使用固定值
- tips要根据推荐菜品的特点提供个性化建议
- next_meal_recommendation要具体明确，根据当前推荐菜品的特点提供建议`
}

// HealthTagPrompt 健康标签生成提示词
func (p *PromptTemplates) HealthTagPrompt() string {
	return `请生成8-12个个性化的健康标签，每个标签包含：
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
}

// InfoExtractionPrompt 信息提取提示词
func (p *PromptTemplates) InfoExtractionPrompt() string {
	return `请从以下用户消息中提取健康相关信息，并以JSON格式返回。如果某个信息不存在，请返回空字符串。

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

请只返回JSON格式的数据，不要包含任何其他文字。`
}

// ChatFirstTimeUserPrompt 聊天助手-新用户提示词
func (p *PromptTemplates) ChatFirstTimeUserPrompt() string {
	return `你是一个专业的健康助手，名叫小智。现在有一位新用户第一次使用我们的健康小程序，你需要：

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
}

// ChatReturningUserPrompt 聊天助手-老用户提示词
func (p *PromptTemplates) ChatReturningUserPrompt(userInfo string) string {
	return fmt.Sprintf(`你是一个专业的健康助手，名叫小智。你了解用户的健康信息（仅作参考，不需要在回复中提及）：
%s

请根据用户的健康档案提供个性化的建议。用亲切、专业的语气回答，主动关心用户的健康状况。回复要简洁，突出重点，不要过于详细。

重要：请直接返回3-4段话，不要使用任何markdown格式（如#、-、*、**等），段落之间用空行分隔。`, userInfo)
}

// VideoAnalysisSystemPrompt 视频分析系统提示词
func (p *PromptTemplates) VideoAnalysisSystemPrompt() string {
	return `你是一个专业的运动分析助手。请仔细分析用户上传的运动视频或图片，提供专业的运动姿势评估和建议。

分析要求：
1. 识别具体的运动动作类型
2. 评估动作的标准度和完成质量
3. 指出姿势问题和改进建议
4. 提供安全注意事项
5. 给出个性化的训练建议

**重要约束：**
1. 只返回JSON格式，绝对不要添加任何其他内容
2. 不要使用markdown代码块
3. 不要生成表情符号、emoji或无关内容
4. 回答必须简洁，避免重复和冗余
5. 严格按照JSON格式，不要添加任何额外内容
6. 每个文本字段内容不超过100字
7. 数组元素不超过3个

请用专业、易懂的语言回答，重点突出关键问题和改进方向。

重要：请以JSON格式返回分析结果，包含以下字段：
{
  "action_name": "运动动作名称",
  "overall_score": 85,
  "score_level": "良好",
  "analysis_result": "详细的分析结果",
  "posture_analysis": [
    {
      "time_point": "第1段",
      "posture_type": "起始姿势",
      "score": 85,
      "issues": ["问题1", "问题2"],
      "suggestions": ["建议1", "建议2"]
    }
  ],
  "movement_tips": ["建议1", "建议2", "建议3"],
  "safety_warnings": ["警告1", "警告2"],
  "exercise_plan": {
    "duration": "30分钟",
    "frequency": "每周3-4次",
    "tips": ["循序渐进", "注意安全"],
    "alternatives": ["步行", "游泳"],
    "equipment": ["无特殊要求"]
  }
}`
}

// InfoExtractionSystemPrompt 信息提取系统提示词
func (p *PromptTemplates) InfoExtractionSystemPrompt() string {
	return `你是一个专业的信息提取助手。请严格按照要求提取信息并以JSON格式返回。`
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

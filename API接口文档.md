# 健康小助手微信小程序 API 接口文档

## 1. 接口概述

### 1.1 基础信息
- **接口版本**: v1.0
- **基础URL**: `https://your-api-domain.com/api/v1`
- **数据格式**: JSON
- **字符编码**: UTF-8
- **认证方式**: 用户ID验证

### 1.2 响应格式
所有接口统一返回格式：
```json
{
  "success": true/false,
  "message": "响应消息",
  "data": {} // 具体数据
}
```

### 1.3 错误码说明
- `200`: 请求成功
- `400`: 请求参数错误
- `401`: 未授权访问
- `500`: 服务器内部错误

## 2. 用户管理接口

### 2.1 用户注册
**接口地址**: `POST /user/register`

**请求参数**:
```json
{
  "open_id": "string",     // 微信OpenID（必填）
  "nickname": "string",    // 用户昵称
  "avatar": "string",      // 头像URL
  "gender": "string",      // 性别
  "age": 25,              // 年龄
  "height": "170",        // 身高(cm)
  "weight": "65"          // 体重(kg)
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "用户注册成功",
  "data": {
    "user_id": "12345",
    "open_id": "wx_openid_123",
    "nickname": "张三",
    "avatar": "https://example.com/avatar.jpg",
    "gender": "男",
    "age": 25,
    "height": "170",
    "weight": "65"
  }
}
```

### 2.2 获取用户信息
**接口地址**: `POST /user/get`

**请求参数**:
```json
{
  "user_id": "string"  // 用户ID（必填）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": {
    "user_id": "12345",
    "open_id": "wx_openid_123",
    "nickname": "张三",
    "avatar": "https://example.com/avatar.jpg",
    "gender": "男",
    "age": 25,
    "height": "170",
    "weight": "65"
  }
}
```

### 2.3 更新用户信息
**接口地址**: `POST /user/update`

**请求参数**:
```json
{
  "user_id": "string",    // 用户ID（必填）
  "nickname": "string",   // 用户昵称
  "avatar": "string",     // 头像URL
  "gender": "string",     // 性别
  "age": 25,             // 年龄
  "height": "170",       // 身高(cm)
  "weight": "65"         // 体重(kg)
}
```

## 3. 健康档案接口

### 3.1 获取健康档案
**接口地址**: `POST /health-profile/get`

**请求参数**:
```json
{
  "user_id": "string"  // 用户ID（必填）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": {
    "user_id": "12345",
    "health_goal": "减重",
    "exercise_frequency": "每周3-5次",
    "diet_preference": "清淡",
    "sleep_quality": "良好",
    "stress_level": "中等",
    "smoking": "不吸烟",
    "drinking": "偶尔",
    "work_type": "办公室工作",
    "health_tags": ["减重目标", "运动爱好者", "清淡饮食"]
  }
}
```

### 3.2 更新健康档案
**接口地址**: `POST /health-profile/update`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "health_goal": "string",       // 健康目标
  "exercise_frequency": "string", // 运动频率
  "diet_preference": "string",   // 饮食偏好
  "sleep_quality": "string",     // 睡眠质量
  "stress_level": "string",      // 压力水平
  "smoking": "string",           // 吸烟情况
  "drinking": "string",          // 饮酒情况
  "work_type": "string"          // 工作类型
}
```

## 4. 聊天功能接口

### 4.1 创建聊天会话
**接口地址**: `POST /chat/sessions`

**请求参数**:
```json
{
  "user_id": "string",  // 用户ID（必填）
  "title": "string"     // 会话标题
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "会话创建成功",
  "data": {
    "id": "session_123",
    "user_id": "12345",
    "title": "健康咨询",
    "created_at": "2024-12-01T10:00:00Z"
  }
}
```

### 4.2 获取会话列表
**接口地址**: `GET /chat/sessions?user_id={user_id}`

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": [
    {
      "id": "session_123",
      "user_id": "12345",
      "title": "健康咨询",
      "created_at": "2024-12-01T10:00:00Z",
      "updated_at": "2024-12-01T10:30:00Z"
    }
  ]
}
```

### 4.3 发送消息
**接口地址**: `POST /chat/messages`

**请求参数**:
```json
{
  "session_id": "string",  // 会话ID（必填）
  "user_id": "string",     // 用户ID（必填）
  "message": "string"      // 消息内容（必填）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "消息发送成功",
  "data": {
    "user_message": {
      "id": "msg_123",
      "session_id": "session_123",
      "user_id": "12345",
      "content": "我最近感觉有点累",
      "sender": "user",
      "type": "text",
      "created_at": "2024-12-01T10:30:00Z"
    },
    "ai_response": {
      "id": "msg_124",
      "session_id": "session_123",
      "user_id": "12345",
      "content": "根据您的描述，建议您注意休息，保持充足睡眠...",
      "sender": "ai",
      "type": "text",
      "created_at": "2024-12-01T10:30:05Z"
    }
  }
}
```

### 4.4 获取消息列表
**接口地址**: `GET /chat/messages?session_id={session_id}&user_id={user_id}`

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": [
    {
      "id": "msg_123",
      "session_id": "session_123",
      "user_id": "12345",
      "content": "我最近感觉有点累",
      "sender": "user",
      "type": "text",
      "created_at": "2024-12-01T10:30:00Z"
    },
    {
      "id": "msg_124",
      "session_id": "session_123",
      "user_id": "12345",
      "content": "根据您的描述，建议您注意休息...",
      "sender": "ai",
      "type": "text",
      "created_at": "2024-12-01T10:30:05Z"
    }
  ]
}
```

## 5. AI分析接口

### 5.1 饮食分析
**接口地址**: `POST /ai/analyze-diet`

**请求参数**:
```json
{
  "user_id": "string",        // 用户ID（必填）
  "image_url": "string",      // 图片URL（可选）
  "image_data": "string",     // Base64图片数据（可选）
  "meal_type": "lunch",       // 用餐类型：breakfast/lunch/dinner（必填）
  "analysis_mode": "menu",    // 分析模式：menu/dishes（必填）
  "diet_goal": "减重",        // 饮食目标（可选）
  "allergies": "海鲜过敏"     // 过敏信息（可选）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "分析完成",
  "data": {
    "recommendations": [
      {
        "id": 1,
        "name": "清蒸鲈鱼",
        "type": "主菜",
        "reason": "富含优质蛋白质，适合减重",
        "calories": 180,
        "health_score": 85,
        "ingredients": ["鲈鱼", "姜丝", "葱花"]
      }
    ],
    "nutrition": {
      "total_calories": 650,
      "protein": 45,
      "carbs": 30,
      "fat": 25,
      "fiber": 8
    },
    "health_score": 82,
    "tips": ["建议搭配蔬菜", "控制油盐用量"],
    "analysis_time": "2024-12-01T10:30:00Z"
  }
}
```

### 5.2 中医分析
**接口地址**: `POST /ai/analyze-tcm`

**请求参数**:
```json
{
  "user_id": "string",        // 用户ID（必填）
  "body_part": "general",     // 身体部位（可选）
  "image_url": "string",      // 图片URL（可选）
  "image_data": "string",     // Base64图片数据（可选）
  "symptoms": "疲劳乏力",     // 症状描述（可选）
  "age": 25,                  // 年龄（可选）
  "gender": "男"              // 性别（可选）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "分析完成",
  "data": {
    "constitution_type": "气虚质",
    "constitution_desc": "气虚质的人容易疲劳，需要补气养血",
    "body_analysis": "根据您的症状，属于气虚体质...",
    "herb_recommendations": [
      {
        "name": "黄芪",
        "category": "补气药",
        "properties": "甘温",
        "effects": "补气升阳，益卫固表",
        "usage": "煎服，每次10-15克",
        "precautions": ["感冒期间不宜服用", "阴虚火旺者慎用"]
      }
    ],
    "health_tips": ["规律作息", "适量运动", "饮食清淡"],
    "lifestyle_advice": "建议您保持规律作息，适量运动...",
    "analysis_time": "2024-12-01T10:30:00Z"
  }
}
```

### 5.3 健康档案分析
**接口地址**: `POST /ai/analyze-health-profile`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "height": 170.0,               // 身高(cm)（可选）
  "weight": 65.0,                // 体重(kg)（可选）
  "age": 25,                     // 年龄（可选）
  "gender": "男",                // 性别（可选）
  "health_goal": "减重",         // 健康目标（可选）
  "exercise_frequency": "每周3-5次", // 运动频率（可选）
  "diet_preference": "清淡",     // 饮食偏好（可选）
  "medical_history": "无",       // 病史（可选）
  "allergies": "无"              // 过敏史（可选）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "分析完成",
  "data": {
    "health_score": 85,
    "score_level": "良好",
    "score_description": "您的健康状况良好，继续保持",
    "bmi_analysis": {
      "bmi": 22.5,
      "bmi_status": "正常",
      "bmi_status_desc": "您的BMI在正常范围内"
    },
    "nutrition_advice": {
      "daily_calories": 2000,
      "daily_water": 2000,
      "protein_target": 150,
      "carbs_target": 250,
      "fat_target": 65,
      "recommended_foods": ["瘦肉", "蔬菜", "水果"],
      "foods_to_avoid": ["油炸食品", "高糖食品"]
    },
    "exercise_plan": {
      "weekly_frequency": "每周3-5次",
      "daily_duration": "30-60分钟",
      "recommended_types": ["有氧运动", "力量训练"],
      "exercise_tips": ["循序渐进", "注意热身"],
      "precautions": ["避免过度运动", "注意运动安全"]
    },
    "lifestyle_tips": ["保持规律作息", "均衡饮食", "适量运动"],
    "analysis_time": "2024-12-01T10:30:00Z"
  }
}
```

### 5.4 视频分析
**接口地址**: `POST /ai/analyze-video`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "video_url": "string",         // 视频URL（可选）
  "video_data": "string",        // Base64视频数据（可选）
  "image_data": "string",        // Base64图片数据（可选）
  "analysis_type": "运动姿势",   // 分析类型（可选）
  "description": "深蹲动作"      // 描述（可选）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "分析完成",
  "data": {
    "action_name": "深蹲",
    "overall_score": 75,
    "score_level": "良好",
    "analysis_result": "整体动作标准，但需要注意膝盖角度",
    "posture_analysis": [
      {
        "time_point": "0-2秒",
        "posture_type": "起始姿势",
        "score": 80,
        "issues": ["膝盖角度稍大"],
        "suggestions": ["膝盖弯曲角度控制在90度以内"]
      }
    ],
    "movement_tips": ["保持背部挺直", "膝盖不要超过脚尖"],
    "safety_warnings": ["注意膝盖保护", "避免过度负重"],
    "exercise_plan": {
      "duration": "30分钟",
      "frequency": "每周3次",
      "tips": ["循序渐进增加重量", "注意呼吸节奏"],
      "alternatives": ["徒手深蹲", "靠墙深蹲"],
      "equipment": ["哑铃", "杠铃"]
    },
    "analysis_time": "2024-12-01T10:30:00Z"
  }
}
```

## 6. 使用统计接口

### 6.1 获取使用统计
**接口地址**: `GET /usage-stats/get?user_id={user_id}`

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": {
    "user_id": "12345",
    "chat_count": 15,
    "diet_analysis_count": 8,
    "tcm_analysis_count": 5,
    "exercise_records": 12,
    "login_days": 30,
    "first_login_date": "2024-11-01"
  }
}
```

### 6.2 更新使用统计
**接口地址**: `POST /usage-stats/update`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "chat_count": 15,              // 聊天次数
  "diet_analysis_count": 8,      // 饮食分析次数
  "tcm_analysis_count": 5,       // 中医分析次数
  "exercise_records": 12,        // 运动记录次数
  "login_days": 30               // 登录天数
}
```

### 6.3 增加对话次数
**接口地址**: `POST /usage-stats/increment-chat?user_id={user_id}`

### 6.4 增加饮食分析次数
**接口地址**: `POST /usage-stats/increment-diet?user_id={user_id}`

### 6.5 增加中医分析次数
**接口地址**: `POST /usage-stats/increment-tcm?user_id={user_id}`

### 6.6 增加运动记录次数
**接口地址**: `POST /usage-stats/increment-exercise?user_id={user_id}`

## 7. 健康标签接口

### 7.1 生成健康标签
**接口地址**: `POST /health-tags/generate`

**请求参数**:
```json
{
  "user_id": "string"  // 用户ID（必填）
}
```

**响应示例**:
```json
{
  "success": true,
  "message": "标签生成成功",
  "data": {
    "health_tags": ["减重目标", "运动爱好者", "清淡饮食", "健康意识强"]
  }
}
```

### 7.2 更新健康标签
**接口地址**: `POST /health-tags/update`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "health_tags": ["减重目标", "运动爱好者"]  // 健康标签数组
}
```

### 7.3 获取健康标签
**接口地址**: `POST /health-tags/get`

**请求参数**:
```json
{
  "user_id": "string"  // 用户ID（必填）
}
```

## 8. 分析记录接口

### 8.1 保存分析记录
**接口地址**: `POST /analysis/save`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "type": "diet",                // 分析类型：diet/tcm/health_profile/video
  "request_data": {},            // 请求数据
  "response_data": {},           // 响应数据
  "status": "success"            // 状态
}
```

### 8.2 获取分析记录
**接口地址**: `GET /analysis/records?user_id={user_id}&type={type}&page={page}&size={size}`

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": {
    "records": [
      {
        "id": 1,
        "user_id": "12345",
        "type": "diet",
        "request_data": {},
        "response_data": {},
        "status": "success",
        "created_at": "2024-12-01T10:30:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "size": 10
  }
}
```

## 9. 运动视频接口

### 9.1 上传视频
**接口地址**: `POST /videos/upload`

**请求参数**:
```json
{
  "user_id": "string",           // 用户ID（必填）
  "video_data": "string",        // Base64视频数据
  "title": "深蹲训练",           // 视频标题
  "description": "深蹲动作练习"  // 视频描述
}
```

### 9.2 获取视频列表
**接口地址**: `GET /videos/list?user_id={user_id}&page={page}&size={size}`

### 9.3 获取视频详情
**接口地址**: `GET /videos/{id}`

### 9.4 更新视频信息
**接口地址**: `PUT /videos/{id}`

### 9.5 删除视频
**接口地址**: `DELETE /videos/{id}`

## 10. 每日推荐接口

### 10.1 获取每日推荐
**接口地址**: `GET /dishes/recommendations`

**响应示例**:
```json
{
  "success": true,
  "message": "获取成功",
  "data": [
    {
      "id": 1,
      "name": "清蒸鲈鱼",
      "description": "营养丰富的清蒸鲈鱼",
      "calories": 180,
      "protein": 25.5,
      "carbs": 2.1,
      "fat": 8.3,
      "health_score": 85,
      "category": "主菜",
      "image_data": "base64_encoded_image"
    }
  ]
}
```

## 11. 健康检查接口

### 11.1 服务健康检查
**接口地址**: `GET /health`

**响应示例**:
```json
{
  "success": true,
  "message": "服务运行正常",
  "timestamp": 1701234567
}
```

## 12. 错误处理

### 12.1 常见错误响应
```json
{
  "success": false,
  "message": "错误描述",
  "error_code": "ERROR_CODE"
}
```

### 12.2 错误码说明
- `INVALID_PARAMS`: 参数错误
- `USER_NOT_FOUND`: 用户不存在
- `AI_SERVICE_ERROR`: AI服务错误
- `DATABASE_ERROR`: 数据库错误
- `UNAUTHORIZED`: 未授权访问

## 13. 接口调用示例

### 13.1 JavaScript调用示例
```javascript
// 用户注册
const registerUser = async (userData) => {
  try {
    const response = await fetch('/api/v1/user/register', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(userData)
    });
    const result = await response.json();
    return result;
  } catch (error) {
    console.error('注册失败:', error);
  }
};

// 饮食分析
const analyzeDiet = async (analysisData) => {
  try {
    const response = await fetch('/api/v1/ai/analyze-diet', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(analysisData)
    });
    const result = await response.json();
    return result;
  } catch (error) {
    console.error('分析失败:', error);
  }
};
```

### 13.2 微信小程序调用示例
```javascript
// 发送消息
const sendMessage = (messageData) => {
  wx.request({
    url: 'https://your-api-domain.com/api/v1/chat/messages',
    method: 'POST',
    data: messageData,
    header: {
      'Content-Type': 'application/json'
    },
    success: (res) => {
      console.log('消息发送成功:', res.data);
    },
    fail: (error) => {
      console.error('消息发送失败:', error);
    }
  });
};
```

## 14. 注意事项

### 14.1 数据格式
- 所有时间字段使用ISO 8601格式
- 图片数据使用Base64编码
- 文件大小限制：图片不超过5MB，视频不超过50MB

### 14.2 频率限制
- 普通接口：每分钟100次
- AI分析接口：每分钟10次
- 文件上传接口：每分钟5次

### 14.3 安全要求
- 所有请求必须包含有效的用户ID
- 敏感数据需要加密传输
- 建议使用HTTPS协议

---

**文档版本**: v1.0  
**更新时间**: 2024年12月  
**维护团队**: 后端开发团队 
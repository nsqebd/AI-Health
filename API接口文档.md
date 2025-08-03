# 健康小助手 API 接口文档

## 基础信息
- **基础URL**: `https://your-api-domain.com/api/v1`
- **数据格式**: JSON
- **响应格式**: `{"success": true/false, "message": "消息", "data": {}}`

## 用户管理

### 用户注册
**POST** `/user/register`
```json
{
  "open_id": "string",     // 微信OpenID
  "nickname": "string",    // 用户昵称
  "avatar": "string",      // 头像URL
  "gender": "string",      // 性别
  "age": 25,              // 年龄
  "height": "170",        // 身高(cm)
  "weight": "65"          // 体重(kg)
}
```

### 获取用户信息
**POST** `/user/get`
```json
{
  "user_id": "string"  // 用户ID
}
```

### 更新用户信息
**POST** `/user/update`
```json
{
  "user_id": "string",    // 用户ID
  "nickname": "string",   // 用户昵称
  "avatar": "string",     // 头像URL
  "gender": "string",     // 性别
  "age": 25,             // 年龄
  "height": "170",       // 身高(cm)
  "weight": "65"         // 体重(kg)
}
```

## 健康档案

### 获取健康档案
**POST** `/health-profile/get`
```json
{
  "user_id": "string"  // 用户ID
}
```

### 更新健康档案
**POST** `/health-profile/update`
```json
{
  "user_id": "string",           // 用户ID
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

## 聊天功能

### 创建聊天会话
**POST** `/chat/sessions`
```json
{
  "user_id": "string",  // 用户ID
  "title": "string"     // 会话标题
}
```

### 获取会话列表
**GET** `/chat/sessions?user_id={user_id}`

### 发送消息
**POST** `/chat/messages`
```json
{
  "session_id": "string",  // 会话ID
  "user_id": "string",     // 用户ID
  "message": "string"      // 消息内容
}
```

### 获取消息列表
**GET** `/chat/messages?session_id={session_id}&user_id={user_id}`

### 删除会话
**POST** `/chat/sessions/delete`
```json
{
  "session_id": "string",  // 会话ID
  "user_id": "string"      // 用户ID
}
```

## AI分析

### 饮食分析
**POST** `/ai/analyze-diet`
```json
{
  "user_id": "string",        // 用户ID
  "image_url": "string",      // 图片URL（可选）
  "image_data": "string",     // Base64图片数据（可选）
  "meal_type": "lunch",       // 用餐类型：breakfast/lunch/dinner
  "analysis_mode": "menu",    // 分析模式：menu/dishes
  "diet_goal": "减重",        // 饮食目标（可选）
  "allergies": "海鲜过敏"     // 过敏信息（可选）
}
```

### 中医分析
**POST** `/ai/analyze-tcm`
```json
{
  "user_id": "string",        // 用户ID
  "body_part": "general",     // 身体部位（可选）
  "image_url": "string",      // 图片URL（可选）
  "image_data": "string",     // Base64图片数据（可选）
  "symptoms": "疲劳乏力",     // 症状描述（可选）
  "age": 25,                  // 年龄（可选）
  "gender": "男"              // 性别（可选）
}
```

### 健康档案分析
**POST** `/ai/analyze-health-profile`
```json
{
  "user_id": "string",           // 用户ID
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

### 视频分析
**POST** `/ai/analyze-video`
```json
{
  "user_id": "string",           // 用户ID
  "video_url": "string",         // 视频URL（可选）
  "video_data": "string",        // Base64视频数据（可选）
  "image_data": "string",        // Base64图片数据（可选）
  "analysis_type": "运动姿势",   // 分析类型（可选）
  "description": "深蹲动作"      // 描述（可选）
}
```

### 智能推荐
**POST** `/ai/smart-recommendation`
```json
{
  "user_id": "string",           // 用户ID
  "recommend_type": "next_meal", // 推荐类型：next_meal/next_day/weekly
  "meal_type": "lunch"           // 用餐类型（可选）
}
```

## 使用统计

### 获取使用统计
**GET** `/usage-stats/get?user_id={user_id}`

### 更新使用统计
**POST** `/usage-stats/update`
```json
{
  "user_id": "string",           // 用户ID
  "chat_count": 15,              // 聊天次数
  "diet_analysis_count": 8,      // 饮食分析次数
  "tcm_analysis_count": 5,       // 中医分析次数
  "exercise_records": 12,        // 运动记录次数
  "login_days": 30               // 登录天数
}
```

### 增加各类统计
- **POST** `/usage-stats/increment-chat?user_id={user_id}`
- **POST** `/usage-stats/increment-diet?user_id={user_id}`
- **POST** `/usage-stats/increment-tcm?user_id={user_id}`
- **POST** `/usage-stats/increment-exercise?user_id={user_id}`

## 健康标签

### 生成健康标签
**POST** `/health-tags/generate`
```json
{
  "user_id": "string"  // 用户ID
}
```

### 更新健康标签
**POST** `/health-tags/update`
```json
{
  "user_id": "string",           // 用户ID
  "health_tags": ["减重目标", "运动爱好者"]  // 健康标签数组
}
```

### 获取健康标签
**POST** `/health-tags/get`
```json
{
  "user_id": "string"  // 用户ID
}
```

## 分析记录

### 保存分析记录
**POST** `/analysis/save`
```json
{
  "user_id": "string",           // 用户ID
  "type": "diet",                // 分析类型：diet/tcm/health_profile/video
  "request_data": {},            // 请求数据
  "response_data": {},           // 响应数据
  "status": "success"            // 状态
}
```

### 获取分析记录
**GET** `/analysis/records?user_id={user_id}&type={type}&page={page}&size={size}`

### 删除分析记录
**DELETE** `/analysis/records/{id}`

### 清空用户分析记录
**DELETE** `/analysis/records/user/{user_id}`

## 运动视频

### 上传视频
**POST** `/videos/upload`
```json
{
  "user_id": "string",           // 用户ID
  "video_data": "string",        // Base64视频数据
  "title": "深蹲训练",           // 视频标题
  "description": "深蹲动作练习"  // 视频描述
}
```

### 获取视频列表
**GET** `/videos/list?user_id={user_id}&page={page}&size={size}`

### 获取视频详情
**GET** `/videos/{id}`

### 更新视频信息
**PUT** `/videos/{id}`

### 删除视频
**DELETE** `/videos/{id}`

## 饮食记录

### 创建饮食记录
**POST** `/diet-records/create`
```json
{
  "user_id": "string",     // 用户ID
  "meal_type": "lunch",    // 用餐类型
  "dishes": ["菜品1", "菜品2"]  // 菜品列表
}
```

### 获取饮食记录
**GET** `/diet-records/get?user_id={user_id}&page={page}&size={size}`

### 删除饮食记录
**DELETE** `/diet-records/{id}`

## 健康检查

### 服务健康检查
**GET** `/health`

## 错误码
- `200`: 请求成功
- `400`: 请求参数错误
- `401`: 未授权访问
- `500`: 服务器内部错误

## 注意事项
- 所有时间字段使用ISO 8601格式
- 图片/视频数据使用Base64编码
- 文件大小限制：图片≤5MB，视频≤50MB
- 频率限制：普通接口100次/分钟，AI分析10次/分钟


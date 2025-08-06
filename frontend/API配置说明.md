# 前端API配置说明

## 📡 API服务器信息

- **服务器地址**: 121.40.185.65
- **API端口**: 8080  
- **完整地址**: http://121.40.185.65:8080
- **API版本**: v1

## 📋 主要API端点

### 基础接口
- **健康检查**: `GET /api/v1/health`
- **主页**: `GET /`

### 聊天接口
- **创建会话**: `POST /api/v1/chat/sessions`
- **发送消息**: `POST /api/v1/chat/messages`
- **流式消息**: `POST /api/v1/chat/messages/stream`
- **获取会话**: `GET /api/v1/chat/sessions`
- **获取消息**: `GET /api/v1/chat/messages`

### AI服务接口
- **饮食分析**: `POST /api/v1/ai/analyze-diet`
- **中医分析**: `POST /api/v1/ai/analyze-tcm`
- **健康档案分析**: `POST /api/v1/ai/analyze-health-profile`
- **视频分析**: `POST /api/v1/ai/analyze-video`
- **智能推荐**: `POST /api/v1/ai/smart-recommendation`

### 用户接口
- **用户注册**: `POST /api/v1/user/register`
- **用户更新**: `POST /api/v1/user/update`
- **更新昵称**: `POST /api/v1/user/update-nickname`

### 健康数据接口
- **饮食记录**: `POST /api/v1/diet-records/create`
- **获取记录**: `GET /api/v1/diet-records/recent`
- **健康标签**: `POST /api/v1/health-tags/generate`
- **使用统计**: `GET /api/v1/usage-stats/get`

## ⚙️ 配置文件位置

### 主配置文件
`config/api.js` - 包含所有API配置和请求方法

### 当前配置
```javascript
const config = {
  development: {
    baseURL: 'http://121.40.185.65:8080',
    apiVersion: 'v1'
  },
  production: {
    baseURL: 'http://121.40.185.65:8080', 
    apiVersion: 'v1'
  }
}

// 当前使用开发环境配置
const env = 'development'
```

## 🔧 管理脚本

### 检查API配置
```bash
node check-api-config.js
```
显示当前配置信息并测试API连接

### 切换环境
```bash
node switch-env.js development   # 切换到开发环境
node switch-env.js production    # 切换到生产环境
```

## 📝 API使用示例

### 健康检查
```javascript
// 直接调用
const result = await chatAPI.healthCheck()

// 返回示例
{
  "success": true,
  "message": "服务运行正常",
  "data": {
    "timestamp": 1754453141
  }
}
```

### 发送聊天消息
```javascript
const response = await chatAPI.sendMessage(
  sessionID,    // 会话ID
  userID,       // 用户ID
  message       // 消息内容
)
```

### 饮食分析
```javascript
const result = await aiAPI.analyzeDiet(
  userID,       // 用户ID
  imageData,    // 图片数据
  '',           // 图片URL
  dietGoal,     // 饮食目标
  allergies,    // 过敏信息
  mealType      // 餐饮类型
)
```

## 🔗 请求配置

### 超时设置
- 默认超时: 30秒
- 健康检查: 5秒

### 请求头
```javascript
header: {
  'Content-Type': 'application/json'
}
```

### 流式请求
```javascript
header: {
  'Content-Type': 'application/json',
  'Accept': 'text/event-stream',
  'Cache-Control': 'no-cache'
}
```

## 🚀 部署状态

✅ **后端服务**: 正常运行  
✅ **API连接**: 测试通过  
✅ **前端配置**: 已更新  
✅ **外部访问**: 可正常访问  

## 🛠 故障排除

### 连接问题
1. 检查服务器状态: `curl http://121.40.185.65:8080/`
2. 验证API配置: `node check-api-config.js`
3. 查看网络环境是否能访问服务器IP

### 配置问题
1. 确认 `config/api.js` 中的baseURL正确
2. 检查当前环境变量 `env` 设置
3. 验证API版本号是否匹配

### 微信小程序开发
1. 在微信开发者工具中添加服务器域名到合法域名列表
2. 开发阶段可在"详情"->"本地设置"中勾选"不校验合法域名"

---

**配置更新时间**: 2025年8月6日  
**API服务器**: 121.40.185.65:8080  
**配置状态**: ✅ 已完成 
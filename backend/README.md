# MyAI Backend

这是一个基于Go语言的后端服务，集成了数据库和Redis缓存功能。

## 功能特性

- 🗄️ **数据库集成**: 使用MySQL数据库存储用户数据、分析记录、聊天会话等
- 🔄 **Redis缓存**: 使用Redis进行数据缓存，提升性能
- 🤖 **AI服务**: 集成通义千问API，提供智能健康分析
- 💬 **聊天功能**: 支持多轮对话，会话管理
- 📊 **分析记录**: 记录所有AI分析结果，支持历史查询

## 技术栈

- **框架**: Gin
- **数据库**: MySQL + GORM
- **缓存**: Redis
- **AI服务**: 通义千问API
- **环境配置**: godotenv

## 数据库表结构

### users - 用户表
- `id`: 用户ID (主键)
- `open_id`: 微信OpenID (唯一索引)
- `nickname`: 昵称
- `avatar`: 头像URL
- `gender`: 性别
- `age`: 年龄
- `height`: 身高
- `weight`: 体重
- `created_at`: 创建时间
- `updated_at`: 更新时间

### analysis_records - 分析记录表
- `id`: 记录ID (主键)
- `user_id`: 用户ID (外键)
- `type`: 分析类型 (diet/tcm/health_profile/video)
- `request_data`: 请求数据 (JSON)
- `response_data`: 响应数据 (JSON)
- `status`: 状态
- `created_at`: 创建时间
- `updated_at`: 更新时间

### chat_sessions - 聊天会话表
- `id`: 会话ID (主键)
- `user_id`: 用户ID (外键)
- `title`: 会话标题
- `created_at`: 创建时间
- `updated_at`: 更新时间

### chat_messages - 聊天消息表
- `id`: 消息ID (主键)
- `session_id`: 会话ID (外键)
- `user_id`: 用户ID (外键)
- `content`: 消息内容
- `sender`: 发送者 (user/ai)
- `type`: 消息类型 (text/image/voice)
- `created_at`: 创建时间
- `updated_at`: 更新时间

## 环境配置

### 环境变量优先级
1. 系统环境变量（最高优先级）
2. `.env` 文件
3. 默认值（最低优先级）

### 必需配置
复制 `env.example` 文件为 `.env` 并配置以下必需的环境变量：

```bash
# 数据库配置（必需）
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=myai_db
DB_CHARSET=utf8mb4

# Redis配置（必需）
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### AI服务配置
`DASHSCOPE_API_KEY` 可以从系统环境变量中读取，无需在 `.env` 文件中设置：

```bash
# 方式1：系统环境变量（推荐）
export DASHSCOPE_API_KEY=your_dashscope_api_key

# 方式2：.env文件（如果系统环境变量未设置）
DASHSCOPE_API_KEY=your_dashscope_api_key
```

**优势：**
- 🔒 **安全性更高**：敏感信息不存储在代码文件中
- 🔄 **灵活性更好**：可以在不同环境中使用不同的配置
- 🚀 **部署更简单**：生产环境直接使用系统环境变量

### 可选配置
```bash
# AI服务可选配置
QIANWEN_BASE_URL=https://dashscope.aliyuncs.com/api/v1
QIANWEN_MODEL=qwen-turbo

# 服务器配置（可选）
PORT=8080
GIN_MODE=debug
```

## 安装和运行

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 配置数据库

确保MySQL服务已启动，并创建数据库：

```sql
CREATE DATABASE myai_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 3. 配置Redis

确保Redis服务已启动。

### 4. 测试配置（可选）

```bash
# 测试环境变量配置
go run cmd/test_config/main.go
```

### 5. 运行服务

```bash
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动。

## API接口

### 健康检查
- `GET /api/v1/health` - 服务健康检查

### 聊天功能
- `POST /api/v1/chat/sessions` - 创建聊天会话
- `GET /api/v1/chat/sessions` - 获取会话列表
- `POST /api/v1/chat/messages` - 发送消息
- `GET /api/v1/chat/messages` - 获取消息列表

### AI分析服务
- `POST /api/v1/ai/diet/analyze` - 饮食分析
- `POST /api/v1/ai/tcm/analyze` - 中医分析
- `POST /api/v1/ai/health-profile/analyze` - 健康档案分析
- `POST /api/v1/ai/video/analyze` - 视频分析

## 缓存策略

### Redis缓存
- **用户信息**: 缓存30分钟
- **分析结果**: 缓存1小时
- **会话列表**: 缓存15分钟

### 缓存键命名规范
- 用户信息: `user:{user_id}`
- 分析记录: `analysis:{user_id}:{type}`
- 会话列表: `sessions:{user_id}`

## 开发说明

### 项目结构
```
backend/
├── cmd/server/          # 主程序入口
├── config/              # 配置文件
├── handlers/            # HTTP处理器
├── middleware/          # 中间件
├── models/              # 数据模型
├── routes/              # 路由配置
└── services/            # 业务服务层
```

### 添加新功能
1. 在 `models/` 中定义数据模型
2. 在 `services/` 中实现业务逻辑
3. 在 `handlers/` 中处理HTTP请求
4. 在 `routes/` 中配置路由

## 注意事项

1. 确保数据库和Redis服务正常运行
2. 配置正确的API密钥
3. 生产环境建议使用环境变量而不是.env文件
4. 定期备份数据库数据 
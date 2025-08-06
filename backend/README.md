# MyAI Backend

基于Go语言和Gin框架的健康管理AI后端服务。

## 项目结构

```
backend/
├── cmd/server/              # 主程序入口
│   └── main.go
├── config/                  # 配置文件
│   ├── ai.go               # AI服务配置
│   ├── database.go         # 数据库配置
│   └── redis.go            # Redis配置
├── handlers/               # HTTP处理器
│   ├── ai_services.go      # AI服务处理器
│   ├── chat.go             # 聊天处理器
│   ├── exercise_video.go   # 运动视频处理器
│   ├── health_profile.go   # 健康档案处理器
│   ├── health_tag_handler.go # 健康标签处理器
│   ├── image_handler.go    # 图片处理器
│   ├── usage_stats_handler.go # 使用统计处理器
│   ├── user_diet_record_handler.go # 饮食记录处理器
│   └── user.go             # 用户处理器
├── middleware/             # 中间件
│   ├── cors.go             # CORS中间件
│   └── logger.go           # 日志中间件
├── models/                 # 数据模型
│   ├── ai_services.go      # AI服务相关模型
│   ├── analysis_record.go  # 分析记录模型
│   ├── chat.go             # 聊天相关模型
│   ├── exercise_video.go   # 运动视频模型
│   ├── health_profile.go   # 健康档案模型
│   ├── usage_stats.go      # 使用统计模型
│   ├── user_diet_record.go # 饮食记录模型
│   └── user.go             # 用户模型
├── routes/                 # 路由配置
│   └── routes.go
├── services/               # 业务服务层
│   ├── ai.go               # AI服务
│   ├── ai_logger.go        # AI日志服务
│   ├── analysis_service.go # 分析服务
│   ├── chat_service.go     # 聊天服务
│   ├── database.go         # 数据库服务
│   ├── exercise_video_service.go # 运动视频服务
│   ├── health_profile_service.go # 健康档案服务
│   ├── health_tag_service.go     # 健康标签服务
│   ├── image_service.go    # 图片服务
│   ├── info_extractor.go   # 信息提取服务
│   ├── redis.go            # Redis服务
│   ├── usage_stats_service.go    # 使用统计服务
│   ├── user_diet_record_service.go # 饮食记录服务
│   └── user_service.go     # 用户服务
├── utils/                  # 工具函数
│   ├── json_parser.go      # JSON解析工具
│   ├── logger.go           # 日志工具
│   ├── response.go         # 响应工具
│   ├── uuid.go             # UUID工具
│   └── validator.go        # 验证工具
├── scripts/                # 脚本文件
│   ├── init_db.sql         # 数据库初始化脚本
│   ├── start.sh            # 启动脚本
│   └── restart.sh          # 重启脚本
├── logs/                   # 日志文件
├── go.mod                  # Go模块文件
├── go.sum                  # Go依赖校验文件
├── env.example             # 环境变量示例
└── README.md               # 项目说明文档
```

## 数据库表结构

### users - 用户表
- `id` - 用户ID (主键)
- `open_id` - 微信OpenID (唯一索引)
- `nickname` - 昵称
- `avatar` - 头像URL
- `gender` - 性别
- `age` - 年龄
- `height` - 身高
- `weight` - 体重
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 删除时间

### analysis_records - 分析记录表
- `id` - 记录ID (主键)
- `user_id` - 用户ID (外键)
- `type` - 分析类型
- `request_data` - 请求数据
- `response_data` - 响应数据
- `status` - 状态
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 删除时间

### chat_sessions - 聊天会话表
- `id` - 会话ID (主键)
- `user_id` - 用户ID (外键)
- `title` - 会话标题
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 删除时间

### chat_messages - 聊天消息表
- `id` - 消息ID (主键)
- `session_id` - 会话ID (外键)
- `user_id` - 用户ID (外键)
- `content` - 消息内容
- `sender` - 发送者
- `type` - 消息类型
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 删除时间

### exercise_videos - 运动视频记录表
- `id` - 视频ID (主键)
- `user_id` - 用户ID (外键)
- `video_data` - 视频数据
- `video_name` - 视频名称
- `action_type` - 运动类型
- `duration` - 视频时长
- `file_size` - 文件大小
- `analysis_result` - AI分析结果
- `score` - 运动评分
- `search_count` - 搜索次数
- `status` - 状态
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 删除时间

### daily_recommendations - 每日推荐菜品表
- `id` - 菜品ID (主键)
- `name` - 菜品名称
- `description` - 菜品描述
- `calories` - 卡路里
- `protein` - 蛋白质
- `carbs` - 碳水化合物
- `fat` - 脂肪
- `health_score` - 健康评分
- `image_data` - 图片数据
- `category` - 菜品分类
- `created_at` - 创建时间
- `updated_at` - 更新时间

### usage_stats - 使用统计表
- `id` - 统计ID (主键)
- `user_id` - 用户ID
- `chat_count` - 聊天次数
- `diet_analysis_count` - 饮食分析次数
- `tcm_analysis_count` - 中医分析次数
- `exercise_records` - 运动记录数
- `last_chat_time` - 最后聊天时间
- `chat_sessions` - 聊天会话
- `created_at` - 创建时间
- `updated_at` - 更新时间

### user_diet_records - 用户饮食记录表
- `id` - 记录ID (主键)
- `user_id` - 用户ID (外键)
- `meal_type` - 餐次类型
- `dishes` - 菜品信息
- `created_at` - 创建时间
- `updated_at` - 更新时间
- `deleted_at` - 删除时间

## API接口

### 健康检查
- `GET /api/v1/health` - 服务健康检查

### 用户管理
- `POST /api/v1/user/register` - 用户注册
- `POST /api/v1/user/get` - 获取用户信息
- `POST /api/v1/user/update` - 更新用户信息
- `POST /api/v1/user/update-nickname` - 更新用户昵称

### 饮食记录
- `POST /api/v1/diet-records/create` - 创建饮食记录
- `POST /api/v1/diet-records/recent` - 获取最近饮食记录

### 健康档案
- `POST /api/v1/health-profile/get` - 获取健康档案
- `POST /api/v1/health-profile/update` - 更新健康档案
- `DELETE /api/v1/health-profile/delete` - 删除健康档案

### 健康标签
- `POST /api/v1/health-tags/generate` - 生成健康标签
- `POST /api/v1/health-tags/update` - 更新健康标签
- `POST /api/v1/health-tags/get` - 获取健康标签

### 使用统计
- `GET /api/v1/usage-stats/get` - 获取使用统计
- `POST /api/v1/usage-stats/update` - 更新使用统计
- `POST /api/v1/usage-stats/increment-chat` - 增加聊天次数
- `POST /api/v1/usage-stats/increment-diet` - 增加饮食分析次数
- `POST /api/v1/usage-stats/increment-tcm` - 增加中医分析次数
- `POST /api/v1/usage-stats/increment-exercise` - 增加运动记录数
- `POST /api/v1/usage-stats/add-session` - 添加聊天会话
- `POST /api/v1/usage-stats/sync` - 同步本地数据

### 聊天功能
- `POST /api/v1/chat/sessions` - 创建聊天会话
- `GET /api/v1/chat/sessions` - 获取会话列表
- `GET /api/v1/chat/sessions/active` - 获取活跃会话
- `DELETE /api/v1/chat/sessions` - 删除会话
- `POST /api/v1/chat/messages` - 发送消息
- `POST /api/v1/chat/messages/stream` - 流式发送消息
- `GET /api/v1/chat/messages` - 获取消息列表

### AI分析服务
- `POST /api/v1/ai/analyze-diet` - 饮食分析
- `POST /api/v1/ai/analyze-tcm` - 中医分析
- `POST /api/v1/ai/analyze-health-profile` - 健康档案分析
- `POST /api/v1/ai/analyze-video` - 视频分析
- `POST /api/v1/ai/smart-recommendation` - 智能推荐

### 分析记录
- `POST /api/v1/analysis/save` - 保存分析记录
- `GET /api/v1/analysis/records` - 获取分析记录
- `DELETE /api/v1/analysis/records/:id` - 删除分析记录
- `DELETE /api/v1/analysis/records` - 清空用户分析记录

### 运动视频
- `POST /api/v1/videos/upload` - 上传视频
- `GET /api/v1/videos/list` - 获取视频列表
- `GET /api/v1/videos/:id` - 获取视频详情
- `PUT /api/v1/videos/:id` - 更新视频
- `DELETE /api/v1/videos/:id` - 删除视频
- `GET /api/v1/videos/popular-actions` - 获取热门动作
- `GET /api/v1/videos/stats` - 获取视频统计

### 每日推荐
- `GET /api/v1/dishes/recommendations` - 获取每日推荐
- `POST /api/v1/dishes/recommendations` - 创建每日推荐
- `PUT /api/v1/dishes/recommendations/:id` - 更新每日推荐
- `DELETE /api/v1/dishes/recommendations/:id` - 删除每日推荐 # 测试自动部署

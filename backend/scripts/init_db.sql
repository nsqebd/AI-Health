-- 创建数据库
CREATE DATABASE IF NOT EXISTS myai_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE myai_db;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY,
    open_id VARCHAR(100) UNIQUE NOT NULL,
    nickname VARCHAR(100),
    avatar VARCHAR(500),
    gender VARCHAR(10),
    age INT DEFAULT 0,
    height DECIMAL(5,2) DEFAULT 0,
    weight DECIMAL(5,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_open_id (open_id),
    INDEX idx_deleted_at (deleted_at)
);

-- 创建分析记录表
CREATE TABLE IF NOT EXISTS analysis_records (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    type VARCHAR(50) NOT NULL,
    request_data LONGTEXT,
    response_data LONGTEXT,
    status VARCHAR(20) DEFAULT 'completed',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_type (type),
    INDEX idx_created_at (created_at),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建聊天会话表
CREATE TABLE IF NOT EXISTS chat_sessions (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    title VARCHAR(200),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_updated_at (updated_at),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建聊天消息表
CREATE TABLE IF NOT EXISTS chat_messages (
    id VARCHAR(36) PRIMARY KEY,
    session_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    content LONGTEXT,
    sender VARCHAR(20) NOT NULL,
    type VARCHAR(20) DEFAULT 'text',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_session_id (session_id),
    INDEX idx_user_id (user_id),
    INDEX idx_created_at (created_at),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (session_id) REFERENCES chat_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建运动视频记录表
CREATE TABLE IF NOT EXISTS exercise_videos (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    video_data LONGTEXT NOT NULL COMMENT 'Base64编码的视频数据',
    video_name VARCHAR(200) COMMENT '视频名称',
    action_type VARCHAR(50) COMMENT '运动类型（深蹲、俯卧撑等）',
    duration INT COMMENT '视频时长（秒）',
    file_size BIGINT COMMENT '文件大小（字节）',
    analysis_result LONGTEXT COMMENT 'AI分析结果',
    score INT COMMENT '运动评分（0-100）',
    search_count INT DEFAULT 1 COMMENT '搜索次数',
    status VARCHAR(20) DEFAULT 'uploaded' COMMENT '状态：uploaded, analyzed, deleted',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_action_type (action_type),
    INDEX idx_created_at (created_at),
    INDEX idx_status (status),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建每日推荐菜品表
CREATE TABLE IF NOT EXISTS daily_recommendations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL COMMENT '菜品名称',
    description TEXT COMMENT '菜品描述',
    calories INT NOT NULL COMMENT '卡路里',
    protein DECIMAL(5,2) NOT NULL COMMENT '蛋白质(g)',
    carbs DECIMAL(5,2) NOT NULL COMMENT '碳水化合物(g)',
    fat DECIMAL(5,2) NOT NULL COMMENT '脂肪(g)',
    health_score INT NOT NULL COMMENT '健康评分(0-100)',
    image_data LONGTEXT NOT NULL COMMENT 'Base64编码的图片数据',
    category VARCHAR(50) COMMENT '菜品分类',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 创建使用统计表
CREATE TABLE IF NOT EXISTS `usage_stats` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` varchar(255) NOT NULL,
  `chat_count` int DEFAULT 0,
  `diet_analysis_count` int DEFAULT 0,
  `tcm_analysis_count` int DEFAULT 0,
  `exercise_records` int DEFAULT 0,
  `last_chat_time` datetime DEFAULT NULL,
  `chat_sessions` text,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci; 


-- 插入测试数据（可选）
INSERT INTO users (id, open_id, nickname, avatar, gender, age, height, weight) VALUES
('test-user-1', 'test_openid_1', '测试用户1', 'https://example.com/avatar1.jpg', '男', 25, 175.5, 70.0),
('test-user-2', 'test_openid_2', '测试用户2', 'https://example.com/avatar2.jpg', '女', 30, 165.0, 55.0)
ON DUPLICATE KEY UPDATE updated_at = CURRENT_TIMESTAMP;

-- 创建用户饮食记录表
CREATE TABLE IF NOT EXISTS user_diet_records (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL,
    meal_type VARCHAR(20) NOT NULL,
    dishes LONGTEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_user_id (user_id),
    INDEX idx_created_at (created_at),
    INDEX idx_deleted_at (deleted_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 显示表结构
SHOW TABLES;
DESCRIBE users;
DESCRIBE analysis_records;
DESCRIBE chat_sessions;
DESCRIBE chat_messages;
DESCRIBE user_diet_records; 
package config

import "os"

// AIConfig AI服务配置
type AIConfig struct {
	APIKey      string  `json:"api_key"`
	BaseURL     string  `json:"base_url"`
	Model       string  `json:"model"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
}

// NewAIConfig 创建AI配置
func NewAIConfig() *AIConfig {
	return &AIConfig{
		APIKey:      getEnv("DASHSCOPE_API_KEY", ""),
		BaseURL:     "https://dashscope.aliyuncs.com/compatible-mode/v1", // 使用OpenAI兼容接口
		Model:       getEnv("QIANWEN_MODEL", "qwen2.5-vl-72b-instruct"),  // 使用支持多模态的模型
		MaxTokens:   1500,                                                // 减少最大token数，避免过长回答
		Temperature: 0.1,                                                 // 降低温度，让模型更保守
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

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
		Model:       getEnv("QIANWEN_MODEL", "qwen-vl-plus"),             // 统一使用qwen2.5-omni-7b模型，支持文本、图片、视频
		MaxTokens:   2000,                                                // 适中的token数，平衡响应质量和速度
		Temperature: 0.3,                                                 // 适中的温度，保持创造性和准确性
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

package ai

import "context"

// AIService 通用AI服务接口
type AIService interface {
	// GenerateText 生成文本内容
	GenerateText(ctx context.Context, prompt string) (string, error)

	// GenerateStructuredResponse 生成结构化响应
	GenerateStructuredResponse(ctx context.Context, prompt string, schema interface{}) (string, error)

	// GenerateTextWithStream 生成文本内容（可选开启流式），onChunk在流式开启时被逐块回调
	GenerateTextWithStream(ctx context.Context, prompt string, enableStreaming bool, onChunk func(string) error) (string, error)

	// GetModelInfo 获取模型信息
	GetModelInfo() ModelInfo
}

// ModelInfo 模型信息
type ModelInfo struct {
	Provider    string  `json:"provider"`    // 提供商：openai、anthropic、gemini等
	ModelName   string  `json:"model_name"`  // 模型名称
	MaxTokens   int     `json:"max_tokens"`  // 最大token数
	Temperature float64 `json:"temperature"` // 温度参数
}

// AIConfig AI配置
type AIConfig struct {
	Provider    string  `json:"provider"`    // AI提供商
	APIKey      string  `json:"api_key"`     // API密钥
	ModelName   string  `json:"model_name"`  // 模型名称
	Temperature float64 `json:"temperature"` // 温度参数
	MaxTokens   int     `json:"max_tokens"`  // 最大tokens
	BaseURL     string  `json:"base_url"`    // 自定义API地址（可选）
}

package ai

import (
	"fmt"
	"log"
)

// ServiceType AI服务类型
type ServiceType string

const (
	ServiceTypeLangchain ServiceType = "langchain"
	ServiceTypeGemini    ServiceType = "gemini"
)

// Factory AI服务工厂
type Factory struct {
	defaultConfig AIConfig
}

// NewFactory 创建新的AI服务工厂
func NewFactory() *Factory {
	return &Factory{
		defaultConfig: LoadConfigFromEnv(),
	}
}

// CreateService 创建AI服务
func (f *Factory) CreateService(serviceType ServiceType, config ...AIConfig) (AIService, error) {
	// 使用提供的配置或默认配置
	var cfg AIConfig
	if len(config) > 0 {
		cfg = config[0]
	} else {
		cfg = f.defaultConfig
	}

	log.Printf("🏭 创建AI服务 - 类型: %s, 提供商: %s", serviceType, cfg.Provider)

	switch serviceType {
	case ServiceTypeLangchain:
		return NewLangchainService(cfg)
	case ServiceTypeGemini:
		// 保持现有Gemini实现，这里暂时返回错误
		// 实际使用时可以创建GeminiService包装器
		return nil, fmt.Errorf("Gemini服务请使用原有实现")
	default:
		return nil, fmt.Errorf("不支持的AI服务类型: %s", serviceType)
	}
}

// CreateLangchainService 创建Langchain服务的便捷方法
func (f *Factory) CreateLangchainService(provider string, customConfig ...AIConfig) (AIService, error) {
	var cfg AIConfig
	if len(customConfig) > 0 {
		cfg = customConfig[0]
	} else {
		cfg = f.defaultConfig
		cfg.Provider = provider // 覆盖提供商
	}

	return f.CreateService(ServiceTypeLangchain, cfg)
}

// CreateOpenAIService 创建OpenAI服务
func (f *Factory) CreateOpenAIService(modelName string, customConfig ...AIConfig) (AIService, error) {
	var cfg AIConfig
	if len(customConfig) > 0 {
		cfg = customConfig[0]
	} else {
		cfg = f.defaultConfig
	}

	cfg.Provider = "openai"
	if modelName != "" {
		cfg.ModelName = modelName
	}

	return f.CreateService(ServiceTypeLangchain, cfg)
}

// GetSupportedProviders 获取支持的AI提供商列表
func (f *Factory) GetSupportedProviders() []string {
	return []string{
		"openai",
		"deepseek",
		// "anthropic", // TODO: 待实现
		// "ollama",    // TODO: 待实现
	}
}

// GetRecommendedModels 获取推荐的模型列表
func (f *Factory) GetRecommendedModels(provider string) []string {
	switch provider {
	case "openai":
		return []string{
			"gpt-4",
			"gpt-4-turbo",
			"gpt-3.5-turbo",
			"gpt-3.5-turbo-16k",
		}
	case "deepseek":
		return []string{
			"deepseek-chat",
			"deepseek-coder",
			"deepseek-reasoning",
		}
	case "anthropic":
		return []string{
			"claude-3-opus",
			"claude-3-sonnet",
			"claude-3-haiku",
		}
	default:
		return []string{}
	}
}

// CreateDeepSeekService 创建DeepSeek服务的便捷方法
func (f *Factory) CreateDeepSeekService(modelName string, customConfig ...AIConfig) (AIService, error) {
	var cfg AIConfig
	if len(customConfig) > 0 {
		cfg = customConfig[0]
	} else {
		cfg = f.defaultConfig
	}

	cfg.Provider = "deepseek"
	if modelName != "" {
		cfg.ModelName = modelName
	}

	return f.CreateService(ServiceTypeLangchain, cfg)
}

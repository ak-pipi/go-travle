package ai

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"go-gin-example/pkg/setting"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

// LangchainService 基于Langchaingo的AI服务实现
type LangchainService struct {
	llm    llms.Model
	config AIConfig
}

// NewLangchainService 创建新的Langchain AI服务
func NewLangchainService(config AIConfig) (*LangchainService, error) {
	log.Printf("🔧 创建Langchain AI服务 - 提供商: %s, 模型: %s", config.Provider, config.ModelName)

	var llm llms.Model
	var err error

	switch config.Provider {
	case "openai":
		llm, err = createOpenAILLM(config)
	case "deepseek":
		llm, err = createDeepSeekLLM(config)
	case "anthropic":
		// TODO: 添加Anthropic支持
		return nil, fmt.Errorf("Anthropic provider 暂未实现")
	case "ollama":
		// TODO: 添加Ollama支持
		return nil, fmt.Errorf("Ollama provider 暂未实现")
	default:
		return nil, fmt.Errorf("不支持的AI提供商: %s", config.Provider)
	}

	if err != nil {
		return nil, fmt.Errorf("创建LLM失败: %v", err)
	}

	log.Printf("✅ Langchain AI服务创建成功")

	return &LangchainService{
		llm:    llm,
		config: config,
	}, nil
}

// createOpenAILLM 创建OpenAI LLM
func createOpenAILLM(config AIConfig) (llms.Model, error) {
	options := []openai.Option{}

	// 设置API密钥
	if config.APIKey != "" {
		options = append(options, openai.WithToken(config.APIKey))
	}

	// 设置模型名称
	if config.ModelName != "" {
		options = append(options, openai.WithModel(config.ModelName))
	} else {
		options = append(options, openai.WithModel("gpt-3.5-turbo"))
	}

	// 设置自定义Base URL（如果提供）
	if config.BaseURL != "" {
		options = append(options, openai.WithBaseURL(config.BaseURL))
	}

	return openai.New(options...)
}

// createDeepSeekLLM 创建DeepSeek LLM（使用OpenAI兼容接口）
func createDeepSeekLLM(config AIConfig) (llms.Model, error) {
	// 从配置文件加载DeepSeek配置
	deepseekConfig := setting.GetDeepSeekConfig()

	// 验证配置
	if !setting.ValidateDeepSeekConfig() {
		return nil, fmt.Errorf("DeepSeek配置无效，请检查API密钥和配置文件")
	}

	log.Printf("🚀 创建DeepSeek LLM - 模型: %s", deepseekConfig.Model)
	log.Printf("📍 Base URL: %s", deepseekConfig.BaseURL)
	log.Printf("📍 Temperature: %.2f", deepseekConfig.Temperature)

	options := []openai.Option{}

	// 使用DeepSeek的API密钥
	options = append(options, openai.WithToken(deepseekConfig.APIKey))

	// 规范化 BaseURL，避免重复 /v1
	baseURL := deepseekConfig.BaseURL
	if strings.HasSuffix(strings.TrimRight(baseURL, "/"), "/v1") {
		options = append(options, openai.WithBaseURL(baseURL))
	} else {
		options = append(options, openai.WithBaseURL(strings.TrimRight(baseURL, "/")+"/v1"))
	}

	// 设置模型
	modelName := deepseekConfig.Model
	if config.ModelName != "" {
		modelName = config.ModelName // 允许通过参数覆盖
	}
	options = append(options, openai.WithModel(modelName))

	log.Printf("✅ DeepSeek LLM配置完成")

	return openai.New(options...)
}

// GenerateText 生成文本内容
func (ls *LangchainService) GenerateText(ctx context.Context, prompt string) (string, error) {
	log.Printf("🚀 使用Langchain生成文本内容")
	log.Printf("📝 提示词长度: %d字符", len(prompt))

	// 设置更长的超时时间 - 增加到1200秒（20分钟）支持复杂任务
	timeoutCtx, cancel := context.WithTimeout(ctx, 1200*time.Second)
	defer cancel()

	// 设置生成选项
	options := []llms.CallOption{}

	if ls.config.Temperature > 0 {
		options = append(options, llms.WithTemperature(ls.config.Temperature))
	}

	if ls.config.MaxTokens > 0 {
		options = append(options, llms.WithMaxTokens(ls.config.MaxTokens))
	}

	// 使用新的 GenerateContent 接口
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, "你是一个旅行定制专家，请根据用户的需求生成旅行计划"),
		llms.TextParts(llms.ChatMessageTypeHuman, prompt),
	}

	resp, err := ls.llm.GenerateContent(timeoutCtx, messages, options...)
	if err != nil {
		log.Printf("❌ Langchain文本生成失败: %v", err)
		return "", fmt.Errorf("AI文本生成失败: %v", err)
	}

	if resp == nil || len(resp.Choices) == 0 || resp.Choices[0] == nil {
		log.Printf("❌ Langchain返回内容为空")
		return "", fmt.Errorf("AI返回为空")
	}

	content := resp.Choices[0].Content
	log.Printf("✅ Langchain文本生成成功，响应长度: %d字符", len(content))

	return content, nil
}

// GenerateTextWithStream 生成文本内容（可选开启流式）
func (ls *LangchainService) GenerateTextWithStream(ctx context.Context, prompt string, enableStreaming bool, onChunk func(string) error) (string, error) {
	log.Printf("🚀 使用Langchain生成文本内容（流式: %v）", enableStreaming)
	log.Printf("📝 提示词长度: %d字符", len(prompt))

	// 超时：与非流式一致
	timeoutCtx, cancel := context.WithTimeout(ctx, 1200*time.Second)
	defer cancel()

	// 选项
	options := []llms.CallOption{}
	if ls.config.Temperature > 0 {
		options = append(options, llms.WithTemperature(ls.config.Temperature))
	}
	if ls.config.MaxTokens > 0 {
		options = append(options, llms.WithMaxTokens(ls.config.MaxTokens))
	}

	if enableStreaming && onChunk != nil {
		options = append(options, llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
			return onChunk(string(chunk))
		}))
	}

	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, "你是一个旅行定制专家，请根据用户的需求生成旅行计划。严格遵循用户需求与输出约束。"),
		llms.TextParts(llms.ChatMessageTypeHuman, prompt),
	}

	resp, err := ls.llm.GenerateContent(timeoutCtx, messages, options...)
	if err != nil {
		log.Printf("❌ Langchain文本生成失败: %v", err)
		return "", fmt.Errorf("AI文本生成失败: %v", err)
	}
	if resp == nil || len(resp.Choices) == 0 || resp.Choices[0] == nil {
		return "", fmt.Errorf("AI返回为空")
	}
	return resp.Choices[0].Content, nil
}

// GenerateStructuredResponse 生成结构化响应
func (ls *LangchainService) GenerateStructuredResponse(ctx context.Context, prompt string, schema interface{}) (string, error) {
	log.Printf("🚀 使用Langchain生成结构化响应")

	// 在提示词中添加JSON格式要求
	structuredPrompt := fmt.Sprintf(`%s

请严格按照JSON格式返回结果，不要包含任何其他文字说明。`, prompt)

	return ls.GenerateText(ctx, structuredPrompt)
}

// GetModelInfo 获取模型信息
func (ls *LangchainService) GetModelInfo() ModelInfo {
	return ModelInfo{
		Provider:    ls.config.Provider,
		ModelName:   ls.config.ModelName,
		MaxTokens:   ls.config.MaxTokens,
		Temperature: ls.config.Temperature,
	}
}

// LoadConfigFromEnv 从环境变量加载AI配置
func LoadConfigFromEnv() AIConfig {
	provider := getEnvOrDefault("AI_PROVIDER", "openai")

	var apiKey, modelName string
	var temperature float64
	var maxTokens int

	// 根据提供商设置默认值
	switch provider {
	case "deepseek":
		deepseekConfig := setting.GetDeepSeekConfig()
		apiKey = deepseekConfig.APIKey
		modelName = deepseekConfig.Model
		temperature = deepseekConfig.Temperature
		maxTokens = deepseekConfig.MaxTokens
	case "openai":
		apiKey = getEnvOrDefault("OPENAI_API_KEY", "")
		modelName = getEnvOrDefault("AI_MODEL_NAME", "gpt-3.5-turbo")
		temperature = getEnvFloat("AI_TEMPERATURE", 0.7)
		maxTokens = getEnvInt("AI_MAX_TOKENS", 2000)
	default:
		apiKey = getEnvOrDefault("OPENAI_API_KEY", "")
		modelName = getEnvOrDefault("AI_MODEL_NAME", "gpt-3.5-turbo")
		temperature = getEnvFloat("AI_TEMPERATURE", 0.7)
		maxTokens = getEnvInt("AI_MAX_TOKENS", 2000)
	}

	return AIConfig{
		Provider:    provider,
		APIKey:      apiKey,
		ModelName:   modelName,
		Temperature: temperature,
		MaxTokens:   maxTokens,
		BaseURL:     getEnvOrDefault("AI_BASE_URL", ""),
	}
}

// LoadConfigFromFile 从配置文件加载AI配置
func LoadConfigFromFile() AIConfig {
	// TODO: 实现从配置文件加载
	// 目前先返回环境变量配置
	return LoadConfigFromEnv()
}

// 辅助函数
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := fmt.Sscanf(value, "%f", new(float64)); parsed == 1 && err == nil {
			var result float64
			fmt.Sscanf(value, "%f", &result)
			return result
		}
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := fmt.Sscanf(value, "%d", new(int)); parsed == 1 && err == nil {
			var result int
			fmt.Sscanf(value, "%d", &result)
			return result
		}
	}
	return defaultValue
}

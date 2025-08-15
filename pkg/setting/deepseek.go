package setting

import (
	"log"
	"time"

	"github.com/go-ini/ini"
)

// DeepSeekSetting DeepSeek配置结构
type DeepSeekSetting struct {
	APIKey           string
	BaseURL          string
	Model            string
	Temperature      float64
	MaxTokens        int
	Timeout          time.Duration
	TopP             float64
	FrequencyPenalty float64
	PresencePenalty  float64
	EnableStreaming  bool
	MaxRetries       int
	RetryDelay       time.Duration
	ProxyURL         string
	DebugMode        bool
	RateLimitRPM     int
}

var DeepSeek = &DeepSeekSetting{}

func init() {
	setupDeepSeek()
}

// setupDeepSeek 初始化DeepSeek配置
func setupDeepSeek() {
	cfg, err := ini.Load("conf/deepseek.ini")
	if err != nil {
		log.Printf("⚠️ 无法加载DeepSeek配置文件: %v", err)
		setDeepSeekDefaults()
		return
	}

	deepseekSection := cfg.Section("deepseek")

	// 基础配置
	DeepSeek.APIKey = deepseekSection.Key("APIKey").String()
	DeepSeek.BaseURL = deepseekSection.Key("BaseURL").MustString("https://api.deepseek.com")
	DeepSeek.Model = deepseekSection.Key("Model").MustString("deepseek-chat")

	// 模型参数
	DeepSeek.Temperature = deepseekSection.Key("Temperature").MustFloat64(0.7)
	DeepSeek.MaxTokens = deepseekSection.Key("MaxTokens").MustInt(2000)
	DeepSeek.TopP = deepseekSection.Key("TopP").MustFloat64(0.95)
	DeepSeek.FrequencyPenalty = deepseekSection.Key("FrequencyPenalty").MustFloat64(0.0)
	DeepSeek.PresencePenalty = deepseekSection.Key("PresencePenalty").MustFloat64(0.0)

	// 超时和重试配置
	timeoutSeconds := deepseekSection.Key("Timeout").MustInt(60)
	DeepSeek.Timeout = time.Duration(timeoutSeconds) * time.Second
	DeepSeek.MaxRetries = deepseekSection.Key("MaxRetries").MustInt(3)
	retryDelaySeconds := deepseekSection.Key("RetryDelay").MustInt(1)
	DeepSeek.RetryDelay = time.Duration(retryDelaySeconds) * time.Second

	// 其他配置
	DeepSeek.EnableStreaming = deepseekSection.Key("EnableStreaming").MustBool(true)
	DeepSeek.ProxyURL = deepseekSection.Key("ProxyURL").String()
	DeepSeek.DebugMode = deepseekSection.Key("DebugMode").MustBool(false)
	DeepSeek.RateLimitRPM = deepseekSection.Key("RateLimitRPM").MustInt(10)

	log.Printf("🔧 DeepSeek配置加载成功:")
	log.Printf("📍 模型: %s", DeepSeek.Model)
	log.Printf("📍 Base URL: %s", DeepSeek.BaseURL)
	log.Printf("📍 Temperature: %.2f", DeepSeek.Temperature)
	log.Printf("📍 Max Tokens: %d", DeepSeek.MaxTokens)
	log.Printf("📍 Timeout: %v", DeepSeek.Timeout)
	log.Printf("📍 API密钥: %s", maskAPIKey(DeepSeek.APIKey))
}

// setDeepSeekDefaults 设置默认配置
func setDeepSeekDefaults() {
	DeepSeek.BaseURL = "https://api.deepseek.com"
	DeepSeek.Model = "deepseek-chat"
	DeepSeek.Temperature = 0.7
	DeepSeek.MaxTokens = 2000
	DeepSeek.Timeout = 60 * time.Second
	DeepSeek.TopP = 0.95
	DeepSeek.FrequencyPenalty = 0.0
	DeepSeek.PresencePenalty = 0.0
	DeepSeek.EnableStreaming = true
	DeepSeek.MaxRetries = 3
	DeepSeek.RetryDelay = 1 * time.Second
	DeepSeek.DebugMode = false
	DeepSeek.RateLimitRPM = 10

	log.Printf("📝 使用DeepSeek默认配置")
}

// maskAPIKey 遮掩API密钥用于日志显示
func maskAPIKey(apiKey string) string {
	if len(apiKey) == 0 {
		return "未配置"
	}
	if len(apiKey) <= 10 {
		return "sk-***"
	}
	return apiKey[:10] + "..."
}

// GetDeepSeekConfig 获取DeepSeek配置（用于外部调用）
func GetDeepSeekConfig() *DeepSeekSetting {
	return DeepSeek
}

// ValidateDeepSeekConfig 验证DeepSeek配置
func ValidateDeepSeekConfig() bool {
	if DeepSeek.APIKey == "" {
		log.Printf("⚠️ DeepSeek API密钥未配置")
		return false
	}

	if DeepSeek.BaseURL == "" {
		log.Printf("⚠️ DeepSeek Base URL未配置")
		return false
	}

	if DeepSeek.Model == "" {
		log.Printf("⚠️ DeepSeek模型未配置")
		return false
	}

	return true
}

// IsDeepSeekAvailable 检查DeepSeek是否可用
func IsDeepSeekAvailable() bool {
	return ValidateDeepSeekConfig()
}

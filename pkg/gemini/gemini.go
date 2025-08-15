package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-ini/ini"
	"google.golang.org/genai"
)

// Config Gemini API 配置
type Config struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

// Client Gemini API 客户端
type Client struct {
	config *Config
	client *genai.Client
}

// NewClient 创建新的 Gemini 客户端
func NewClient() *Client {
	config := loadConfig()
	log.Printf("🔧 使用Google官方genai库创建Gemini客户端")
	log.Printf("📍 模型: %s", config.Model)
	log.Printf("📍 API密钥: %s...", config.APIKey[:10])

	ctx := context.Background()

	// 检查代理设置
	httpProxy := os.Getenv("HTTP_PROXY")
	httpsProxy := os.Getenv("HTTPS_PROXY")

	if httpProxy != "" || httpsProxy != "" {
		log.Printf("🌐 检测到代理设置 - HTTP_PROXY: %s, HTTPS_PROXY: %s", httpProxy, httpsProxy)
	}

	// 创建自定义HTTP客户端，设置更长的超时时间
	httpClient := &http.Client{
		Timeout: 5 * time.Minute, // 减少超时时间，避免长时间等待
		Transport: &http.Transport{
			MaxIdleConns:       10,
			IdleConnTimeout:    30 * time.Second,
			DisableCompression: true,
		},
	}

	// 使用API密钥和自定义HTTP客户端创建客户端配置
	clientConfig := &genai.ClientConfig{
		APIKey:     config.APIKey,
		HTTPClient: httpClient,
		HTTPOptions: genai.HTTPOptions{
			BaseURL: strings.TrimSuffix(config.BaseURL, "/"), // 确保BaseURL不以斜杠结尾
		},
	}

	// 创建客户端
	client, err := genai.NewClient(ctx, clientConfig)
	if err != nil {
		log.Printf("❌ 创建Gemini客户端失败: %v", err)
		return nil
	}

	log.Printf("✅ Gemini客户端创建成功")
	log.Printf("🌐 HTTP客户端超时设置: 5分钟")

	return &Client{
		config: config,
		client: client,
	}
}

// loadConfig 加载配置
func loadConfig() *Config {
	config := &Config{
		APIKey:  "AIzaSyCpuczvyRW9sSgYHj047U1WeLnE6JFFUk4",
		BaseURL: "https://generativelanguage.googleapis.com",
		Model:   "gemini-2.5-flash", // 使用标准模型，但启用思考功能
		Timeout: 300 * time.Second,  // 设置5分钟超时
	}

	// 首先尝试从环境变量获取
	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
		log.Printf("🔧 从环境变量加载API密钥")
	}

	// 然后尝试从配置文件读取
	if cfg, err := ini.Load("conf/gemini.ini"); err == nil {
		if geminiSection := cfg.Section("gemini"); geminiSection != nil {
			if apiKey := geminiSection.Key("APIKey").String(); apiKey != "" && apiKey != "AIzaSyCpuczvyRW9sSgYHj047U1WeLnE6JFFUk4" {
				config.APIKey = apiKey
				log.Printf("🔧 从配置文件加载API密钥")
			}
			if baseURL := geminiSection.Key("BaseURL").String(); baseURL != "" {
				config.BaseURL = baseURL
			}
			if model := geminiSection.Key("Model").String(); model != "" {
				config.Model = model
				log.Printf("🔧 从配置文件加载模型: %s", model)
			}
			if timeout := geminiSection.Key("Timeout").MustInt(0); timeout > 0 {
				config.Timeout = time.Duration(timeout) * time.Second
			}
		}
	}

	return config
}

// GenerateContent 生成内容（支持思考过程输出）
func (c *Client) GenerateContent(prompt string) (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("Gemini客户端未初始化")
	}

	log.Printf("🚀 开始使用Google官方genai库生成内容")
	log.Printf("📝 提示词长度: %d字符", len(prompt))
	log.Printf("🧠 启用思考过程输出，无超时限制")

	ctx := context.Background()
	if c.config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.config.Timeout)
		defer cancel()
		log.Printf("⏱️ 设置超时时间: %v", c.config.Timeout)
	} else {
		log.Printf("⏱️ 无超时限制，允许长时间思考")
	}

	// 创建内容
	contents := genai.Text(prompt)

	// 配置生成参数，启用思考过程
	config := &genai.GenerateContentConfig{
		ThinkingConfig: &genai.ThinkingConfig{
			IncludeThoughts: true, // 启用思考功能
		},
	}

	log.Printf("📡 发送请求到Gemini API（启用思考过程）")
	log.Printf("🌐 目标URL: https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", c.config.Model)
	startTime := time.Now()

	// 调用API生成内容（启用思考功能）
	resp, err := c.client.Models.GenerateContent(ctx, c.config.Model, contents, config)
	requestDuration := time.Since(startTime)

	if err != nil {
		log.Printf("❌ Gemini API调用失败: %v", err)
		log.Printf("⏱️ 请求耗时: %v", requestDuration)
		log.Printf("🔍 错误类型: %T", err)

		// 添加网络诊断信息
		if strings.Contains(err.Error(), "timeout") {
			log.Printf("⚠️ 检测到超时错误，可能原因:")
			log.Printf("   - 网络连接问题")
			log.Printf("   - API密钥无效")
			log.Printf("   - 模型名称错误: %s", c.config.Model)
			log.Printf("   - 防火墙或代理设置")
		}

		return "", fmt.Errorf("Gemini API调用失败: %v", err)
	}

	log.Printf("✅ Gemini API调用成功")
	log.Printf("⏱️ 请求耗时: %v", requestDuration)

	if len(resp.Candidates) == 0 {
		log.Printf("❌ 响应中没有候选结果")
		return "", fmt.Errorf("no candidates in response")
	}

	if len(resp.Candidates[0].Content.Parts) == 0 {
		log.Printf("❌ 候选结果中没有内容部分")
		return "", fmt.Errorf("no content parts in response")
	}

	// 提取文本内容
	var result string
	for _, part := range resp.Candidates[0].Content.Parts {
		if part.Text != "" {
			result += part.Text
		}
	}

	log.Printf("✅ 成功获取生成内容，长度: %d字符", len(result))

	// 记录完成原因
	if resp.Candidates[0].FinishReason != "" {
		log.Printf("🛡️ 完成原因: %s", resp.Candidates[0].FinishReason)
	}

	// 记录使用统计
	if resp.UsageMetadata != nil {
		log.Printf("📊 使用统计 - 提示词tokens: %d, 响应tokens: %d, 总tokens: %d",
			resp.UsageMetadata.PromptTokenCount,
			resp.UsageMetadata.CandidatesTokenCount,
			resp.UsageMetadata.TotalTokenCount)
	}

	return result, nil
}

// GenerateContentSimple 生成内容（简单模式，无思考过程）
func (c *Client) GenerateContentSimple(prompt string) (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("Gemini客户端未初始化")
	}

	log.Printf("🚀 开始使用Google官方genai库生成内容（简单模式）")
	log.Printf("📝 提示词长度: %d字符", len(prompt))

	// 使用重试机制
	maxRetries := 3
	for attempt := 1; attempt <= maxRetries; attempt++ {
		log.Printf("🔄 第%d次尝试（共%d次）", attempt, maxRetries)

		result, err := c.generateWithRetry(prompt)
		if err == nil {
			return result, nil
		}

		log.Printf("⚠️ 第%d次尝试失败: %v", attempt, err)

		// 如果是网络相关错误或服务过载，继续重试
		if strings.Contains(err.Error(), "unexpected EOF") ||
			strings.Contains(err.Error(), "timeout") ||
			strings.Contains(err.Error(), "connection reset") ||
			strings.Contains(err.Error(), "overloaded") ||
			strings.Contains(err.Error(), "UNAVAILABLE") {
			if attempt < maxRetries {
				waitTime := time.Duration(attempt) * 2 * time.Second
				log.Printf("⏰ 网络错误，等待%v后重试...", waitTime)
				time.Sleep(waitTime)
				continue
			}
		} else {
			// 非网络错误，直接返回
			return "", err
		}
	}

	return "", fmt.Errorf("网络重试失败，请检查网络连接或代理设置")
}

// generateWithRetry 单次生成尝试
func (c *Client) generateWithRetry(prompt string) (string, error) {
	// 设置较短的超时时间，避免长时间等待
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// 创建内容
	contents := genai.Text(prompt)

	log.Printf("📡 发送请求到Gemini API")
	startTime := time.Now()

	// 调用API生成内容（无思考配置）
	resp, err := c.client.Models.GenerateContent(ctx, c.config.Model, contents, nil)
	requestDuration := time.Since(startTime)

	if err != nil {
		log.Printf("❌ Gemini API调用失败: %v", err)
		log.Printf("⏱️ 请求耗时: %v", requestDuration)
		return "", err
	}

	log.Printf("✅ Gemini API调用成功")
	log.Printf("⏱️ 请求耗时: %v", requestDuration)

	if len(resp.Candidates) == 0 {
		log.Printf("❌ 响应中没有候选结果")
		return "", fmt.Errorf("no candidates in response")
	}

	if len(resp.Candidates[0].Content.Parts) == 0 {
		log.Printf("❌ 候选结果中没有内容部分")
		return "", fmt.Errorf("no content parts in response")
	}

	// 提取文本内容
	var result string
	for _, part := range resp.Candidates[0].Content.Parts {
		if part.Text != "" {
			result += part.Text
		}
	}

	log.Printf("✅ 成功获取生成内容，长度: %d字符", len(result))

	// 记录完成原因
	if resp.Candidates[0].FinishReason != "" {
		log.Printf("🛡️ 完成原因: %s", resp.Candidates[0].FinishReason)
	}

	// 记录使用统计
	if resp.UsageMetadata != nil {
		log.Printf("📊 使用统计 - 提示词tokens: %d, 响应tokens: %d, 总tokens: %d",
			resp.UsageMetadata.PromptTokenCount,
			resp.UsageMetadata.CandidatesTokenCount,
			resp.UsageMetadata.TotalTokenCount)
	}

	return result, nil
}

// GenerateMatchPrediction 生成比赛预测（启用思考过程）
func (c *Client) GenerateMatchPrediction(team1, team2 string) (string, error) {
	prompt := fmt.Sprintf(`请分析%s和%s这两支足球队的比赛，并给出详细的预测结果。请考虑以下因素：
1. 两支球队的历史交锋记录
2. 最近的比赛状态和表现
3. 球员伤病情况
4. 主客场优势
5. 联赛排名和积分情况

请以JSON格式返回预测结果，包含以下字段：
{
  "prediction": "预测结果（如：主队胜/客队胜/平局）",
  "confidence": "置信度（0-100）",
  "score": "预测比分（如：2-1）",
  "analysis": "详细分析",
  "key_factors": ["关键因素1", "关键因素2", "关键因素3"]
}

请确保返回的是有效的JSON格式。`, team1, team2)

	log.Printf("🏈 生成比赛预测 - %s vs %s", team1, team2)
	log.Printf("🧠 启用思考过程，允许长时间分析")
	return c.GenerateContent(prompt)
}

// GenerateMatchPredictionSimple 生成比赛预测（简单模式）
func (c *Client) GenerateMatchPredictionSimple(team1, team2 string) (string, error) {
	prompt := fmt.Sprintf(`请分析%s和%s这两支足球队的比赛，并给出详细的预测结果。请考虑以下因素：
1. 两支球队的历史交锋记录
2. 最近的比赛状态和表现
3. 球员伤病情况
4. 主客场优势
5. 联赛排名和积分情况

请以JSON格式返回预测结果，包含以下字段：
{
  "prediction": "预测结果（如：主队胜/客队胜/平局）",
  "confidence": "置信度（0-100）",
  "score": "预测比分（如：2-1）",
  "analysis": "详细分析",
  "key_factors": ["关键因素1", "关键因素2", "关键因素3"]
}

请确保返回的是有效的JSON格式。`, team1, team2)

	log.Printf("🏈 生成比赛预测（简单模式）- %s vs %s", team1, team2)
	return c.GenerateContentSimple(prompt)
}

// ThinkingCallback 思考过程回调函数类型
type ThinkingCallback func(step, message, details string, metadata map[string]interface{})

// GenerateContentWithThinking 生成内容并展示真实的AI思考过程
func (c *Client) GenerateContentWithThinking(prompt string, enableThinking bool, callback ThinkingCallback) (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("Gemini客户端未初始化")
	}

	ctx := context.Background()

	// 构建包含思考过程的提示词
	var fullPrompt string
	if enableThinking {
		fullPrompt = fmt.Sprintf(`你是一个专业的AI助手。请按照以下格式回答：

<thinking>
请在这里展示你的真实思考过程，包括：
1. 问题分析：如何理解用户的需求
2. 信息提取：从输入中识别关键信息
3. 推理过程：基于什么逻辑得出结论
4. 方案设计：如何构建解决方案
5. 质量检查：如何确保回答的准确性

请用自然语言描述你的思考过程，就像你在和同事讨论问题一样。
</thinking>

<answer>
请在这里提供最终的回答内容。
</answer>

用户问题：%s`, prompt)
	} else {
		fullPrompt = prompt
	}

	// 创建内容
	contents := genai.Text(fullPrompt)

	// 配置生成参数，启用思考过程
	config := &genai.GenerateContentConfig{
		ThinkingConfig: &genai.ThinkingConfig{
			IncludeThoughts: true, // 启用思考功能
		},
	}

	// 调用API生成内容（启用思考功能）
	resp, err := c.client.Models.GenerateContent(ctx, c.config.Model, contents, config)
	if err != nil {
		return "", fmt.Errorf("生成内容失败: %v", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("AI未返回有效响应")
	}

	// 解析响应，提取思考过程和最终答案
	result := c.parseThinkingResponse(resp, callback)

	return result, nil
}

// parseThinkingResponse 解析AI响应，提取思考过程和最终答案
func (c *Client) parseThinkingResponse(resp *genai.GenerateContentResponse, callback ThinkingCallback) string {
	if len(resp.Candidates) == 0 {
		return ""
	}

	content := resp.Candidates[0].Content
	if len(content.Parts) == 0 {
		return ""
	}

	// 提取文本内容
	var responseText string
	for _, part := range content.Parts {
		if part.Text != "" {
			responseText += part.Text
		}
	}

	// 如果启用了思考过程回调，解析并调用回调
	if callback != nil {
		c.extractAndCallThinkingCallback(responseText, callback)
	}

	// 提取最终答案部分
	return c.extractAnswerFromResponse(responseText)
}

// extractAndCallThinkingCallback 从响应中提取思考过程并调用回调
func (c *Client) extractAndCallThinkingCallback(responseText string, callback ThinkingCallback) {
	// 查找思考过程部分
	thinkingStart := strings.Index(responseText, "<thinking>")
	thinkingEnd := strings.Index(responseText, "</thinking>")

	if thinkingStart != -1 && thinkingEnd != -1 && thinkingEnd > thinkingStart {
		thinkingContent := responseText[thinkingStart+10 : thinkingEnd]
		thinkingContent = strings.TrimSpace(thinkingContent)

		// 解析思考过程的不同步骤
		steps := c.parseThinkingSteps(thinkingContent)

		// 为每个步骤调用回调
		for i, step := range steps {
			metadata := map[string]interface{}{
				"step_number": i + 1,
				"total_steps": len(steps),
				"confidence":  0.8 + float64(i)*0.05, // 模拟置信度递增
			}

			callback(step.title, step.message, step.details, metadata)
		}
	}
}

// ThinkingStep 思考步骤结构
type ThinkingStep struct {
	title   string
	message string
	details string
}

// parseThinkingSteps 解析思考过程为多个步骤
func (c *Client) parseThinkingSteps(thinkingContent string) []ThinkingStep {
	var steps []ThinkingStep

	// 按行分割思考内容
	lines := strings.Split(thinkingContent, "\n")
	var currentStep ThinkingStep
	var currentDetails []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 检测步骤标题（数字开头的行）
		if strings.HasPrefix(line, "1.") || strings.HasPrefix(line, "2.") ||
			strings.HasPrefix(line, "3.") || strings.HasPrefix(line, "4.") ||
			strings.HasPrefix(line, "5.") {
			// 保存前一个步骤
			if currentStep.title != "" {
				currentStep.details = strings.Join(currentDetails, "\n")
				steps = append(steps, currentStep)
			}

			// 开始新步骤
			currentStep = ThinkingStep{
				title:   line,
				message: line,
			}
			currentDetails = []string{}
		} else if currentStep.title != "" {
			// 添加到当前步骤的详细信息
			currentDetails = append(currentDetails, line)
		}
	}

	// 添加最后一个步骤
	if currentStep.title != "" {
		currentStep.details = strings.Join(currentDetails, "\n")
		steps = append(steps, currentStep)
	}

	// 如果没有检测到明确的步骤，将整个内容作为一个步骤
	if len(steps) == 0 {
		steps = []ThinkingStep{{
			title:   "深度分析",
			message: "AI正在分析用户需求...",
			details: thinkingContent,
		}}
	}

	return steps
}

// extractAnswerFromResponse 从响应中提取最终答案
func (c *Client) extractAnswerFromResponse(responseText string) string {
	// 查找答案部分
	answerStart := strings.Index(responseText, "<answer>")
	answerEnd := strings.Index(responseText, "</answer>")

	if answerStart != -1 && answerEnd != -1 && answerEnd > answerStart {
		return strings.TrimSpace(responseText[answerStart+8 : answerEnd])
	}

	// 如果没有找到答案标签，返回整个响应
	return responseText
}

// GenerateTravelRequirementsInit 生成旅行需求初始化（解析用户输入并生成问题）
func (c *Client) GenerateTravelRequirementsInit(userInput string, enableThinking bool) (string, error) {
	prompt := fmt.Sprintf(`IMPORTANT: You must respond ONLY with valid JSON format. No other text allowed.

Parse this travel request and generate questions in JSON format:
User input: %s

Required JSON response format:
{
  "extracted_info": {
    "departure": "extracted departure city",
    "destination": "extracted destination", 
    "start_date": "extracted start date",
    "duration": "extracted duration",
    "travelers_count": 2,
    "relationship": "extracted relationship",
    "budget_range": "extracted budget",
    "interests": ["interest1", "interest2"],
    "travel_pace": "extracted pace",
    "confidence_score": 0.9
  },
  "questions": [
    {
      "question_id": "q1",
      "question_text": "What type of accommodation do you prefer?",
      "question_type": "single_choice",
      "options": [
        {"value": "hotel", "label": "Hotel"},
        {"value": "guesthouse", "label": "Guesthouse"}
      ],
      "allow_custom": true,
      "required": true,
      "reason": "To understand accommodation preference"
    }
  ],
  "ai_analysis": "Brief analysis of user requirements",
  "question_generation_logic": "Logic for generating these questions"
}

RESPOND ONLY WITH THE JSON. NO OTHER TEXT.`, userInput)

	log.Printf("🧠 生成旅行需求初始化 - 用户输入长度: %d", len(userInput))

	// 不使用思考模式，直接调用简单模式确保JSON格式正确
	return c.GenerateContentSimple(prompt)
}

// GenerateTravelRequirementsSummary 生成旅行需求总结
func (c *Client) GenerateTravelRequirementsSummary(sessionData map[string]interface{}, enableThinking bool) (string, error) {
	userInput := sessionData["user_input"].(string)
	extractedInfoBytes, _ := json.Marshal(sessionData["extracted_info"])
	questionAnswersBytes, _ := json.Marshal(sessionData["question_answers"])

	// 构建提示词 - 支持思考模式和结构化输出
	prompt := fmt.Sprintf(`你是专业的AI旅行规划师。请基于用户的完整需求信息，生成结构化的需求总结。

用户原始输入：%s

提取的基础信息：%s

用户问题答案：%s

请综合分析用户的原始表达和详细回答，生成需求总结。

%s

请按以下JSON格式返回：
{
  "travel_profile": {
    "type": "旅行类型（如：浪漫文化之旅）",
    "style": "旅行风格（如：深度体验 + 休闲度假）",
    "pace": "节奏偏好（如：轻松休闲）"
  },
  "accommodation": {
    "type": "住宿类型",
    "preference": "具体偏好描述",
    "special_request": "特殊要求（如果有）"
  },
  "dining": {
    "focus": ["美食重点1", "美食重点2"],
    "must_try": ["必尝美食1", "必尝美食2"],
    "description": "餐饮需求描述"
  },
  "activities": {
    "cultural": ["文化活动1", "文化活动2"],
    "photography": ["拍照需求1", "拍照需求2"],
    "leisure": ["休闲活动描述"]
  },
  "transportation": {
    "primary": "主要交通方式",
    "secondary": "辅助交通方式",
    "description": "交通偏好说明"
  },
  "schedule_preference": {
    "pace": "节奏偏好",
    "daily_activities": "每日活动安排",
    "rest_time": "休息时间需求"
  },
  "budget_allocation": {
    "total": "总预算",
    "accommodation": "住宿占比",
    "dining": "餐饮占比",
    "activities": "活动占比",
    "transportation": "交通占比",
    "shopping": "购物占比"
  },
  "summary_description": "用于前端展示的简洁描述，3-4段话总结用户的旅行需求重点，包括：出行信息、核心诉求、预算情况、特别关注点",
  "ai_insights": "AI个性化洞察和建议",
  "next_step": "下一步建议"
}`, userInput, string(extractedInfoBytes), string(questionAnswersBytes), getThinkingPrompt(enableThinking))

	log.Printf("🧠 生成旅行需求总结 - 用户输入长度: %d", len(userInput))

	if enableThinking {
		return c.GenerateContentWithThinking(prompt, true, nil)
	} else {
		return c.GenerateContentSimple(prompt)
	}
}

// getThinkingPrompt 根据是否启用思考模式返回相应的提示词
func getThinkingPrompt(enableThinking bool) string {
	if enableThinking {
		return `如果需要展示思考过程，请先在<thinking>标签中展示详细分析：
<thinking>
1. 用户画像分析：分析用户的旅行偏好特征
2. 偏好整合分析：整合原始需求和问答结果  
3. 需求优先级判断：识别用户最重要的需求点
4. 个性化洞察：基于分析得出的个性化建议
</thinking>

然后在<answer>标签中提供JSON格式的总结：
<answer>
[JSON内容]
</answer>`
	}
	return "请直接返回JSON格式的需求总结："
}

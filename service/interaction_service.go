package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/gemini"
)

// InteractionService 交互管理服务
type InteractionService struct {
	aiService    ai.AIService
	geminiClient *gemini.Client
}

// NewInteractionService 创建交互管理服务
func NewInteractionService(aiService ai.AIService, geminiClient *gemini.Client) *InteractionService {
	return &InteractionService{
		aiService:    aiService,
		geminiClient: geminiClient,
	}
}

// AnalyzeInteractionWithAI 使用AI分析交互
func (is *InteractionService) AnalyzeInteractionWithAI(requirements, responses, action string) (string, []models.InteractionQuestion, string, error) {
	// 简化版本：基于回答数量判断
	var responseList []models.InteractionResponse
	json.Unmarshal([]byte(responses), &responseList)

	if len(responseList) >= 3 || action == "finalize" {
		// 生成需求总结
		summary := is.GenerateRequirementsSummary(requirements, responses)
		return "start_research", []models.InteractionQuestion{}, summary, nil
	}

	return "continue_interaction", []models.InteractionQuestion{}, "", nil
}

// GenerateRequirementsSummary 生成需求总结
func (is *InteractionService) GenerateRequirementsSummary(requirements, responses string) string {
	// 解析基础需求和用户回答
	var baseRequirements map[string]interface{}
	json.Unmarshal([]byte(requirements), &baseRequirements)

	var userResponses []models.InteractionResponse
	json.Unmarshal([]byte(responses), &userResponses)

	log.Printf("📊 开始AI生成需求总结 - 基础需求: %v", baseRequirements)
	log.Printf("📊 用户交互回答数量: %d", len(userResponses))

	// 优先使用新的AI服务（Langchain）
	if is.aiService != nil {
		return is.generateRequirementsSummaryWithLangchain(baseRequirements, userResponses)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if is.geminiClient != nil {
		return is.generateRequirementsSummaryWithGemini(baseRequirements, userResponses)
	}

	// 都不可用时返回基础总结
	log.Printf("⚠️ 所有AI服务都不可用，使用基础总结")
	return is.generateBasicRequirementsSummary(baseRequirements, userResponses)
}

// generateRequirementsSummaryWithLangchain 使用Langchain生成需求总结
func (is *InteractionService) generateRequirementsSummaryWithLangchain(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	log.Printf("🚀 使用Langchain AI生成需求总结")

	// 构建AI提示词
	prompt := is.buildSummaryPrompt(baseRequirements, userResponses)

	ctx := context.Background()
	aiSummary, err := is.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("⚠️ Langchain AI生成总结失败: %v，使用基础总结", err)
		return is.generateBasicRequirementsSummary(baseRequirements, userResponses)
	}

	// 清理AI生成的内容
	cleanSummary := strings.TrimSpace(aiSummary)

	log.Printf("✅ Langchain AI需求总结生成成功，长度: %d字符", len(cleanSummary))

	return cleanSummary
}

// generateRequirementsSummaryWithGemini 使用Gemini生成需求总结（备用）
func (is *InteractionService) generateRequirementsSummaryWithGemini(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	log.Printf("🚀 使用Gemini AI生成需求总结（备用）")

	// 构建AI提示词
	prompt := is.buildSummaryPrompt(baseRequirements, userResponses)

	// 调用AI生成总结
	aiSummary, err := is.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI生成总结失败: %v，使用基础总结", err)
		return is.generateBasicRequirementsSummary(baseRequirements, userResponses)
	}

	// 清理AI生成的内容
	cleanSummary := strings.TrimSpace(aiSummary)

	log.Printf("✅ Gemini AI需求总结生成成功，长度: %d字符", len(cleanSummary))

	return cleanSummary
}

// buildSummaryPrompt 构建AI总结提示词
func (is *InteractionService) buildSummaryPrompt(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	prompt := `请基于用户的初始需求和交互回答，生成一份专业、详细的旅行需求总结。这份总结将作为深度定制旅行计划的核心输入，用户可以修改。

## 用户初始需求分析：
`

	// 添加基础需求信息
	for key, value := range baseRequirements {
		if value != nil && value != "待确定" {
			prompt += fmt.Sprintf("- %s: %v\n", key, value)
		}
	}

	prompt += "\n## 用户交互回答：\n"

	// 添加用户交互回答
	for _, response := range userResponses {
		questionText := is.getQuestionTextByID(response.QuestionID)
		if questionText != "" {
			prompt += fmt.Sprintf("问题: %s\n", questionText)
			prompt += fmt.Sprintf("回答: %v\n\n", response.Answer)
		}
	}

	prompt += `
## 请生成需求总结，要求：

1. **总结格式**：使用自然语言，条理清晰，便于理解和修改
2. **内容完整**：包含目的地、时间、预算、出行人群、兴趣偏好、住宿餐饮要求等
3. **个性化**：基于用户回答体现个性化需求和偏好
4. **可操作性**：为后续深度研究提供明确指导
5. **用户友好**：用户可以轻松理解和修改

请直接输出需求总结文本，不要包含其他格式标记：`

	return prompt
}

// generateBasicRequirementsSummary 生成基础需求总结（备用方案）
func (is *InteractionService) generateBasicRequirementsSummary(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	summary := "根据您提供的信息，为您整理的旅行需求如下：\n\n"

	// 基础信息
	if destination, ok := baseRequirements["destination"].(string); ok && destination != "待确定" {
		summary += fmt.Sprintf("目的地：%s\n", destination)
	}

	if duration, ok := baseRequirements["duration"].(string); ok && duration != "待确定" {
		summary += fmt.Sprintf("行程时长：%s\n", duration)
	}

	if budget, ok := baseRequirements["budget"].(string); ok && budget != "待确定" {
		summary += fmt.Sprintf("预算范围：%s\n", budget)
	}

	if groupType, ok := baseRequirements["group_type"].(string); ok {
		summary += fmt.Sprintf("出行类型：%s\n", groupType)
	}

	// 兴趣偏好
	if interests, ok := baseRequirements["interests"].([]interface{}); ok && len(interests) > 0 {
		summary += "主要兴趣："
		interestStrs := make([]string, len(interests))
		for i, interest := range interests {
			if str, ok := interest.(string); ok {
				interestStrs[i] = str
			}
		}
		summary += strings.Join(interestStrs, "、") + "\n"
	}

	// 用户偏好
	if len(userResponses) > 0 {
		summary += "\n个性化偏好：\n"
		for _, response := range userResponses {
			questionText := is.getQuestionTextByID(response.QuestionID)
			answerText := is.formatAnswerText(response.Answer)
			if questionText != "" && answerText != "" {
				summary += fmt.Sprintf("- %s：%s\n", questionText, answerText)
			}
		}
	}

	summary += "\n基于以上需求，将为您进行深度研究和定制化行程规划。"

	return summary
}

// getQuestionTextByID 根据问题ID获取问题文本
func (is *InteractionService) getQuestionTextByID(questionID string) string {
	questionMap := map[string]string{
		"accommodation_preference": "住宿偏好",
		"dining_style":             "餐饮偏好",
		"activity_pace":            "行程节奏",
		"photography_interests":    "摄影兴趣",
	}

	if text, exists := questionMap[questionID]; exists {
		return text
	}
	return questionID
}

// formatAnswerText 格式化回答文本
func (is *InteractionService) formatAnswerText(answer interface{}) string {
	switch v := answer.(type) {
	case string:
		// 将英文选项值转换为中文
		answerMap := map[string]string{
			"hotel":         "舒适酒店",
			"boutique":      "精品民宿",
			"luxury":        "奢华度假村",
			"budget":        "经济实惠",
			"local_cuisine": "地道当地菜",
			"street_food":   "街头小食",
			"fine_dining":   "高档餐厅",
			"vegetarian":    "素食选择",
			"relaxed":       "轻松悠闲",
			"moderate":      "适中平衡",
			"packed":        "紧凑充实",
			"landscape":     "自然风光",
			"architecture":  "建筑人文",
			"cultural":      "文化民俗",
			"food":          "美食记录",
		}

		if chinese, exists := answerMap[v]; exists {
			return chinese
		}
		return v
	case []interface{}:
		// 处理多选答案
		var answers []string
		for _, item := range v {
			if str, ok := item.(string); ok {
				if chinese, exists := map[string]string{
					"local_cuisine": "地道当地菜",
					"street_food":   "街头小食",
					"fine_dining":   "高档餐厅",
					"vegetarian":    "素食选择",
					"landscape":     "自然风光",
					"architecture":  "建筑人文",
					"cultural":      "文化民俗",
					"food":          "美食记录",
				}[str]; exists {
					answers = append(answers, chinese)
				} else {
					answers = append(answers, str)
				}
			}
		}
		return strings.Join(answers, "、")
	default:
		return fmt.Sprintf("%v", v)
	}
}

// ParseJSONToSlice 解析JSON字符串为交互响应切片
func (is *InteractionService) ParseJSONToSlice(jsonStr string) []models.InteractionResponse {
	var responses []models.InteractionResponse
	json.Unmarshal([]byte(jsonStr), &responses)
	return responses
}

// CalculateProgress 计算进度
func (is *InteractionService) CalculateProgress(plan *models.DeepTravelPlan, responseCount int) int {
	baseProgress := 15
	interactionProgress := minInt(responseCount*5, 15) // 最多15%
	return baseProgress + interactionProgress
}

// EstimatePlanDuration 估算计划时长
func (is *InteractionService) EstimatePlanDuration(level string) int {
	switch level {
	case "basic":
		return 30 // 30分钟
	case "detailed":
		return 60 // 1小时
	case "comprehensive":
		return 120 // 2小时
	default:
		return 60
	}
}

// minInt 辅助函数
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

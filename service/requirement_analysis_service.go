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

// RequirementAnalysisService 需求分析服务
type RequirementAnalysisService struct {
	aiService    ai.AIService
	geminiClient *gemini.Client
}

// NewRequirementAnalysisService 创建需求分析服务
func NewRequirementAnalysisService(aiService ai.AIService, geminiClient *gemini.Client) *RequirementAnalysisService {
	return &RequirementAnalysisService{
		aiService:    aiService,
		geminiClient: geminiClient,
	}
}

// ExtractRequirementsWithAI 使用AI提取需求
func (ras *RequirementAnalysisService) ExtractRequirementsWithAI(userInput string, enableThinking bool) (map[string]interface{}, error) {
	// 首先尝试基于关键词的简单解析作为备用
	baseRequirements := ras.parseRequirementsFromText(userInput)

	// 优先使用新的AI服务（Langchain）
	if ras.aiService != nil {
		return ras.extractRequirementsWithLangchain(userInput, baseRequirements)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if ras.geminiClient != nil {
		return ras.extractRequirementsWithGemini(userInput, baseRequirements)
	}

	// 都不可用时返回基础解析结果
	log.Printf("⚠️ 所有AI服务都不可用，使用基础解析")
	return baseRequirements, nil
}

// extractRequirementsWithLangchain 使用Langchain AI提取需求
func (ras *RequirementAnalysisService) extractRequirementsWithLangchain(userInput string, baseRequirements map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("🚀 使用Langchain AI提取旅行需求")

	prompt := fmt.Sprintf(`请分析以下用户的旅行需求，提取关键信息并以JSON格式返回：

用户需求：%s

请提取以下信息：
- destination: 目的地（城市/地区）
- duration: 旅行天数
- budget: 预算范围
- travel_type: 旅行类型（休闲/商务/探险/文化/美食等）
- travel_style: 旅行风格（舒适/经济/奢华/背包客等）
- group_type: 出行人群（独自/情侣/家庭/朋友/商务等）
- interests: 兴趣偏好数组
- special_requirements: 特殊需求
- departure_location: 出发地（如果提到）
- travel_dates: 具体日期（如果提到）

返回标准JSON格式，如果信息不明确请标注"待确定"。
请严格按照JSON格式返回，不要包含任何其他文字说明。`, userInput)

	ctx := context.Background()
	result, err := ras.aiService.GenerateStructuredResponse(ctx, prompt, nil)
	if err != nil {
		log.Printf("⚠️ Langchain AI需求提取失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 解析AI生成的JSON
	aiRequirements, err := ras.parseAIRequirementsResponse(result)
	if err != nil {
		log.Printf("⚠️ Langchain AI响应解析失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 合并结果
	return ras.mergeRequirements(baseRequirements, aiRequirements), nil
}

// extractRequirementsWithGemini 使用Gemini提取需求（备用方案）
func (ras *RequirementAnalysisService) extractRequirementsWithGemini(userInput string, baseRequirements map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("🚀 使用Gemini AI提取旅行需求（备用）")

	prompt := fmt.Sprintf(`请分析以下用户的旅行需求，提取关键信息并以JSON格式返回：

用户需求：%s

请提取以下信息：
- destination: 目的地（城市/地区）
- duration: 旅行天数
- budget: 预算范围
- travel_type: 旅行类型（休闲/商务/探险/文化/美食等）
- travel_style: 旅行风格（舒适/经济/奢华/背包客等）
- group_type: 出行人群（独自/情侣/家庭/朋友/商务等）
- interests: 兴趣偏好数组
- special_requirements: 特殊需求
- departure_location: 出发地（如果提到）
- travel_dates: 具体日期（如果提到）

返回标准JSON格式，如果信息不明确请标注"待确定"。`, userInput)

	result, err := ras.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI需求提取失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 解析AI生成的JSON
	aiRequirements, err := ras.parseAIRequirementsResponse(result)
	if err != nil {
		log.Printf("⚠️ Gemini AI响应解析失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 合并结果
	return ras.mergeRequirements(baseRequirements, aiRequirements), nil
}

// parseAIRequirementsResponse 解析AI生成的需求响应
func (ras *RequirementAnalysisService) parseAIRequirementsResponse(response string) (map[string]interface{}, error) {
	// 清理并解析JSON
	cleanResult := strings.TrimSpace(response)
	if strings.HasPrefix(cleanResult, "```json") {
		cleanResult = strings.TrimPrefix(cleanResult, "```json")
		cleanResult = strings.TrimSuffix(cleanResult, "```")
		cleanResult = strings.TrimSpace(cleanResult)
	}

	var aiRequirements map[string]interface{}
	if err := json.Unmarshal([]byte(cleanResult), &aiRequirements); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	return aiRequirements, nil
}

// mergeRequirements 合并基础需求和AI需求
func (ras *RequirementAnalysisService) mergeRequirements(baseRequirements, aiRequirements map[string]interface{}) map[string]interface{} {
	finalRequirements := make(map[string]interface{})

	// 先复制基础解析结果
	for key, value := range baseRequirements {
		finalRequirements[key] = value
	}

	// 用AI结果覆盖（如果AI结果更好）
	for key, value := range aiRequirements {
		if value != nil && value != "待确定" && value != "" {
			finalRequirements[key] = value
		}
	}

	return finalRequirements
}

// parseRequirementsFromText 基于关键词解析需求
func (ras *RequirementAnalysisService) parseRequirementsFromText(userInput string) map[string]interface{} {
	input := strings.ToLower(userInput)
	requirements := make(map[string]interface{})

	// 解析目的地
	destinations := []string{"日本", "东京", "大阪", "京都", "北海道", "冲绳", "中国", "北京", "上海", "广州", "深圳", "成都", "西安", "杭州", "苏州", "大理", "丽江", "三亚", "青岛"}
	for _, dest := range destinations {
		if strings.Contains(input, dest) {
			requirements["destination"] = dest
			break
		}
	}
	if requirements["destination"] == nil {
		requirements["destination"] = "待确定"
	}

	// 解析天数
	if strings.Contains(input, "7天") || strings.Contains(input, "七天") || strings.Contains(input, "一周") {
		requirements["duration"] = "7天"
	} else if strings.Contains(input, "3天") || strings.Contains(input, "三天") {
		requirements["duration"] = "3天"
	} else if strings.Contains(input, "5天") || strings.Contains(input, "五天") {
		requirements["duration"] = "5天"
	} else if strings.Contains(input, "10天") || strings.Contains(input, "十天") {
		requirements["duration"] = "10天"
	} else {
		requirements["duration"] = "待确定"
	}

	// 解析预算
	if strings.Contains(input, "15000") || strings.Contains(input, "一万五") {
		requirements["budget"] = "15000元"
	} else if strings.Contains(input, "10000") || strings.Contains(input, "一万") {
		requirements["budget"] = "10000元"
	} else if strings.Contains(input, "5000") || strings.Contains(input, "五千") {
		requirements["budget"] = "5000元"
	} else if strings.Contains(input, "3000") || strings.Contains(input, "三千") {
		requirements["budget"] = "3000元"
	} else {
		requirements["budget"] = "待确定"
	}

	// 解析出行类型
	if strings.Contains(input, "女朋友") || strings.Contains(input, "男朋友") || strings.Contains(input, "情侣") {
		requirements["group_type"] = "情侣"
		requirements["travel_style"] = "浪漫"
	} else if strings.Contains(input, "家人") || strings.Contains(input, "父母") || strings.Contains(input, "孩子") {
		requirements["group_type"] = "家庭"
		requirements["travel_style"] = "舒适"
	} else if strings.Contains(input, "朋友") {
		requirements["group_type"] = "朋友"
		requirements["travel_style"] = "休闲"
	} else {
		requirements["group_type"] = "独自"
		requirements["travel_style"] = "自由"
	}

	// 解析兴趣偏好
	interests := []string{}
	if strings.Contains(input, "温泉") {
		interests = append(interests, "温泉体验")
	}
	if strings.Contains(input, "美食") || strings.Contains(input, "品尝") {
		interests = append(interests, "美食")
	}
	if strings.Contains(input, "樱花") || strings.Contains(input, "赏花") {
		interests = append(interests, "赏樱")
	}
	if strings.Contains(input, "文化") || strings.Contains(input, "传统") {
		interests = append(interests, "文化体验")
	}
	if strings.Contains(input, "购物") {
		interests = append(interests, "购物")
	}
	if strings.Contains(input, "拍照") || strings.Contains(input, "摄影") {
		interests = append(interests, "摄影")
	}
	if len(interests) == 0 {
		interests = []string{"观光", "休闲"}
	}
	requirements["interests"] = interests

	// 解析住宿偏好
	if strings.Contains(input, "日式旅馆") || strings.Contains(input, "传统") {
		requirements["accommodation_preference"] = "传统日式旅馆"
	} else if strings.Contains(input, "酒店") {
		requirements["accommodation_preference"] = "酒店"
	} else if strings.Contains(input, "民宿") {
		requirements["accommodation_preference"] = "民宿"
	} else {
		requirements["accommodation_preference"] = "待确定"
	}

	// 设置旅行类型
	requirements["travel_type"] = "休闲度假"
	requirements["parsed_from"] = userInput
	requirements["parsing_method"] = "keyword_based"

	return requirements
}

// GenerateInteractionQuestions 使用AI生成个性化交互问题
func (ras *RequirementAnalysisService) GenerateInteractionQuestions(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	log.Printf("🤖 开始AI生成个性化交互问题 - 级别: %s", level)

	// 优先使用新的AI服务（Langchain）
	if ras.aiService != nil {
		return ras.generateInteractionQuestionsWithLangchain(requirements, level)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if ras.geminiClient != nil {
		return ras.generateInteractionQuestionsWithGemini(requirements, level)
	}

	// 都不可用时返回基础问题
	log.Printf("⚠️ 所有AI服务都不可用，使用基础交互问题")
	return ras.generateBasicInteractionQuestions(requirements, level), nil
}

// generateInteractionQuestionsWithLangchain 使用Langchain生成交互问题
func (ras *RequirementAnalysisService) generateInteractionQuestionsWithLangchain(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	log.Printf("🚀 使用Langchain AI生成个性化交互问题")

	// 构建AI提示词
	prompt := ras.buildInteractionQuestionsPrompt(requirements, level)

	ctx := context.Background()
	aiResponse, err := ras.aiService.GenerateStructuredResponse(ctx, prompt, nil)
	if err != nil {
		log.Printf("⚠️ Langchain AI生成交互问题失败: %v，使用基础问题", err)
		return ras.generateBasicInteractionQuestions(requirements, level), nil
	}

	// 解析AI生成的问题
	questions, err := ras.parseAIGeneratedQuestions(aiResponse)
	if err != nil {
		log.Printf("⚠️ Langchain AI问题解析失败: %v，使用基础问题", err)
		return ras.generateBasicInteractionQuestions(requirements, level), nil
	}

	log.Printf("✅ Langchain AI成功生成 %d 个个性化交互问题", len(questions))
	return questions, nil
}

// generateInteractionQuestionsWithGemini 使用Gemini生成交互问题（备用）
func (ras *RequirementAnalysisService) generateInteractionQuestionsWithGemini(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	log.Printf("🚀 使用Gemini AI生成个性化交互问题（备用）")

	// 构建AI提示词
	prompt := ras.buildInteractionQuestionsPrompt(requirements, level)

	// 调用AI生成问题
	aiResponse, err := ras.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI生成交互问题失败: %v，使用基础问题", err)
		return ras.generateBasicInteractionQuestions(requirements, level), nil
	}

	// 解析AI生成的问题
	questions, err := ras.parseAIGeneratedQuestions(aiResponse)
	if err != nil {
		log.Printf("⚠️ Gemini AI问题解析失败: %v，使用基础问题", err)
		return ras.generateBasicInteractionQuestions(requirements, level), nil
	}

	log.Printf("✅ Gemini AI成功生成 %d 个个性化交互问题", len(questions))
	return questions, nil
}

// buildInteractionQuestionsPrompt 构建AI交互问题生成提示词
func (ras *RequirementAnalysisService) buildInteractionQuestionsPrompt(requirements map[string]interface{}, level string) string {
	destination, _ := requirements["destination"].(string)
	duration, _ := requirements["duration"].(string)
	budget, _ := requirements["budget"].(string)
	groupType, _ := requirements["group_type"].(string)
	interests, _ := requirements["interests"].([]string)

	prompt := fmt.Sprintf(`请根据用户的初始旅行需求，生成个性化的深度交互问题，用于进一步了解用户的具体偏好和需求。

## 用户初始需求分析：
- 目的地: %s
- 行程时长: %s
- 预算范围: %s
- 出行类型: %s
- 兴趣偏好: %v

## 个性化级别: %s
- basic: 生成3-4个核心问题
- detailed: 生成5-6个详细问题  
- comprehensive: 生成7-8个全面问题

## 问题生成要求：

1. **个性化针对性**：基于用户的目的地和兴趣生成针对性问题
2. **深度挖掘**：挖掘用户未明确表达的潜在需求和偏好
3. **实用性**：问题答案能直接指导行程规划和推荐
4. **多样化**：涵盖住宿、餐饮、活动、交通、文化体验等维度

## 输出格式（严格按照JSON格式）：
{
  "questions": [
    {
      "id": "unique_question_id",
      "type": "single_choice|multiple_choice|text_input|range_slider",
      "question": "问题内容",
      "description": "问题说明",
      "category": "accommodation|dining|activities|transport|culture|budget|special",
      "priority": 1,
      "required": true,
      "options": [
        {
          "value": "option_value",
          "label": "选项标签",
          "description": "选项描述"
        }
      ]
    }
  ]
}

请直接返回JSON格式，不要包含其他文字说明：`, destination, duration, budget, groupType, interests, level)

	return prompt
}

// parseAIGeneratedQuestions 解析AI生成的问题
func (ras *RequirementAnalysisService) parseAIGeneratedQuestions(aiResponse string) ([]models.InteractionQuestion, error) {
	// 清理AI响应
	cleanResponse := strings.TrimSpace(aiResponse)
	if strings.HasPrefix(cleanResponse, "```json") {
		cleanResponse = strings.TrimPrefix(cleanResponse, "```json")
		cleanResponse = strings.TrimSuffix(cleanResponse, "```")
		cleanResponse = strings.TrimSpace(cleanResponse)
	}

	// 解析JSON
	var response struct {
		Questions []models.InteractionQuestion `json:"questions"`
	}

	if err := json.Unmarshal([]byte(cleanResponse), &response); err != nil {
		return nil, fmt.Errorf("解析AI生成的问题JSON失败: %v", err)
	}

	// 验证和补充问题数据
	for i := range response.Questions {
		question := &response.Questions[i]

		// 确保必要字段
		if question.ID == "" {
			question.ID = fmt.Sprintf("ai_question_%d", i+1)
		}
		if question.Type == "" {
			question.Type = "single_choice"
		}
		if question.Category == "" {
			question.Category = "general"
		}
		if question.Priority == 0 {
			question.Priority = i + 1
		}
	}

	return response.Questions, nil
}

// generateBasicInteractionQuestions 生成基础交互问题（备用方案）
func (ras *RequirementAnalysisService) generateBasicInteractionQuestions(requirements map[string]interface{}, level string) []models.InteractionQuestion {
	destination, _ := requirements["destination"].(string)
	groupType, _ := requirements["group_type"].(string)

	questions := []models.InteractionQuestion{}

	// 根据目的地和出行类型生成针对性问题
	if destination == "日本" {
		questions = append(questions, models.InteractionQuestion{
			ID:          "japan_experience_preference",
			Type:        "multiple_choice",
			Question:    "在日本旅行中，您最希望体验哪些特色？",
			Description: "选择您感兴趣的日本文化体验",
			Category:    "culture",
			Priority:    1,
			Required:    true,
			Options: []models.QuestionOption{
				{Value: "onsen", Label: "温泉体验", Description: "传统日式温泉，放松身心"},
				{Value: "kaiseki", Label: "怀石料理", Description: "精致的传统日式料理"},
				{Value: "temple", Label: "寺庙参拜", Description: "体验日本宗教文化"},
				{Value: "sakura", Label: "赏樱体验", Description: "春季樱花观赏（季节性）"},
				{Value: "traditional_craft", Label: "传统工艺", Description: "茶道、花道等传统艺术"},
			},
		})
	} else if destination == "大理" {
		questions = append(questions, models.InteractionQuestion{
			ID:          "dali_culture_interest",
			Type:        "multiple_choice",
			Question:    "在大理，您对哪些白族文化体验感兴趣？",
			Description: "选择您想深度了解的大理文化",
			Category:    "culture",
			Priority:    1,
			Required:    true,
			Options: []models.QuestionOption{
				{Value: "bai_cuisine", Label: "白族美食", Description: "三道茶、乳扇等特色美食"},
				{Value: "ancient_town", Label: "古城漫步", Description: "大理古城文化探索"},
				{Value: "erhai_activities", Label: "洱海活动", Description: "环湖骑行、游船体验"},
				{Value: "cangshan_hiking", Label: "苍山徒步", Description: "苍山自然风光探索"},
			},
		})
	}

	// 通用住宿偏好问题
	questions = append(questions, models.InteractionQuestion{
		ID:          "accommodation_style",
		Type:        "single_choice",
		Question:    "您更偏好什么风格的住宿？",
		Description: "选择最符合您期望的住宿体验",
		Category:    "accommodation",
		Priority:    2,
		Required:    true,
		Options: []models.QuestionOption{
			{Value: "local_featured", Label: "当地特色", Description: "体验当地文化特色的住宿"},
			{Value: "comfort_standard", Label: "舒适标准", Description: "标准化的舒适住宿服务"},
			{Value: "luxury_experience", Label: "奢华体验", Description: "高端奢华的住宿享受"},
			{Value: "budget_friendly", Label: "经济实惠", Description: "性价比高的经济型住宿"},
		},
	})

	// 根据出行类型添加针对性问题
	if groupType == "情侣" {
		questions = append(questions, models.InteractionQuestion{
			ID:          "romantic_activities",
			Type:        "multiple_choice",
			Question:    "您希望安排哪些浪漫的双人活动？",
			Description: "为情侣出行推荐浪漫体验",
			Category:    "activities",
			Priority:    3,
			Required:    false,
			Options: []models.QuestionOption{
				{Value: "sunset_viewing", Label: "日落观赏", Description: "浪漫的日落时光"},
				{Value: "couples_spa", Label: "双人SPA", Description: "放松身心的双人护理"},
				{Value: "romantic_dinner", Label: "烛光晚餐", Description: "私密的浪漫用餐体验"},
				{Value: "photography", Label: "情侣摄影", Description: "专业的情侣写真拍摄"},
			},
		})
	}

	// 餐饮偏好问题
	questions = append(questions, models.InteractionQuestion{
		ID:          "dining_exploration",
		Type:        "single_choice",
		Question:    "在美食探索方面，您的偏好是？",
		Description: "了解您的餐饮偏好和探索程度",
		Category:    "dining",
		Priority:    4,
		Required:    true,
		Options: []models.QuestionOption{
			{Value: "adventurous", Label: "冒险尝试", Description: "愿意尝试各种新奇美食"},
			{Value: "selective", Label: "精选品尝", Description: "选择口碑好的经典美食"},
			{Value: "safe_choices", Label: "安全选择", Description: "偏好熟悉和安全的食物"},
			{Value: "special_diet", Label: "特殊饮食", Description: "有特殊饮食需求或限制"},
		},
	})

	// 根据个性化级别调整问题数量
	if level == "comprehensive" {
		questions = append(questions, models.InteractionQuestion{
			ID:          "travel_pace_detail",
			Type:        "range_slider",
			Question:    "您希望的每日活动强度是多少？",
			Description: "1-10分，1表示非常轻松，10表示非常充实",
			Category:    "activities",
			Priority:    5,
			Required:    false,
			Metadata:    map[string]interface{}{"min": 1, "max": 10, "default": 5},
		})

		questions = append(questions, models.InteractionQuestion{
			ID:          "cultural_immersion",
			Type:        "single_choice",
			Question:    "您希望多深入地体验当地文化？",
			Description: "选择您期望的文化体验深度",
			Category:    "culture",
			Priority:    6,
			Required:    false,
			Options: []models.QuestionOption{
				{Value: "surface", Label: "浅层体验", Description: "观光为主，了解基本文化"},
				{Value: "moderate", Label: "适度深入", Description: "参与一些文化活动和体验"},
				{Value: "deep", Label: "深度沉浸", Description: "深入当地生活，体验原汁原味文化"},
			},
		})
	}

	return questions
}

// GenerateAIInsights 生成AI洞察
func (ras *RequirementAnalysisService) GenerateAIInsights(userInput string, requirements map[string]interface{}) (string, error) {
	// 首先生成基于规则的洞察
	insights := ras.generateRuleBasedInsights(requirements)

	// 优先使用新的AI服务（Langchain）
	if ras.aiService != nil {
		return ras.generateAIInsightsWithLangchain(userInput, requirements, insights)
	}

	// 使用Gemini作为备用
	if ras.geminiClient != nil {
		return ras.generateAIInsightsWithGemini(userInput, requirements, insights)
	}

	// 都不可用时返回基础洞察
	return insights, nil
}

// generateAIInsightsWithLangchain 使用Langchain生成AI洞察
func (ras *RequirementAnalysisService) generateAIInsightsWithLangchain(userInput string, requirements map[string]interface{}, baseInsights string) (string, error) {
	log.Printf("🚀 使用Langchain AI生成洞察分析")

	prompt := fmt.Sprintf(`基于用户的旅行需求，生成简洁的AI洞察分析：

用户需求：%s
提取信息：%s

请生成1-2句话的洞察，包含：
1. 对用户旅行偏好的理解
2. 一个个性化建议或亮点推荐

保持简洁、友好、有用的语调。`, userInput, ras.marshalToJSON(requirements))

	ctx := context.Background()
	result, err := ras.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("⚠️ Langchain AI洞察生成失败: %v，使用基础洞察", err)
		return baseInsights, nil
	}

	return strings.TrimSpace(result), nil
}

// generateAIInsightsWithGemini 使用Gemini生成AI洞察（备用）
func (ras *RequirementAnalysisService) generateAIInsightsWithGemini(userInput string, requirements map[string]interface{}, baseInsights string) (string, error) {
	log.Printf("🚀 使用Gemini AI生成洞察分析（备用）")

	prompt := fmt.Sprintf(`基于用户的旅行需求，生成简洁的AI洞察分析：

用户需求：%s
提取信息：%s

请生成1-2句话的洞察，包含：
1. 对用户旅行偏好的理解
2. 一个个性化建议或亮点推荐

保持简洁、友好、有用的语调。`, userInput, ras.marshalToJSON(requirements))

	result, err := ras.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI洞察生成失败: %v，使用基础洞察", err)
		return baseInsights, nil
	}

	return strings.TrimSpace(result), nil
}

// generateRuleBasedInsights 基于规则生成洞察
func (ras *RequirementAnalysisService) generateRuleBasedInsights(requirements map[string]interface{}) string {
	destination, _ := requirements["destination"].(string)
	groupType, _ := requirements["group_type"].(string)
	interests, _ := requirements["interests"].([]string)
	duration, _ := requirements["duration"].(string)
	budget, _ := requirements["budget"].(string)

	insights := ""

	// 基于目的地的洞察
	switch destination {
	case "日本":
		if groupType == "情侣" {
			insights = "🌸 日本情侣之旅非常浪漫！特别推荐体验温泉、品尝怀石料理，春季还可以一起赏樱花。"
		} else {
			insights = "🗾 日本是一个文化与现代完美融合的国家，非常适合深度体验传统文化和现代都市生活。"
		}
	case "大理":
		insights = "🏔️ 大理古城风光秀美，白族文化独特，非常适合放慢节奏，享受悠闲时光。"
	case "三亚":
		insights = "🏖️ 三亚的海滩和热带风情非常适合度假放松，建议安排海滨活动和海鲜美食。"
	default:
		insights = "✨ 根据您的需求，我将为您量身定制一个完美的旅行计划。"
	}

	// 基于兴趣的补充建议
	if len(interests) > 0 {
		interestStr := strings.Join(interests, "、")
		insights += fmt.Sprintf("您对%s特别感兴趣，我会重点为您推荐相关的体验和地点。", interestStr)
	}

	// 基于预算的建议
	if budget != "待确定" && duration != "待确定" {
		insights += fmt.Sprintf("基于您%s的预算和%s的行程，我会为您平衡体验质量和性价比。", budget, duration)
	}

	return insights
}

// marshalToJSON 辅助方法
func (ras *RequirementAnalysisService) marshalToJSON(data interface{}) string {
	bytes, _ := json.Marshal(data)
	return string(bytes)
}

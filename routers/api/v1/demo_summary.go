package v1

import (
	"fmt"
	"net/http"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"
	"go-gin-example/service"

	"github.com/gin-gonic/gin"
)

// @Summary 演示智能需求总结功能
// @Description 演示AI根据用户需求和交互回答生成智能需求总结的完整流程
// @Accept json
// @Produce json
// @Success 200 {object} app.Response
// @Router /api/v1/demo/requirements-summary [post]
func DemoRequirementsSummary(c *gin.Context) {
	appG := app.Gin{C: c}

	var req struct {
		UserInput string `json:"user_input" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 创建深度旅行服务
	deepTravelService := service.NewDeepTravelService()

	// 1. 模拟需求提取（不调用AI，使用基于规则的解析）
	extractedRequirements := deepTravelService.ParseRequirementsFromText(req.UserInput)

	// 2. 模拟用户交互回答
	mockResponses := []models.InteractionResponse{
		{
			QuestionID: "accommodation_preference",
			Answer:     "boutique",
		},
		{
			QuestionID: "dining_style",
			Answer:     []string{"local_cuisine", "fine_dining"},
		},
		{
			QuestionID: "activity_pace",
			Answer:     "relaxed",
		},
	}

	// 3. 生成基础需求总结（不调用AI）
	basicSummary := deepTravelService.GenerateBasicRequirementsSummary(extractedRequirements, mockResponses)

	// 4. 模拟AI生成的高质量总结（演示效果）
	aiMockSummary := generateMockAISummary(req.UserInput, extractedRequirements, mockResponses)

	// 构建演示响应
	response := map[string]interface{}{
		"user_input": req.UserInput,
		"step_1_requirement_extraction": map[string]interface{}{
			"method":      "keyword_based_parsing",
			"result":      extractedRequirements,
			"description": "基于关键词解析用户需求，提取基础信息",
		},
		"step_2_interaction_simulation": map[string]interface{}{
			"questions_asked": []map[string]interface{}{
				{
					"question": "您更偏好什么类型的住宿？",
					"answer":   "精品民宿",
				},
				{
					"question": "您希望体验哪些美食？",
					"answer":   "地道当地菜、高档餐厅",
				},
				{
					"question": "您希望的行程节奏是？",
					"answer":   "轻松悠闲",
				},
			},
			"responses": mockResponses,
		},
		"step_3_summary_generation": map[string]interface{}{
			"basic_summary": map[string]interface{}{
				"method":      "rule_based",
				"content":     basicSummary,
				"description": "基于规则生成的基础总结，作为备用方案",
			},
			"ai_enhanced_summary": map[string]interface{}{
				"method":      "ai_generated",
				"content":     aiMockSummary,
				"description": "AI生成的智能总结，更加个性化和详细",
				"features": []string{
					"自然语言表达",
					"个性化建议",
					"用户可编辑",
					"为深度研究提供指导",
				},
			},
		},
		"comparison": map[string]interface{}{
			"basic_length": len(basicSummary),
			"ai_length":    len(aiMockSummary),
			"improvement":  "AI总结更加自然、详细，包含更多个性化建议",
		},
		"next_steps": []string{
			"用户可以修改和完善需求总结",
			"基于总结启动深度研究",
			"收集目的地详细信息",
			"生成个性化旅行计划",
		},
	}

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// generateMockAISummary 生成模拟的AI高质量总结
func generateMockAISummary(userInput string, requirements map[string]interface{}, responses []models.InteractionResponse) string {
	destination, _ := requirements["destination"].(string)
	duration, _ := requirements["duration"].(string)
	budget, _ := requirements["budget"].(string)
	groupType, _ := requirements["group_type"].(string)

	var summary string

	switch destination {
	case "日本":
		summary = `您希望与女朋友进行一次7天的日本浪漫之旅，预算控制在15000元。根据您的需求分析，这将是一次完美融合传统文化与现代体验的深度旅行。

您特别钟情于温泉体验、美食探索和樱花观赏，希望入住传统日式旅馆感受正宗和式服务。基于您的个性化偏好，我们了解到您更倾向于精品民宿的住宿体验，在餐饮方面希望品尝地道当地菜和高档餐厅，并且偏好轻松悠闲的行程节奏。

建议行程安排：东京现代都市体验（2天）→箱根温泉度假（2天）→京都传统文化（3天）。重点安排私人温泉体验、怀石料理品尝、樱花季赏花（如适逢季节）、传统茶道体验等浪漫活动。

预算分配建议：住宿40%（6000元，精选日式旅馆）、餐饮30%（4500元，包含怀石料理）、交通20%（3000元，新干线+当地交通）、活动体验10%（1500元，温泉、文化体验）。

这份计划将为您打造一次难忘的日本文化深度体验之旅，完美平衡浪漫情调与文化探索。`

	case "大理":
		summary = `您计划进行一次3天的大理文化美食之旅，预算3000元。大理古城的白族文化和苍山洱海的自然美景将为您提供完美的放松体验。

根据您的偏好，我们为您推荐精品民宿住宿，让您更深入地体验当地文化氛围。在美食方面，将安排地道的白族菜品尝和街头小食探索，让您充分感受大理的饮食文化。考虑到您偏好轻松悠闲的节奏，行程将合理安排休息时间。

建议行程：大理古城文化探索（1天）→洱海环湖休闲（1天）→苍山自然体验（1天）。重点体验白族三道茶、大理古城漫步、洱海日出日落、苍山索道等。

预算分配：住宿35%（1050元）、餐饮35%（1050元）、交通15%（450元）、活动体验15%（450元）。

这将是一次深度的文化体验之旅，让您在有限的时间和预算内最大化地感受大理的独特魅力。`

	default:
		summary = fmt.Sprintf(`根据您的旅行需求，我们为您规划了一次%s的%s之旅，预算%s。

您的出行类型为%s，我们将根据这一特点为您定制相应的体验内容。基于您在住宿、餐饮和活动节奏方面的个性化偏好，我们将为您安排精品民宿住宿、地道美食体验，并保持轻松悠闲的行程安排。

我们会重点关注您感兴趣的文化体验和美食探索，确保每一天的行程都能带给您新的发现和感受。预算分配将合理规划，确保在有限的资源下获得最佳的旅行体验。

这份个性化的旅行计划将充分考虑您的需求和偏好，为您创造一次难忘的旅行回忆。`, duration, destination, budget, groupType)
	}

	return summary
}

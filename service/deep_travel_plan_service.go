package service

import (
	"fmt"
	"log"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/gemini"
)

// DeepTravelPlanService 深度旅行计划服务
type DeepTravelPlanService struct {
	geminiClient *gemini.Client
	aiService    ai.AIService
	aiFactory    *ai.Factory
}

// NewDeepTravelPlanService 创建深度旅行计划服务
func NewDeepTravelPlanService(aiService ai.AIService, aiFactory *ai.Factory) *DeepTravelPlanService {
	return &DeepTravelPlanService{
		geminiClient: gemini.NewClient(),
		aiService:    aiService,
		aiFactory:    aiFactory,
	}
}

// InitializeDeepTravelPlan 初始化深度旅行计划
func (dtps *DeepTravelPlanService) InitializeDeepTravelPlan(req models.DeepTravelInitRequest) (*models.DeepTravelInitResponse, error) {
	planID := fmt.Sprintf("deep_plan_%d", time.Now().UnixNano())

	log.Printf("🚀 开始初始化深度旅行计划: %s", planID)
	log.Printf("📝 用户输入: %s", req.UserInput)
	log.Printf("🎯 个性化级别: %s", req.PersonalizationLevel)

	// 设置默认值
	if req.PersonalizationLevel == "" {
		req.PersonalizationLevel = "detailed"
	}

	// 使用AI分析用户需求并提取结构化信息
	extractedRequirements, err := dtps.extractRequirementsWithAI(req.UserInput, req.EnableThinking)
	if err != nil {
		return nil, fmt.Errorf("需求提取失败: %v", err)
	}

	// 生成个性化交互问题
	questions, err := dtps.generateInteractionQuestions(extractedRequirements, req.PersonalizationLevel)
	if err != nil {
		return nil, fmt.Errorf("问题生成失败: %v", err)
	}

	// 生成AI洞察
	insights, err := dtps.generateAIInsights(req.UserInput, extractedRequirements)
	if err != nil {
		log.Printf("⚠️ AI洞察生成失败: %v", err)
		insights = "AI正在分析您的需求，将为您提供个性化的旅行建议"
	}

	// 创建深度旅行计划记录
	plan := &models.DeepTravelPlan{
		PlanID:                planID,
		Status:                "creating",
		CurrentStage:          "需求收集与交互",
		Progress:              15,
		UserInput:             req.UserInput,
		ExtractedRequirements: dtps.marshalToJSON(extractedRequirements),
		InteractionQuestions:  dtps.marshalToJSON(questions),
		UserResponses:         "[]",
		PersonalizationLevel:  req.PersonalizationLevel,
		AIInsights:            insights,
		EstimatedDuration:     dtps.estimatePlanDuration(req.PersonalizationLevel),
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	// 保存到数据库
	if err := models.CreateDeepTravelPlan(plan); err != nil {
		return nil, fmt.Errorf("保存计划失败: %v", err)
	}

	log.Printf("✅ 深度旅行计划初始化成功: %s", planID)

	return &models.DeepTravelInitResponse{
		PlanID:                planID,
		Status:                "creating",
		CurrentStage:          "需求收集与交互",
		Progress:              15,
		ExtractedRequirements: extractedRequirements,
		InteractionQuestions:  questions,
		AIInsights:            insights,
		NextStepURL:           fmt.Sprintf("/api/v1/deep-travel/plan/%s/interact", planID),
		EstimatedDuration:     dtps.estimatePlanDuration(req.PersonalizationLevel),
		CreatedAt:             time.Now(),
	}, nil
}

// ProcessInteraction 处理用户交互
func (dtps *DeepTravelPlanService) ProcessInteraction(req models.DeepTravelInteractionRequest) (*models.DeepTravelInteractionResponse, error) {
	log.Printf("🔄 处理用户交互: %s", req.PlanID)

	// 获取计划信息
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return nil, fmt.Errorf("获取计划失败: %v", err)
	}

	// 解析现有回答
	existingResponses := dtps.parseJSONToSlice(plan.UserResponses)

	// 合并新的回答
	allResponses := append(existingResponses, req.Responses...)

	// 计算进度
	progress := dtps.calculateProgress(plan, len(allResponses))

	// 分析交互结果
	additionalQuestions, summary, action, err := dtps.analyzeInteractionWithAI(
		plan.ExtractedRequirements,
		dtps.marshalToJSON(allResponses),
		req.Action,
	)
	if err != nil {
		log.Printf("⚠️ 交互分析失败: %v", err)
		action = "continue"
	}

	// 更新计划状态
	updateData := map[string]interface{}{
		"user_responses": dtps.marshalToJSON(allResponses),
		"progress":       progress,
		"updated_at":     time.Now(),
	}

	// 根据分析结果决定下一步
	if action == "finalize" {
		updateData["status"] = "ready_for_research"
		updateData["current_stage"] = "准备开始深度研究"
		updateData["final_requirements"] = summary
	} else {
		updateData["current_stage"] = "继续交互收集需求"
	}

	if err := models.UpdateDeepTravelPlan(req.PlanID, updateData); err != nil {
		return nil, fmt.Errorf("更新计划失败: %v", err)
	}

	return &models.DeepTravelInteractionResponse{
		PlanID:              req.PlanID,
		Status:              updateData["status"].(string),
		Progress:            progress,
		ProcessedResponses:  allResponses,
		AdditionalQuestions: additionalQuestions,
		RequirementsSummary: summary,
		ReadyForResearch:    action == "finalize",
		NextAction:          action,
		UpdatedAt:           time.Now(),
	}, nil
}

// 辅助方法
func (dtps *DeepTravelPlanService) extractRequirementsWithAI(userInput string, enableThinking bool) (map[string]interface{}, error) {
	// 实现需求提取逻辑
	return map[string]interface{}{
		"destination": "大理",
		"duration":    "7天",
		"budget":      "7000-8000元",
		"travelers":   "2人",
		"interests":   []string{"文化体验", "美食", "摄影"},
	}, nil
}

func (dtps *DeepTravelPlanService) generateInteractionQuestions(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	// 实现问题生成逻辑
	return []models.InteractionQuestion{
		{
			ID:       "q1",
			Type:     "single_choice",
			Question: "您更偏好哪种住宿类型？",
			Required: true,
			Category: "accommodation",
		},
	}, nil
}

func (dtps *DeepTravelPlanService) generateAIInsights(userInput string, requirements map[string]interface{}) (string, error) {
	// 实现AI洞察生成逻辑
	return "基于您的需求，我为您推荐一次深度文化体验之旅...", nil
}

func (dtps *DeepTravelPlanService) analyzeInteractionWithAI(requirements, responses, action string) ([]models.InteractionQuestion, string, string, error) {
	// 实现交互分析逻辑
	return []models.InteractionQuestion{}, "需求总结", "finalize", nil
}

func (dtps *DeepTravelPlanService) marshalToJSON(data interface{}) string {
	// 实现JSON序列化
	return "{}"
}

func (dtps *DeepTravelPlanService) parseJSONToSlice(jsonStr string) []models.InteractionResponse {
	// 实现JSON反序列化
	return []models.InteractionResponse{}
}

func (dtps *DeepTravelPlanService) calculateProgress(plan *models.DeepTravelPlan, responseCount int) int {
	// 实现进度计算逻辑
	return min(responseCount*10, 100)
}

func (dtps *DeepTravelPlanService) estimatePlanDuration(level string) int {
	// 实现时长估算逻辑
	switch level {
	case "basic":
		return 15
	case "detailed":
		return 30
	case "comprehensive":
		return 45
	default:
		return 30
	}
}

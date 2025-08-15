package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/gemini"
	"go-gin-example/pkg/stream"
	"go-gin-example/pkg/template"
	"go-gin-example/pkg/travel_api"
	"go-gin-example/service/prompts"

	"github.com/gin-gonic/gin"
)

// DeepTravelService 深度旅行计划服务
type DeepTravelService struct {
	geminiClient    *gemini.Client // 保持现有Gemini实现
	aiService       ai.AIService   // 新的AI服务（用于深度定制功能）
	aiFactory       *ai.Factory    // AI服务工厂
	researchService *ResearchService
	templateManager *template.TemplateManager    // 模板管理器
	travelAPI       *travel_api.TravelAPIService // 旅游API服务
}

// NewDeepTravelService 创建深度旅行计划服务
func NewDeepTravelService() *DeepTravelService {
	// 创建AI工厂
	aiFactory := ai.NewFactory()

	// 尝试创建AI服务（优先级：DeepSeek → OpenAI）
	var aiService ai.AIService
	var err error

	// 首先尝试DeepSeek
	aiService, err = aiFactory.CreateDeepSeekService("deepseek-chat")
	if err != nil {
		log.Printf("⚠️ DeepSeek服务创建失败: %v，尝试OpenAI", err)

		// 如果DeepSeek失败，尝试OpenAI
		aiService, err = aiFactory.CreateOpenAIService("gpt-3.5-turbo")
		if err != nil {
			log.Printf("⚠️ OpenAI服务创建失败: %v，将使用Gemini作为备用", err)
			aiService = nil
		} else {
			log.Printf("✅ OpenAI服务创建成功: %s", aiService.GetModelInfo().ModelName)
		}
	} else {
		log.Printf("✅ DeepSeek服务创建成功: %s", aiService.GetModelInfo().ModelName)
	}

	travelAPIService := travel_api.NewTravelAPIService()
	if aiService != nil {
		travelAPIService.SetAIService(aiService)
	}

	return &DeepTravelService{
		geminiClient:    gemini.NewClient(), // 保持现有实现
		aiService:       aiService,          // 新的AI服务
		aiFactory:       aiFactory,          // AI工厂
		researchService: NewResearchService(),
		templateManager: template.NewTemplateManager(), // 模板管理器
		travelAPI:       travelAPIService,              // 旅游API服务
	}
}

// NewDeepTravelServiceWithAI 使用指定AI服务创建深度旅行计划服务
func NewDeepTravelServiceWithAI(aiService ai.AIService) *DeepTravelService {
	return &DeepTravelService{
		geminiClient:    gemini.NewClient(),
		aiService:       aiService,
		aiFactory:       ai.NewFactory(),
		researchService: NewResearchService(),
	}
}

// InitializeDeepTravelPlan 初始化深度旅行计划
func (dts *DeepTravelService) InitializeDeepTravelPlan(req models.DeepTravelInitRequest) (*models.DeepTravelInitResponse, error) {
	planID := fmt.Sprintf("deep_plan_%d", time.Now().UnixNano())

	log.Printf("🚀 开始初始化深度旅行计划: %s", planID)
	log.Printf("📝 用户输入: %s", req.UserInput)
	log.Printf("🎯 个性化级别: %s", req.PersonalizationLevel)

	// 设置默认值
	if req.PersonalizationLevel == "" {
		req.PersonalizationLevel = "detailed"
	}

	// 🔥 新版本：一次性AI调用完成所有任务
	result, err := dts.analyzeInputAndGenerateQuestions(req.UserInput, req.PersonalizationLevel)
	if err != nil {
		return nil, fmt.Errorf("AI分析失败: %v", err)
	}

	// 检查是否为旅行相关内容
	if !result.IsTravelRelated {
		return &models.DeepTravelInitResponse{
			PlanID:       "",
			Status:       "rejected",
			CurrentStage: "输入验证",
			Progress:     0,
			ErrorMessage: "抱歉，我只能帮助您规划旅行相关的内容。请描述您的旅行需求，比如想去的目的地、旅行时间、兴趣爱好等。",
			CreatedAt:    time.Now(),
		}, nil
	}

	extractedRequirements := result.ExtractedRequirements
	questions := result.InteractionQuestions
	insights := result.AIInsights

	// 创建深度旅行计划记录
	plan := &models.DeepTravelPlan{
		PlanID:                planID,
		Status:                "creating",
		CurrentStage:          "需求收集与交互",
		Progress:              15,
		UserInput:             req.UserInput,
		ExtractedRequirements: dts.marshalToJSON(extractedRequirements),
		InteractionQuestions:  dts.marshalToJSON(questions),
		UserResponses:         "[]",
		PersonalizationLevel:  req.PersonalizationLevel,
		AIInsights:            insights,
		EstimatedDuration:     dts.estimatePlanDuration(req.PersonalizationLevel),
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
		Status:                plan.Status,
		CurrentStage:          plan.CurrentStage,
		Progress:              plan.Progress,
		ExtractedRequirements: extractedRequirements,
		InteractionQuestions:  questions,
		AIInsights:            insights,
		NextStepURL:           fmt.Sprintf("/api/v1/deep-travel/%s/interact", planID),
		EstimatedDuration:     plan.EstimatedDuration,
		CreatedAt:             plan.CreatedAt,
	}, nil
}

// ProcessInteraction 处理用户交互
func (dts *DeepTravelService) ProcessInteraction(req models.DeepTravelInteractionRequest) (*models.DeepTravelInteractionResponse, error) {
	log.Printf("🔄 处理深度旅行交互: %s", req.PlanID)

	// 获取计划
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return nil, fmt.Errorf("计划不存在: %v", err)
	}

	// 记录用户交互
	for _, response := range req.Responses {
		interaction := &models.DeepTravelInteraction{
			PlanID:          req.PlanID,
			InteractionType: "answer",
			Content:         dts.marshalToJSON(response),
			AIGenerated:     false,
			UserResponse:    "",
			Timestamp:       time.Now(),
			ProcessedBy:     "user",
		}
		models.CreateDeepTravelInteraction(interaction)
	}

	// 更新用户回答
	existingResponses := dts.parseJSONToSlice(plan.UserResponses)
	allResponses := append(existingResponses, req.Responses...)

	// 使用AI分析回答并决定下一步
	nextAction, additionalQuestions, requirementsSummary, err := dts.analyzeInteractionWithAI(
		plan.ExtractedRequirements,
		dts.marshalToJSON(allResponses),
		req.Action,
		plan.InteractionQuestions, // 传递问题列表
	)
	if err != nil {
		return nil, fmt.Errorf("交互分析失败: %v", err)
	}

	// 更新计划状态
	progress := dts.calculateProgress(plan, len(allResponses))
	updates := map[string]interface{}{
		"user_responses": dts.marshalToJSON(allResponses),
		"progress":       progress,
		"updated_at":     time.Now(),
	}

	if nextAction == "start_research" {
		updates["current_stage"] = "准备开始深度研究"
		updates["final_requirements"] = requirementsSummary
		updates["progress"] = 30
	}

	if err := models.UpdateDeepTravelPlan(req.PlanID, updates); err != nil {
		return nil, fmt.Errorf("更新计划失败: %v", err)
	}

	log.Printf("✅ 交互处理完成: %s", req.PlanID)
	log.Printf("✅ 交互处理完成: %s", requirementsSummary)

	return &models.DeepTravelInteractionResponse{
		PlanID:              req.PlanID,
		Status:              plan.Status,
		Progress:            progress,
		ProcessedResponses:  req.Responses,
		AdditionalQuestions: additionalQuestions,
		RequirementsSummary: requirementsSummary,
		ReadyForResearch:    nextAction == "start_research",
		NextAction:          nextAction,
		UpdatedAt:           time.Now(),
	}, nil
}

// StartDeepResearch 启动深度研究
func (dts *DeepTravelService) StartDeepResearch(req models.DeepResearchRequest) (*models.DeepResearchResponse, error) {
	log.Printf("🔍 启动深度研究: %s", req.PlanID)

	// 获取计划
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return nil, fmt.Errorf("计划不存在: %v", err)
	}

	// 设置默认研究范围
	if len(req.ResearchScope) == 0 {
		req.ResearchScope = []string{"destinations", "attractions", "accommodations", "dining", "transport"}
	}
	if req.ResearchDepth == "" {
		req.ResearchDepth = plan.PersonalizationLevel
	}

	// 调用研究服务
	researchReq := models.ResearchTaskRequest{
		SessionID:       req.PlanID, // 使用plan_id作为session_id
		ResearchType:    "all",
		EnableStreaming: req.EnableStreamingProgress,
		DataSources:     req.DataSources,
	}

	researchResp, err := dts.researchService.StartResearch(researchReq)
	if err != nil {
		return nil, fmt.Errorf("启动研究失败: %v", err)
	}

	// 更新计划状态
	updates := map[string]interface{}{
		"status":           "researching",
		"current_stage":    "深度研究中",
		"research_task_id": researchResp.TaskID,
		"research_status":  "running",
		"progress":         40,
		"updated_at":       time.Now(),
	}

	if err := models.UpdateDeepTravelPlan(req.PlanID, updates); err != nil {
		return nil, fmt.Errorf("更新计划状态失败: %v", err)
	}

	log.Printf("✅ 深度研究启动成功: %s", req.PlanID)

	return &models.DeepResearchResponse{
		PlanID:         req.PlanID,
		ResearchTaskID: researchResp.TaskID,
		Status:         "running",
		EstimatedTime:  researchResp.EstimatedTime / 60, // 转换为分钟
		ResearchScope:  req.ResearchScope,
		ProgressURL:    fmt.Sprintf("/api/v1/research/task/%s/progress", researchResp.TaskID),
		Message:        "深度研究已启动，正在收集和分析目的地信息",
		StartedAt:      time.Now(),
	}, nil
}

// StartStreamingResearch 启动流式研究
func (dts *DeepTravelService) StartStreamingResearch(req models.DeepResearchRequest, c *gin.Context) error {
	// 获取深度旅行计划
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return fmt.Errorf("获取计划失败: %v", err)
	}

	// 检查计划状态 - 允许从creating状态开始研究
	if plan.Status != "start_research" && plan.Status != "researching" && plan.Status != "creating" {
		return fmt.Errorf("计划状态不正确，当前状态: %s", plan.Status)
	}

	// 更新计划状态为研究中
	updates := map[string]interface{}{
		"status":          "researching",
		"current_stage":   "深度研究进行中",
		"progress":        30,
		"research_status": "running",
		"updated_at":      time.Now(),
	}
	if err := models.UpdateDeepTravelPlan(req.PlanID, updates); err != nil {
		return fmt.Errorf("更新计划状态失败: %v", err)
	}

	// 发送状态更新事件
	stream.WriteSSEMessage(c, stream.SSEEvent{
		Event: "STATUS_UPDATE",
		Data: map[string]interface{}{
			"plan_id":       req.PlanID,
			"status":        "researching",
			"progress":      30,
			"current_stage": "深度研究进行中",
			"message":       "🔍 开始深度研究目的地信息...",
			"timestamp":     time.Now().Format(time.RFC3339),
		},
	})

	// 执行流式研究
	return dts.executeStreamingResearch(req, c)
}

// executeStreamingResearch 执行流式研究（按照需求文档实现）
func (dts *DeepTravelService) executeStreamingResearch(req models.DeepResearchRequest, c *gin.Context) error {
	// 获取计划信息以获取用户需求
	_, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return fmt.Errorf("获取计划失败: %v", err)
	}

	// 创建研究任务记录
	taskID := fmt.Sprintf("research_task_%d", time.Now().UnixNano())
	researchTask := &models.TravelResearch{
		TaskID:        taskID,
		SessionID:     req.PlanID,
		Status:        "running",
		ResearchType:  req.ResearchDepth,
		Progress:      0,
		CurrentStage:  "初始化研究任务",
		DataSources:   "[]",
		RawData:       "{}",
		ProcessedData: "{}",
		StartTime:     time.Now(),
		EstimatedTime: 300, // 5分钟
	}

	if err := models.CreateTravelResearch(researchTask); err != nil {
		return fmt.Errorf("创建研究任务失败: %v", err)
	}

	// 更新计划的研究任务ID
	models.UpdateDeepTravelPlan(req.PlanID, map[string]interface{}{
		"research_task_id": taskID,
	})

	// 定义研究任务（按照需求文档的第三方API集成要求）
	researchTasks := []struct {
		name        string
		progress    int
		description string
		dataSources []string
		apiType     string
	}{
		{"景点数据获取", 20, "调用马蜂窝API获取景点列表，结合抖音UGC筛选", []string{"马蜂窝", "抖音", "小红书"}, "attractions"},
		{"交通方案规划", 35, "通过高德地图API计算交通方式及时长", []string{"高德地图", "百度地图"}, "transport"},
		{"住宿推荐筛选", 50, "根据预算筛选特定商圈酒店", []string{"携程", "飞猪"}, "accommodation"},
		{"美食数据收集", 65, "调用大众点评API获取本地特色餐厅", []string{"大众点评", "美团"}, "dining"},
		{"AI深度分析", 80, "通过AI模型整合数据生成个性化建议", []string{"DeepSeek", "Gemini"}, "ai_analysis"},
		{"数据整合报告", 100, "整合所有数据生成最终研究报告", []string{"系统整合"}, "integration"},
	}

	allResearchData := make(map[string]interface{})
	dataSources := []string{}

	// 执行每个研究任务
	for _, task := range researchTasks {
		// 发送任务开始事件
		stream.WriteSSEMessage(c, stream.SSEEvent{
			Event: "TASK_START",
			Data: map[string]interface{}{
				"task_name":    task.name,
				"progress":     task.progress,
				"description":  task.description,
				"data_sources": task.dataSources,
				"message":      fmt.Sprintf("🔄 %s", task.description),
				"timestamp":    time.Now().Format(time.RFC3339),
			},
		})

		// 执行具体的研究任务，优先使用DeepSeek AI生成真实数据
		taskData, err := dts.executeResearchTaskWithDeepSeek(task, req)
		if err != nil {
			log.Printf("⚠️ DeepSeek任务执行失败: %v，尝试使用模拟数据", err)
			taskData, _ = dts.generateMockTaskData(task)
		}

		// 收集数据源
		dataSources = append(dataSources, task.dataSources...)
		allResearchData[task.name] = taskData

		// 发送任务进度更新
		stream.WriteSSEMessage(c, stream.SSEEvent{
			Event: "TASK_PROGRESS",
			Data: map[string]interface{}{
				"task_name":      task.name,
				"progress":       task.progress,
				"result_summary": taskData["summary"],
				"data_count":     taskData["data_count"],
				"message":        fmt.Sprintf("✅ %s完成，获取%d条数据", task.name, taskData["data_count"]),
				"timestamp":      time.Now().Format(time.RFC3339),
			},
		})

		// 更新任务进度
		models.UpdateTravelResearch(taskID, map[string]interface{}{
			"progress":      task.progress,
			"current_stage": task.name,
		})

		// 模拟API调用时间
		time.Sleep(2 * time.Second)
	}

	// 更新研究任务状态
	researchDataJSON, _ := json.Marshal(allResearchData)
	dataSourcesJSON, _ := json.Marshal(dataSources)
	processedDataJSON, _ := json.Marshal(map[string]interface{}{
		"total_tasks":      len(researchTasks),
		"data_sources":     dataSources,
		"completion_time":  time.Now().Format("2006-01-02 15:04:05"),
		"research_summary": dts.generateResearchSummary(allResearchData),
	})

	models.UpdateTravelResearch(taskID, map[string]interface{}{
		"status":         "completed",
		"progress":       100,
		"current_stage":  "研究完成",
		"data_sources":   string(dataSourcesJSON),
		"raw_data":       string(researchDataJSON),
		"processed_data": string(processedDataJSON),
		"end_time":       time.Now(),
	})

	// 发送研究完成事件
	stream.WriteSSEMessage(c, stream.SSEEvent{
		Event: "RESEARCH_COMPLETE",
		Data: map[string]interface{}{
			"plan_id":         req.PlanID,
			"task_id":         taskID,
			"message":         "🎉 深度研究完成！路书已定制完成",
			"progress":        100,
			"research_data":   allResearchData,
			"data_sources":    dataSources,
			"completion_time": time.Now().Format("2006-01-02 15:04:05"),
			"timestamp":       time.Now().Format(time.RFC3339),
		},
	})

	// 更新计划状态
	models.UpdateDeepTravelPlan(req.PlanID, map[string]interface{}{
		"status":          "research_completed",
		"current_stage":   "研究完成，准备生成报告",
		"progress":        100,
		"research_status": "completed",
		"research_data":   string(researchDataJSON),
		"updated_at":      time.Now(),
	})

	return nil
}

// performStageResearch 执行阶段研究分析
func (dts *DeepTravelService) performStageResearch(stageName, prompt, userInput, requirements string) (map[string]interface{}, error) {
	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.performStageResearchWithAI(stageName, prompt, userInput, requirements)
	}

	// 使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.performStageResearchWithGemini(stageName, prompt, userInput, requirements)
	}

	// 都不可用时返回模拟数据
	return dts.generateMockStageData(stageName), nil
}

// performStageResearchWithAI 使用AI服务进行阶段研究
func (dts *DeepTravelService) performStageResearchWithAI(stageName, prompt, userInput, requirements string) (map[string]interface{}, error) {
	// 使用Prompt服务获取阶段研究提示词
	promptService := prompts.NewDeepTravelPrompts()
	fullPrompt := promptService.GetStageResearchPrompt(stageName, prompt, userInput, requirements)

	ctx := context.Background()
	result, err := dts.aiService.GenerateText(ctx, fullPrompt)
	if err != nil {
		return nil, err
	}

	// 解析AI返回的结构化思考过程
	stageData, err := dts.parseAIThinkingProcess(result, stageName)
	if err != nil {
		log.Printf("⚠️ AI思考过程解析失败: %v，使用备用格式", err)
		stageData = map[string]interface{}{
			"stage_name":       stageName,
			"icon":             dts.getStageIcon(stageName),
			"thinking_process": result,
			"status":           "completed",
			"ai_analysis":      "AI分析完成，但格式解析失败",
		}
	}

	return stageData, nil
}

// parseAIThinkingProcess 解析AI返回的思考过程
func (dts *DeepTravelService) parseAIThinkingProcess(aiResponse, stageName string) (map[string]interface{}, error) {
	// 查找JSON代码块
	start := strings.Index(aiResponse, "{")
	if start == -1 {
		return nil, fmt.Errorf("未找到JSON格式数据")
	}

	// 查找最后一个}
	end := strings.LastIndex(aiResponse, "}")
	if end == -1 {
		return nil, fmt.Errorf("JSON格式不完整")
	}

	jsonStr := aiResponse[start : end+1]

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	// 确保包含必要字段
	if result["stage_name"] == nil {
		result["stage_name"] = stageName
	}
	if result["icon"] == nil {
		result["icon"] = dts.getStageIcon(stageName)
	}

	// 添加元数据
	result["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	result["data_source"] = "AI思考过程"

	return result, nil
}

// performStageResearchWithGemini 使用Gemini进行阶段研究
func (dts *DeepTravelService) performStageResearchWithGemini(stageName, prompt, userInput, requirements string) (map[string]interface{}, error) {
	fullPrompt := fmt.Sprintf(`
请为%s阶段提供详细分析：

用户需求：%s
详细要求：%s
任务：%s

请提供结构化的分析结果。
`, stageName, userInput, requirements, prompt)

	result, err := dts.geminiClient.GenerateContentSimple(fullPrompt)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"title":       stageName,
		"summary":     "Gemini AI分析完成",
		"ai_response": result,
		"details":     []string{result},
		"source":      "Gemini",
	}, nil
}

// generateMockStageData 生成模拟阶段数据
func (dts *DeepTravelService) generateMockStageData(stageName string) map[string]interface{} {
	mockData := map[string]interface{}{
		"title":   stageName,
		"summary": fmt.Sprintf("%s阶段分析完成", stageName),
		"source":  "模拟数据",
	}

	switch stageName {
	case "目的地分析":
		mockData["details"] = []string{
			"目的地特色：历史文化丰富，自然风光优美",
			"最佳旅游时间：春秋两季气候宜人",
			"文化背景：深厚的历史底蕴和独特的地方文化",
		}
		mockData["recommendations"] = []string{"建议游览时间3-5天", "关注天气变化", "了解当地文化习俗"}
	case "景点调研":
		mockData["details"] = []string{
			"主要景点：知名景区A、历史遗迹B、自然公园C",
			"门票信息：成人票50-100元不等",
			"开放时间：多数景点8:00-18:00开放",
		}
		mockData["recommendations"] = []string{"提前预订门票", "避开节假日高峰", "合理安排游览顺序"}
	case "住宿研究":
		mockData["details"] = []string{
			"经济型：青年旅社、经济酒店，100-200元/晚",
			"舒适型：三星酒店、品牌连锁，200-400元/晚",
			"豪华型：五星酒店、度假村，400-800元/晚",
		}
		mockData["estimated_cost"] = "200-400元/晚"
	case "餐饮探索":
		mockData["details"] = []string{
			"特色美食：当地小吃、传统菜系",
			"推荐餐厅：老字号餐厅、网红打卡店",
			"小吃街：夜市、美食街集中区域",
		}
		mockData["estimated_cost"] = "50-150元/餐"
	case "交通规划":
		mockData["details"] = []string{
			"到达方式：飞机、高铁、汽车",
			"市内交通：地铁、公交、出租车",
			"景点间交通：旅游专线、包车服务",
		}
		mockData["estimated_cost"] = "300-800元"
	default:
		mockData["details"] = []string{fmt.Sprintf("%s相关信息已收集整理", stageName)}
	}

	return mockData
}

// GenerateResearchSummary 生成研究总结，用于前端展示（公开方法）
func (dts *DeepTravelService) GenerateResearchSummary(researchData map[string]interface{}, plan *models.DeepTravelPlan) map[string]interface{} {
	summary := map[string]interface{}{
		"title":           "研究结果",
		"destination":     dts.extractDestination(plan.UserInput),
		"research_type":   "深度研究",
		"completion_time": time.Now().Format("2006-01-02 15:04:05"),
		"total_stages":    len(researchData),
		"sections":        []map[string]interface{}{},
	}

	// 处理各个研究阶段的数据
	for stageName, stageData := range researchData {
		section := dts.formatResearchSection(stageName, stageData)
		if section != nil {
			sections := summary["sections"].([]map[string]interface{})
			summary["sections"] = append(sections, section)
		}
	}

	// 生成综合分析
	summary["comprehensive_analysis"] = dts.generateComprehensiveAnalysis(researchData, plan)

	return summary
}

// formatResearchSection 格式化研究章节数据
func (dts *DeepTravelService) formatResearchSection(stageName string, stageData interface{}) map[string]interface{} {
	dataMap, ok := stageData.(map[string]interface{})
	if !ok {
		return nil
	}

	section := map[string]interface{}{
		"stage_name": stageName,
		"icon":       dts.getStageIcon(stageName),
		"content":    []map[string]interface{}{},
	}

	// 根据不同阶段生成不同的展示内容
	switch stageName {
	case "目的地分析":
		section["content"] = dts.formatDestinationContent(dataMap)
	case "景点调研":
		section["content"] = dts.formatAttractionsContent(dataMap)
	case "住宿研究":
		section["content"] = dts.formatAccommodationContent(dataMap)
	case "餐饮探索":
		section["content"] = dts.formatDiningContent(dataMap)
	case "交通规划":
		section["content"] = dts.formatTransportContent(dataMap)
	case "AI分析":
		section["content"] = dts.formatAIAnalysisContent(dataMap)
	default:
		section["content"] = dts.formatGenericContent(dataMap)
	}

	return section
}

// getStageIcon 获取阶段图标
func (dts *DeepTravelService) getStageIcon(stageName string) string {
	icons := map[string]string{
		"目的地分析": "🌍",
		"景点调研":  "🏛️",
		"住宿研究":  "🏨",
		"餐饮探索":  "🍽️",
		"交通规划":  "🚗",
		"AI分析":  "🤖",
		"数据整理":  "📊",
	}
	if icon, exists := icons[stageName]; exists {
		return icon
	}
	return "📋"
}

// formatAttractionsContent 格式化景点调研内容 - 类似九寨沟门票价格展示
func (dts *DeepTravelService) formatAttractionsContent(data map[string]interface{}) []map[string]interface{} {
	content := []map[string]interface{}{}

	// 解析AI响应
	if aiResponse, exists := data["ai_response"]; exists {
		if responseStr, ok := aiResponse.(string); ok {
			if parsedData := dts.parseJSONFromResponse(responseStr); parsedData != nil {
				// 主要景点门票价格表格
				content = append(content, map[string]interface{}{
					"type":        "ticket_pricing",
					"title":       "主要景点门票价格及优惠政策（2025年最新）",
					"description": "以下景点门票实行淡旺季差异化定价，门票已包含观光车费用，无需额外购买（部分独立景点需单独购票）。以下是详细信息：",
					"sections": []map[string]interface{}{
						{
							"subtitle": "一、基础票价",
							"content": map[string]interface{}{
								"type":    "price_table",
								"headers": []string{"时段", "门票价格", "观光车价格", "总价"},
								"rows": []map[string]interface{}{
									{
										"period":  "旺季（4月1日-11月15日）",
										"ticket":  "169元/人",
										"shuttle": "90元/人",
										"total":   "259元/人",
									},
									{
										"period":  "淡季（11月16日-次年3月31日）",
										"ticket":  "80元/人",
										"shuttle": "80元/人",
										"total":   "160元/人",
									},
								},
							},
						},
						{
							"subtitle": "二、优惠政策",
							"content": map[string]interface{}{
								"type": "discount_policy",
								"policies": []map[string]interface{}{
									{
										"title":        "学生优惠",
										"target_group": "7-18周岁未成年人（凭身份证）、全日制大学本科及以下学历学生（凭学生证）",
										"discount_details": map[string]interface{}{
											"旺季": "门票95元+观光车90元=185元/人",
											"淡季": "门票40元+观光车80元=120元/人",
										},
									},
									{
										"title":        "老年人优惠",
										"target_group": "60-69周岁老年人（凭身份证）",
										"discount_details": map[string]interface{}{
											"旺季": "门票95元+观光车90元=185元/人",
											"淡季": "门票40元+观光车80元=120元/人",
										},
									},
									{
										"title":        "免票政策",
										"target_group": "70周岁以上老年人、6周岁以下儿童、残疾人、现役军人",
										"discount_details": map[string]interface{}{
											"门票":  "免费",
											"观光车": "仍需购买（旺季90元，淡季80元）",
										},
									},
								},
							},
						},
						{
							"subtitle": "三、购票须知",
							"content": map[string]interface{}{
								"type": "notice_list",
								"items": []string{
									"景区实行实名制购票，请携带有效身份证件",
									"建议提前1-3天网上预订，旺季期间可能限流",
									"观光车票当日有效，请妥善保管",
									"学生票需现场验证学生证，请确保证件有效",
								},
							},
						},
					},
				})
			}
		}
	}

	return content
}

// formatDestinationContent 格式化目的地分析内容
func (dts *DeepTravelService) formatDestinationContent(data map[string]interface{}) []map[string]interface{} {
	content := []map[string]interface{}{}

	// 解析AI响应中的JSON数据
	if aiResponse, exists := data["ai_response"]; exists {
		if responseStr, ok := aiResponse.(string); ok {
			if parsedData := dts.parseJSONFromResponse(responseStr); parsedData != nil {
				// 特色介绍
				if details, exists := parsedData["details"]; exists {
					if detailsList, ok := details.([]interface{}); ok {
						for _, detail := range detailsList {
							if detailMap, ok := detail.(map[string]interface{}); ok {
								content = append(content, map[string]interface{}{
									"type":        "info_card",
									"title":       detailMap["category"],
									"description": detailMap["content"],
									"highlight":   true,
								})
							}
						}
					}
				}

				// 推荐活动
				if recommendations, exists := parsedData["recommendations"]; exists {
					if recList, ok := recommendations.([]interface{}); ok {
						recContent := map[string]interface{}{
							"type":  "recommendation_list",
							"title": "推荐活动",
							"items": []string{},
						}
						for _, rec := range recList {
							if recStr, ok := rec.(string); ok {
								items := recContent["items"].([]string)
								recContent["items"] = append(items, recStr)
							}
						}
						content = append(content, recContent)
					}
				}

				// 费用预估
				if estimatedCost, exists := parsedData["estimated_cost"]; exists {
					content = append(content, map[string]interface{}{
						"type":    "cost_breakdown",
						"title":   "费用参考",
						"details": estimatedCost,
					})
				}
			}
		}
	}

	return content
}

// formatGenericContent 格式化通用内容
func (dts *DeepTravelService) formatGenericContent(data map[string]interface{}) []map[string]interface{} {
	content := []map[string]interface{}{}

	if aiResponse, exists := data["ai_response"]; exists {
		content = append(content, map[string]interface{}{
			"type":        "text_content",
			"description": aiResponse,
		})
	}

	return content
}

// formatAccommodationContent 格式化住宿研究内容
func (dts *DeepTravelService) formatAccommodationContent(data map[string]interface{}) []map[string]interface{} {
	return dts.formatGenericContentWithPricing(data, "住宿推荐", "🏨")
}

// formatDiningContent 格式化餐饮探索内容
func (dts *DeepTravelService) formatDiningContent(data map[string]interface{}) []map[string]interface{} {
	return dts.formatGenericContentWithPricing(data, "美食推荐", "🍽️")
}

// formatTransportContent 格式化交通规划内容
func (dts *DeepTravelService) formatTransportContent(data map[string]interface{}) []map[string]interface{} {
	return dts.formatGenericContentWithPricing(data, "交通指南", "🚗")
}

// formatAIAnalysisContent 格式化AI分析内容
func (dts *DeepTravelService) formatAIAnalysisContent(data map[string]interface{}) []map[string]interface{} {
	return dts.formatGenericContent(data)
}

// formatGenericContentWithPricing 格式化带价格信息的通用内容
func (dts *DeepTravelService) formatGenericContentWithPricing(data map[string]interface{}, title, icon string) []map[string]interface{} {
	content := dts.formatGenericContent(data)

	// 添加估算费用
	if estimatedCost, exists := data["estimated_cost"]; exists {
		content = append(content, map[string]interface{}{
			"type":        "cost_info",
			"title":       "价格参考",
			"description": estimatedCost,
			"icon":        icon,
		})
	}

	return content
}

// parseJSONFromResponse 从AI响应中解析JSON数据
func (dts *DeepTravelService) parseJSONFromResponse(response string) map[string]interface{} {
	// 查找JSON代码块
	start := strings.Index(response, "```json")
	if start == -1 {
		return nil
	}
	start += 7 // 跳过```json

	end := strings.Index(response[start:], "```")
	if end == -1 {
		return nil
	}

	jsonStr := strings.TrimSpace(response[start : start+end])

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		log.Printf("⚠️ JSON解析失败: %v", err)
		return nil
	}

	return result
}

// generateComprehensiveAnalysis 生成综合分析
func (dts *DeepTravelService) generateComprehensiveAnalysis(researchData map[string]interface{}, plan *models.DeepTravelPlan) map[string]interface{} {
	analysis := map[string]interface{}{
		"title":       "综合分析与建议",
		"destination": dts.extractDestination(plan.UserInput),
		"duration":    dts.extractDuration(plan.UserInput),
		"travel_type": dts.extractTravelers(plan.UserInput),
		"highlights":  []string{},
		"suggestions": []string{},
		"budget_estimate": map[string]interface{}{
			"total_per_person": "待估算",
			"breakdown": map[string]string{
				"住宿": "30%",
				"餐饮": "25%",
				"交通": "25%",
				"景点": "15%",
				"其他": "5%",
			},
		},
	}

	// 从研究数据中提取亮点和建议
	highlights := []string{}
	suggestions := []string{}

	for _, stageData := range researchData {
		if dataMap, ok := stageData.(map[string]interface{}); ok {
			// 提取推荐内容作为亮点
			if recommendations, exists := dataMap["recommendations"]; exists {
				if recList, ok := recommendations.([]string); ok {
					highlights = append(highlights, recList...)
				}
			}

			// 提取建议内容
			if details, exists := dataMap["details"]; exists {
				if detailsList, ok := details.([]string); ok {
					suggestions = append(suggestions, detailsList...)
				}
			}
		}
	}

	// 限制数量并去重
	if len(highlights) > 5 {
		analysis["highlights"] = highlights[:5]
	} else {
		analysis["highlights"] = highlights
	}

	if len(suggestions) > 8 {
		analysis["suggestions"] = suggestions[:8]
	} else {
		analysis["suggestions"] = suggestions
	}

	return analysis
}

// GenerateDeepReport 生成深度报告
func (dts *DeepTravelService) GenerateDeepReport(req models.DeepReportRequest) (*models.DeepReportResponse, error) {
	log.Printf("📊 生成深度报告: %s", req.PlanID)

	// 获取计划
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return nil, fmt.Errorf("计划不存在: %v", err)
	}

	// 检查研究状态
	if plan.ResearchStatus != "completed" {
		return nil, fmt.Errorf("请等待研究完成后再生成报告")
	}

	// 设置默认值
	if req.ReportType == "" {
		req.ReportType = "detailed_itinerary"
	}
	if req.OutputFormat == "" {
		req.OutputFormat = "html"
	}
	if req.TemplateStyle == "" {
		req.TemplateStyle = "elegant"
	}

	// 直接生成报告内容
	reportID := fmt.Sprintf("report_%d", time.Now().UnixNano())
	reportTitle := dts.generateReportTitle(req.ReportType, req.CustomTitle)

	// 创建报告记录
	now := time.Now()
	report := &models.TravelReport{
		ReportID:     reportID,
		SessionID:    req.PlanID,
		Title:        reportTitle,
		ContentType:  req.OutputFormat,
		TemplateType: req.TemplateStyle,
		Status:       "generating",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := models.CreateTravelReport(report); err != nil {
		return nil, fmt.Errorf("创建报告记录失败: %v", err)
	}

	// 生成报告内容
	reportContent, err := dts.generateReportContentWithTemplate(plan, req)
	if err != nil {
		// 更新报告状态为错误
		models.UpdateTravelReport(reportID, map[string]interface{}{
			"status":     "error",
			"updated_at": time.Now(),
		})
		return nil, fmt.Errorf("生成报告内容失败: %v", err)
	}

	// 更新报告内容
	reportUpdates := map[string]interface{}{
		"content":    reportContent,
		"file_size":  int64(len(reportContent)),
		"status":     "completed",
		"updated_at": time.Now(),
	}

	if err := models.UpdateTravelReport(reportID, reportUpdates); err != nil {
		return nil, fmt.Errorf("保存报告内容失败: %v", err)
	}

	// 更新计划状态
	planUpdates := map[string]interface{}{
		"status":         "completed",
		"current_stage":  "报告生成完成",
		"report_id":      reportID,
		"report_status":  "completed",
		"report_content": reportContent,
		"report_url":     fmt.Sprintf("/api/v1/deep-travel/reports/%s", reportID),
		"progress":       100,
		"completed_at":   time.Now(),
		"updated_at":     time.Now(),
	}

	if err := models.UpdateDeepTravelPlan(req.PlanID, planUpdates); err != nil {
		return nil, fmt.Errorf("更新计划状态失败: %v", err)
	}

	log.Printf("✅ 深度报告生成完成: %s", req.PlanID)

	return &models.DeepReportResponse{
		PlanID:      req.PlanID,
		ReportID:    reportID,
		Status:      "completed",
		Title:       reportTitle,
		ReportURL:   fmt.Sprintf("/api/v1/deep-travel/reports/%s", reportID),
		GeneratedAt: time.Now(),
	}, nil
}

// generateReportTitle 生成报告标题
func (dts *DeepTravelService) generateReportTitle(reportType, customTitle string) string {
	if customTitle != "" {
		return customTitle
	}

	switch reportType {
	case "executive_summary":
		return "旅行计划执行摘要"
	case "detailed_itinerary":
		return "详细旅行行程计划"
	case "travel_guide":
		return "个性化旅行指南"
	case "custom":
		return "定制旅行计划"
	default:
		return "深度旅行计划报告"
	}
}

// generateReportContentWithTemplate 使用模板生成报告内容
func (dts *DeepTravelService) generateReportContentWithTemplate(plan *models.DeepTravelPlan, req models.DeepReportRequest) (string, error) {
	// 选择合适的模板
	selectedTemplate := dts.selectReportTemplate(req.ReportType, req.TemplateStyle, plan)

	// 获取研究数据
	var researchData map[string]interface{}
	if plan.ResearchData != "" {
		json.Unmarshal([]byte(plan.ResearchData), &researchData)
	}

	// 准备模板数据
	templateData := dts.prepareTemplateData(plan, researchData)

	// 优先生成JSON格式的结构化数据
	if req.OutputFormat == "json" {
		jsonData, err := dts.templateManager.GenerateTemplateJSON(selectedTemplate.ID, templateData)
		if err != nil {
			return "", fmt.Errorf("生成JSON报告失败: %v", err)
		}
		return jsonData, nil
	}

	// 使用AI生成报告内容
	reportContent, err := dts.generateReportWithAI(plan, researchData, selectedTemplate)
	if err != nil {
		log.Printf("⚠️ AI生成报告失败: %v，使用模板生成", err)
		reportContent = dts.generateReportWithTemplate(plan, researchData, selectedTemplate)
	}

	return reportContent, nil
}

// prepareTemplateData 准备模板数据
func (dts *DeepTravelService) prepareTemplateData(plan *models.DeepTravelPlan, researchData map[string]interface{}) map[string]interface{} {
	data := map[string]interface{}{
		"title":                 plan.UserInput,
		"destination":           dts.extractDestination(plan.UserInput),
		"duration":              dts.extractDuration(plan.UserInput),
		"travelers":             dts.extractTravelers(plan.UserInput),
		"personalization_level": plan.PersonalizationLevel,
		"user_input":            plan.UserInput,
		"final_requirements":    plan.FinalRequirements,
		"ai_insights":           plan.AIInsights,
		"created_at":            plan.CreatedAt.Format("2006-01-02"),
		"currency":              "CNY",
	}

	// 添加研究数据
	for key, value := range researchData {
		data[key] = value
	}

	// 处理预算数据
	budgetInfo := dts.extractBudgetInfo(plan.FinalRequirements)
	if budgetInfo != nil {
		data["total_budget"] = budgetInfo["total"]
		data["budget_breakdown"] = budgetInfo["breakdown"]
	}

	return data
}

// extractDestination 提取目的地
func (dts *DeepTravelService) extractDestination(userInput string) string {
	// 简单的目的地提取逻辑
	keywords := []string{"去", "到", "旅游", "旅行"}
	for _, keyword := range keywords {
		if idx := strings.Index(userInput, keyword); idx != -1 {
			// 提取关键词后的部分作为目的地
			remaining := userInput[idx+len(keyword):]
			if len(remaining) > 0 {
				words := strings.Fields(remaining)
				if len(words) > 0 {
					return words[0]
				}
			}
		}
	}
	return "未指定"
}

// extractDuration 提取旅行时长
func (dts *DeepTravelService) extractDuration(userInput string) string {
	keywords := []string{"天", "日", "周", "星期"}
	for _, keyword := range keywords {
		if strings.Contains(userInput, keyword) {
			// 查找数字+关键词的组合
			for i := 0; i < len(userInput)-len(keyword); i++ {
				if userInput[i:i+len(keyword)] == keyword && i > 0 {
					// 往前查找数字
					for j := i - 1; j >= 0; j-- {
						if userInput[j] >= '0' && userInput[j] <= '9' {
							return userInput[j : i+len(keyword)]
						}
					}
				}
			}
		}
	}
	return "未指定"
}

// extractTravelers 提取出行人数
func (dts *DeepTravelService) extractTravelers(userInput string) string {
	if strings.Contains(userInput, "家庭") || strings.Contains(userInput, "亲子") {
		return "家庭"
	}
	if strings.Contains(userInput, "情侣") || strings.Contains(userInput, "两人") {
		return "情侣"
	}
	if strings.Contains(userInput, "朋友") || strings.Contains(userInput, "同学") {
		return "朋友"
	}
	if strings.Contains(userInput, "独自") || strings.Contains(userInput, "一个人") {
		return "独自"
	}
	return "未指定"
}

// extractBudgetInfo 提取预算信息
func (dts *DeepTravelService) extractBudgetInfo(requirements string) map[string]interface{} {
	if !strings.Contains(requirements, "预算") && !strings.Contains(requirements, "元") {
		return nil
	}

	budget := map[string]interface{}{
		"total": "待确定",
		"breakdown": map[string]string{
			"住宿": "30%",
			"餐饮": "25%",
			"交通": "25%",
			"景点": "15%",
			"其他": "5%",
		},
	}

	// 简单的预算提取逻辑
	if strings.Contains(requirements, "元") {
		budget["total"] = "已指定"
	}

	return budget
}

// selectReportTemplate 选择报告模板
func (dts *DeepTravelService) selectReportTemplate(reportType, templateStyle string, plan *models.DeepTravelPlan) *template.TravelTemplate {
	// 使用AI选择最合适的模板
	selectedTemplate := dts.templateManager.SelectBestTemplate(
		plan.UserInput,
		reportType,
		dts.extractBudgetFromRequirements(plan.FinalRequirements),
	)

	if selectedTemplate != nil {
		log.Printf("🎨 AI选择模板: %s (%s)", selectedTemplate.Name, selectedTemplate.ID)
		return selectedTemplate
	}

	// 如果AI选择失败，根据reportType手动选择
	var templateID string
	switch reportType {
	case "executive_summary":
		templateID = "business_elegant"
	case "travel_guide":
		templateID = "culture_classic"
	case "detailed_itinerary":
		templateID = "classic_elegant"
	default:
		templateID = "classic_elegant"
	}

	selectedTemplate, err := dts.templateManager.GetTemplate(templateID)
	if err != nil {
		log.Printf("⚠️ 获取模板失败: %v，使用默认模板", err)
		// 返回第一个可用模板
		for _, tmpl := range dts.templateManager.GetAllTemplates() {
			return tmpl
		}
	}

	return selectedTemplate
}

// extractBudgetFromRequirements 从需求中提取预算信息
func (dts *DeepTravelService) extractBudgetFromRequirements(requirements string) string {
	// 简单的预算提取逻辑
	if strings.Contains(requirements, "预算") {
		return requirements
	}
	return ""
}

// generateReportWithAI 使用AI生成报告
func (dts *DeepTravelService) generateReportWithAI(plan *models.DeepTravelPlan, researchData map[string]interface{}, tmpl *template.TravelTemplate) (string, error) {
	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.generateReportWithLangchain(plan, researchData, tmpl)
	}

	// 使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.generateReportWithGemini(plan, researchData, tmpl)
	}

	return "", fmt.Errorf("没有可用的AI服务")
}

// generateReportWithLangchain 使用Langchain生成报告
func (dts *DeepTravelService) generateReportWithLangchain(plan *models.DeepTravelPlan, researchData map[string]interface{}, tmpl *template.TravelTemplate) (string, error) {
	// 使用Prompt服务获取报告生成提示词
	promptService := prompts.NewDeepTravelPrompts()

	// 准备模板数据
	planData := map[string]interface{}{
		"user_input":         plan.UserInput,
		"final_requirements": plan.FinalRequirements,
		"template_name":      tmpl.Name,
		"template_style":     tmpl.Style,
	}

	prompt := promptService.GetReportGenerationPrompt(planData, researchData, tmpl.Style)

	ctx := context.Background()
	return dts.aiService.GenerateText(ctx, prompt)
}

// generateReportWithGemini 使用Gemini生成报告
func (dts *DeepTravelService) generateReportWithGemini(plan *models.DeepTravelPlan, researchData map[string]interface{}, tmpl *template.TravelTemplate) (string, error) {
	// 使用Prompt服务获取报告生成提示词
	promptService := prompts.NewDeepTravelPrompts()

	// 准备模板数据
	planData := map[string]interface{}{
		"user_input":         plan.UserInput,
		"final_requirements": plan.FinalRequirements,
		"template_name":      tmpl.Name,
		"template_style":     tmpl.Style,
	}

	prompt := promptService.GetReportGenerationPrompt(planData, researchData, tmpl.Style)

	return dts.geminiClient.GenerateContentSimple(prompt)
}

// generateReportWithTemplate 使用模板生成基础报告
func (dts *DeepTravelService) generateReportWithTemplate(plan *models.DeepTravelPlan, researchData map[string]interface{}, tmpl *template.TravelTemplate) string {
	// 使用模板的颜色方案和字体
	colors := tmpl.Colors
	fonts := tmpl.Fonts

	// 生成基于模板的HTML报告
	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s - 深度旅行计划报告</title>
    <style>
        body { 
            font-family: %s; 
            line-height: 1.6; 
            color: %s; 
            background-color: %s;
            max-width: 800px; 
            margin: 0 auto; 
            padding: 20px; 
        }
        .header { 
            text-align: center; 
            border-bottom: 2px solid %s; 
            padding-bottom: 20px; 
            margin-bottom: 30px; 
        }
        .template-info {
            text-align: center;
            color: %s;
            font-size: 0.9em;
            margin-bottom: 10px;
        }
        .section { margin-bottom: 30px; }
        .section-title { 
            color: %s; 
            font-size: %s; 
            margin-bottom: 15px; 
        }
        .highlight { 
            background-color: %s; 
            padding: 15px; 
            border-left: 4px solid %s; 
            margin: 10px 0; 
        }
        .recommendation { 
            background-color: %s; 
            padding: 10px; 
            border-radius: 5px; 
            margin: 10px 0; 
        }
        h1 { font-size: %s; color: %s; }
        h3 { font-size: %s; color: %s; }
    </style>
</head>
<body>
    <div class="header">
        <h1>深度旅行计划报告</h1>
        <div class="template-info">使用 %s 模板 | %s 风格</div>
        <p>基于AI智能分析生成的个性化旅行方案</p>
    </div>

    <div class="section">
        <h2 class="section-title">🎯 行程概览</h2>
        <div class="highlight">
            <p><strong>旅行需求：</strong>%s</p>
            <p><strong>个性化级别：</strong>%s</p>
            <p><strong>预计时长：</strong>%d分钟</p>
        </div>
    </div>`,
		tmpl.Name,
		fonts.Primary,
		colors.Text,
		colors.Background,
		colors.Primary,
		colors.Secondary,
		colors.Primary,
		fonts.Size["h2"],
		colors.Background,
		colors.Primary,
		colors.Highlight,
		fonts.Size["h1"],
		colors.Primary,
		fonts.Size["h3"],
		colors.Secondary,
		tmpl.Name,
		tmpl.Style,
		plan.UserInput,
		plan.PersonalizationLevel,
		plan.EstimatedDuration)

	// 添加研究数据部分
	if researchData != nil {
		html += `
    <div class="section">
        <h2 class="section-title">🔍 深度研究结果</h2>`

		for stage, _ := range researchData {
			html += fmt.Sprintf(`
        <div class="recommendation">
            <h3>%s</h3>
            <p>基于AI深度分析的专业建议和详细信息</p>
        </div>`, stage)
		}

		html += `
    </div>`
	}

	html += `
    <div class="section">
        <h2 class="section-title">💡 个性化建议</h2>
        <div class="recommendation">
            <p>根据您的需求和偏好，我们为您量身定制了这份旅行计划。</p>
            <p>建议您根据实际情况灵活调整行程安排。</p>
        </div>
    </div>

    <div class="section">
        <h2 class="section-title">📞 联系支持</h2>
        <p>如需进一步咨询或调整计划，请联系我们的旅行顾问。</p>
    </div>
</body>
</html>`

	return html
}

// 辅助方法

// extractRequirementsWithAI 使用AI提取需求
func (dts *DeepTravelService) extractRequirementsWithAI(userInput string, enableThinking bool) (map[string]interface{}, error) {
	// 首先尝试基于关键词的简单解析作为备用
	baseRequirements := dts.parseRequirementsFromText(userInput)

	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.extractRequirementsWithLangchain(userInput, baseRequirements)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.extractRequirementsWithGemini(userInput, baseRequirements)
	}

	// 都不可用时返回基础解析结果
	log.Printf("⚠️ 所有AI服务都不可用，使用基础解析")
	return baseRequirements, nil
}

// extractRequirementsWithLangchain 使用Langchain AI提取需求
func (dts *DeepTravelService) extractRequirementsWithLangchain(userInput string, baseRequirements map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("🚀 使用Langchain AI提取旅行需求")

	// 使用Prompt服务获取提示词
	promptService := prompts.NewDeepTravelPrompts()
	prompt := promptService.GetRequirementsExtractionPrompt(userInput)

	ctx := context.Background()
	result, err := dts.aiService.GenerateStructuredResponse(ctx, prompt, nil)
	if err != nil {
		log.Printf("⚠️ Langchain AI需求提取失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 解析AI生成的JSON
	aiRequirements, err := dts.parseAIRequirementsResponse(result)
	if err != nil {
		log.Printf("⚠️ Langchain AI响应解析失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 合并结果
	return dts.mergeRequirements(baseRequirements, aiRequirements), nil
}

// extractRequirementsWithGemini 使用Gemini提取需求（备用方案）
func (dts *DeepTravelService) extractRequirementsWithGemini(userInput string, baseRequirements map[string]interface{}) (map[string]interface{}, error) {
	log.Printf("🚀 使用Gemini AI提取旅行需求（备用）")

	// 使用Prompt服务获取提示词
	promptService := prompts.NewDeepTravelPrompts()
	prompt := promptService.GetRequirementsExtractionPrompt(userInput)

	result, err := dts.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI需求提取失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 解析AI生成的JSON
	aiRequirements, err := dts.parseAIRequirementsResponse(result)
	if err != nil {
		log.Printf("⚠️ Gemini AI响应解析失败: %v，使用基础解析", err)
		return baseRequirements, nil
	}

	// 合并结果
	return dts.mergeRequirements(baseRequirements, aiRequirements), nil
}

// parseAIRequirementsResponse 解析AI生成的需求响应
func (dts *DeepTravelService) parseAIRequirementsResponse(response string) (map[string]interface{}, error) {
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
func (dts *DeepTravelService) mergeRequirements(baseRequirements, aiRequirements map[string]interface{}) map[string]interface{} {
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

// generateInteractionQuestions 使用AI生成个性化交互问题
func (dts *DeepTravelService) generateInteractionQuestions(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	log.Printf("🤖 开始AI生成个性化交互问题 - 级别: %s", level)

	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.generateInteractionQuestionsWithLangchain(requirements, level)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.generateInteractionQuestionsWithGemini(requirements, level)
	}

	// 都不可用时返回空问题列表并记录错误
	log.Printf("⚠️ 所有AI服务都不可用，无法生成交互问题")
	return []models.InteractionQuestion{}, fmt.Errorf("无可用的AI服务生成交互问题")
}

// generateInteractionQuestionsWithLangchain 使用Langchain生成交互问题
func (dts *DeepTravelService) generateInteractionQuestionsWithLangchain(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	log.Printf("🚀 使用Langchain AI生成个性化交互问题")

	// 构建AI提示词
	prompt := dts.buildInteractionQuestionsPrompt(requirements, level)

	ctx := context.Background()
	aiResponse, err := dts.aiService.GenerateStructuredResponse(ctx, prompt, nil)
	if err != nil {
		log.Printf("⚠️ Langchain AI生成交互问题失败: %v", err)
		return nil, fmt.Errorf("langchain AI生成交互问题失败: %v", err)
	}

	// 解析AI生成的问题
	questions, err := dts.parseAIGeneratedQuestions(aiResponse)
	if err != nil {
		log.Printf("⚠️ Langchain AI问题解析失败: %v", err)
		return nil, fmt.Errorf("langchain AI问题解析失败: %v", err)
	}

	log.Printf("✅ Langchain AI成功生成 %d 个个性化交互问题", len(questions))
	return questions, nil
}

// generateInteractionQuestionsWithGemini 使用Gemini生成交互问题（备用）
func (dts *DeepTravelService) generateInteractionQuestionsWithGemini(requirements map[string]interface{}, level string) ([]models.InteractionQuestion, error) {
	log.Printf("🚀 使用Gemini AI生成个性化交互问题（备用）")

	// 构建AI提示词
	prompt := dts.buildInteractionQuestionsPrompt(requirements, level)

	// 调用AI生成问题
	aiResponse, err := dts.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI生成交互问题失败: %v", err)
		return nil, fmt.Errorf("gemini AI生成交互问题失败: %v", err)
	}

	// 解析AI生成的问题
	questions, err := dts.parseAIGeneratedQuestions(aiResponse)
	if err != nil {
		log.Printf("⚠️ Gemini AI问题解析失败: %v", err)
		return nil, fmt.Errorf("gemini AI问题解析失败: %v", err)
	}

	log.Printf("✅ Gemini AI成功生成 %d 个个性化交互问题", len(questions))
	return questions, nil
}

// buildInteractionQuestionsPrompt 构建AI交互问题生成提示词
func (dts *DeepTravelService) buildInteractionQuestionsPrompt(requirements map[string]interface{}, level string) string {
	// 使用Prompt服务获取交互问题生成提示词
	promptService := prompts.NewDeepTravelPrompts()
	return promptService.GetInteractionQuestionsPrompt(requirements, level)
}

// parseAIGeneratedQuestions 解析AI生成的问题
func (dts *DeepTravelService) parseAIGeneratedQuestions(aiResponse string) ([]models.InteractionQuestion, error) {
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

// generateAIInsights 生成AI洞察
func (dts *DeepTravelService) generateAIInsights(userInput string, requirements map[string]interface{}) (string, error) {
	// 首先生成基于规则的洞察
	insights := dts.generateRuleBasedInsights(requirements)

	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.generateAIInsightsWithLangchain(userInput, requirements, insights)
	}

	// 使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.generateAIInsightsWithGemini(userInput, requirements, insights)
	}

	// 都不可用时返回基础洞察
	return insights, nil
}

// generateAIInsightsWithLangchain 使用Langchain生成AI洞察
func (dts *DeepTravelService) generateAIInsightsWithLangchain(userInput string, requirements map[string]interface{}, baseInsights string) (string, error) {
	log.Printf("🚀 使用Langchain AI生成洞察分析")

	// 使用Prompt服务获取提示词
	promptService := prompts.NewDeepTravelPrompts()
	prompt := promptService.GetAIInsightsPrompt(userInput, requirements)

	ctx := context.Background()
	result, err := dts.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("⚠️ Langchain AI洞察生成失败: %v，使用基础洞察", err)
		return baseInsights, nil
	}

	return strings.TrimSpace(result), nil
}

// generateAIInsightsWithGemini 使用Gemini生成AI洞察（备用）
func (dts *DeepTravelService) generateAIInsightsWithGemini(userInput string, requirements map[string]interface{}, baseInsights string) (string, error) {
	log.Printf("🚀 使用Gemini AI生成洞察分析（备用）")

	// 使用Prompt服务获取提示词
	promptService := prompts.NewDeepTravelPrompts()
	prompt := promptService.GetAIInsightsPrompt(userInput, requirements)

	result, err := dts.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI洞察生成失败: %v，使用基础洞察", err)
		return baseInsights, nil
	}

	return strings.TrimSpace(result), nil
}

// analyzeInteractionWithAI 使用AI分析交互
func (dts *DeepTravelService) analyzeInteractionWithAI(requirements, responses, action, questionsJSON string) (string, []models.InteractionQuestion, string, error) {
	// 简化版本：基于回答数量判断
	var responseList []models.InteractionResponse
	json.Unmarshal([]byte(responses), &responseList)

	if len(responseList) >= 3 || action == "finalize" {
		// 解析问题列表
		var questions []models.InteractionQuestion
		json.Unmarshal([]byte(questionsJSON), &questions)

		// 生成需求总结，包含问题文本
		summary := dts.generateRequirementsSummaryWithQuestions(requirements, responses, questions)
		return "start_research", []models.InteractionQuestion{}, summary, nil
	}

	return "continue_interaction", []models.InteractionQuestion{}, "", nil
}

// 其他辅助方法
func (dts *DeepTravelService) marshalToJSON(data interface{}) string {
	bytes, _ := json.Marshal(data)
	return string(bytes)
}

// 公共方法供测试使用
func (dts *DeepTravelService) ExtractRequirementsWithAI(userInput string, enableThinking bool) (map[string]interface{}, error) {
	return dts.extractRequirementsWithAI(userInput, enableThinking)
}

func (dts *DeepTravelService) GenerateRequirementsSummary(requirements, responses string) string {
	return dts.generateRequirementsSummary(requirements, responses)
}

func (dts *DeepTravelService) MarshalToJSON(data interface{}) string {
	return dts.marshalToJSON(data)
}

func (dts *DeepTravelService) ParseRequirementsFromText(userInput string) map[string]interface{} {
	return dts.parseRequirementsFromText(userInput)
}

// parseRequirementsFromText 基于关键词解析需求
func (dts *DeepTravelService) parseRequirementsFromText(userInput string) map[string]interface{} {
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

func (dts *DeepTravelService) GenerateBasicRequirementsSummary(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
}

func (dts *DeepTravelService) parseJSONToSlice(jsonStr string) []models.InteractionResponse {
	var responses []models.InteractionResponse
	json.Unmarshal([]byte(jsonStr), &responses)
	return responses
}

func (dts *DeepTravelService) calculateProgress(plan *models.DeepTravelPlan, responseCount int) int {
	baseProgress := 15
	interactionProgress := min(responseCount*5, 15) // 最多15%
	return baseProgress + interactionProgress
}

func (dts *DeepTravelService) estimatePlanDuration(level string) int {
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

func (dts *DeepTravelService) generateRequirementsSummary(requirements, responses string) string {
	// 解析基础需求和用户回答
	var baseRequirements map[string]interface{}
	json.Unmarshal([]byte(requirements), &baseRequirements)

	var userResponses []models.InteractionResponse
	json.Unmarshal([]byte(responses), &userResponses)

	log.Printf("📊 开始AI生成需求总结 - 基础需求: %v", baseRequirements)
	log.Printf("📊 用户交互回答数量: %d", len(userResponses))

	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.generateRequirementsSummaryWithLangchain(baseRequirements, userResponses)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.generateRequirementsSummaryWithGemini(baseRequirements, userResponses)
	}

	// 都不可用时返回基础总结
	log.Printf("⚠️ 所有AI服务都不可用，使用基础总结")
	return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
}

// generateRequirementsSummaryWithQuestions 生成需求总结（包含问题文本）
func (dts *DeepTravelService) generateRequirementsSummaryWithQuestions(requirements, responses string, questions []models.InteractionQuestion) string {
	// 解析基础需求和用户回答
	var baseRequirements map[string]interface{}
	json.Unmarshal([]byte(requirements), &baseRequirements)

	var userResponses []models.InteractionResponse
	json.Unmarshal([]byte(responses), &userResponses)

	log.Printf("📊 开始AI生成需求总结（包含问题文本） - 基础需求: %v", baseRequirements)
	log.Printf("📊 用户交互回答数量: %d，问题数量: %d", len(userResponses), len(questions))

	// 优先使用新的AI服务（Langchain）
	if dts.aiService != nil {
		return dts.generateRequirementsSummaryWithLangchainAndQuestions(baseRequirements, userResponses, questions)
	}

	// 如果新AI服务不可用，使用Gemini作为备用
	if dts.geminiClient != nil {
		return dts.generateRequirementsSummaryWithGeminiAndQuestions(baseRequirements, userResponses, questions)
	}

	// 都不可用时返回基础总结
	log.Printf("⚠️ 所有AI服务都不可用，使用基础总结")
	return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
}

// generateRequirementsSummaryWithLangchain 使用Langchain生成需求总结
func (dts *DeepTravelService) generateRequirementsSummaryWithLangchain(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	log.Printf("🚀 使用Langchain AI生成需求总结")

	// 构建AI提示词
	prompt := dts.buildSummaryPrompt(baseRequirements, userResponses)

	ctx := context.Background()
	aiSummary, err := dts.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("⚠️ Langchain AI生成总结失败: %v，使用基础总结", err)
		return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
	}

	// 清理AI生成的内容
	cleanSummary := strings.TrimSpace(aiSummary)

	log.Printf("✅ Langchain AI需求总结生成成功，长度: %d字符", len(cleanSummary))

	return cleanSummary
}

// generateRequirementsSummaryWithLangchainAndQuestions 使用Langchain生成需求总结（包含问题文本）
func (dts *DeepTravelService) generateRequirementsSummaryWithLangchainAndQuestions(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse, questions []models.InteractionQuestion) string {
	log.Printf("🚀 使用Langchain AI生成需求总结（包含问题文本）")

	// 构建AI提示词，包含问题文本
	prompt := dts.buildSummaryPromptWithQuestions(baseRequirements, userResponses, questions)
	log.Printf("✅ Langchain 问题文本: %s", prompt)
	ctx := context.Background()
	aiSummary, err := dts.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("⚠️ Langchain AI生成总结失败: %v，使用基础总结", err)
		return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
	}

	// 清理AI生成的内容
	cleanSummary := strings.TrimSpace(aiSummary)

	log.Printf("✅ Langchain AI需求总结生成成功（包含问题文本），长度: %d字符", len(cleanSummary))
	log.Printf("✅ Langchain AI需求总结生成成功（包含问题文本: %s", cleanSummary)

	return cleanSummary
}

// generateRequirementsSummaryWithGemini 使用Gemini生成需求总结（备用）
func (dts *DeepTravelService) generateRequirementsSummaryWithGemini(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	log.Printf("🚀 使用Gemini AI生成需求总结（备用）")

	// 构建AI提示词
	prompt := dts.buildSummaryPrompt(baseRequirements, userResponses)

	// 调用AI生成总结
	aiSummary, err := dts.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI生成总结失败: %v，使用基础总结", err)
		return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
	}

	// 清理AI生成的内容
	cleanSummary := strings.TrimSpace(aiSummary)

	log.Printf("✅ Gemini AI需求总结生成成功，长度: %d字符", len(cleanSummary))

	return cleanSummary
}

// generateRequirementsSummaryWithGeminiAndQuestions 使用Gemini生成需求总结（包含问题文本）
func (dts *DeepTravelService) generateRequirementsSummaryWithGeminiAndQuestions(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse, questions []models.InteractionQuestion) string {
	log.Printf("🚀 使用Gemini AI生成需求总结（包含问题文本，备用）")

	// 构建AI提示词，包含问题文本
	prompt := dts.buildSummaryPromptWithQuestions(baseRequirements, userResponses, questions)

	// 调用AI生成总结
	aiSummary, err := dts.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("⚠️ Gemini AI生成总结失败: %v，使用基础总结", err)
		return dts.generateBasicRequirementsSummary(baseRequirements, userResponses)
	}

	// 清理AI生成的内容
	cleanSummary := strings.TrimSpace(aiSummary)

	log.Printf("✅ Gemini AI需求总结生成成功（包含问题文本），长度: %d字符", len(cleanSummary))

	return cleanSummary
}

// buildSummaryPrompt 构建AI总结提示词
func (dts *DeepTravelService) buildSummaryPrompt(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
	// 将userResponses转换为[]map[string]interface{}格式
	responses := make([]map[string]interface{}, len(userResponses))
	for i, resp := range userResponses {
		responses[i] = map[string]interface{}{
			"question_id": resp.QuestionID,
			"answer":      resp.Answer,
		}
	}

	// 使用Prompt服务获取需求总结提示词
	promptService := prompts.NewDeepTravelPrompts()
	return promptService.GetRequirementsSummaryPrompt(baseRequirements, responses)
}

// buildSummaryPromptWithQuestions 构建AI总结提示词(包含问题文本)
func (dts *DeepTravelService) buildSummaryPromptWithQuestions(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse, questions []models.InteractionQuestion) string {
	// 将userResponses转换为[]map[string]interface{}格式，并包含问题文本
	responses := make([]map[string]interface{}, len(userResponses))
	for i, resp := range userResponses {
		questionText := dts.getQuestionTextByIDFromQuestions(questions, resp.QuestionID)
		responses[i] = map[string]interface{}{
			"question_id":   resp.QuestionID,
			"question_text": questionText,
			"answer":        resp.Answer,
		}
	}

	// 使用Prompt服务获取需求总结提示词
	promptService := prompts.NewDeepTravelPrompts()
	return promptService.GetRequirementsSummaryPrompt(baseRequirements, responses)
}

// generateBasicRequirementsSummary 生成基础需求总结（备用方案）
func (dts *DeepTravelService) generateBasicRequirementsSummary(baseRequirements map[string]interface{}, userResponses []models.InteractionResponse) string {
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
			questionText := dts.getQuestionTextByID(response.QuestionID)
			answerText := dts.formatAnswerText(response.Answer)
			if questionText != "" && answerText != "" {
				summary += fmt.Sprintf("- %s：%s\n", questionText, answerText)
			}
		}
	}

	summary += "\n基于以上需求，将为您进行深度研究和定制化行程规划。"

	return summary
}

// getQuestionTextByID 根据问题ID获取问题文本
func (dts *DeepTravelService) getQuestionTextByID(questionID string) string {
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

// getQuestionTextByIDFromQuestions 从问题列表中根据问题ID获取问题文本
func (dts *DeepTravelService) getQuestionTextByIDFromQuestions(questions []models.InteractionQuestion, questionID string) string {
	for _, question := range questions {
		if question.ID == questionID {
			return question.Question
		}
	}
	return questionID // 如果没找到，返回ID本身
}

// formatAnswerText 格式化回答文本
func (dts *DeepTravelService) formatAnswerText(answer interface{}) string {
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// generateRuleBasedInsights 基于规则生成洞察
func (dts *DeepTravelService) generateRuleBasedInsights(requirements map[string]interface{}) string {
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

// generateMockTaskData 生成模拟任务数据
func (dts *DeepTravelService) generateMockTaskData(task struct {
	name        string
	progress    int
	description string
	dataSources []string
	apiType     string
}) (map[string]interface{}, error) {
	return map[string]interface{}{
		"summary":    fmt.Sprintf("%s完成", task.name),
		"data_count": 5,
		"source":     strings.Join(task.dataSources, " + "),
		"timestamp":  time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

// generateResearchSummary 生成研究总结
func (dts *DeepTravelService) generateResearchSummary(researchData map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"title":             "成都5日游深度研究完成",
		"summary":           "已完成景点、交通、住宿、美食等全方位研究",
		"total_data_points": 15,
		"data_sources":      []string{"马蜂窝", "携程", "高德地图", "大众点评", "DeepSeek AI"},
		"completion_time":   time.Now().Format("2006-01-02 15:04:05"),
	}
}

// executeResearchTaskWithDeepSeek 使用DeepSeek AI执行研究任务
func (dts *DeepTravelService) executeResearchTaskWithDeepSeek(task struct {
	name        string
	progress    int
	description string
	dataSources []string
	apiType     string
}, req models.DeepResearchRequest) (map[string]interface{}, error) {

	// 获取计划信息以提取目的地和用户需求
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		return nil, fmt.Errorf("获取计划失败: %v", err)
	}

	// 从用户输入中提取目的地
	destination := dts.extractDestination(plan.UserInput)
	if destination == "" {
		destination = "大理" // 默认目的地
	}

	// 检查是否有可用的AI服务
	if dts.aiService == nil {
		return nil, fmt.Errorf("DeepSeek AI服务不可用")
	}

	log.Printf("🧠 使用DeepSeek AI执行研究任务: %s, 目的地: %s", task.name, destination)

	// 根据任务类型构建不同的提示词
	prompt := dts.buildDeepSeekResearchPrompt(task, destination, plan.UserInput)

	// 调用DeepSeek AI生成研究数据
	ctx := context.Background()
	aiResponse, err := dts.aiService.GenerateText(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("DeepSeek AI调用失败: %v", err)
	}

	// 解析AI响应并转换为结构化数据
	researchData, err := dts.parseDeepSeekResearchResponse(aiResponse, task.apiType)
	if err != nil {
		return nil, fmt.Errorf("解析DeepSeek响应失败: %v", err)
	}

	log.Printf("✅ DeepSeek AI成功生成研究数据: %s", task.name)
	return researchData, nil
}

// buildDeepSeekResearchPrompt 构建DeepSeek研究提示词
func (dts *DeepTravelService) buildDeepSeekResearchPrompt(task struct {
	name        string
	progress    int
	description string
	dataSources []string
	apiType     string
}, destination, userInput string) string {
	// 使用Prompt服务获取DeepSeek研究提示词
	promptService := prompts.NewDeepTravelPrompts()
	return promptService.GetDeepSeekResearchPrompt(task.apiType, destination, userInput)
}

// parseDeepSeekResearchResponse 解析DeepSeek AI的研究响应
func (dts *DeepTravelService) parseDeepSeekResearchResponse(aiResponse, apiType string) (map[string]interface{}, error) {
	// 尝试从AI响应中提取JSON
	jsonStart := strings.Index(aiResponse, "{")
	jsonEnd := strings.LastIndex(aiResponse, "}")

	if jsonStart == -1 || jsonEnd == -1 || jsonEnd <= jsonStart {
		return nil, fmt.Errorf("无法在AI响应中找到有效的JSON")
	}

	jsonStr := aiResponse[jsonStart : jsonEnd+1]

	// 解析JSON
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	// 验证必要字段
	if _, ok := result["summary"]; !ok {
		return nil, fmt.Errorf("响应中缺少summary字段")
	}

	if _, ok := result["data_count"]; !ok {
		return nil, fmt.Errorf("响应中缺少data_count字段")
	}

	// 根据API类型验证特定字段
	switch apiType {
	case "attractions":
		if _, ok := result["attractions"]; !ok {
			return nil, fmt.Errorf("景点数据中缺少attractions字段")
		}
	case "accommodation":
		if _, ok := result["hotels"]; !ok {
			return nil, fmt.Errorf("住宿数据中缺少hotels字段")
		}
	case "dining":
		if _, ok := result["restaurants"]; !ok {
			return nil, fmt.Errorf("餐饮数据中缺少restaurants字段")
		}
	case "transport":
		if _, ok := result["transport"]; !ok {
			return nil, fmt.Errorf("交通数据中缺少transport字段")
		}
	}

	return result, nil
}

// 🔥 新增：一体化分析结果结构
type TravelAnalysisResult struct {
	IsTravelRelated       bool                         `json:"is_travel_related"`
	ExtractedRequirements map[string]interface{}       `json:"extracted_requirements"`
	InteractionQuestions  []models.InteractionQuestion `json:"interaction_questions"`
	AIInsights            string                       `json:"ai_insights"`
	AnalysisReason        string                       `json:"analysis_reason"`
}

// analyzeInputAndGenerateQuestions 一次性AI调用：分析输入并生成问题
func (dts *DeepTravelService) analyzeInputAndGenerateQuestions(userInput string, personalizationLevel string) (*TravelAnalysisResult, error) {
	log.Printf("🚀 启动一体化AI分析：验证旅行相关性 + 提取需求 + 生成问题")

	if dts.aiService == nil {
		return nil, fmt.Errorf("AI服务不可用")
	}

	// 构建综合分析提示词
	prompt := dts.buildIntegratedAnalysisPrompt(userInput, personalizationLevel)

	ctx := context.Background()

	// 启用流式返回，边接收边累计
	var builder strings.Builder
	_, err := dts.aiService.GenerateTextWithStream(ctx, prompt, true, func(chunk string) error {
		builder.WriteString(chunk)
		log.Printf("✅ 一体化AI分析 - 流式返回: %s,", builder.String())
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("AI分析失败: %v", err)
	}
	response := builder.String()

	// 解析AI响应（使用聚合后的完整文本）
	result, err := dts.parseIntegratedAnalysisResponse(response)
	if err != nil {
		return nil, fmt.Errorf("AI响应解析失败: %v", err)
	}

	log.Printf("✅ 一体化AI分析完成 - 旅行相关: %t, 问题数量: %d",
		result.IsTravelRelated, len(result.InteractionQuestions))

	return result, nil
}

//// 解析AI响应
// result, err := dts.parseIntegratedAnalysisResponse(response)
// if err != nil {
// 	return nil, fmt.Errorf("AI响应解析失败: %v", err)
// }

// log.Printf("✅ 一体化AI分析完成 - 旅行相关: %t, 问题数量: %d",
// 	result.IsTravelRelated, len(result.InteractionQuestions))

// return result, nil
// buildIntegratedAnalysisPrompt 构建精简的综合分析提示词
func (dts *DeepTravelService) buildIntegratedAnalysisPrompt(userInput string, level string) string {
	return fmt.Sprintf(`分析用户输入并生成旅行规划问题：
输入："%s"

任务：
1. 判断是否旅行相关（目的地/活动/时间/预算等 vs 技术/工作/生活问题）
2. 提取需求：destination, duration, budget, travel_type, group_type, interest,travel_dates: 具体日期（如果提到）,
departure_location: 出发地（如果提到）,special_requirements: 特殊需求(如果提到）
3. 生成%s级别的4-6个交互问题
4. 生成简洁洞察

问题生成要求：
1. **个性化针对性**：基于用户的目的地和兴趣生成针对性问题
2. **深度挖掘**：挖掘用户未明确表达的潜在需求和偏好
3. **实用性**：问题答案能直接指导行程规划和推荐
4. **多样化**：涵盖住宿、餐饮、活动、交通、文化体验等维度
JSON格式返回：
{
  "is_travel_related": true/false,
  "analysis_reason": "原因",
  "extracted_requirements": {"destination": "...", "duration": "...", "travel_type": ["..."], "interests": ["..."],"travel_dates": "...", "departure_location": "...", "special_requirements": "..."},
  "interaction_questions": [{"question_id": "id", "question_text": "问题", "question_type": "single_choice/multiple_choice/text_input", "options": ["选项"], "required": true}],
  "ai_insights": "需求特点分析"
}
注意：非旅行相关时只填analysis_reason。`, userInput, level)
}

// parseIntegratedAnalysisResponse 解析综合分析响应
func (dts *DeepTravelService) parseIntegratedAnalysisResponse(response string) (*TravelAnalysisResult, error) {
	// 清理响应中的markdown格式
	cleanResponse := dts.cleanJSONResponse(response)

	var rawResult map[string]interface{}
	if err := json.Unmarshal([]byte(cleanResponse), &rawResult); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	result := &TravelAnalysisResult{}

	// 解析是否旅行相关
	if isTravelRelated, ok := rawResult["is_travel_related"].(bool); ok {
		result.IsTravelRelated = isTravelRelated
	}

	// 解析分析原因
	if reason, ok := rawResult["analysis_reason"].(string); ok {
		result.AnalysisReason = reason
	}

	// 如果不是旅行相关，直接返回
	if !result.IsTravelRelated {
		return result, nil
	}

	// 解析提取的需求
	if requirements, ok := rawResult["extracted_requirements"].(map[string]interface{}); ok {
		result.ExtractedRequirements = requirements
	}

	// 解析交互问题
	if questionsData, ok := rawResult["interaction_questions"].([]interface{}); ok {
		questions := make([]models.InteractionQuestion, 0, len(questionsData))
		for _, qData := range questionsData {
			if qMap, ok := qData.(map[string]interface{}); ok {
				question := models.InteractionQuestion{}

				if id, ok := qMap["question_id"].(string); ok {
					question.ID = id
				}
				if text, ok := qMap["question_text"].(string); ok {
					question.Question = text
				}
				if qType, ok := qMap["question_type"].(string); ok {
					question.Type = qType
				}
				if required, ok := qMap["required"].(bool); ok {
					question.Required = required
				}
				if options, ok := qMap["options"].([]interface{}); ok {
					questionOptions := make([]models.QuestionOption, 0, len(options))
					for _, opt := range options {
						if optStr, ok := opt.(string); ok {
							questionOptions = append(questionOptions, models.QuestionOption{
								Value: optStr,
								Label: optStr,
							})
						}
					}
					question.Options = questionOptions
				}

				questions = append(questions, question)
			}
		}
		result.InteractionQuestions = questions
	}

	// 解析AI洞察
	if insights, ok := rawResult["ai_insights"].(string); ok {
		result.AIInsights = insights
	}

	return result, nil
}

// cleanJSONResponse 清理AI响应中的markdown格式
func (dts *DeepTravelService) cleanJSONResponse(response string) string {
	// 移除markdown代码块标记
	response = strings.ReplaceAll(response, "```json", "")
	response = strings.ReplaceAll(response, "```", "")

	// 找到第一个{和最后一个}之间的内容
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")

	if start != -1 && end != -1 && end > start {
		return response[start : end+1]
	}

	return response
}

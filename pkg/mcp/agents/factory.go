package agents

import (
	"context"
	"fmt"
	"log"
	"strings"

	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/mcp"
	"go-gin-example/pkg/tavily"
)

// AgentFactory 智能体工厂实现
type AgentFactory struct {
	aiService    ai.AIService
	tavilyClient *tavily.Client
}

// NewAgentFactory 创建智能体工厂
func NewAgentFactory(aiService ai.AIService, tavilyClient *tavily.Client) *AgentFactory {
	return &AgentFactory{
		aiService:    aiService,
		tavilyClient: tavilyClient,
	}
}

// CreateAgent 创建智能体 - 支持动态智能体类型
func (af *AgentFactory) CreateAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	// 新的动态智能体创建逻辑：使用通用智能体但设置专业化参数
	return af.createDynamicAgent(taskDef)
}

// GetSupportedTypes 获取支持的类型
func (af *AgentFactory) GetSupportedTypes() []string {
	return []string{
		"requirements_analysis",
		"transportation_analysis",
		"accommodation_analysis",
		"dining_analysis",
		"budget_planning",
		"final_report",
		"generic",
	}
}

// createRequirementsAnalysisAgent 创建需求分析智能体
func (af *AgentFactory) createRequirementsAnalysisAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		"需求分析师",
		"专门分析用户旅行需求，识别关键偏好和约束条件",
		[]string{"需求分析", "用户画像", "偏好识别"},
		af.aiService,
		af.tavilyClient,
	)

	// 创建专门的需求分析智能体
	return &RequirementsAnalysisAgent{BaseAgent: agent}, nil
}

// createTransportationAnalysisAgent 创建交通分析智能体
func (af *AgentFactory) createTransportationAnalysisAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		"交通规划师",
		"专门分析目的地交通方案，提供最优出行建议",
		[]string{"交通规划", "路线优化", "成本分析"},
		af.aiService,
		af.tavilyClient,
	)

	return &TransportationAnalysisAgent{BaseAgent: agent}, nil
}

// createAccommodationAnalysisAgent 创建住宿分析智能体
func (af *AgentFactory) createAccommodationAnalysisAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		"住宿顾问",
		"专门评估住宿选项，推荐最适合的住宿方案",
		[]string{"住宿评估", "价格分析", "位置优化"},
		af.aiService,
		af.tavilyClient,
	)

	return &AccommodationAnalysisAgent{BaseAgent: agent}, nil
}

// createDiningAnalysisAgent 创建餐饮分析智能体
func (af *AgentFactory) createDiningAnalysisAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		"美食向导",
		"专门规划餐饮推荐，发现当地特色美食",
		[]string{"美食推荐", "餐厅评估", "饮食文化"},
		af.aiService,
		af.tavilyClient,
	)

	return &DiningAnalysisAgent{BaseAgent: agent}, nil
}

// createBudgetPlanningAgent 创建预算规划智能体
func (af *AgentFactory) createBudgetPlanningAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		"预算规划师",
		"专门制定旅行预算方案，优化费用分配",
		[]string{"预算规划", "成本控制", "价格分析"},
		af.aiService,
		af.tavilyClient,
	)

	return &BudgetPlanningAgent{BaseAgent: agent}, nil
}

// createFinalReportAgent 创建最终报告智能体
func (af *AgentFactory) createFinalReportAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		"报告整合师",
		"专门整合所有分析结果，生成完整旅行方案",
		[]string{"信息整合", "方案生成", "报告编写"},
		af.aiService,
		af.tavilyClient,
	)

	return &FinalReportAgent{BaseAgent: agent}, nil
}

// createGenericAgent 创建通用智能体
func (af *AgentFactory) createGenericAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	agent := NewBaseAgent(
		taskDef.ID,
		taskDef.Name,
		taskDef.Description,
		[]string{"通用分析", "信息搜索", "数据处理"},
		af.aiService,
		af.tavilyClient,
	)

	return agent, nil
}

// RequirementsAnalysisAgent 需求分析智能体
type RequirementsAnalysisAgent struct {
	*BaseAgent
}

// generateSearchQueries 重写搜索查询生成
func (raa *RequirementsAnalysisAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	destination, _ := parameters["destination"].(string)
	travelType, _ := parameters["travel_type"].(string)

	queries := []string{
		fmt.Sprintf("%s 旅行攻略 用户评价", destination),
		fmt.Sprintf("%s %s 旅行体验", destination, travelType),
	}

	return queries
}

// TransportationAnalysisAgent 交通分析智能体
type TransportationAnalysisAgent struct {
	*BaseAgent
}

// generateSearchQueries 重写搜索查询生成
func (taa *TransportationAnalysisAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	destination, _ := parameters["destination"].(string)

	queries := []string{
		fmt.Sprintf("%s 交通攻略 机票火车", destination),
		fmt.Sprintf("%s 当地交通 公交地铁", destination),
		fmt.Sprintf("%s 交通费用 交通卡", destination),
	}

	return queries
}

// AccommodationAnalysisAgent 住宿分析智能体
type AccommodationAnalysisAgent struct {
	*BaseAgent
}

// generateSearchQueries 重写搜索查询生成
func (aaa *AccommodationAnalysisAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	destination, _ := parameters["destination"].(string)
	budget, _ := parameters["budget"].(string)

	queries := []string{
		fmt.Sprintf("%s 住宿推荐 酒店民宿", destination),
		fmt.Sprintf("%s %s 住宿 性价比", destination, budget),
		fmt.Sprintf("%s 住宿位置 交通便利", destination),
	}

	return queries
}

// DiningAnalysisAgent 餐饮分析智能体
type DiningAnalysisAgent struct {
	*BaseAgent
}

// generateSearchQueries 重写搜索查询生成
func (daa *DiningAnalysisAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	destination, _ := parameters["destination"].(string)

	queries := []string{
		fmt.Sprintf("%s 美食推荐 特色菜", destination),
		fmt.Sprintf("%s 餐厅推荐 必吃", destination),
		fmt.Sprintf("%s 小吃街 夜市", destination),
	}

	return queries
}

// BudgetPlanningAgent 预算规划智能体
type BudgetPlanningAgent struct {
	*BaseAgent
}

// generateSearchQueries 重写搜索查询生成
func (bpa *BudgetPlanningAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	destination, _ := parameters["destination"].(string)
	duration, _ := parameters["duration"].(string)

	queries := []string{
		fmt.Sprintf("%s 旅行费用 预算", destination),
		fmt.Sprintf("%s %s 花费", destination, duration),
		fmt.Sprintf("%s 省钱攻略 便宜", destination),
	}

	return queries
}

// FinalReportAgent 最终报告智能体
type FinalReportAgent struct {
	*BaseAgent
}

// executeTask 重写任务执行逻辑
func (fra *FinalReportAgent) executeTask(ctx context.Context, taskDef map[string]interface{}) (*mcp.TaskResult, error) {
	// 最终报告智能体需要整合其他智能体的结果
	// 这里实现特殊的整合逻辑
	return fra.BaseAgent.executeTask(ctx, taskDef)
}

// createDynamicAgent 创建动态智能体（新方法）
func (af *AgentFactory) createDynamicAgent(taskDef *mcp.TaskDefinition) (mcp.MCPAgent, error) {
	log.Printf("🎭 创建动态智能体: %s (%s)", taskDef.Name, taskDef.Type)

	// 从任务参数中提取专业化信息
	destination := ""
	expertise := ""
	focusAreas := []string{}

	if taskDef.Parameters != nil {
		params := taskDef.Parameters
		if dest, ok := params["destination"].(string); ok {
			destination = dest
		}
		if exp, ok := params["expertise"].(string); ok {
			expertise = exp
		}
		if areas, ok := params["focus_areas"].([]interface{}); ok {
			for _, area := range areas {
				if areaStr, ok := area.(string); ok {
					focusAreas = append(focusAreas, areaStr)
				}
			}
		}
	}

	// 创建专业化的基础智能体
	agent := &DynamicAgent{
		BaseAgent: &BaseAgent{
			id:           taskDef.ID,
			name:         taskDef.Name,
			status:       mcp.StatusIdle,
			aiService:    af.aiService,
			tavilyClient: af.tavilyClient,
		},
		destination: destination,
		expertise:   expertise,
		focusAreas:  focusAreas,
		taskType:    taskDef.Type,
		isIntegrator: strings.Contains(strings.ToLower(taskDef.Name), "整合") ||
			strings.Contains(strings.ToLower(taskDef.Name), "汇总") ||
			strings.Contains(strings.ToLower(taskDef.Name), "方案"),
	}

	log.Printf("✅ 动态智能体创建成功: %s | 目的地: %s | 专业: %s | 关注: %v",
		taskDef.Name, destination, expertise, focusAreas)

	return agent, nil
}

// DynamicAgent 动态智能体结构
type DynamicAgent struct {
	*BaseAgent
	destination  string   // 目的地
	expertise    string   // 专业领域
	focusAreas   []string // 关注领域
	taskType     string   // 任务类型
	isIntegrator bool     // 是否为整合类智能体
}

// think 重写思考方法 - 专业化思考
func (da *DynamicAgent) think(ctx context.Context, taskDef map[string]interface{}) (string, error) {
	if da.aiService == nil {
		log.Printf("⚠️ [%s] AI服务未配置，跳过思考阶段", da.id)
		return "## 🤔 思考过程\n\n暂无AI服务，跳过思考阶段。", nil
	}

	taskName, _ := taskDef["name"].(string)
	taskDesc, _ := taskDef["description"].(string)

	log.Printf("🧠 [%s] 准备专业化思考提示词...", da.id)

	// 构建专业化的思考提示词
	prompt := fmt.Sprintf(`你是一个专业的%s，专门负责%s地区的%s相关工作。

你的身份：%s
负责任务：%s
任务描述：%s
目的地：%s
专业领域：%s
关注重点：%v

作为该领域的专家，请基于你的专业知识进行深度思考：

1. **专业视角分析**：从你的专业角度分析这个任务的核心要点
2. **目的地特色考量**：结合%s的具体特色和情况
3. **关键信息识别**：识别完成这个任务需要收集的关键信息
4. **执行策略制定**：制定针对性的执行策略和方法
5. **预期成果规划**：明确输出的预期成果和价值

请用markdown格式返回你的专业思考过程。`,
		da.name, da.destination, da.expertise,
		da.name, taskName, taskDesc, da.destination, da.expertise, da.focusAreas,
		da.destination)

	log.Printf("🧠 [%s] 调用AI进行专业化思考，提示词长度: %d字符", da.id, len(prompt))
	thinking, err := da.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("❌ [%s] AI专业化思考失败: %v", da.id, err)
		return "", fmt.Errorf("AI thinking failed: %v", err)
	}
	log.Printf("✅ [%s] AI专业化思考成功，返回内容长度: %d字符", da.id, len(thinking))

	result := fmt.Sprintf("## 🤔 专业思考过程\n\n%s", thinking)
	return result, nil
}

// generateSearchQueries 重写搜索查询生成 - 专业化搜索
func (da *DynamicAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	var queries []string

	// 基础查询：目的地 + 专业领域
	baseQuery := fmt.Sprintf("%s %s", da.destination, da.expertise)
	queries = append(queries, baseQuery)

	// 为每个关注领域生成专门查询
	for _, area := range da.focusAreas {
		query := fmt.Sprintf("%s %s %s", da.destination, area, da.expertise)
		queries = append(queries, query)
	}

	// 根据任务类型生成特定查询
	if strings.Contains(strings.ToLower(taskName), "景点") {
		queries = append(queries, fmt.Sprintf("%s 必游景点 推荐", da.destination))
	}
	if strings.Contains(strings.ToLower(taskName), "住宿") {
		queries = append(queries, fmt.Sprintf("%s 酒店住宿 推荐", da.destination))
	}
	if strings.Contains(strings.ToLower(taskName), "交通") {
		queries = append(queries, fmt.Sprintf("%s 交通攻略 出行方式", da.destination))
	}
	if strings.Contains(strings.ToLower(taskName), "美食") {
		queries = append(queries, fmt.Sprintf("%s 特色美食 餐厅推荐", da.destination))
	}
	if strings.Contains(strings.ToLower(taskName), "文化") || strings.Contains(strings.ToLower(taskName), "人文") {
		queries = append(queries, fmt.Sprintf("%s 文化特色 历史人文", da.destination))
	}

	log.Printf("🔍 [%s] 生成专业化搜索查询: %v", da.id, queries)
	return queries
}

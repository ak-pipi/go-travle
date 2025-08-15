package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/mcp"
	"go-gin-example/pkg/mcp/agents"
	"go-gin-example/pkg/setting"
	"go-gin-example/pkg/stream"
	"go-gin-example/pkg/tavily"
)

// MCPTravelService MCP 多智能体旅行规划服务
type MCPTravelService struct {
	aiService    ai.AIService
	tavilyClient *tavily.Client
	agentFactory *agents.AgentFactory
}

// NewMCPTravelService 创建 MCP 旅行服务
func NewMCPTravelService(aiService ai.AIService) (*MCPTravelService, error) {
	tavilyClient, err := tavily.NewClientFromSetting(setting.TavilySetting.TavilyKey)
	if err != nil {
		return nil, fmt.Errorf("创建Tavily客户端失败: %v", err)
	}
	agentFactory := agents.NewAgentFactory(aiService, tavilyClient)

	return &MCPTravelService{
		aiService:    aiService,
		tavilyClient: tavilyClient,
		agentFactory: agentFactory,
	}, nil
}

// ExecutePlanWithAgents 使用多智能体执行旅行规划
func (mts *MCPTravelService) ExecutePlanWithAgents(ctx context.Context, plan *models.DeepTravelPlan, sseManager *stream.SSEManager, sessionID string) (*TravelPlanResult, error) {
	log.Printf("🚀 启动 MCP 多智能体旅行规划 - Plan ID: %s", plan.PlanID)

	// 1. 分析用户需求，动态生成任务
	tasks, err := mts.generateTasksFromPlan(ctx, plan)
	if err != nil {
		return nil, fmt.Errorf("生成任务失败: %v", err)
	}

	log.Printf("📋 生成了 %d 个任务", len(tasks))

	// 2. 创建 MCP 消息代理
	broker := mcp.NewDefaultBroker(sessionID, sseManager)
	if err := broker.Start(ctx); err != nil {
		return nil, fmt.Errorf("启动消息代理失败: %v", err)
	}
	defer broker.Stop(ctx)

	// 3. 为每个任务创建专门的智能体
	agents, err := mts.createAgentsForTasks(tasks, broker)
	if err != nil {
		return nil, fmt.Errorf("创建智能体失败: %v", err)
	}

	// 4. 注册智能体到代理
	for _, agent := range agents {
		if err := broker.RegisterAgent(agent); err != nil {
			return nil, fmt.Errorf("注册智能体失败: %v", err)
		}
		if err := agent.Start(ctx); err != nil {
			return nil, fmt.Errorf("启动智能体失败: %v", err)
		}
	}

	// 5. 并发执行任务（考虑依赖关系）
	log.Printf("🚀 选择并发执行模式，提升性能")
	results, err := mts.executeTasksConcurrently(ctx, tasks, broker)
	if err != nil {
		log.Printf("⚠️ 并发执行失败，回退到顺序执行: %v", err)
		// 如果并发执行失败，回退到顺序执行
		results, err = mts.executeTasksInOrder(ctx, tasks, broker)
		if err != nil {
			return nil, fmt.Errorf("执行任务失败: %v", err)
		}
	}

	// 6. 整合所有结果生成最终方案
	finalPlan, err := mts.generateFinalPlan(ctx, plan, results)
	if err != nil {
		return nil, fmt.Errorf("生成最终方案失败: %v", err)
	}

	return &TravelPlanResult{
		PlanID:     plan.PlanID,
		Tasks:      tasks,
		Results:    results,
		FinalPlan:  finalPlan,
		AgentCount: len(agents),
	}, nil
}

// TravelPlanResult 旅行规划结果
type TravelPlanResult struct {
	PlanID     string                     `json:"plan_id"`
	Tasks      []*mcp.TaskDefinition      `json:"tasks"`
	Results    map[string]*mcp.TaskResult `json:"results"`
	FinalPlan  string                     `json:"final_plan"`
	AgentCount int                        `json:"agent_count"`
}

// generateTasksFromPlan 从旅行计划生成任务
func (mts *MCPTravelService) generateTasksFromPlan(ctx context.Context, plan *models.DeepTravelPlan) ([]*mcp.TaskDefinition, error) {
	// 构建用户需求上下文
	userContext := fmt.Sprintf(`
用户输入: %s
最终需求: %s
`, plan.UserInput, plan.FinalRequirements)

	// 使用 AI 动态生成任务
	taskPrompt := fmt.Sprintf(`你是一个智能旅行规划系统的任务分配专家。请基于用户的具体旅行需求，动态生成4-8个高度定制化的专业智能体任务。

用户需求分析：
%s

请根据用户需求的特点，智能生成相应的专业智能体任务。例如：

🌟 示例1：用户想去"北京旅游，看故宫长城"
生成智能体：北京景点分析师、北京交通规划师、北京住宿顾问、北京历史文化专家、预算规划师

🌟 示例2：用户想去"贵州体验人文风情"  
生成智能体：贵州人文分析师、贵州景点规划师、贵州美食专家、贵州住宿顾问、少数民族文化专家

🌟 示例3：用户想去"马尔代夫度假，水上活动"
生成智能体：马尔代夫度假规划师、水上活动专家、马尔代夫住宿顾问、海岛交通专家、度假预算分析师

智能体生成原则：
1. 🎯 目的地特化：智能体名称必须包含具体目的地（如"北京景点分析师"而非"景点分析师"）
2. 🔍 需求导向：根据用户兴趣生成相应专家（历史→历史专家，美食→美食专家，户外→户外专家）
3. 📊 核心覆盖：确保覆盖交通、住宿、活动、预算等核心要素
4. 🔗 最终整合：必须包含一个"旅行方案整合师"作为最终汇总

每个任务JSON格式：
{
  "id": "agent_类型_序号",
  "name": "具体目的地+专业角色",
  "description": "详细描述该智能体的职责和专业领域",
  "type": "agent_type",
  "priority": 1-10,
  "dependencies": ["依赖的其他任务ID"],
  "parameters": {
    "destination": "目的地",
    "expertise": "专业领域",
    "focus_areas": ["关注点1", "关注点2"],
    "search_query": "搜索关键词"
  }
}

返回JSON格式：
{
  "tasks": [...]
}

重要：请完全根据用户的具体需求生成定制化智能体，不要使用固定模板！`, userContext)

	response, err := mts.aiService.GenerateStructuredResponse(ctx, taskPrompt, nil)
	if err != nil {
		return nil, fmt.Errorf("AI 生成任务失败: %v", err)
	}

	// 清理AI响应，移除markdown格式
	cleanedResponse := cleanJSONResponse(response)

	// 解析 AI 响应
	var taskResponse struct {
		Tasks []*mcp.TaskDefinition `json:"tasks"`
	}

	if err := json.Unmarshal([]byte(cleanedResponse), &taskResponse); err != nil {
		return nil, fmt.Errorf("解析任务定义失败: %v\n原始响应: %s", err, cleanedResponse)
	}

	// 设置默认超时
	for _, task := range taskResponse.Tasks {
		if task.Timeout == 0 {
			task.Timeout = 5 * time.Minute
		}
	}

	return taskResponse.Tasks, nil
}

// createAgentsForTasks 为任务创建智能体
func (mts *MCPTravelService) createAgentsForTasks(tasks []*mcp.TaskDefinition, broker mcp.MCPBroker) ([]mcp.MCPAgent, error) {
	var agents []mcp.MCPAgent

	for _, task := range tasks {
		agent, err := mts.agentFactory.CreateAgent(task)
		if err != nil {
			return nil, fmt.Errorf("创建智能体失败 [%s]: %v", task.ID, err)
		}

		// 设置消息代理（所有智能体都应该有这个方法）
		if setterAgent, ok := agent.(interface{ SetBroker(mcp.MCPBroker) }); ok {
			setterAgent.SetBroker(broker)
		}

		agents = append(agents, agent)
		log.Printf("✅ 创建智能体: %s (%s)", agent.GetID(), agent.GetName())
	}

	return agents, nil
}

// executeTasksConcurrently 并发执行任务（考虑依赖关系）
func (mts *MCPTravelService) executeTasksConcurrently(ctx context.Context, tasks []*mcp.TaskDefinition, broker mcp.MCPBroker) (map[string]*mcp.TaskResult, error) {
	results := make(map[string]*mcp.TaskResult)
	completed := make(map[string]bool)
	executing := make(map[string]bool)

	// 使用channel来收集结果
	resultChan := make(chan struct {
		taskID string
		result *mcp.TaskResult
		err    error
	}, len(tasks))

	// 使用mutex保护共享状态
	var mutex sync.RWMutex

	log.Printf("🚀 启动并发任务执行器，共 %d 个任务", len(tasks))

	// 工作函数：执行单个任务
	executeTaskWorker := func(task *mcp.TaskDefinition) {
		log.Printf("🔄 并发执行任务: %s", task.Name)

		// 获取当前结果的安全副本
		mutex.RLock()
		currentResults := make(map[string]*mcp.TaskResult)
		for k, v := range results {
			currentResults[k] = v
		}
		mutex.RUnlock()

		result, err := mts.executeTask(ctx, task, broker, currentResults)
		resultChan <- struct {
			taskID string
			result *mcp.TaskResult
			err    error
		}{task.ID, result, err}
	}

	// 执行循环，直到所有任务完成
	for len(completed) < len(tasks) {
		// 检查哪些任务可以并发执行
		var readyTasks []*mcp.TaskDefinition

		mutex.RLock()
		for _, task := range tasks {
			if completed[task.ID] || executing[task.ID] {
				continue
			}

			// 检查依赖是否已完成
			canExecute := true
			for _, depID := range task.Dependencies {
				if !completed[depID] {
					canExecute = false
					break
				}
			}

			if canExecute {
				readyTasks = append(readyTasks, task)
			}
		}
		mutex.RUnlock()

		// 启动可执行的任务
		for _, task := range readyTasks {
			mutex.Lock()
			executing[task.ID] = true
			mutex.Unlock()

			// 并发执行任务
			go executeTaskWorker(task)
		}

		// 等待至少一个任务完成
		if len(readyTasks) > 0 || len(executing) > 0 {
			select {
			case result := <-resultChan:
				mutex.Lock()
				if result.err != nil {
					mutex.Unlock()
					return nil, fmt.Errorf("任务执行失败 [%s]: %v", result.taskID, result.err)
				}

				results[result.taskID] = result.result
				completed[result.taskID] = true
				executing[result.taskID] = false
				mutex.Unlock()

				log.Printf("✅ 并发任务完成: %s", result.result.TaskID)

			case <-ctx.Done():
				return nil, ctx.Err()
			}
		} else {
			// 没有可执行的任务，检查是否死锁
			mutex.RLock()
			hasExecuting := len(executing) > 0
			mutex.RUnlock()

			if !hasExecuting {
				return nil, fmt.Errorf("任务执行陷入死锁，可能存在循环依赖")
			}
		}
	}

	log.Printf("🎉 所有并发任务执行完成！")
	return results, nil
}

// executeTasksInOrder 按顺序执行任务
func (mts *MCPTravelService) executeTasksInOrder(ctx context.Context, tasks []*mcp.TaskDefinition, broker mcp.MCPBroker) (map[string]*mcp.TaskResult, error) {
	results := make(map[string]*mcp.TaskResult)
	completed := make(map[string]bool)

	// 执行循环，直到所有任务完成
	for len(completed) < len(tasks) {
		progress := false

		for _, task := range tasks {
			if completed[task.ID] {
				continue
			}

			// 检查依赖是否已完成
			canExecute := true
			for _, depID := range task.Dependencies {
				if !completed[depID] {
					canExecute = false
					break
				}
			}

			if !canExecute {
				continue
			}

			// 执行任务
			log.Printf("🔄 执行任务: %s", task.Name)
			result, err := mts.executeTask(ctx, task, broker, results)
			if err != nil {
				return nil, fmt.Errorf("任务执行失败 [%s]: %v", task.ID, err)
			}

			results[task.ID] = result
			completed[task.ID] = true
			progress = true

			log.Printf("✅ 任务完成: %s", task.Name)
		}

		if !progress {
			return nil, fmt.Errorf("任务执行陷入死锁，可能存在循环依赖")
		}
	}

	return results, nil
}

// executeTask 执行单个任务
func (mts *MCPTravelService) executeTask(ctx context.Context, task *mcp.TaskDefinition, broker mcp.MCPBroker, prevResults map[string]*mcp.TaskResult) (*mcp.TaskResult, error) {
	agent, err := broker.GetAgent(task.ID)
	if err != nil {
		return nil, fmt.Errorf("找不到智能体: %v", err)
	}

	// 准备任务参数，包含前置任务的结果
	taskParams := make(map[string]interface{})
	for key, value := range task.Parameters {
		taskParams[key] = value
	}

	// 添加依赖任务的结果
	if len(task.Dependencies) > 0 {
		depResults := make(map[string]interface{})
		for _, depID := range task.Dependencies {
			if result, exists := prevResults[depID]; exists {
				depResults[depID] = result
			}
		}
		taskParams["dependency_results"] = depResults
	}

	// 创建任务执行消息
	msg := &mcp.MCPMessage{
		ID:     fmt.Sprintf("task_%s_%d", task.ID, time.Now().UnixNano()),
		Type:   "request",
		Method: "task.execute",
		Params: map[string]interface{}{
			"task": map[string]interface{}{
				"id":          task.ID,
				"name":        task.Name,
				"description": task.Description,
				"type":        task.Type,
				"parameters":  taskParams,
			},
		},
		Timestamp: time.Now(),
	}

	// 发送任务给智能体
	response, err := agent.HandleMessage(ctx, msg)
	if err != nil {
		return nil, fmt.Errorf("智能体处理任务失败: %v", err)
	}

	if response.Error != nil {
		return nil, fmt.Errorf("智能体返回错误: %s", response.Error.Message)
	}

	// 提取任务结果
	result, ok := response.Result.(*mcp.TaskResult)
	if !ok {
		return nil, fmt.Errorf("智能体返回结果格式错误")
	}

	return result, nil
}

// generateFinalPlan 生成最终旅行方案
func (mts *MCPTravelService) generateFinalPlan(ctx context.Context, plan *models.DeepTravelPlan, results map[string]*mcp.TaskResult) (string, error) {
	// 收集所有智能体的 markdown 结果
	var sections []string

	// 按特定顺序整理结果
	taskOrder := []string{"requirements_analysis", "transportation_analysis", "accommodation_analysis", "dining_analysis", "budget_planning"}

	for _, taskType := range taskOrder {
		for taskID, result := range results {
			if strings.Contains(taskID, taskType) {
				sections = append(sections, result.Markdown)
				break
			}
		}
	}

	// 如果有最终报告任务，单独处理
	for taskID, result := range results {
		if strings.Contains(taskID, "final_report") {
			sections = append(sections, result.Markdown)
			break
		}
	}

	// 合并所有 markdown 内容
	combinedMarkdown := strings.Join(sections, "\n\n---\n\n")

	// 使用 AI 生成最终整合报告
	finalPrompt := fmt.Sprintf(`基于以下多个智能体的分析结果，请生成一份完整、专业的旅行规划方案。

用户原始需求：
%s

智能体分析结果：
%s

请生成一份结构化的旅行方案，包括：
1. 行程概览
2. 详细日程安排
3. 预算分解
4. 实用建议
5. 注意事项

要求：
- 使用markdown格式
- 信息要准确实用
- 结构清晰易读
- 整合各智能体的专业建议`, plan.UserInput, combinedMarkdown)

	finalPlan, err := mts.aiService.GenerateText(ctx, finalPrompt)
	if err != nil {
		// 如果 AI 生成失败，返回合并的 markdown
		return fmt.Sprintf("# 旅行规划方案\n\n%s", combinedMarkdown), nil
	}

	return finalPlan, nil
}

// cleanJSONResponse 清理AI响应中的markdown格式
func cleanJSONResponse(response string) string {
	// 移除markdown代码块标记
	re := regexp.MustCompile("```[a-zA-Z]*\n?")
	cleaned := re.ReplaceAllString(response, "")

	// 移除反引号
	cleaned = strings.ReplaceAll(cleaned, "`", "")

	// 尝试提取JSON部分
	if strings.Contains(cleaned, "{") && strings.Contains(cleaned, "}") {
		start := strings.Index(cleaned, "{")
		end := strings.LastIndex(cleaned, "}") + 1
		if start >= 0 && end > start {
			cleaned = cleaned[start:end]
		}
	}

	return strings.TrimSpace(cleaned)
}

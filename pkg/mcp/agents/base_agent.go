package agents

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/mcp"
	"go-gin-example/pkg/tavily"
)

// BaseAgent 基础智能体实现
type BaseAgent struct {
	id           string
	name         string
	description  string
	capabilities []string
	status       mcp.AgentStatus
	broker       mcp.MCPBroker
	aiService    ai.AIService
	tavilyClient *tavily.Client
	mutex        sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	taskResult   *mcp.TaskResult
}

// NewBaseAgent 创建基础智能体
func NewBaseAgent(id, name, description string, capabilities []string, aiService ai.AIService, tavilyClient *tavily.Client) *BaseAgent {
	ctx, cancel := context.WithCancel(context.Background())

	return &BaseAgent{
		id:           id,
		name:         name,
		description:  description,
		capabilities: capabilities,
		status:       mcp.StatusIdle,
		aiService:    aiService,
		tavilyClient: tavilyClient,
		ctx:          ctx,
		cancel:       cancel,
	}
}

// GetID 获取智能体ID
func (ba *BaseAgent) GetID() string {
	return ba.id
}

// GetName 获取智能体名称
func (ba *BaseAgent) GetName() string {
	return ba.name
}

// GetDescription 获取智能体描述
func (ba *BaseAgent) GetDescription() string {
	return ba.description
}

// GetCapabilities 获取智能体能力
func (ba *BaseAgent) GetCapabilities() []string {
	return ba.capabilities
}

// GetStatus 获取智能体状态
func (ba *BaseAgent) GetStatus() mcp.AgentStatus {
	ba.mutex.RLock()
	defer ba.mutex.RUnlock()
	return ba.status
}

// SetStatus 设置智能体状态
func (ba *BaseAgent) SetStatus(status mcp.AgentStatus) {
	ba.mutex.Lock()
	defer ba.mutex.Unlock()
	ba.status = status

	// 通知状态变化
	if ba.broker != nil {
		err := ba.broker.BroadcastMessage(ba.id, &mcp.MCPMessage{
			ID:     fmt.Sprintf("status_%d", time.Now().UnixNano()),
			Type:   "notification",
			Method: "agent.status_changed",
			Params: map[string]interface{}{
				"agent_id": ba.id,
				"status":   string(status),
			},
			Timestamp: time.Now(),
		})
		if err != nil {
			// 如果broker已停止，只记录日志不panic
			log.Printf("⚠️ [%s] 发送状态通知失败: %v", ba.id, err)
		}
	}
}

// SetBroker 设置消息代理
func (ba *BaseAgent) SetBroker(broker mcp.MCPBroker) {
	ba.broker = broker
}

// HandleMessage 处理消息
func (ba *BaseAgent) HandleMessage(ctx context.Context, msg *mcp.MCPMessage) (*mcp.MCPMessage, error) {
	log.Printf("🤖 [%s] 收到消息: %s - %s", ba.id, msg.Type, msg.Method)

	switch msg.Method {
	case "task.execute":
		return ba.handleTaskExecute(ctx, msg)
	case "task.status":
		return ba.handleTaskStatus(ctx, msg)
	case "task.result":
		return ba.handleTaskResult(ctx, msg)
	case "agent.status_changed":
		// 这是一个通知消息，不需要响应
		return ba.handleStatusNotification(ctx, msg)
	default:
		return nil, fmt.Errorf("unsupported method: %s", msg.Method)
	}
}

// SendMessage 发送消息
func (ba *BaseAgent) SendMessage(ctx context.Context, to string, msg *mcp.MCPMessage) error {
	if ba.broker == nil {
		return fmt.Errorf("broker not set")
	}

	return ba.broker.SendMessage(ba.id, to, msg)
}

// Start 启动智能体
func (ba *BaseAgent) Start(ctx context.Context) error {
	log.Printf("🚀 启动智能体: %s", ba.id)
	ba.SetStatus(mcp.StatusIdle)
	return nil
}

// Stop 停止智能体
func (ba *BaseAgent) Stop(ctx context.Context) error {
	log.Printf("🛑 停止智能体: %s", ba.id)
	ba.cancel()
	ba.SetStatus(mcp.StatusStopped)
	return nil
}

// handleTaskExecute 处理任务执行请求
func (ba *BaseAgent) handleTaskExecute(ctx context.Context, msg *mcp.MCPMessage) (*mcp.MCPMessage, error) {
	ba.SetStatus(mcp.StatusProcessing)

	// 解析任务参数
	taskDef, ok := msg.Params["task"].(map[string]interface{})
	if !ok {
		ba.SetStatus(mcp.StatusError)
		return nil, fmt.Errorf("invalid task definition")
	}

	// 执行任务
	result, err := ba.executeTask(ctx, taskDef)
	if err != nil {
		ba.SetStatus(mcp.StatusError)
		return &mcp.MCPMessage{
			ID:        fmt.Sprintf("response_%d", time.Now().UnixNano()),
			Type:      "response",
			Error:     &mcp.MCPError{Code: -1, Message: err.Error()},
			Timestamp: time.Now(),
		}, nil
	}

	ba.SetStatus(mcp.StatusCompleted)
	ba.taskResult = result

	return &mcp.MCPMessage{
		ID:        fmt.Sprintf("response_%d", time.Now().UnixNano()),
		Type:      "response",
		Result:    result,
		Timestamp: time.Now(),
	}, nil
}

// handleTaskStatus 处理状态查询
func (ba *BaseAgent) handleTaskStatus(ctx context.Context, msg *mcp.MCPMessage) (*mcp.MCPMessage, error) {
	return &mcp.MCPMessage{
		ID:   fmt.Sprintf("response_%d", time.Now().UnixNano()),
		Type: "response",
		Result: map[string]interface{}{
			"agent_id": ba.id,
			"status":   string(ba.status),
		},
		Timestamp: time.Now(),
	}, nil
}

// handleTaskResult 处理结果查询
func (ba *BaseAgent) handleTaskResult(ctx context.Context, msg *mcp.MCPMessage) (*mcp.MCPMessage, error) {
	return &mcp.MCPMessage{
		ID:        fmt.Sprintf("response_%d", time.Now().UnixNano()),
		Type:      "response",
		Result:    ba.taskResult,
		Timestamp: time.Now(),
	}, nil
}

// handleStatusNotification 处理状态变更通知
func (ba *BaseAgent) handleStatusNotification(ctx context.Context, msg *mcp.MCPMessage) (*mcp.MCPMessage, error) {
	// 这是一个通知消息，只需要日志记录，不需要响应
	if agentID, ok := msg.Params["agent_id"].(string); ok {
		if status, ok := msg.Params["status"].(string); ok {
			log.Printf("📊 [%s] 收到智能体状态通知: %s -> %s", ba.id, agentID, status)
		}
	}
	// 通知消息不需要响应
	return nil, nil
}

// executeTask 执行任务（基础实现，子类可重写）
func (ba *BaseAgent) executeTask(ctx context.Context, taskDef map[string]interface{}) (*mcp.TaskResult, error) {
	startTime := time.Now()

	taskID, _ := taskDef["id"].(string)
	taskName, _ := taskDef["name"].(string)
	taskDesc, _ := taskDef["description"].(string)

	log.Printf("🔄 [%s] 开始执行任务: %s", ba.id, taskName)
	log.Printf("📋 [%s] 任务描述: %s", ba.id, taskDesc)

	// 1. 思考阶段
	log.Printf("🧠 [%s] 开始思考阶段...", ba.id)
	thinkingMarkdown, err := ba.think(ctx, taskDef)
	if err != nil {
		log.Printf("❌ [%s] 思考阶段失败: %v", ba.id, err)
		return nil, fmt.Errorf("thinking failed: %v", err)
	}
	log.Printf("✅ [%s] 思考阶段完成，生成内容长度: %d字符", ba.id, len(thinkingMarkdown))
	log.Printf("🧠 [%s] 思考内容预览: %s", ba.id, truncateString(thinkingMarkdown, 200))

	// 2. 搜索阶段
	log.Printf("🔍 [%s] 开始搜索阶段...", ba.id)
	searchMarkdown, err := ba.search(ctx, taskDef)
	if err != nil {
		log.Printf("❌ [%s] 搜索阶段失败: %v", ba.id, err)
		return nil, fmt.Errorf("search failed: %v", err)
	}
	log.Printf("✅ [%s] 搜索阶段完成，生成内容长度: %d字符", ba.id, len(searchMarkdown))
	log.Printf("🔍 [%s] 搜索内容预览: %s", ba.id, truncateString(searchMarkdown, 200))

	// 3. 分析阶段
	log.Printf("🔬 [%s] 开始分析阶段...", ba.id)
	analysisMarkdown, err := ba.analyze(ctx, taskDef, searchMarkdown)
	if err != nil {
		log.Printf("❌ [%s] 分析阶段失败: %v", ba.id, err)
		return nil, fmt.Errorf("analysis failed: %v", err)
	}
	log.Printf("✅ [%s] 分析阶段完成，生成内容长度: %d字符", ba.id, len(analysisMarkdown))
	log.Printf("🔬 [%s] 分析内容预览: %s", ba.id, truncateString(analysisMarkdown, 200))

	// 4. 合并结果
	finalMarkdown := fmt.Sprintf(`# %s

%s

%s

%s`, taskName, thinkingMarkdown, searchMarkdown, analysisMarkdown)

	result := &mcp.TaskResult{
		TaskID:  taskID,
		AgentID: ba.id,
		Status:  "success",
		Result: map[string]interface{}{
			"task_name": taskName,
			"summary":   taskDesc,
			"thinking":  thinkingMarkdown,
			"search":    searchMarkdown,
			"analysis":  analysisMarkdown,
		},
		Markdown:  finalMarkdown,
		StartTime: startTime,
		EndTime:   time.Now(),
	}

	// 记录完成状态
	duration := time.Since(startTime)
	log.Printf("🎯 [%s] 任务执行完成，耗时: %v", ba.id, duration)
	log.Printf("📊 [%s] 最终结果长度: %d字符", ba.id, len(finalMarkdown))
	log.Printf("✅ [%s] 任务 '%s' 全部完成！", ba.id, taskName)

	return result, nil
}

// think 思考阶段
func (ba *BaseAgent) think(ctx context.Context, taskDef map[string]interface{}) (string, error) {
	if ba.aiService == nil {
		log.Printf("⚠️ [%s] AI服务未配置，跳过思考阶段", ba.id)
		return "## 🤔 思考过程\n\n暂无AI服务，跳过思考阶段。", nil
	}

	taskName, _ := taskDef["name"].(string)
	taskDesc, _ := taskDef["description"].(string)
	parameters, _ := taskDef["parameters"].(map[string]interface{})

	log.Printf("🧠 [%s] 准备思考提示词...", ba.id)
	prompt := fmt.Sprintf(`你是一个专业的旅行规划智能体，负责任务：%s

任务描述：%s

请详细分析这个任务，包括：
1. 任务理解和关键要点
2. 需要收集的信息类型
3. 分析方法和策略
4. 预期产出和建议

请用markdown格式返回你的思考过程。

任务参数：%v`, taskName, taskDesc, parameters)

	log.Printf("🧠 [%s] 调用AI进行思考，提示词长度: %d字符", ba.id, len(prompt))
	thinking, err := ba.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("❌ [%s] AI思考失败: %v", ba.id, err)
		return "", fmt.Errorf("AI thinking failed: %v", err)
	}
	log.Printf("✅ [%s] AI思考成功，返回内容长度: %d字符", ba.id, len(thinking))

	result := fmt.Sprintf("## 🤔 思考过程\n\n%s", thinking)
	return result, nil
}

// search 搜索阶段
func (ba *BaseAgent) search(ctx context.Context, taskDef map[string]interface{}) (string, error) {
	if ba.tavilyClient == nil {
		log.Printf("⚠️ [%s] Tavily服务未配置，跳过搜索阶段", ba.id)
		return "## 🔍 搜索结果\n\n暂无搜索服务，跳过搜索阶段。", nil
	}

	taskName, _ := taskDef["name"].(string)
	parameters, _ := taskDef["parameters"].(map[string]interface{})

	// 构建搜索查询
	log.Printf("🔍 [%s] 构建搜索查询...", ba.id)
	var searchQueries []string
	if query, ok := parameters["search_query"].(string); ok && query != "" {
		searchQueries = append(searchQueries, query)
		log.Printf("🔍 [%s] 使用指定搜索查询: %s", ba.id, query)
	} else {
		// 根据任务类型生成默认搜索查询
		searchQueries = ba.generateSearchQueries(taskName, parameters)
		log.Printf("🔍 [%s] 生成默认搜索查询: %v", ba.id, searchQueries)
	}

	var allResults []string
	log.Printf("🔍 [%s] 开始执行 %d 个搜索查询", ba.id, len(searchQueries))
	for i, query := range searchQueries {
		log.Printf("🔍 [%s] 执行搜索 %d/%d: %s", ba.id, i+1, len(searchQueries), query)

		// 使用通用域名进行搜索
		results, err := ba.tavilyClient.SearchSite(query, "", 5)
		if err != nil {
			log.Printf("❌ [%s] 搜索失败 [%s]: %v", ba.id, query, err)
			continue
		}
		log.Printf("✅ [%s] 搜索成功 [%s]: 找到 %d 个结果", ba.id, query, len(results))

		markdown := tavily.BuildMarkdown(query, map[string][]tavily.Result{"tavily": results})
		allResults = append(allResults, markdown)
	}

	if len(allResults) == 0 {
		log.Printf("⚠️ [%s] 所有搜索查询都失败，未找到结果", ba.id)
		return "## 🔍 搜索结果\n\n未找到相关信息。", nil
	}

	combinedMarkdown := fmt.Sprintf("## 🔍 搜索结果\n\n%s", strings.Join(allResults, "\n\n---\n\n"))
	log.Printf("✅ [%s] 搜索阶段完成，合并了 %d 个搜索结果", ba.id, len(allResults))
	return combinedMarkdown, nil
}

// analyze 分析阶段
func (ba *BaseAgent) analyze(ctx context.Context, taskDef map[string]interface{}, searchData string) (string, error) {
	if ba.aiService == nil {
		log.Printf("⚠️ [%s] AI服务未配置，跳过分析阶段", ba.id)
		return "## 📊 分析结论\n\n暂无AI服务，跳过分析阶段。", nil
	}

	taskName, _ := taskDef["name"].(string)
	taskDesc, _ := taskDef["description"].(string)

	log.Printf("🔬 [%s] 准备分析提示词，搜索数据长度: %d字符", ba.id, len(searchData))
	prompt := fmt.Sprintf(`基于以下搜索数据，请为任务"%s"提供专业分析：

任务描述：%s

搜索数据：
%s

请提供：
1. 数据概要和要点总结
2. 针对任务需求的深度分析
3. 实用建议和推荐
4. 注意事项和风险提示

请用markdown格式返回分析结果。`, taskName, taskDesc, searchData)

	log.Printf("🔬 [%s] 调用AI进行分析，提示词长度: %d字符", ba.id, len(prompt))
	analysis, err := ba.aiService.GenerateText(ctx, prompt)
	if err != nil {
		log.Printf("❌ [%s] AI分析失败: %v", ba.id, err)
		return "", fmt.Errorf("AI analysis failed: %v", err)
	}
	log.Printf("✅ [%s] AI分析成功，返回内容长度: %d字符", ba.id, len(analysis))

	result := fmt.Sprintf("## 📊 分析结论\n\n%s", analysis)
	return result, nil
}

// generateSearchQueries 生成搜索查询
func (ba *BaseAgent) generateSearchQueries(taskName string, parameters map[string]interface{}) []string {
	destination, _ := parameters["destination"].(string)
	if destination == "" {
		destination = "旅行目的地"
	}

	switch {
	case strings.Contains(taskName, "需求分析"):
		return []string{fmt.Sprintf("%s 旅行需求 用户评价", destination)}
	case strings.Contains(taskName, "交通"):
		return []string{fmt.Sprintf("%s 交通攻略 交通方式", destination)}
	case strings.Contains(taskName, "住宿"):
		return []string{fmt.Sprintf("%s 住宿推荐 酒店民宿", destination)}
	case strings.Contains(taskName, "餐饮"):
		return []string{fmt.Sprintf("%s 美食推荐 餐厅小吃", destination)}
	case strings.Contains(taskName, "预算"):
		return []string{fmt.Sprintf("%s 旅行费用 预算攻略", destination)}
	default:
		return []string{fmt.Sprintf("%s %s", destination, taskName)}
	}
}

// truncateString 截断字符串用于日志预览
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

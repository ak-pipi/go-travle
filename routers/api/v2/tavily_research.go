package v2

import (
	"context"
	"log"
	"net/http"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/stream"
	"go-gin-example/service"

	"github.com/gin-gonic/gin"
)

// TavilyResearchRequest V2版本请求结构
type TavilyResearchRequest struct {
	PlanID string `json:"plan_id" binding:"required"`
	Mode   string `json:"mode"` // "stream" 或 "compose"
}

// TestHandler 简单测试处理器
func TestHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "V2 包工作正常",
		"version": "v2",
		"path":    c.Request.URL.Path,
	})
}

// TavilyResearchHandler V2版本的多智能体Tavily研究处理器
func TavilyResearchHandler(c *gin.Context) {
	log.Printf("🚀 [V2] 收到多智能体 Tavily Research 请求")

	var req TavilyResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数错误: " + err.Error(),
			"version": "v2",
		})
		return
	}

	log.Printf("📋 [V2] 处理请求 - Plan ID: %s, Mode: %s", req.PlanID, req.Mode)

	// 获取旅行计划
	plan, err := models.GetDeepTravelPlanByID(req.PlanID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "旅行计划不存在",
			"version": "v2",
		})
		return
	}

	// 初始化 AI 服务
	factory := ai.NewFactory()
	aiService, err := factory.CreateDeepSeekService("deepseek-reasoner")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "AI服务初始化失败: " + err.Error(),
			"version": "v2",
		})
		return
	}

	// 创建 MCP 旅行服务
	mcpService, err := service.NewMCPTravelService(aiService)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "MCP服务初始化失败: " + err.Error(),
			"version": "v2",
		})
		return
	}

	log.Printf("✅ [V2] 服务初始化完成，准备执行多智能体规划")

	// 流式模式
	if req.Mode == "stream" {
		handleStreamMode(c, plan, mcpService)
		return
	}

	// 组合模式
	handleComposeMode(c, plan, mcpService)
}

// handleStreamMode 处理流式模式
func handleStreamMode(c *gin.Context, plan *models.DeepTravelPlan, mcpService *service.MCPTravelService) {
	log.Printf("🌊 [V2] 启动流式模式")

	// 设置 SSE 头部
	stream.SetupSSEHeaders(c)

	// 创建 SSE 管理器
	sseManager := stream.NewSSEManager()
	sessionID := plan.PlanID
	clientChan := sseManager.AddClient(sessionID)
	defer sseManager.RemoveClient(sessionID)

	// 启动一个 goroutine 来处理 SSE 消息发送
	go func() {
		for event := range clientChan {
			if err := stream.WriteSSEMessage(c, event); err != nil {
				log.Printf("⚠️ [V2] SSE 消息发送失败: %v", err)
				break
			}
			c.Writer.Flush()
		}
	}()

	// 发送开始事件
	stream.WriteSSEMessage(c, stream.SSEEvent{
		Event: "v2_process_start",
		Data: gin.H{
			"plan_id":   plan.PlanID,
			"version":   "v2",
			"message":   "🚀 启动V2多智能体旅行规划系统",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	})

	// 创建上下文 - 取消超时限制，让多智能体有足够时间处理
	ctx := context.Background()

	// 执行多智能体规划
	log.Printf("🎯 [V2] 开始执行多智能体规划")
	result, err := mcpService.ExecutePlanWithAgents(ctx, plan, sseManager, sessionID)
	if err != nil {
		log.Printf("❌ [V2] 多智能体规划失败: %v", err)
		stream.WriteSSEMessage(c, stream.SSEEvent{
			Event: "v2_process_error",
			Data: gin.H{
				"error":     err.Error(),
				"version":   "v2",
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
		return
	}

	log.Printf("✅ [V2] 多智能体规划完成，生成了 %d 个任务", len(result.Tasks))

	// 发送最终结果
	stream.WriteSSEMessage(c, stream.SSEEvent{
		Event: "v2_process_complete",
		Data: gin.H{
			"plan_id":     result.PlanID,
			"version":     "v2",
			"agent_count": result.AgentCount,
			"task_count":  len(result.Tasks),
			"final_plan":  result.FinalPlan,
			"timestamp":   time.Now().Format(time.RFC3339),
		},
	})

	// 发送任务详情
	for i, task := range result.Tasks {
		if taskResult, exists := result.Results[task.ID]; exists {
			log.Printf("📊 [V2] 发送任务结果 %d/%d: %s", i+1, len(result.Tasks), task.Name)
			stream.WriteSSEMessage(c, stream.SSEEvent{
				Event: "v2_task_complete",
				Data: gin.H{
					"task_id":    task.ID,
					"task_name":  task.Name,
					"task_type":  task.Type,
					"agent_id":   taskResult.AgentID,
					"status":     taskResult.Status,
					"markdown":   taskResult.Markdown,
					"start_time": taskResult.StartTime.Format(time.RFC3339),
					"end_time":   taskResult.EndTime.Format(time.RFC3339),
					"duration":   taskResult.EndTime.Sub(taskResult.StartTime).String(),
					"version":    "v2",
				},
			})
		}
	}

	// 结束事件
	stream.WriteSSEMessage(c, stream.SSEEvent{
		Event: "v2_stream_end",
		Data: gin.H{
			"version":   "v2",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	})

	log.Printf("🏁 [V2] 流式响应完成")
}

// handleComposeMode 处理组合模式
func handleComposeMode(c *gin.Context, plan *models.DeepTravelPlan, mcpService *service.MCPTravelService) {
	log.Printf("📝 [V2] 启动组合模式")

	// 创建上下文 - 取消超时限制，让多智能体有足够时间处理
	ctx := context.Background()

	// 执行多智能体规划
	result, err := mcpService.ExecutePlanWithAgents(ctx, plan, nil, "")
	if err != nil {
		log.Printf("❌ [V2] 多智能体规划失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "多智能体规划失败: " + err.Error(),
			"version": "v2",
		})
		return
	}

	log.Printf("✅ [V2] 组合模式完成，生成了 %d 个任务", len(result.Tasks))

	// 返回完整结果
	c.JSON(http.StatusOK, gin.H{
		"plan_id":     result.PlanID,
		"version":     "v2",
		"agent_count": result.AgentCount,
		"task_count":  len(result.Tasks),
		"tasks":       result.Tasks,
		"results":     result.Results,
		"final_plan":  result.FinalPlan,
		"mode":        "compose",
	})
}

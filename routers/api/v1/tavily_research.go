package v1

import (
	"log"
	"net/http"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/setting"
	"go-gin-example/pkg/stream"
	"go-gin-example/pkg/tavily"
	"go-gin-example/service"

	"github.com/gin-gonic/gin"
)

// TavilyResearchRequest represents input body
// plan_id is optional; if provided we load plan and summarize requirements; else use inline query
// If both provided, prefer plan.
type TavilyResearchRequest struct {
	PlanID string `json:"plan_id"`
	Query  string `json:"query"`
	Mode   string `json:"mode"` // "compose" to return thinking+search+final plan; "stream" for SSE streaming
}

// TavilyResearchHandler handles Tavily research
func TavilyResearchHandler(c *gin.Context) {
	log.Printf("🚀 收到 Tavily Research 请求")
	if setting.TavilySetting.TavilyKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing tavily key in config [tavily] TavilyKey"})
		return
	}

	var req TavilyResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Init AI (optional, for summarization & compose)
	factory := ai.NewFactory()
	aiService, _ := factory.CreateDeepSeekService("deepseek-reasoner")
	trs, err := service.NewTavilyResearchService(aiService)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var plan *models.DeepTravelPlan
	query := req.Query
	if req.PlanID != "" {
		p, err := models.GetDeepTravelPlanByID(req.PlanID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "plan not found"})
			return
		}
		plan = p
		query, _ = trs.SummarizeRequirements(plan)
	}
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty query"})
		return
	}

	// SSE streaming mode
	if req.Mode == "stream" {
		stream.SetupSSEHeaders(c)

		// 1) Thinking process
		thinking := trs.BuildThinkingMarkdown(plan, query)
		stream.WriteSSEMessage(c, stream.SSEEvent{Event: "thinking_markdown", Data: gin.H{"markdown": thinking}})

		// 2) Multi-dimension search process
		tasks, allResults, taskMarkdowns := trs.CollectMultiDimensionResults(plan, query)

		// Debug log
		log.Printf("🔍 AI生成了 %d 个研究任务", len(tasks))
		for i, task := range tasks {
			log.Printf("📋 任务%d: %s - %s", i+1, task.Name, task.Description)
		}

		// Stream each research task result
		for _, task := range tasks {
			if md, exists := taskMarkdowns[task.Name]; exists {
				stream.WriteSSEMessage(c, stream.SSEEvent{
					Event: "search_task_markdown",
					Data: gin.H{
						"task_name":        task.Name,
						"task_description": task.Description,
						"markdown":         md,
					},
				})
			}
		}

		// 3) Aggregate all results for final plan
		combinedResults := make(map[string][]tavily.Result)
		for _, taskResults := range allResults {
			for domain, results := range taskResults {
				combinedResults[domain] = append(combinedResults[domain], results...)
			}
		}

		finalPlan := trs.ComposeFinalPlan(plan, query, combinedResults)
		stream.WriteSSEMessage(c, stream.SSEEvent{Event: "final_markdown", Data: gin.H{"markdown": finalPlan}})

		// end
		stream.WriteSSEMessage(c, stream.SSEEvent{Event: "stream_end", Data: gin.H{"timestamp": time.Now().Format(time.RFC3339)}})
		return
	}

	// If compose mode, return chained markdown (thinking + search + final plan)
	if req.Mode == "compose" && plan != nil {
		md, err := trs.ResearchAndCompose(plan, query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"markdown": md, "query": query, "mode": "compose"})
		return
	}

	// Otherwise return only search markdown
	md, err := trs.DoResearch(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":    query,
		"markdown": md,
	})
}

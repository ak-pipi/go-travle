package v1

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"
	"go-gin-example/pkg/stream"
	"go-gin-example/service"

	"github.com/gin-gonic/gin"
)

// 全局深度旅行服务实例
var deepTravelService = service.NewDeepTravelService()

// @Summary 初始化深度旅行计划
// @Description 创建一个全新的AI深度定制旅行计划，通过智能分析用户需求并生成个性化交互问题
// @Accept json
// @Produce json
// @Param user_input body string true "用户旅行需求描述"
// @Param personalization_level body string false "个性化级别：basic/detailed/comprehensive"
// @Param enable_thinking body bool false "是否启用AI思考过程"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/deep-travel/init [post]
func InitDeepTravelPlan(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := generateRandomID(8)

	log.Printf("[%s] 🚀 开始初始化深度旅行计划", requestID)

	var req models.DeepTravelInitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] 📝 用户输入: %s", requestID, req.UserInput)
	log.Printf("[%s] 🎯 个性化级别: %s", requestID, req.PersonalizationLevel)
	log.Printf("[%s] 🧠 思考模式: %t", requestID, req.EnableThinking)

	// 调用深度旅行服务
	response, err := deepTravelService.InitializeDeepTravelPlan(req)
	if err != nil {
		log.Printf("[%s] ❌ 初始化失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "初始化深度旅行计划失败: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] ✅ 深度旅行计划初始化成功", requestID)
	log.Printf("[%s] 📊 计划ID: %s", requestID, response.PlanID)
	log.Printf("[%s] 📋 生成问题数量: %d", requestID, len(response.InteractionQuestions))

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 处理用户交互
// @Description 处理用户对AI生成问题的回答，并决定是否需要更多交互或开始研究
// @Accept json
// @Produce json
// @Param plan_id body string true "计划ID"
// @Param responses body []models.InteractionResponse true "用户回答列表"
// @Param action body string false "操作类型：continue/finalize/regenerate"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/deep-travel/interact [post]
func ProcessDeepTravelInteraction(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := generateRandomID(8)

	log.Printf("[%s] 🔄 处理深度旅行交互", requestID)

	var req models.DeepTravelInteractionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] 📝 计划ID: %s", requestID, req.PlanID)
	log.Printf("[%s] 📊 回答数量: %d", requestID, len(req.Responses))
	log.Printf("[%s] 🎬 操作类型: %s", requestID, req.Action)

	// 处理交互
	response, err := deepTravelService.ProcessInteraction(req)
	if err != nil {
		log.Printf("[%s] ❌ 交互处理失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "处理交互失败: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] ✅ 交互处理成功", requestID)
	log.Printf("[%s] 📈 当前进度: %d%%", requestID, response.Progress)
	log.Printf("[%s] 🎯 下一步: %s", requestID, response.NextAction)

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 启动深度研究
// @Description 基于收集的用户需求启动AI深度研究，分析目的地信息
// @Accept json
// @Produce json
// @Param plan_id body string true "计划ID"
// @Param research_scope body []string false "研究范围"
// @Param research_depth body string false "研究深度：basic/detailed/comprehensive"
// @Param enable_streaming_progress body bool false "是否启用流式进度推送"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/deep-travel/research [post]
func StartDeepTravelResearch(c *gin.Context) {
	requestID := generateRandomID(8)

	log.Printf("[%s] 🔍 启动深度旅行研究（流式）", requestID)

	var req models.DeepResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数无效: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] 📝 计划ID: %s", requestID, req.PlanID)
	log.Printf("[%s] 🔬 研究范围: %v", requestID, req.ResearchScope)
	log.Printf("[%s] 📊 研究深度: %s", requestID, req.ResearchDepth)

	// 设置SSE响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")

	// 发送开始事件
	stream.WriteSSEMessage(c, stream.SSEEvent{
		Event: "RESEARCH_STARTED",
		Data: map[string]interface{}{
			"plan_id":        req.PlanID,
			"research_scope": req.ResearchScope,
			"research_depth": req.ResearchDepth,
			"message":        "🔍 开始深度旅行研究...",
			"timestamp":      time.Now().Format(time.RFC3339),
		},
	})

	// 启动流式研究
	err := deepTravelService.StartStreamingResearch(req, c)
	if err != nil {
		log.Printf("[%s] ❌ 流式研究失败: %v", requestID, err)
		stream.WriteSSEMessage(c, stream.SSEEvent{
			Event: "RESEARCH_ERROR",
			Data: map[string]interface{}{
				"error":     "研究失败: " + err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
		return
	}

	log.Printf("[%s] ✅ 流式研究完成", requestID)
}

// @Summary 生成深度报告
// @Description 基于深度研究结果生成个性化的旅行计划报告
// @Accept json
// @Produce json
// @Param plan_id body string true "计划ID"
// @Param report_type body string false "报告类型：executive_summary/detailed_itinerary/travel_guide/custom"
// @Param output_format body string false "输出格式：html/pdf/markdown"
// @Param template_style body string false "模板风格：elegant/modern/classic/travel_magazine"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/deep-travel/report [post]
func GenerateDeepTravelReport(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := generateRandomID(8)

	log.Printf("[%s] 📊 生成深度旅行报告", requestID)

	var req models.DeepReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] 📝 计划ID: %s", requestID, req.PlanID)
	log.Printf("[%s] 📄 报告类型: %s", requestID, req.ReportType)
	log.Printf("[%s] 🎨 输出格式: %s", requestID, req.OutputFormat)
	log.Printf("[%s] 🎭 模板风格: %s", requestID, req.TemplateStyle)

	// 生成深度报告
	response, err := deepTravelService.GenerateDeepReport(req)
	if err != nil {
		log.Printf("[%s] ❌ 报告生成失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "生成深度报告失败: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] ✅ 深度报告生成启动", requestID)
	log.Printf("[%s] 📊 报告ID: %s", requestID, response.ReportID)
	log.Printf("[%s] 📋 报告标题: %s", requestID, response.Title)

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取深度旅行计划状态
// @Description 获取深度旅行计划的当前状态和进度
// @Produce json
// @Param plan_id path string true "计划ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/deep-travel/{plan_id}/status [get]
func GetDeepTravelPlanStatus(c *gin.Context) {
	appG := app.Gin{C: c}
	planID := c.Param("plan_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📊 获取深度旅行计划状态 - 计划ID: %s", requestID, planID)

	// 获取计划
	plan, err := models.GetDeepTravelPlanByID(planID)
	if err != nil {
		log.Printf("[%s] ❌ 计划不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "计划不存在",
		})
		return
	}

	// 构建状态响应
	response := map[string]interface{}{
		"plan_id":               plan.PlanID,
		"status":                plan.Status,
		"current_stage":         plan.CurrentStage,
		"progress":              plan.Progress,
		"personalization_level": plan.PersonalizationLevel,
		"estimated_duration":    plan.EstimatedDuration,
		"created_at":            plan.CreatedAt,
		"updated_at":            plan.UpdatedAt,
	}

	// 添加研究状态
	if plan.ResearchTaskID != "" {
		response["research_task_id"] = plan.ResearchTaskID
		response["research_status"] = plan.ResearchStatus

		// 获取研究详细状态
		if task, err := models.GetTravelResearchByTaskID(plan.ResearchTaskID); err == nil {
			response["research_progress"] = task.Progress
			response["research_current_stage"] = task.CurrentStage
		}
	}

	// 添加报告状态
	if plan.ReportID != "" {
		response["report_id"] = plan.ReportID
		response["report_status"] = plan.ReportStatus

		// 获取报告详细状态
		if report, err := models.GetTravelReportByID(plan.ReportID); err == nil {
			response["report_url"] = plan.ReportURL
			response["report_title"] = report.Title
		}
	}

	// 添加完成时间
	if plan.CompletedAt != nil {
		response["completed_at"] = plan.CompletedAt
	}

	log.Printf("[%s] ✅ 计划状态返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取深度旅行计划详情
// @Description 获取深度旅行计划的完整详情，包括所有交互记录和研究结果
// @Produce json
// @Param plan_id path string true "计划ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/deep-travel/{plan_id} [get]
func GetDeepTravelPlan(c *gin.Context) {
	appG := app.Gin{C: c}
	planID := c.Param("plan_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📖 获取深度旅行计划详情 - 计划ID: %s", requestID, planID)

	// 获取计划
	plan, err := models.GetDeepTravelPlanByID(planID)
	if err != nil {
		log.Printf("[%s] ❌ 计划不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "计划不存在",
		})
		return
	}

	// 获取交互记录
	interactions, _ := models.GetDeepTravelInteractionsByPlanID(planID)

	// 构建详细响应
	response := map[string]interface{}{
		"plan_id":                plan.PlanID,
		"status":                 plan.Status,
		"current_stage":          plan.CurrentStage,
		"progress":               plan.Progress,
		"user_input":             plan.UserInput,
		"extracted_requirements": plan.ExtractedRequirements,
		"interaction_questions":  plan.InteractionQuestions,
		"user_responses":         plan.UserResponses,
		"final_requirements":     plan.FinalRequirements,
		"ai_insights":            plan.AIInsights,
		"personalization_level":  plan.PersonalizationLevel,
		"estimated_duration":     plan.EstimatedDuration,
		"interactions":           interactions,
		"created_at":             plan.CreatedAt,
		"updated_at":             plan.UpdatedAt,
	}

	// 添加研究数据
	if plan.ResearchData != "" {
		response["research_data"] = plan.ResearchData
	}

	// 添加报告内容
	if plan.ReportContent != "" {
		response["report_content"] = plan.ReportContent
		response["report_url"] = plan.ReportURL
	}

	// 添加完成时间
	if plan.CompletedAt != nil {
		response["completed_at"] = plan.CompletedAt
	}

	log.Printf("[%s] ✅ 计划详情返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取深度旅行报告
// @Description 获取生成的深度旅行报告内容
// @Produce json
// @Param report_id path string true "报告ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/deep-travel/report/{report_id} [get]
func GetDeepTravelReport(c *gin.Context) {
	appG := app.Gin{C: c}
	reportID := c.Param("report_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📄 获取深度旅行报告 - 报告ID: %s", requestID, reportID)

	// 获取报告
	report, err := models.GetTravelReportByID(reportID)
	if err != nil {
		log.Printf("[%s] ❌ 报告不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "报告不存在",
		})
		return
	}

	// 构建报告响应
	response := map[string]interface{}{
		"report_id":      report.ReportID,
		"session_id":     report.SessionID,
		"title":          report.Title,
		"content":        report.Content,
		"content_type":   report.ContentType,
		"template_type":  report.TemplateType,
		"status":         report.Status,
		"file_url":       report.FileURL,
		"file_size":      report.FileSize,
		"share_url":      report.ShareURL,
		"download_count": report.DownloadCount,
		"created_at":     report.CreatedAt,
		"updated_at":     report.UpdatedAt,
	}

	// 添加分享过期时间
	if report.ShareExpiry != nil {
		response["share_expiry"] = report.ShareExpiry
	}

	log.Printf("[%s] ✅ 报告内容返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取报告列表
// @Description 获取指定计划的报告列表
// @Produce json
// @Param plan_id path string true "计划ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/deep-travel/{plan_id}/reports [get]
func GetDeepTravelReports(c *gin.Context) {
	appG := app.Gin{C: c}
	planID := c.Param("plan_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📋 获取深度旅行报告列表 - 计划ID: %s", requestID, planID)

	// 获取计划
	plan, err := models.GetDeepTravelPlanByID(planID)
	if err != nil {
		log.Printf("[%s] ❌ 计划不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "计划不存在",
		})
		return
	}

	// 构建报告列表响应
	reports := []map[string]interface{}{}

	// 如果有报告ID，获取报告详情
	if plan.ReportID != "" {
		if report, err := models.GetTravelReportByID(plan.ReportID); err == nil {
			reportInfo := map[string]interface{}{
				"report_id":      report.ReportID,
				"title":          report.Title,
				"content_type":   report.ContentType,
				"template_type":  report.TemplateType,
				"status":         report.Status,
				"file_size":      report.FileSize,
				"download_count": report.DownloadCount,
				"created_at":     report.CreatedAt,
				"updated_at":     report.UpdatedAt,
			}
			reports = append(reports, reportInfo)
		}
	}

	response := map[string]interface{}{
		"plan_id": planID,
		"reports": reports,
		"count":   len(reports),
	}

	log.Printf("[%s] ✅ 报告列表返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// GetResearchThinkingProcess 获取AI思考过程（直接从research_data获取）
func GetResearchThinkingProcess(c *gin.Context) {
	requestID := generateRandomID(8)
	log.Printf("[%s] 🧠 获取AI思考过程", requestID)

	planID := c.Param("plan_id")
	if planID == "" {
		log.Printf("[%s] ❌ 计划ID为空", requestID)
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "计划ID不能为空",
		})
		return
	}

	log.Printf("[%s] 📝 计划ID: %s", requestID, planID)

	// 获取计划信息
	plan, err := models.GetDeepTravelPlanByID(planID)
	if err != nil {
		log.Printf("[%s] ❌ 获取计划失败: %v", requestID, err)
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "计划不存在: " + err.Error(),
		})
		return
	}

	// 检查研究状态
	if plan.ResearchStatus != "completed" {
		log.Printf("[%s] ⚠️ 研究未完成，状态: %s", requestID, plan.ResearchStatus)
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "研究尚未完成，请等待研究完成后查看思考过程",
			"data": map[string]interface{}{
				"research_status": plan.ResearchStatus,
				"current_stage":   plan.CurrentStage,
				"progress":        plan.Progress,
			},
		})
		return
	}

	// 解析AI思考过程数据
	var thinkingProcesses map[string]interface{}
	if plan.ResearchData != "" && plan.ResearchData != "null" {
		if err := json.Unmarshal([]byte(plan.ResearchData), &thinkingProcesses); err != nil {
			log.Printf("[%s] ⚠️ 思考过程数据解析失败: %v", requestID, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "思考过程数据解析失败",
			})
			return
		}
	} else {
		log.Printf("[%s] ⚠️ 思考过程数据为空", requestID)
		thinkingProcesses = map[string]interface{}{}
	}

	log.Printf("[%s] ✅ AI思考过程获取成功", requestID)
	log.Printf("[%s] 📊 包含 %d 个阶段的思考过程", requestID, len(thinkingProcesses))

	// 直接返回AI的结构化思考过程
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "AI思考过程获取成功",
		"data": map[string]interface{}{
			"plan_id":            planID,
			"research_status":    plan.ResearchStatus,
			"completion_time":    plan.UpdatedAt.Format("2006-01-02 15:04:05"),
			"thinking_processes": thinkingProcesses, // 直接返回AI的思考过程
			"total_stages":       len(thinkingProcesses),
		},
	})
}

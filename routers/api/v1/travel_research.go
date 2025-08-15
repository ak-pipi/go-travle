package v1

import (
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

// 全局研究服务实例
var researchService = service.NewResearchService()

// @Summary 开始深度研究
// @Description 启动AI深度研究任务，分析目的地信息并整合多源数据
// @Accept json
// @Produce json
// @Param session_id body string true "会话ID"
// @Param research_type body string false "研究类型：all/destinations/attractions/hotels/restaurants/transport"
// @Param enable_streaming body bool false "是否启用流式推送"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/research/start [post]
func StartTravelResearch(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := generateRandomID(8)

	log.Printf("[%s] 🔍 开始深度研究请求", requestID)

	var req models.ResearchTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 设置默认值
	if req.ResearchType == "" {
		req.ResearchType = "all"
	}

	log.Printf("[%s] 📝 会话ID: %s", requestID, req.SessionID)
	log.Printf("[%s] 🔬 研究类型: %s", requestID, req.ResearchType)
	log.Printf("[%s] 🌊 流式推送: %t", requestID, req.EnableStreaming)

	// 验证会话是否存在
	_, err := models.GetTravelSessionByID(req.SessionID)
	if err != nil {
		log.Printf("[%s] ❌ 获取会话失败: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "会话不存在",
		})
		return
	}

	log.Printf("[%s] ✅ 会话验证成功", requestID)

	// 启动研究任务
	startTime := time.Now()
	response, err := researchService.StartResearch(req)
	if err != nil {
		log.Printf("[%s] ❌ 启动研究任务失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "启动研究任务失败: " + err.Error(),
		})
		return
	}

	duration := time.Since(startTime)
	log.Printf("[%s] ✅ 研究任务启动成功", requestID)
	log.Printf("[%s] 🕐 任务ID: %s", requestID, response.TaskID)
	log.Printf("[%s] ⏱️ 启动耗时: %v", requestID, duration)

	// 更新会话状态
	updateData := map[string]interface{}{
		"status":           "researching",
		"research_task_id": response.TaskID,
		"updated_at":       time.Now(),
	}

	if err := models.UpdateTravelSession(req.SessionID, updateData); err != nil {
		log.Printf("[%s] ⚠️ 更新会话状态失败: %v", requestID, err)
		// 不影响主流程
	}

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取研究进度（SSE）
// @Description 通过Server-Sent Events实时推送研究进度
// @Produce text/event-stream
// @Param task_id path string true "任务ID"
// @Success 200 {string} string "SSE流"
// @Failure 404 {object} app.Response
// @Router /api/v1/research/{task_id}/progress [get]
func GetResearchProgress(c *gin.Context) {
	taskID := c.Param("task_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📡 SSE连接请求 - 任务ID: %s", requestID, taskID)

	// 验证任务是否存在
	task, err := models.GetTravelResearchByTaskID(taskID)
	if err != nil {
		log.Printf("[%s] ❌ 任务不存在: %v", requestID, err)
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "研究任务不存在",
			"data": nil,
		})
		return
	}

	log.Printf("[%s] ✅ 任务验证成功 - 状态: %s", requestID, task.Status)

	// 获取进度推送通道
	progressChan, exists := researchService.GetProgressChannel(taskID)
	if !exists {
		log.Printf("[%s] ❌ 进度通道不存在", requestID)

		// 如果任务已完成，发送完成状态
		if task.Status == "completed" {
			stream.SetupSSEHeaders(c)
			completeEvent := stream.SSEEvent{
				Event: "COMPLETED",
				Data: map[string]interface{}{
					"task_id":   taskID,
					"progress":  100,
					"message":   "研究已完成",
					"timestamp": time.Now().Format(time.RFC3339),
				},
			}
			stream.WriteSSEMessage(c, completeEvent)
			return
		}

		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "进度推送通道不存在",
			"data": nil,
		})
		return
	}

	log.Printf("[%s] 🌊 开始SSE流式推送", requestID)

	// 开始流式推送
	stream.StreamResearchProgress(c, progressChan)

	log.Printf("[%s] 🔌 SSE连接结束", requestID)
}

// @Summary 获取研究结果
// @Description 获取完整的研究结果数据
// @Produce json
// @Param task_id path string true "任务ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/research/{task_id}/result [get]
func GetResearchResult(c *gin.Context) {
	appG := app.Gin{C: c}
	taskID := c.Param("task_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📊 获取研究结果 - 任务ID: %s", requestID, taskID)

	// 获取研究任务
	task, err := models.GetTravelResearchByTaskID(taskID)
	if err != nil {
		log.Printf("[%s] ❌ 任务不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "研究任务不存在",
		})
		return
	}

	log.Printf("[%s] ✅ 任务查询成功 - 状态: %s", requestID, task.Status)

	// 检查任务状态
	if task.Status != "completed" {
		appG.Response(http.StatusBadRequest, e.ERROR, map[string]interface{}{
			"error":    "研究任务尚未完成",
			"status":   task.Status,
			"progress": task.Progress,
		})
		return
	}

	// 构建响应数据
	response := map[string]interface{}{
		"task_id":        task.TaskID,
		"session_id":     task.SessionID,
		"research_type":  task.ResearchType,
		"status":         task.Status,
		"progress":       task.Progress,
		"start_time":     task.StartTime,
		"end_time":       task.EndTime,
		"processed_data": task.ProcessedData,
		"data_sources":   task.DataSources,
	}

	log.Printf("[%s] ✅ 研究结果返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 生成旅行报告
// @Description 基于研究结果生成详细的旅行报告
// @Accept json
// @Produce json
// @Param session_id body string true "会话ID"
// @Param report_type body string false "报告类型：detailed/summary/custom"
// @Param format body string false "格式：html/pdf"
// @Param template_style body string false "模板风格：elegant/simple/travel_magazine"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/research/generate-report [post]
func GenerateTravelReport(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := generateRandomID(8)

	log.Printf("[%s] 📝 生成旅行报告请求", requestID)

	var req models.ReportGenerationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 设置默认值
	if req.ReportType == "" {
		req.ReportType = "detailed"
	}
	if req.Format == "" {
		req.Format = "html"
	}
	if req.TemplateStyle == "" {
		req.TemplateStyle = "elegant"
	}

	log.Printf("[%s] 📝 会话ID: %s", requestID, req.SessionID)
	log.Printf("[%s] 📄 报告类型: %s", requestID, req.ReportType)
	log.Printf("[%s] 🎨 模板风格: %s", requestID, req.TemplateStyle)

	// 验证会话是否存在
	_, err := models.GetTravelSessionByID(req.SessionID)
	if err != nil {
		log.Printf("[%s] ❌ 获取会话失败: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "会话不存在",
		})
		return
	}

	// 创建报告服务并生成报告
	reportService := service.NewReportService()
	startTime := time.Now()

	response, err := reportService.GenerateReport(req)
	if err != nil {
		log.Printf("[%s] ❌ 生成报告失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "生成报告失败: " + err.Error(),
		})
		return
	}

	duration := time.Since(startTime)
	log.Printf("[%s] ✅ 报告生成任务启动成功", requestID)
	log.Printf("[%s] 📊 报告ID: %s", requestID, response.ReportID)
	log.Printf("[%s] ⏱️ 启动耗时: %v", requestID, duration)

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取旅行报告
// @Description 获取生成的旅行报告内容
// @Produce json
// @Param report_id path string true "报告ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/research/report/{report_id} [get]
func GetTravelReport(c *gin.Context) {
	appG := app.Gin{C: c}
	reportID := c.Param("report_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📖 获取旅行报告 - 报告ID: %s", requestID, reportID)

	// 获取报告
	reportService := service.NewReportService()
	report, err := reportService.GetReport(reportID)
	if err != nil {
		log.Printf("[%s] ❌ 报告不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "报告不存在",
		})
		return
	}

	log.Printf("[%s] ✅ 报告查询成功 - 状态: %s", requestID, report.Status)

	// 如果是HTML格式，直接返回内容
	if report.ContentType == "html" && report.Status == "completed" {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, report.Content)
		return
	}

	// 构建响应数据
	response := map[string]interface{}{
		"report_id":      report.ReportID,
		"session_id":     report.SessionID,
		"title":          report.Title,
		"content_type":   report.ContentType,
		"template_type":  report.TemplateType,
		"status":         report.Status,
		"file_size":      report.FileSize,
		"download_count": report.DownloadCount,
		"created_at":     report.CreatedAt,
		"updated_at":     report.UpdatedAt,
	}

	// 如果报告已完成，包含内容
	if report.Status == "completed" {
		response["content"] = report.Content
		if report.FileURL != "" {
			response["file_url"] = report.FileURL
		}
		if report.ShareURL != "" {
			response["share_url"] = report.ShareURL
		}
	}

	log.Printf("[%s] ✅ 报告内容返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// @Summary 获取会话研究状态
// @Description 获取指定会话的所有研究任务状态
// @Produce json
// @Param session_id path string true "会话ID"
// @Success 200 {object} app.Response
// @Failure 404 {object} app.Response
// @Router /api/v1/research/session/{session_id}/status [get]
func GetSessionResearchStatus(c *gin.Context) {
	appG := app.Gin{C: c}
	sessionID := c.Param("session_id")
	requestID := generateRandomID(8)

	log.Printf("[%s] 📊 获取会话研究状态 - 会话ID: %s", requestID, sessionID)

	// 验证会话是否存在
	session, err := models.GetTravelSessionByID(sessionID)
	if err != nil {
		log.Printf("[%s] ❌ 会话不存在: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, map[string]string{
			"error": "会话不存在",
		})
		return
	}

	// 构建状态响应
	response := map[string]interface{}{
		"session_id":        session.SessionID,
		"session_status":    session.Status,
		"research_task_id":  session.ResearchTaskID,
		"has_research_data": session.ResearchTaskID != "",
		"updated_at":        session.UpdatedAt,
	}

	// 如果有研究任务，获取详细状态
	if session.ResearchTaskID != "" {
		if task, err := models.GetTravelResearchByTaskID(session.ResearchTaskID); err == nil {
			response["research_status"] = task.Status
			response["research_progress"] = task.Progress
			response["current_stage"] = task.CurrentStage
			response["start_time"] = task.StartTime
			response["end_time"] = task.EndTime
			response["estimated_time"] = task.EstimatedTime
		}
	}

	log.Printf("[%s] ✅ 会话状态返回成功", requestID)
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

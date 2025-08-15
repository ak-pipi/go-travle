package v1

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"
	"go-gin-example/pkg/gemini"

	"github.com/gin-gonic/gin"
)

// generateRandomID 生成随机ID
func generateRandomID(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// @Summary 初始化旅行需求
// @Description 用户输入自然语言描述的旅行需求，AI智能体自动解析并提取关键信息，然后生成一组个性化的细化问题来深入了解用户偏好
// @Accept json
// @Produce json
// @Param user_input body string true "用户输入的自然语言描述"
// @Param enable_thinking body bool false "是否启用思考过程（默认true）"
// @Param thinking_detail_level body string false "思考详细程度（默认detailed）"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/travel/init-requirements [post]
func InitTravelRequirements(c *gin.Context) {
	appG := app.Gin{C: c}

	var req models.InitRequirementsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 生成会话ID
	sessionID := fmt.Sprintf("travel_session_%s", generateRandomID(8))
	requestID := fmt.Sprintf("req_%s", generateRandomID(8))

	log.Printf("[%s] 🚀 开始初始化旅行需求", requestID)
	log.Printf("[%s] 📝 用户输入: %s", requestID, req.UserInput)

	startTime := time.Now()

	// 创建 Gemini 客户端
	log.Printf("[%s] 🔧 创建Gemini客户端", requestID)
	client := gemini.NewClient()
	if client == nil {
		log.Printf("[%s] ❌ Gemini客户端创建失败", requestID)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "AI服务暂时不可用",
		})
		return
	}
	log.Printf("[%s] ✅ Gemini客户端创建成功", requestID)

	// 调用 Gemini API 生成需求解析和问题，不启用思考模式确保返回JSON格式
	log.Printf("[%s] 🚀 开始调用Gemini API解析需求并生成问题", requestID)
	apiStartTime := time.Now()

	result, err := client.GenerateTravelRequirementsInit(req.UserInput, false)

	apiDuration := time.Since(apiStartTime)

	if err != nil {
		log.Printf("[%s] ❌ Gemini API调用失败: %v", requestID, err)
		log.Printf("[%s] ⏱️ API调用耗时: %v", requestID, apiDuration)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "AI需求解析服务暂时不可用: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] ✅ Gemini API调用成功", requestID)
	log.Printf("[%s] ⏱️ API调用耗时: %v", requestID, apiDuration)
	log.Printf("[%s] 📝 生成结果长度: %d字符", requestID, len(result))

	// 清理AI返回的JSON结果（移除可能的代码块标记）
	cleanResult := result
	if strings.Contains(result, "```json") {
		// 提取```json和```之间的内容
		start := strings.Index(result, "```json") + 7
		end := strings.LastIndex(result, "```")
		if start < end {
			cleanResult = strings.TrimSpace(result[start:end])
		}
	} else if strings.Contains(result, "```") {
		// 提取```和```之间的内容
		start := strings.Index(result, "```") + 3
		end := strings.LastIndex(result, "```")
		if start < end {
			cleanResult = strings.TrimSpace(result[start:end])
		}
	}

	// 解析AI返回的JSON结果
	var aiResponse map[string]interface{}
	if err := json.Unmarshal([]byte(cleanResult), &aiResponse); err != nil {
		log.Printf("[%s] ❌ 解析AI返回结果失败: %v", requestID, err)
		log.Printf("[%s] 📝 原始返回内容: %s", requestID, result)
		log.Printf("[%s] 📝 清理后内容: %s", requestID, cleanResult)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "AI返回结果解析失败",
		})
		return
	}

	log.Printf("[%s] ✅ AI返回结果解析成功", requestID)

	// 提取AI解析的信息
	extractedInfo := models.ExtractedInfo{}
	if extracted, ok := aiResponse["extracted_info"].(map[string]interface{}); ok {
		if departure, exists := extracted["departure"].(string); exists {
			extractedInfo.Departure = departure
		}
		if destination, exists := extracted["destination"].(string); exists {
			extractedInfo.Destination = destination
		}
		if startDate, exists := extracted["start_date"].(string); exists {
			extractedInfo.StartDate = startDate
		}
		if duration, exists := extracted["duration"].(string); exists {
			extractedInfo.Duration = duration
		}
		if travelersCount, exists := extracted["travelers_count"].(float64); exists {
			extractedInfo.TravelersCount = int(travelersCount)
		}
		if relationship, exists := extracted["relationship"].(string); exists {
			extractedInfo.Relationship = relationship
		}
		if budgetRange, exists := extracted["budget_range"].(string); exists {
			extractedInfo.BudgetRange = budgetRange
		}
		if interests, exists := extracted["interests"].([]interface{}); exists {
			for _, interest := range interests {
				if str, ok := interest.(string); ok {
					extractedInfo.Interests = append(extractedInfo.Interests, str)
				}
			}
		}
		if travelPace, exists := extracted["travel_pace"].(string); exists {
			extractedInfo.TravelPace = travelPace
		}
		if confidenceScore, exists := extracted["confidence_score"].(float64); exists {
			extractedInfo.ConfidenceScore = confidenceScore
		}
	}

	// 提取生成的问题
	questions := []models.Question{}
	if questionsData, ok := aiResponse["questions"].([]interface{}); ok {
		for _, q := range questionsData {
			if questionMap, ok := q.(map[string]interface{}); ok {
				question := models.Question{}

				if id, exists := questionMap["question_id"].(string); exists {
					question.QuestionID = id
				}
				if text, exists := questionMap["question_text"].(string); exists {
					question.QuestionText = text
				}
				if qType, exists := questionMap["question_type"].(string); exists {
					question.QuestionType = qType
				}
				if allowCustom, exists := questionMap["allow_custom"].(bool); exists {
					question.AllowCustom = allowCustom
				}
				if required, exists := questionMap["required"].(bool); exists {
					question.Required = required
				}
				if reason, exists := questionMap["reason"].(string); exists {
					question.Reason = reason
				}

				// 处理选项
				if options, exists := questionMap["options"].([]interface{}); exists {
					for _, opt := range options {
						if optMap, ok := opt.(map[string]interface{}); ok {
							option := models.Option{}
							if value, exists := optMap["value"].(string); exists {
								option.Value = value
							}
							if label, exists := optMap["label"].(string); exists {
								option.Label = label
							}
							question.Options = append(question.Options, option)
						}
					}
				}

				questions = append(questions, question)
			}
		}
	}

	// 创建旅行会话记录
	log.Printf("[%s] 💾 创建旅行会话记录", requestID)

	// 将提取的信息序列化为JSON字符串存储
	basicReqJSON, _ := json.Marshal(extractedInfo)
	basicReqStr := string(basicReqJSON)

	// 将问题序列化为JSON字符串存储为TEXT
	questionsJSON, _ := json.Marshal(questions)
	questionsStr := string(questionsJSON)

	// 获取AI分析结果
	aiAnalysis := ""
	if analysis, ok := aiResponse["ai_analysis"].(string); ok {
		aiAnalysis = analysis
	}

	session := &models.TravelSession{
		SessionID:          sessionID,
		Status:             "init",
		UserInput:          req.UserInput, // 单独存储用户输入
		BasicRequirements:  basicReqStr,   // 存储为TEXT字符串
		GeneratedQuestions: questionsStr,  // 存储为TEXT类型
		AIAnalysis:         aiAnalysis,    // 存储为TEXT类型
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	if err := models.CreateTravelSession(session); err != nil {
		log.Printf("[%s] ⚠️ 保存会话到数据库失败: %v", requestID, err)
		// 不影响主流程，继续返回结果
	} else {
		log.Printf("[%s] ✅ 会话已保存到数据库", requestID)
	}

	// 构建响应
	response := models.InitRequirementsResponse{
		SessionID:               sessionID,
		UserInput:               req.UserInput,
		ExtractedInfo:           extractedInfo,
		Questions:               questions,
		EstimatedCompletionTime: "5-8分钟",
	}

	// 添加AI分析和问题生成逻辑
	if aiAnalysis, ok := aiResponse["ai_analysis"].(string); ok {
		response.AIAnalysis = aiAnalysis
	}
	if questionLogic, ok := aiResponse["question_generation_logic"].(string); ok {
		response.QuestionGenerationLogic = questionLogic
	}

	totalDuration := time.Since(startTime)
	log.Printf("[%s] ✅ 需求初始化完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, totalDuration)
	log.Printf("[%s] 📊 生成问题数量: %d", requestID, len(questions))
	log.Printf("[%s] 🎯 提取信息置信度: %.2f", requestID, extractedInfo.ConfidenceScore)

	// 返回成功响应
	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// SummarizeTravelRequirements 需求总结接口
func SummarizeTravelRequirements(c *gin.Context) {
	appG := app.Gin{C: c}

	var req models.SummarizeRequirementsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, err.Error())
		return
	}

	// 生成请求ID用于日志追踪
	requestID := fmt.Sprintf("req_%s", generateRandomID(8))
	startTime := time.Now()

	log.Printf("[%s] 🚀 开始总结旅行需求", requestID)
	log.Printf("[%s] 📝 会话ID: %s", requestID, req.SessionID)
	log.Printf("[%s] 🧠 思考模式: %v", requestID, req.EnableThinking)
	log.Printf("[%s] 📊 问题答案数量: %d", requestID, len(req.QuestionAnswers))

	// 获取会话数据
	session, err := models.GetTravelSessionByID(req.SessionID)
	if err != nil {
		log.Printf("[%s] ❌ 获取会话失败: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, "会话不存在")
		return
	}

	log.Printf("[%s] ✅ 会话数据获取成功", requestID)

	// 创建 Gemini 客户端
	log.Printf("[%s] 🔧 创建Gemini客户端", requestID)
	client := gemini.NewClient()
	log.Printf("[%s] ✅ Gemini客户端创建成功", requestID)

	// 准备会话数据
	sessionData := map[string]interface{}{
		"user_input":       session.UserInput,
		"extracted_info":   session.BasicRequirements, // 这里是JSON字符串，需要解析
		"question_answers": req.QuestionAnswers,
	}

	// 解析基础需求JSON字符串
	var extractedInfo models.ExtractedInfo
	if err := json.Unmarshal([]byte(session.BasicRequirements), &extractedInfo); err != nil {
		log.Printf("[%s] ⚠️ 解析基础需求失败: %v", requestID, err)
		// 继续执行，使用原始字符串
	} else {
		sessionData["extracted_info"] = extractedInfo
	}

	// 调用 Gemini API 生成需求总结
	log.Printf("[%s] 🚀 开始调用Gemini API生成需求总结", requestID)
	apiStartTime := time.Now()

	result, err := client.GenerateTravelRequirementsSummary(sessionData, req.EnableThinking)

	apiDuration := time.Since(apiStartTime)

	if err != nil {
		log.Printf("[%s] ❌ Gemini API调用失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, "AI需求总结生成失败")
		return
	}

	log.Printf("[%s] ✅ Gemini API调用成功", requestID)
	log.Printf("[%s] ⏱️ API调用耗时: %v", requestID, apiDuration)
	log.Printf("[%s] 📝 生成结果长度: %d字符", requestID, len(result))

	// 解析AI返回结果 - 支持思考模式和纯JSON模式
	var thinkingProcess *models.ThinkingProcess
	var jsonContent string

	if req.EnableThinking {
		// 解析思考过程和JSON内容
		thinkingContent, answerContent := parseThinkingAndAnswer(result)
		if thinkingContent != "" {
			thinkingProcess = &models.ThinkingProcess{
				AnalysisSteps: []models.ThinkingStep{
					{
						Step:    "requirement_summary",
						Thought: "🧠 AI需求总结思考过程",
						Details: thinkingContent,
					},
				},
				ReasoningSummary: "基于用户原始需求和详细问答，生成个性化的旅行需求总结",
			}
		}
		jsonContent = answerContent
	} else {
		jsonContent = result
	}

	// 清理可能的代码块标记
	jsonContent = cleanJSONResponse(jsonContent)

	// 解析JSON响应
	var summaryData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonContent), &summaryData); err != nil {
		log.Printf("[%s] ❌ 解析AI返回结果失败: %v", requestID, err)
		log.Printf("[%s] 📝 原始返回内容: %s", requestID, result)
		appG.Response(http.StatusInternalServerError, e.ERROR, "AI返回结果解析失败")
		return
	}

	log.Printf("[%s] ✅ AI返回结果解析成功", requestID)

	// 构建需求总结响应
	var requirementsSummary models.RequirementsSummary
	if summaryBytes, err := json.Marshal(summaryData); err == nil {
		json.Unmarshal(summaryBytes, &requirementsSummary)
	}

	// 预览模式：只保存用户答案，不保存summary（等用户确认后再保存）
	log.Printf("[%s] 💾 保存用户答案到数据库（预览模式）", requestID)
	answersJSON, _ := json.Marshal(req.QuestionAnswers)

	updateData := map[string]interface{}{
		"user_answers": string(answersJSON),
		"status":       "answered", // 标识用户已回答问题，但未最终确认
		"updated_at":   time.Now(),
	}

	if err := models.UpdateTravelSession(req.SessionID, updateData); err != nil {
		log.Printf("[%s] ⚠️ 保存用户答案失败: %v", requestID, err)
		// 不影响主流程，继续返回结果
	} else {
		log.Printf("[%s] ✅ 用户答案已保存（预览模式）", requestID)
	}

	// 构建响应
	response := models.SummarizeRequirementsResponse{
		SessionID:           req.SessionID,
		ThinkingProcess:     thinkingProcess,
		RequirementsSummary: requirementsSummary,
		SummaryDescription:  getStringValue(summaryData, "summary_description"),
		AIInsights:          getStringValue(summaryData, "ai_insights"),
		NextStep:            getStringValue(summaryData, "next_step"),
		IsPreview:           true, // 标识这是预览模式，用户可以修改描述
	}

	totalDuration := time.Since(startTime)
	log.Printf("[%s] ✅ 需求总结完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, totalDuration)

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// parseThinkingAndAnswer 解析思考过程和答案内容
func parseThinkingAndAnswer(content string) (thinking, answer string) {
	// 提取<thinking>标签内容
	if strings.Contains(content, "<thinking>") && strings.Contains(content, "</thinking>") {
		thinkingStart := strings.Index(content, "<thinking>") + len("<thinking>")
		thinkingEnd := strings.Index(content, "</thinking>")
		if thinkingStart < thinkingEnd {
			thinking = strings.TrimSpace(content[thinkingStart:thinkingEnd])
		}
	}

	// 提取<answer>标签内容
	if strings.Contains(content, "<answer>") && strings.Contains(content, "</answer>") {
		answerStart := strings.Index(content, "<answer>") + len("<answer>")
		answerEnd := strings.Index(content, "</answer>")
		if answerStart < answerEnd {
			answer = strings.TrimSpace(content[answerStart:answerEnd])
		}
	}

	// 如果没有找到answer标签，尝试整体作为JSON
	if answer == "" {
		answer = content
	}

	return thinking, answer
}

// cleanJSONResponse 清理JSON响应中的代码块标记
func cleanJSONResponse(response string) string {
	// 移除可能的代码块标记
	if strings.Contains(response, "```json") {
		start := strings.Index(response, "```json") + 7
		end := strings.LastIndex(response, "```")
		if start < end {
			return strings.TrimSpace(response[start:end])
		}
	} else if strings.Contains(response, "```") {
		start := strings.Index(response, "```") + 3
		end := strings.LastIndex(response, "```")
		if start < end {
			return strings.TrimSpace(response[start:end])
		}
	}
	return strings.TrimSpace(response)
}

// StartTravelPlanning 开始规划旅行计划（流式响应）
func StartTravelPlanning(c *gin.Context) {
	startTime := time.Now()
	requestID := generateRandomID(8)
	log.Printf("[%s] 🚀 开始规划旅行计划", requestID)

	var req models.StartPlanningRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 请求参数解析失败: %v", requestID, err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数格式错误: " + err.Error(),
			"data": nil,
		})
		return
	}

	log.Printf("[%s] 📝 会话ID: %s", requestID, req.SessionID)
	log.Printf("[%s] 📄 最终描述长度: %d字符", requestID, len(req.FinalDescription))
	log.Printf("[%s] 🌊 流式响应: %t", requestID, req.EnableStreaming)
	log.Printf("[%s] 🧠 思考模式: %t", requestID, req.EnableThinking)

	// 验证会话是否存在
	session, err := models.GetTravelSessionByID(req.SessionID)
	if err != nil {
		log.Printf("[%s] ❌ 获取会话失败: %v", requestID, err)
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "会话不存在",
			"data": nil,
		})
		return
	}

	log.Printf("[%s] ✅ 会话数据获取成功", requestID)

	// 保存用户最终确认的描述到数据库
	log.Printf("[%s] 💾 保存最终描述到数据库", requestID)
	updateData := map[string]interface{}{
		"final_description": req.FinalDescription,
		"status":            "confirmed",
		"updated_at":        time.Now(),
	}

	if err := models.UpdateTravelSession(req.SessionID, updateData); err != nil {
		log.Printf("[%s] ⚠️ 保存最终描述失败: %v", requestID, err)
		// 不影响主流程，继续执行
	} else {
		log.Printf("[%s] ✅ 最终描述已保存到数据库", requestID)
	}

	// 检查是否启用流式响应
	if req.EnableStreaming {
		startStreamingPlanning(c, req, session, requestID, startTime)
	} else {
		startRegularPlanning(c, req, session, requestID, startTime)
	}
}

// startStreamingPlanning 启动流式规划
func startStreamingPlanning(c *gin.Context, req models.StartPlanningRequest, session *models.TravelSession, requestID string, startTime time.Time) {
	log.Printf("[%s] 🌊 启动流式响应模式", requestID)

	// 设置流式响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 更新数据库状态为planning
	updatePlanningStatus(req.SessionID, "planning", requestID)

	// 创建Gemini客户端
	log.Printf("[%s] 🔧 创建Gemini客户端", requestID)
	geminiClient := gemini.NewClient()
	if geminiClient == nil {
		log.Printf("[%s] ❌ Gemini客户端创建失败", requestID)
		sendStreamingError(c, "AI服务暂时不可用，请稍后重试")
		return
	}
	log.Printf("[%s] ✅ Gemini客户端创建成功", requestID)

	// 构建旅行规划提示词
	prompt := buildTravelPlanningPrompt(req.FinalDescription, session)
	log.Printf("[%s] 🚀 开始调用Gemini API生成旅行计划（真实思考模式）", requestID)

	var planContent string
	var err error

	if req.EnableThinking {
		// 发送开始思考的消息
		sendStreamingData(c, map[string]interface{}{
			"type": "thinking_start",
			"data": map[string]interface{}{
				"message":      "🧠 AI开始深度思考，正在分析您的需求...",
				"session_id":   req.SessionID,
				"user_profile": extractUserProfile(req.FinalDescription),
				"timestamp":    time.Now().Format(time.RFC3339),
			},
		})
		c.Writer.Flush()

		// 使用真实思考功能
		planContent, err = geminiClient.GenerateContentWithThinking(prompt, true, func(step, message, details string, metadata map[string]interface{}) {
			// 实时发送AI的真实思考过程
			log.Printf("[%s] 💭 AI思考步骤: %s - %s", requestID, step, message)
			sendStreamingData(c, map[string]interface{}{
				"type": "ai_thinking",
				"data": map[string]interface{}{
					"step":      step,
					"message":   message,
					"details":   details,
					"metadata":  metadata,
					"timestamp": time.Now().Format(time.RFC3339),
				},
			})
			c.Writer.Flush()
		})
	} else {
		// 不启用思考过程
		planContent, err = geminiClient.GenerateContentSimple(prompt)
	}
	if err != nil {
		log.Printf("[%s] ❌ Gemini API调用失败: %v", requestID, err)
		sendStreamingError(c, "生成旅行计划失败："+err.Error())
		return
	}

	log.Printf("[%s] ✅ Gemini API调用成功", requestID)
	log.Printf("[%s] 📝 生成结果长度: %d字符", requestID, len(planContent))

	// 保存完整计划到数据库
	saveTravelPlan(req.SessionID, planContent, requestID)

	// 发送完整计划
	sendStreamingData(c, map[string]interface{}{
		"type": "plan_complete",
		"data": map[string]interface{}{
			"session_id":        req.SessionID,
			"plan_content":      planContent,
			"plan_title":        "🌟 专属定制旅行计划",
			"generated_at":      time.Now().Format(time.RFC3339),
			"planning_duration": time.Since(startTime).String(),
			"thinking_summary": map[string]interface{}{
				"total_thinking_time": time.Since(startTime).String(),
				"analysis_depth":      "深度分析",
				"key_insights": []string{
					"基于用户最终确认的需求描述",
					"结合目的地特色资源",
					"个性化定制专属方案",
					"注重实用性和可操作性",
				},
				"decision_rationale": "基于用户最终确认的需求描述，制定了符合个人偏好的详细旅行计划，确保每个环节都贴合用户的实际需求。",
			},
		},
	})

	// 更新最终状态
	updatePlanningStatus(req.SessionID, "completed", requestID)

	totalDuration := time.Since(startTime)
	log.Printf("[%s] ✅ 旅行计划生成完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, totalDuration)
}

// startRegularPlanning 启动常规规划（非流式）
func startRegularPlanning(c *gin.Context, req models.StartPlanningRequest, session *models.TravelSession, requestID string, startTime time.Time) {
	log.Printf("[%s] 📋 启动常规响应模式", requestID)

	// 更新数据库状态为planning
	updatePlanningStatus(req.SessionID, "planning", requestID)

	// 创建Gemini客户端
	log.Printf("[%s] 🔧 创建Gemini客户端", requestID)
	geminiClient := gemini.NewClient()
	if geminiClient == nil {
		log.Printf("[%s] ❌ Gemini客户端创建失败", requestID)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "AI服务暂时不可用，请稍后重试",
			"data": nil,
		})
		return
	}
	log.Printf("[%s] ✅ Gemini客户端创建成功", requestID)

	// 构建旅行规划提示词
	prompt := buildTravelPlanningPrompt(req.FinalDescription, session)
	log.Printf("[%s] 🚀 开始调用Gemini API生成旅行计划", requestID)

	// 调用Gemini生成旅行计划
	planContent, err := geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("[%s] ❌ Gemini API调用失败: %v", requestID, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "生成旅行计划失败：" + err.Error(),
			"data": nil,
		})
		return
	}

	log.Printf("[%s] ✅ Gemini API调用成功", requestID)
	log.Printf("[%s] 📝 生成结果长度: %d字符", requestID, len(planContent))

	// 保存完整计划到数据库
	saveTravelPlan(req.SessionID, planContent, requestID)

	// 更新最终状态
	updatePlanningStatus(req.SessionID, "completed", requestID)

	// 构建响应
	response := map[string]interface{}{
		"session_id":        req.SessionID,
		"plan_content":      planContent,
		"plan_title":        "🌟 专属定制旅行计划",
		"generated_at":      time.Now().Format(time.RFC3339),
		"planning_duration": time.Since(startTime).String(),
	}

	totalDuration := time.Since(startTime)
	log.Printf("[%s] ✅ 旅行计划生成完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, totalDuration)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": response,
	})
}

// sendStreamingData 发送流式数据
func sendStreamingData(c *gin.Context, data interface{}) {
	jsonData, _ := json.Marshal(data)
	c.Writer.WriteString("data: " + string(jsonData) + "\n\n")
}

// sendStreamingError 发送流式错误
func sendStreamingError(c *gin.Context, message string) {
	sendStreamingData(c, map[string]interface{}{
		"type": "error",
		"data": map[string]interface{}{
			"message":   message,
			"timestamp": time.Now().Format(time.RFC3339),
		},
	})
	c.Writer.Flush()
}

// extractUserProfile 从最终描述中提取用户画像
func extractUserProfile(finalDescription string) string {
	// 简单的用户画像提取逻辑
	if len(finalDescription) > 100 {
		return "详细需求用户"
	}
	return "简洁需求用户"
}

// updatePlanningStatus 更新规划状态
func updatePlanningStatus(sessionID, status, requestID string) {
	updateData := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	if err := models.UpdateTravelSession(sessionID, updateData); err != nil {
		log.Printf("[%s] ⚠️ 更新状态为%s失败: %v", requestID, status, err)
	} else {
		log.Printf("[%s] ✅ 状态已更新为: %s", requestID, status)
	}
}

// saveTravelPlan 保存旅行计划
func saveTravelPlan(sessionID, planContent, requestID string) {
	updateData := map[string]interface{}{
		"travel_plan": planContent,
		"updated_at":  time.Now(),
	}

	if err := models.UpdateTravelSession(sessionID, updateData); err != nil {
		log.Printf("[%s] ⚠️ 保存旅行计划失败: %v", requestID, err)
	} else {
		log.Printf("[%s] ✅ 旅行计划已保存到数据库", requestID)
	}
}

// buildTravelPlanningPrompt 构建旅行规划提示词
func buildTravelPlanningPrompt(finalDescription string, session *models.TravelSession) string {
	return fmt.Sprintf(`
你是中国顶级的旅行规划专家，精通全国各地的旅游资源。请基于用户最终确认的需求描述制定详细的旅行计划。

用户最终需求描述：
%s

请参考以下中国主流旅游平台的信息来源：
- 携程网：酒店预订、景点门票、当地玩乐、价格参考
- 马蜂窝：旅游攻略、用户评价、实用信息、深度体验
- 去哪儿：价格对比、交通信息、优惠活动
- 大众点评：餐厅推荐、本地生活服务、用户评价
- 小红书：网红景点、拍照攻略、穿搭建议、最新趋势
- 抖音/快手：热门景点、当地特色体验、实时信息

制定计划时请确保包含：

🏨 **住宿安排**
- 推荐具体酒店/民宿名称
- 包含预订平台和价格区间
- 说明选择理由和特色

🍽️ **餐饮规划**  
- 推荐特色餐厅和必吃美食
- 包含具体地址和人均消费
- 提供预订建议和注意事项

🎯 **景点行程**
- 详细的每日行程安排
- 包含门票信息和最佳游览时间
- 提供交通路线和时间预估

🚗 **交通规划**
- 具体的出行方式和路线
- 包含费用预算和预订方式
- 提供时间安排和注意事项

💰 **费用预算**
- 详细的成本分解和总预算
- 包含各项开支的合理分配
- 提供省钱小贴士和优惠信息

📸 **拍照建议**
- 推荐最佳拍照点和时间
- 提供构图建议和穿搭推荐
- 包含网红打卡地和小众景点

🎁 **购物指南**
- 当地特产和纪念品推荐
- 包含购买地点和价格参考
- 提供邮寄和携带建议

⚠️ **实用信息**
- 天气情况和穿衣建议
- 文化习俗和注意事项
- 应急联系方式和安全提醒

请用结构化的格式返回完整的旅行计划，使用适当的emoji图标增强可读性，确保信息实用、详细且可操作。
	`, finalDescription)
}

// min 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// getStringValue 从map中安全获取字符串值
func getStringValue(data map[string]interface{}, key string) string {
	if value, ok := data[key].(string); ok {
		return value
	}
	return ""
}

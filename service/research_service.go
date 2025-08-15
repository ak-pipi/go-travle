package service

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/gemini"
)

// ResearchService 研究服务
type ResearchService struct {
	progressChannels map[string]chan models.ResearchProgress
	mutex            sync.RWMutex
	geminiClient     *gemini.Client
}

// NewResearchService 创建研究服务实例
func NewResearchService() *ResearchService {
	return &ResearchService{
		progressChannels: make(map[string]chan models.ResearchProgress),
		geminiClient:     gemini.NewClient(),
	}
}

// StartResearch 开始研究任务
func (rs *ResearchService) StartResearch(req models.ResearchTaskRequest) (*models.ResearchTaskResponse, error) {
	taskID := fmt.Sprintf("research_task_%d", time.Now().UnixNano())

	// 创建研究任务记录
	task := &models.TravelResearch{
		TaskID:        taskID,
		SessionID:     req.SessionID,
		Status:        "pending",
		ResearchType:  req.ResearchType,
		Progress:      0,
		CurrentStage:  "初始化研究任务",
		DataSources:   "[]", // 初始化为空JSON数组字符串
		RawData:       "{}", // 初始化为空JSON对象字符串
		ProcessedData: "{}", // 初始化为空JSON对象字符串
		StartTime:     time.Now(),
		EstimatedTime: rs.estimateResearchTime(req.ResearchType),
	}

	// 保存到数据库
	if err := models.CreateTravelResearch(task); err != nil {
		return nil, fmt.Errorf("创建研究任务失败: %v", err)
	}

	// 创建进度推送通道
	if req.EnableStreaming {
		rs.mutex.Lock()
		rs.progressChannels[taskID] = make(chan models.ResearchProgress, 100)
		rs.mutex.Unlock()
	}

	// 异步执行研究任务
	go rs.executeResearchTask(task, req)

	return &models.ResearchTaskResponse{
		TaskID:        taskID,
		SessionID:     req.SessionID,
		Status:        "pending",
		EstimatedTime: task.EstimatedTime,
		Message:       "研究任务已创建，正在启动深度调研...",
		ProgressURL:   fmt.Sprintf("/api/v1/research/%s/progress", taskID),
		CreatedAt:     time.Now(),
	}, nil
}

// executeResearchTask 执行研究任务
func (rs *ResearchService) executeResearchTask(task *models.TravelResearch, req models.ResearchTaskRequest) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("❌ 研究任务执行异常: %v", r)
			rs.updateTaskStatus(task.TaskID, "failed", fmt.Sprintf("任务执行异常: %v", r))
		}
	}()

	log.Printf("🚀 开始执行研究任务: %s", task.TaskID)

	// 更新状态为运行中
	rs.updateTaskStatus(task.TaskID, "running", "正在深度调研目的地信息...")
	rs.sendProgress(task.TaskID, models.ResearchProgress{
		TaskID:    task.TaskID,
		SessionID: task.SessionID,
		EventType: "STAGE_CHANGE",
		Progress:  10,
		Stage:     "开始深度调研",
		Message:   "🔍 AI正在分析您的需求，准备开始深度调研...",
		Sources:   []string{},
		Timestamp: time.Now(),
	})

	// 根据研究类型执行不同的研究策略
	switch req.ResearchType {
	case "all":
		rs.executeComprehensiveResearch(task, req)
	case "destinations":
		rs.executeDestinationResearch(task, req)
	case "attractions":
		rs.executeAttractionResearch(task, req)
	case "hotels":
		rs.executeHotelResearch(task, req)
	case "restaurants":
		rs.executeRestaurantResearch(task, req)
	case "transport":
		rs.executeTransportResearch(task, req)
	default:
		rs.executeComprehensiveResearch(task, req)
	}

	// 完成研究
	rs.finalizeResearch(task)
}

// executeComprehensiveResearch 执行综合研究
func (rs *ResearchService) executeComprehensiveResearch(task *models.TravelResearch, req models.ResearchTaskRequest) {
	stages := []struct {
		name     string
		progress int
		sources  []string
		action   func() map[string]interface{}
	}{
		{
			name:     "目的地基础信息收集",
			progress: 20,
			sources:  []string{"马蜂窝", "携程"},
			action:   func() map[string]interface{} { return rs.collectDestinationInfo(task, req) },
		},
		{
			name:     "景点与体验调研",
			progress: 40,
			sources:  []string{"抖音", "小红书", "大众点评"},
			action:   func() map[string]interface{} { return rs.collectAttractionInfo(task, req) },
		},
		{
			name:     "住宿与餐饮分析",
			progress: 60,
			sources:  []string{"携程", "美团", "去哪儿"},
			action:   func() map[string]interface{} { return rs.collectAccommodationInfo(task, req) },
		},
		{
			name:     "交通与行程优化",
			progress: 80,
			sources:  []string{"高德地图", "12306"},
			action:   func() map[string]interface{} { return rs.collectTransportInfo(task, req) },
		},
		{
			name:     "AI智能分析与个性化推荐",
			progress: 95,
			sources:  []string{"Gemini AI"},
			action:   func() map[string]interface{} { return rs.performAIAnalysis(task, req) },
		},
	}

	allData := make(map[string]interface{})

	for _, stage := range stages {
		rs.sendProgress(task.TaskID, models.ResearchProgress{
			TaskID:    task.TaskID,
			SessionID: task.SessionID,
			EventType: "STAGE_CHANGE",
			Progress:  stage.progress,
			Stage:     stage.name,
			Message:   fmt.Sprintf("🔍 正在%s...", stage.name),
			Sources:   stage.sources,
			Timestamp: time.Now(),
		})

		// 模拟数据收集过程
		stageData := stage.action()
		allData[stage.name] = stageData

		// 发送阶段性结果
		rs.sendProgress(task.TaskID, models.ResearchProgress{
			TaskID:    task.TaskID,
			SessionID: task.SessionID,
			EventType: "DATA_FOUND",
			Progress:  stage.progress,
			Stage:     stage.name,
			Message:   fmt.Sprintf("✅ %s完成", stage.name),
			Sources:   stage.sources,
			Data:      stageData,
			Timestamp: time.Now(),
		})

		// 模拟处理时间
		time.Sleep(2 * time.Second)
	}

	// 保存研究数据
	dataJSON, _ := json.Marshal(allData)
	rs.updateTaskData(task.TaskID, string(dataJSON))
}

// collectDestinationInfo 收集目的地信息
func (rs *ResearchService) collectDestinationInfo(task *models.TravelResearch, req models.ResearchTaskRequest) map[string]interface{} {
	// 这里应该调用实际的第三方API
	// 目前返回模拟数据
	return map[string]interface{}{
		"destination_overview": "目的地概况信息",
		"climate_info":         "气候和天气信息",
		"cultural_background":  "文化背景介绍",
		"local_customs":        "当地风俗习惯",
		"best_travel_time":     "最佳旅行时间",
		"safety_tips":          "安全注意事项",
	}
}

// collectAttractionInfo 收集景点信息
func (rs *ResearchService) collectAttractionInfo(task *models.TravelResearch, req models.ResearchTaskRequest) map[string]interface{} {
	return map[string]interface{}{
		"top_attractions": []map[string]interface{}{
			{
				"name":        "热门景点1",
				"rating":      4.8,
				"description": "景点详细描述",
				"tips":        "游玩建议",
				"photo_spots": "最佳拍照点",
			},
		},
		"hidden_gems":     "小众景点推荐",
		"cultural_sites":  "文化景点",
		"natural_scenery": "自然风光",
		"photo_locations": "网红打卡地",
	}
}

// collectAccommodationInfo 收集住宿餐饮信息
func (rs *ResearchService) collectAccommodationInfo(task *models.TravelResearch, req models.ResearchTaskRequest) map[string]interface{} {
	return map[string]interface{}{
		"recommended_hotels": []map[string]interface{}{
			{
				"name":         "推荐酒店1",
				"type":         "特色民宿",
				"price_range":  "300-500元/晚",
				"location":     "古城核心区",
				"features":     "白族传统建筑风格",
				"booking_tips": "提前预订享优惠",
			},
		},
		"local_cuisine": []map[string]interface{}{
			{
				"dish_name":   "特色菜品1",
				"restaurant":  "推荐餐厅",
				"price":       "人均80元",
				"description": "菜品介绍",
				"location":    "餐厅位置",
			},
		},
		"food_streets": "美食街推荐",
		"dining_tips":  "用餐建议",
	}
}

// collectTransportInfo 收集交通信息
func (rs *ResearchService) collectTransportInfo(task *models.TravelResearch, req models.ResearchTaskRequest) map[string]interface{} {
	return map[string]interface{}{
		"transport_options": []map[string]interface{}{
			{
				"type":         "高铁",
				"route":        "北京 → 大理",
				"duration":     "12小时",
				"price_range":  "600-1200元",
				"booking_tips": "提前30天购票",
			},
		},
		"local_transport": "当地交通方式",
		"route_planning":  "路线规划建议",
		"cost_estimation": "交通费用预估",
	}
}

// performAIAnalysis 执行AI分析
func (rs *ResearchService) performAIAnalysis(task *models.TravelResearch, req models.ResearchTaskRequest) map[string]interface{} {
	if rs.geminiClient == nil {
		return map[string]interface{}{
			"analysis_result": "AI分析服务暂时不可用",
		}
	}

	// 获取会话信息
	session, err := models.GetTravelSessionByID(req.SessionID)
	if err != nil {
		return map[string]interface{}{
			"analysis_result": "无法获取用户需求信息",
		}
	}

	// 构建AI分析提示词
	analysisPrompt := fmt.Sprintf(`
作为专业的旅行规划师，请基于以下用户需求进行深度分析：

用户原始需求：%s
最终确认描述：%s

请从以下维度提供个性化分析：
1. 用户旅行偏好分析
2. 目的地匹配度评估  
3. 行程节奏建议
4. 特色体验推荐
5. 预算优化建议
6. 风险提示与注意事项

请以JSON格式返回分析结果。
`, session.UserInput, session.FinalDescription)

	result, err := rs.geminiClient.GenerateContentSimple(analysisPrompt)
	if err != nil {
		log.Printf("❌ AI分析失败: %v", err)
		return map[string]interface{}{
			"analysis_result": "AI分析过程中遇到问题，但已收集到丰富的目的地信息",
			"error":           err.Error(),
		}
	}

	return map[string]interface{}{
		"ai_analysis":      result,
		"analysis_quality": "high",
		"personalization":  "detailed",
	}
}

// 其他研究类型的具体实现方法...
func (rs *ResearchService) executeDestinationResearch(task *models.TravelResearch, req models.ResearchTaskRequest) {
	// 目的地专项研究
}

func (rs *ResearchService) executeAttractionResearch(task *models.TravelResearch, req models.ResearchTaskRequest) {
	// 景点专项研究
}

func (rs *ResearchService) executeHotelResearch(task *models.TravelResearch, req models.ResearchTaskRequest) {
	// 住宿专项研究
}

func (rs *ResearchService) executeRestaurantResearch(task *models.TravelResearch, req models.ResearchTaskRequest) {
	// 餐饮专项研究
}

func (rs *ResearchService) executeTransportResearch(task *models.TravelResearch, req models.ResearchTaskRequest) {
	// 交通专项研究
}

// finalizeResearch 完成研究
func (rs *ResearchService) finalizeResearch(task *models.TravelResearch) {
	endTime := time.Now()
	rs.updateTaskStatus(task.TaskID, "completed", "深度研究已完成")

	// 更新结束时间
	models.UpdateTravelResearch(task.TaskID, map[string]interface{}{
		"end_time": endTime,
		"progress": 100,
	})

	// 发送完成消息
	rs.sendProgress(task.TaskID, models.ResearchProgress{
		TaskID:    task.TaskID,
		SessionID: task.SessionID,
		EventType: "COMPLETED",
		Progress:  100,
		Stage:     "研究完成",
		Message:   "🎉 深度研究已完成，已为您收集到丰富的目的地信息！",
		Sources:   []string{"综合分析"},
		Timestamp: time.Now(),
	})

	// 关闭进度通道
	rs.mutex.Lock()
	if ch, exists := rs.progressChannels[task.TaskID]; exists {
		close(ch)
		delete(rs.progressChannels, task.TaskID)
	}
	rs.mutex.Unlock()

	log.Printf("✅ 研究任务完成: %s", task.TaskID)
}

// sendProgress 发送进度更新
func (rs *ResearchService) sendProgress(taskID string, progress models.ResearchProgress) {
	rs.mutex.RLock()
	ch, exists := rs.progressChannels[taskID]
	rs.mutex.RUnlock()

	if exists {
		select {
		case ch <- progress:
		default:
			log.Printf("⚠️ 进度通道已满，跳过消息: %s", taskID)
		}
	}
}

// GetProgressChannel 获取进度推送通道
func (rs *ResearchService) GetProgressChannel(taskID string) (chan models.ResearchProgress, bool) {
	rs.mutex.RLock()
	defer rs.mutex.RUnlock()
	ch, exists := rs.progressChannels[taskID]
	return ch, exists
}

// updateTaskStatus 更新任务状态
func (rs *ResearchService) updateTaskStatus(taskID, status, stage string) {
	models.UpdateTravelResearch(taskID, map[string]interface{}{
		"status":        status,
		"current_stage": stage,
		"updated_at":    time.Now(),
	})
}

// updateTaskData 更新任务数据
func (rs *ResearchService) updateTaskData(taskID, data string) {
	models.UpdateTravelResearch(taskID, map[string]interface{}{
		"processed_data": data,
		"updated_at":     time.Now(),
	})
}

// estimateResearchTime 估算研究时间
func (rs *ResearchService) estimateResearchTime(researchType string) int {
	switch researchType {
	case "all":
		return 120 // 2分钟
	case "destinations":
		return 60 // 1分钟
	case "attractions":
		return 45
	case "hotels":
		return 30
	case "restaurants":
		return 30
	case "transport":
		return 45
	default:
		return 90
	}
}

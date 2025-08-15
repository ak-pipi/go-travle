package v1

import (
	"net/http"
	"time"

	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"

	"github.com/gin-gonic/gin"
)

// @Summary 演示深度旅行计划完整工作流
// @Description 演示AI深度定制旅行计划的完整功能，包括需求分析、交互问答、深度研究、报告生成
// @Accept json
// @Produce json
// @Param user_input body string true "用户旅行需求描述"
// @Success 200 {object} app.Response
// @Router /api/v1/demo/deep-travel-workflow [post]
func DemoDeepTravelWorkflow(c *gin.Context) {
	appG := app.Gin{C: c}

	var req struct {
		UserInput string `json:"user_input" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	planID := "demo_deep_plan_12345"

	// 模拟完整的深度旅行计划工作流
	workflow := map[string]interface{}{
		"plan_id":    planID,
		"user_input": req.UserInput,
		"created_at": time.Now().Format(time.RFC3339),

		// 阶段1：需求分析
		"stage_1_requirement_analysis": map[string]interface{}{
			"status": "completed",
			"extracted_requirements": map[string]interface{}{
				"destination":              "日本",
				"duration":                 "7天",
				"budget":                   "15000元",
				"group_type":               "情侣",
				"travel_style":             "浪漫",
				"interests":                []string{"温泉体验", "美食", "赏樱", "文化体验"},
				"accommodation_preference": "传统日式旅馆",
				"travel_type":              "休闲度假",
			},
			"ai_insights": "🌸 日本情侣之旅非常浪漫！特别推荐体验温泉、品尝怀石料理，春季还可以一起赏樱花。您对温泉体验、美食、赏樱、文化体验特别感兴趣，我会重点为您推荐相关的体验和地点。基于您15000元的预算和7天的行程，我会为您平衡体验质量和性价比。",
		},

		// 阶段2：智能交互问答
		"stage_2_interaction": map[string]interface{}{
			"status":              "completed",
			"questions_generated": 3,
			"questions": []map[string]interface{}{
				{
					"id":          "accommodation_preference",
					"question":    "您更偏好什么类型的住宿？",
					"type":        "single_choice",
					"options":     []string{"舒适酒店", "精品民宿", "奢华度假村", "经济实惠"},
					"user_answer": "精品民宿",
				},
				{
					"id":          "dining_style",
					"question":    "您希望体验哪些美食？",
					"type":        "multiple_choice",
					"options":     []string{"地道当地菜", "街头小食", "高档餐厅", "素食选择"},
					"user_answer": []string{"地道当地菜", "高档餐厅"},
				},
				{
					"id":          "activity_pace",
					"question":    "您希望的行程节奏是？",
					"type":        "single_choice",
					"options":     []string{"轻松悠闲", "适中平衡", "紧凑充实"},
					"user_answer": "轻松悠闲",
				},
			},
			"requirements_summary": "基于您的需求分析和交互回答，我们已经收集到足够的信息来为您定制专属的旅行计划。准备开始深度研究阶段。",
		},

		// 阶段3：深度研究
		"stage_3_deep_research": map[string]interface{}{
			"status":            "completed",
			"research_duration": "2分钟",
			"data_sources":      []string{"马蜂窝", "携程", "抖音", "小红书", "大众点评", "Gemini AI"},
			"research_results": map[string]interface{}{
				"destinations": map[string]interface{}{
					"primary_destinations": []string{"东京", "京都", "箱根"},
					"cultural_sites":       []string{"清水寺", "金阁寺", "浅草寺"},
					"hot_springs":          []string{"箱根温泉", "河口湖温泉", "修善寺温泉"},
				},
				"accommodations": []map[string]interface{}{
					{
						"name":     "箱根传统日式旅馆",
						"type":     "日式旅馆",
						"price":    "800-1200元/晚",
						"features": "私人温泉、怀石料理、传统和室",
						"rating":   4.8,
					},
					{
						"name":     "京都町屋民宿",
						"type":     "传统民宿",
						"price":    "600-900元/晚",
						"features": "古典建筑、茶道体验、庭院景观",
						"rating":   4.6,
					},
				},
				"dining": []map[string]interface{}{
					{
						"name":      "银座怀石料理",
						"type":      "高档餐厅",
						"specialty": "传统怀石料理",
						"price":     "人均500-800元",
						"rating":    4.9,
					},
					{
						"name":      "筑地市场",
						"type":      "海鲜市场",
						"specialty": "新鲜海鲜、寿司",
						"price":     "人均200-400元",
						"rating":    4.7,
					},
				},
				"activities": []map[string]interface{}{
					{
						"name":       "樱花季赏樱",
						"location":   "上野公园、新宿御苑",
						"best_time":  "3-5月",
						"experience": "浪漫樱花观赏、野餐",
					},
					{
						"name":       "温泉体验",
						"location":   "箱根、河口湖",
						"experience": "私人温泉、放松身心",
					},
				},
				"ai_analysis": "基于深度研究，为您的7天日本之旅推荐经典的东京-箱根-京都路线，完美融合现代都市、自然温泉和传统文化体验。",
			},
		},

		// 阶段4：个性化报告生成
		"stage_4_report_generation": map[string]interface{}{
			"status":         "completed",
			"report_type":    "detailed_itinerary",
			"template_style": "elegant",
			"report_preview": map[string]interface{}{
				"title": "🌸 日本7天浪漫之旅 - 专属定制计划",
				"sections": []string{
					"行程总览",
					"每日详细安排",
					"住宿推荐",
					"美食指南",
					"温泉体验攻略",
					"赏樱最佳地点",
					"交通指南",
					"预算明细",
					"实用贴士",
					"紧急联系信息",
				},
				"highlights": []string{
					"🏨 精选3家传统日式旅馆，体验正宗和式服务",
					"♨️ 私人温泉体验，享受浪漫双人时光",
					"🌸 最佳赏樱地点推荐，捕捉春日美景",
					"🍱 怀石料理与街头美食完美结合",
					"🚄 新干线+当地交通无缝衔接",
					"💰 15000元预算精准分配，性价比最优",
				},
			},
			"estimated_savings": "相比自由行，为您节省30%的规划时间和15%的费用",
		},

		// 总体状态
		"overall_status":               "completed",
		"completion_time":              time.Now().Add(10 * time.Minute).Format(time.RFC3339),
		"personalization_score":        95,
		"user_satisfaction_prediction": 4.8,

		// 后续服务
		"next_services": []map[string]interface{}{
			{
				"service":     "实时行程调整",
				"description": "旅行期间根据天气、突发情况智能调整行程",
				"available":   true,
			},
			{
				"service":     "24/7客服支持",
				"description": "旅行期间提供紧急帮助和咨询服务",
				"available":   true,
			},
			{
				"service":     "行程分享",
				"description": "生成精美的行程分享页面，与朋友分享",
				"available":   true,
			},
		},

		// API接口信息
		"api_workflow": map[string]interface{}{
			"step_1":  "POST /api/v1/deep-travel/init - 初始化深度计划",
			"step_2":  "POST /api/v1/deep-travel/interact - 处理用户交互",
			"step_3":  "POST /api/v1/deep-travel/research - 启动深度研究",
			"step_4":  "POST /api/v1/deep-travel/report - 生成专属报告",
			"monitor": "GET /api/v1/deep-travel/{plan_id}/status - 监控进度",
		},
	}

	appG.Response(http.StatusOK, e.SUCCESS, workflow)
}

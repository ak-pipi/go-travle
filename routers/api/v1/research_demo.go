package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// DemoResearchSummary 演示研究总结的完整数据结构
func DemoResearchSummary(c *gin.Context) {
	// 模拟完整的研究总结数据，展示前端需要的所有字段
	demoData := map[string]interface{}{
		"title":           "杭州家庭文化之旅 - 研究结果",
		"destination":     "杭州",
		"research_type":   "深度研究",
		"completion_time": "2025-08-07 16:23:01",
		"total_stages":    7,
		"sections": []map[string]interface{}{
			{
				"stage_name": "目的地分析",
				"icon":       "🌍",
				"content": []map[string]interface{}{
					{
						"type":        "info_card",
						"title":       "特色",
						"description": "杭州以'西湖文化景观'世界遗产为核心，拥有丰富的文化古迹、茶文化和江南水乡风情。",
						"highlight":   true,
					},
					{
						"type":        "info_card",
						"title":       "最佳旅游时间",
						"description": "3-5月（春季）和9-11月（秋季），气候温和，景色宜人，适合户外活动。",
						"highlight":   true,
					},
					{
						"type":  "recommendation_list",
						"title": "推荐活动",
						"items": []string{
							"西湖游船（避开周末人流高峰）",
							"中国茶叶博物馆（亲子茶艺体验）",
							"南宋御街（文化街区步行游览）",
							"灵隐寺景区（上午人少，适合老人祈福）",
						},
					},
					{
						"type":  "cost_breakdown",
						"title": "费用参考",
						"details": map[string]interface{}{
							"住宿": "四星级酒店约600-1000元/晚",
							"餐饮": "正餐人均80-150元，小吃人均30-50元",
							"交通": "包车约500-800元/天",
							"门票": "灵隐寺45元+30元，西湖游船50-100元/人",
						},
					},
				},
			},
			{
				"stage_name": "景点调研",
				"icon":       "🏛️",
				"content": []map[string]interface{}{
					{
						"type":        "ticket_pricing",
						"title":       "主要景点门票价格及优惠政策（2025年最新）",
						"description": "以下景点门票实行淡旺季差异化定价，门票已包含观光车费用，无需额外购买（部分独立景点需单独购票）。以下是详细信息：",
						"sections": []map[string]interface{}{
							{
								"subtitle": "一、基础票价",
								"content": map[string]interface{}{
									"type":    "price_table",
									"headers": []string{"时段", "门票价格", "观光车价格", "总价"},
									"rows": []map[string]interface{}{
										{
											"period":  "旺季（4月1日-11月15日）",
											"ticket":  "169元/人",
											"shuttle": "90元/人",
											"total":   "259元/人",
										},
										{
											"period":  "淡季（11月16日-次年3月31日）",
											"ticket":  "80元/人",
											"shuttle": "80元/人",
											"total":   "160元/人",
										},
									},
								},
							},
							{
								"subtitle": "二、优惠政策",
								"content": map[string]interface{}{
									"type": "discount_policy",
									"policies": []map[string]interface{}{
										{
											"title":        "学生优惠",
											"target_group": "7-18周岁未成年人（凭身份证）、全日制大学本科及以下学历学生（凭学生证）",
											"discount_details": map[string]interface{}{
												"旺季": "门票95元+观光车90元=185元/人",
												"淡季": "门票40元+观光车80元=120元/人",
											},
										},
										{
											"title":        "老年人优惠",
											"target_group": "60-69周岁老年人（凭身份证）",
											"discount_details": map[string]interface{}{
												"旺季": "门票95元+观光车90元=185元/人",
												"淡季": "门票40元+观光车80元=120元/人",
											},
										},
										{
											"title":        "免票政策",
											"target_group": "70周岁以上老年人、6周岁以下儿童、残疾人、现役军人",
											"discount_details": map[string]interface{}{
												"门票":  "免费",
												"观光车": "仍需购买（旺季90元，淡季80元）",
											},
										},
									},
								},
							},
							{
								"subtitle": "三、购票须知",
								"content": map[string]interface{}{
									"type": "notice_list",
									"items": []string{
										"景区实行实名制购票，请携带有效身份证件",
										"建议提前1-3天网上预订，旺季期间可能限流",
										"观光车票当日有效，请妥善保管",
										"学生票需现场验证学生证，请确保证件有效",
									},
								},
							},
						},
					},
				},
			},
			{
				"stage_name": "住宿研究",
				"icon":       "🏨",
				"content": []map[string]interface{}{
					{
						"type":        "text_content",
						"description": "根据家庭出行需求，推荐以下住宿选择：经济型酒店适合预算有限的家庭，三星级酒店提供舒适的住宿环境，五星级酒店为追求品质的家庭提供优质服务。",
					},
					{
						"type":        "cost_info",
						"title":       "价格参考",
						"description": "200-400元/晚",
						"icon":        "🏨",
					},
				},
			},
			{
				"stage_name": "餐饮探索",
				"icon":       "🍽️",
				"content": []map[string]interface{}{
					{
						"type":        "text_content",
						"description": "杭州菜以清淡著称，适合老人和孩子。推荐楼外楼、知味观等老字号餐厅，以及河坊街的小吃。",
					},
					{
						"type":        "cost_info",
						"title":       "价格参考",
						"description": "50-150元/餐",
						"icon":        "🍽️",
					},
				},
			},
		},
		"comprehensive_analysis": map[string]interface{}{
			"title":       "综合分析与建议",
			"destination": "杭州",
			"duration":    "3天",
			"travel_type": "家庭",
			"highlights": []string{
				"西湖游船体验",
				"灵隐寺文化之旅",
				"中国茶叶博物馆亲子活动",
				"南宋御街历史文化体验",
				"杭帮菜美食品尝",
			},
			"suggestions": []string{
				"建议选择工作日出行，避开周末人流高峰",
				"老人可携带轻便折叠凳，景区休息区有限",
				"杭帮菜偏甜，点餐时可要求少油少糖",
				"4月采茶季可安排龙井村体验，需提前预约",
				"包车出行更适合带老人孩子的家庭",
				"住宿建议选择西湖周边，交通便利",
				"准备雨具，杭州春季多雨",
				"关注景区开放时间，合理安排行程",
			},
			"budget_estimate": map[string]interface{}{
				"total_per_person": "1500-2500元/人",
				"breakdown": map[string]string{
					"住宿": "30%",
					"餐饮": "25%",
					"交通": "25%",
					"景点": "15%",
					"其他": "5%",
				},
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "研究总结演示数据",
		"data": demoData,
	})
}

// DemoResearchProgress 演示研究进度的实时展示
func DemoResearchProgress(c *gin.Context) {
	// 模拟研究进度数据
	progressData := map[string]interface{}{
		"plan_id":         "demo_plan_123",
		"status":          "researching",
		"research_status": "running",
		"current_stage":   "景点调研",
		"progress":        60,
		"estimated_time":  "还需2分钟",
		"completed_stages": []map[string]interface{}{
			{
				"stage_name":      "目的地分析",
				"icon":            "🌍",
				"status":          "completed",
				"completion_time": "2025-08-07 16:20:30",
				"summary":         "已完成杭州目的地特色分析，包括文化背景、最佳旅游时间等",
			},
			{
				"stage_name":      "住宿研究",
				"icon":            "🏨",
				"status":          "completed",
				"completion_time": "2025-08-07 16:21:15",
				"summary":         "已收集不同价位住宿选项，包括位置、价格、设施信息",
			},
		},
		"current_stage_detail": map[string]interface{}{
			"stage_name": "景点调研",
			"icon":       "🏛️",
			"status":     "running",
			"progress":   75,
			"message":    "正在分析景点门票价格和优惠政策...",
			"sub_tasks": []map[string]interface{}{
				{
					"task":   "收集门票信息",
					"status": "completed",
				},
				{
					"task":   "分析优惠政策",
					"status": "running",
				},
				{
					"task":   "整理购票须知",
					"status": "pending",
				},
			},
		},
		"next_stages": []string{
			"餐饮探索",
			"交通规划",
			"AI分析",
			"数据整理",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "研究进度演示数据",
		"data": progressData,
	})
}

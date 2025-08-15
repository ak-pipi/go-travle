package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"go-gin-example/models"
	"go-gin-example/pkg/ai"
	"go-gin-example/pkg/setting"
	"go-gin-example/pkg/tavily"
)

// TavilyResearchService performs Tavily-powered research
type TavilyResearchService struct {
	aiService ai.AIService
	client    *tavily.Client
}

func NewTavilyResearchService(aiService ai.AIService) (*TavilyResearchService, error) {
	client, err := tavily.NewClientFromSetting(setting.TavilySetting.TavilyKey)
	if err != nil {
		return nil, err
	}
	return &TavilyResearchService{aiService: aiService, client: client}, nil
}

// SummarizeRequirements takes plan.FinalRequirements or ExtractedRequirements and produces a concise query
func (trs *TavilyResearchService) SummarizeRequirements(plan *models.DeepTravelPlan) (string, error) {
	// prefer FinalRequirements else ExtractedRequirements else UserInput
	var base string
	if strings.TrimSpace(plan.FinalRequirements) != "" {
		base = plan.FinalRequirements
	} else if strings.TrimSpace(plan.ExtractedRequirements) != "" {
		base = plan.ExtractedRequirements
	} else {
		base = plan.UserInput
	}
	// if JSON, keep short
	var tmp map[string]interface{}
	if json.Unmarshal([]byte(base), &tmp) == nil {
		// try to build a short summary
		dest, _ := tmp["destination"].(string)
		dur, _ := tmp["duration"].(string)
		budget, _ := tmp["budget"].(string)
		group, _ := tmp["group_type"].(string)
		interests, _ := tmp["interests"].([]interface{})
		var interestStr string
		if len(interests) > 0 {
			parts := make([]string, 0, len(interests))
			for _, it := range interests {
				if s, ok := it.(string); ok {
					parts = append(parts, s)
				}
			}
			interestStr = strings.Join(parts, "、")
		}
		return strings.TrimSpace(fmt.Sprintf("%s %s 预算%s %s %s", dest, dur, budget, group, interestStr)), nil
	}
	// else call LLM for a one-line summary
	if trs.aiService == nil {
		return base, nil
	}
	prompt := fmt.Sprintf("请将以下旅行需求压缩为适合搜索的短语（20字以内，中文）：\n\n%s", base)
	ctx := context.Background()
	q, err := trs.aiService.GenerateText(ctx, prompt)
	if err != nil {
		return base, nil
	}
	return strings.TrimSpace(q), nil
}

var researchDomains = []string{
	"xiaohongshu.com", // 小红书
	"mafengwo.cn",     // 马蜂窝
	"ctrip.com",       // 携程
	"douyin.com",      // 抖音
	"weibo.com",       // 新浪微博
	"toutiao.com",     // 今日头条
	"kuaishou.com",    // 快手
	"tuniu.com",       // 途牛
}

// DoResearch executes Tavily searches across the configured domains
func (trs *TavilyResearchService) DoResearch(query string) (string, error) {
	siteToResults := map[string][]tavily.Result{}
	for _, d := range researchDomains {
		res, err := trs.client.SearchSite(query, d, 5)
		if err != nil {
			// skip single site errors to be robust
			continue
		}
		siteToResults[d] = res
	}
	md := tavily.BuildMarkdown(query, siteToResults)
	return md, nil
}

// ResearchAndCompose runs multi-dimensional Tavily search then composes full markdown
func (trs *TavilyResearchService) ResearchAndCompose(plan *models.DeepTravelPlan, query string) (string, error) {
	// 1) Thinking: explain brief reasoning with task breakdown
	thinking := trs.BuildThinkingMarkdown(plan, query)

	// 2) Multi-dimensional search process
	tasks, allResults, taskMarkdowns := trs.CollectMultiDimensionResults(plan, query)

	log.Printf("🔍 AI生成了 %d 个研究任务", len(tasks))
	for i, task := range tasks {
		log.Printf("📋 任务%d: %s - %s", i+1, task.Name, task.Description)
	}

	// 3) Combine all task markdowns
	var searchParts []string
	searchParts = append(searchParts, "# 🔎 多维度研究结果")
	for _, task := range tasks {
		if md, exists := taskMarkdowns[task.Name]; exists {
			searchParts = append(searchParts, md)
		}
	}
	searchMD := strings.Join(searchParts, "\n\n")

	// 4) Aggregate all results for final plan
	combinedResults := make(map[string][]tavily.Result)
	for _, taskResults := range allResults {
		for domain, results := range taskResults {
			combinedResults[domain] = append(combinedResults[domain], results...)
		}
	}

	// 5) Final plan text using AI over aggregated snippets
	finalPlan := trs.buildPlanFromResults(plan, query, combinedResults)

	// Combine all parts
	combined := fmt.Sprintf("%s\n\n%s\n\n%s", thinking, searchMD, finalPlan)
	return combined, nil
}

func (trs *TavilyResearchService) buildPlanFromResults(plan *models.DeepTravelPlan, query string, siteToResults map[string][]tavily.Result) string {
	// Flatten results into brief snippets for prompt
	var lines []string
	for site, items := range siteToResults {
		count := 0
		for _, r := range items {
			if count >= 3 {
				break
			}
			snippet := r.Content
			if len(snippet) > 200 {
				snippet = snippet[:200] + "..."
			}
			lines = append(lines, fmt.Sprintf("[%s] %s - %s", site, r.Title, snippet))
			count++
		}
	}
	data := strings.Join(lines, "\n")

	// If no AI available, fallback to outline
	if trs.aiService == nil || data == "" {
		return fmt.Sprintf("### 最终计划（简版）\n- 目的地：从需求/检索中解析：%s\n- 行程：结合检索结果与用户偏好生成（请在后续步骤用AI完善）\n", query)
	}

	prompt := fmt.Sprintf(`你是一位专业中文旅行规划师。基于以下三个部分生成最终的旅行计划（Markdown）：
1) 用户需求摘要：%s
2) 检索短语：%s
3) 检索证据（按行提供，可能不完整）：
%s

要求：
- 输出Markdown
- 包含：行程概览、每日行程、必看景点、餐饮与住宿建议、交通衔接、预算建议、注意事项
- 用简洁项目符号+表格呈现，条理清晰，可直接给用户查看
- 避免虚构，尽量参考证据，如不确定请标注“待确认”
`, safePlanSummary(plan), query, data)

	ctx := context.Background()
	text, err := trs.aiService.GenerateText(ctx, prompt)
	if err != nil {
		return "### 最终计划\n生成失败，请稍后重试。"
	}
	// Ensure starts with a heading for consistency
	if !strings.HasPrefix(strings.TrimSpace(text), "#") {
		text = "### 最终计划\n\n" + strings.TrimSpace(text)
	}
	return text
}

func safePlanSummary(plan *models.DeepTravelPlan) string {
	// Prefer FinalRequirements (may be plain or JSON)
	if s := strings.TrimSpace(plan.FinalRequirements); s != "" {
		return s
	}
	if s := strings.TrimSpace(plan.ExtractedRequirements); s != "" {
		return s
	}
	return plan.UserInput
}

// ResearchTask represents a search subtask
type ResearchTask struct {
	Name        string
	Description string
	Query       string
	Keywords    []string
}

// BuildThinkingMarkdown returns a short reasoning markdown for streaming
func (trs *TavilyResearchService) BuildThinkingMarkdown(plan *models.DeepTravelPlan, query string) string {
	tasks := trs.generateResearchTasks(plan, query)
	taskList := ""
	for i, task := range tasks {
		taskList += fmt.Sprintf("   %d. **%s**: %s\n", i+1, task.Name, task.Description)
	}

	return fmt.Sprintf("### 思考过程\n- 基于用户需求（PlanID: %s）分解为 %d 个研究任务\n- 每个任务将在多平台（小红书/马蜂窝/携程/抖音/微博/头条/快手/途牛）进行专项检索\n\n**研究任务分解：**\n%s\n- 通过分维度深度搜索，聚合高质量结果生成可执行计划\n\n", plan.PlanID, len(tasks), taskList)
}

// generateResearchTasks creates multiple research dimensions based on travel plan using AI
func (trs *TavilyResearchService) generateResearchTasks(plan *models.DeepTravelPlan, baseQuery string) []ResearchTask {
	// Construct travel context for AI
	travelContext := ""
	if plan != nil {
		if plan.FinalRequirements != "" {
			travelContext = plan.FinalRequirements
		} else if plan.UserInput != "" {
			travelContext = plan.UserInput
		}
	}

	if travelContext == "" {
		travelContext = baseQuery
	}

	// Use AI to generate customized research tasks
	tasks, err := trs.generateTasksWithAI(travelContext)
	if err != nil {
		log.Printf("❌ AI生成研究任务失败: %v，使用默认任务", err)
		return trs.generateDefaultTasks(travelContext)
	}

	return tasks
}

// generateTasksWithAI uses AI to create customized research tasks
func (trs *TavilyResearchService) generateTasksWithAI(travelContext string) ([]ResearchTask, error) {
	prompt := fmt.Sprintf(`基于以下旅行需求，请生成4-6个定制化的研究任务，每个任务针对旅行的不同维度进行深度搜索。

旅行需求：
%s

请以JSON格式返回研究任务列表，每个任务包含：
- name: 任务名称（简洁明了）
- description: 任务描述（说明搜索目标和策略）
- query: 搜索关键词（适合中文旅游平台搜索）
- keywords: 相关关键词数组

示例格式：
{
  "tasks": [
    {
      "name": "目的地概况",
      "description": "搜索目的地基本信息、交通方式、最佳旅行时间",
      "query": "北海道 旅游攻略 交通 最佳时间",
      "keywords": ["攻略", "交通", "时间"]
    }
  ]
}

注意：
1. 根据用户的具体需求定制任务（如滑雪、美食、温泉等）
2. 搜索词要符合中文用户在小红书、马蜂窝等平台的搜索习惯
3. 任务数量控制在4-6个，确保覆盖全面但不冗余
4. 只返回JSON，不要其他文字`, travelContext)

	ctx := context.Background()
	response, err := trs.aiService.GenerateStructuredResponse(ctx, prompt, nil)
	if err != nil {
		return nil, fmt.Errorf("AI生成失败: %v", err)
	}

	// Parse AI response
	var result struct {
		Tasks []ResearchTask `json:"tasks"`
	}

	err = json.Unmarshal([]byte(response), &result)
	if err != nil {
		return nil, fmt.Errorf("解析AI响应失败: %v", err)
	}

	if len(result.Tasks) == 0 {
		return nil, fmt.Errorf("AI未生成有效任务")
	}

	log.Printf("✅ AI成功生成 %d 个定制化研究任务", len(result.Tasks))
	return result.Tasks, nil
}

// generateDefaultTasks provides fallback tasks when AI generation fails
func (trs *TavilyResearchService) generateDefaultTasks(travelContext string) []ResearchTask {
	// Extract basic destination info
	destination := "目的地"
	if strings.Contains(travelContext, "日本") || strings.Contains(travelContext, "Japan") {
		destination = "日本"
	}
	if strings.Contains(travelContext, "北海道") {
		destination = "北海道"
	}
	if strings.Contains(travelContext, "东京") {
		destination = "东京"
	}
	if strings.Contains(travelContext, "京都") {
		destination = "京都"
	}

	// Default tasks
	defaultTasks := []ResearchTask{
		{
			Name:        "目的地概况",
			Description: "搜索目的地基本信息、最佳旅行时间、交通指南",
			Query:       fmt.Sprintf("%s 旅游攻略 交通 最佳时间", destination),
			Keywords:    []string{"攻略", "交通", "时间", "概况"},
		},
		{
			Name:        "住宿推荐",
			Description: "搜索性价比酒店、特色民宿、位置便利的住宿选择",
			Query:       fmt.Sprintf("%s 酒店推荐 住宿 性价比 位置", destination),
			Keywords:    []string{"酒店", "住宿", "民宿", "位置"},
		},
		{
			Name:        "美食体验",
			Description: "搜索当地特色美食、推荐餐厅、街头小吃",
			Query:       fmt.Sprintf("%s 美食 特色菜 餐厅推荐 小吃", destination),
			Keywords:    []string{"美食", "餐厅", "特色", "小吃"},
		},
		{
			Name:        "景点活动",
			Description: "搜索必游景点、体验活动、门票预订信息",
			Query:       fmt.Sprintf("%s 景点 活动 体验 门票", destination),
			Keywords:    []string{"景点", "活动", "体验", "门票"},
		},
	}

	// Add context-specific tasks
	if strings.Contains(travelContext, "滑雪") {
		defaultTasks = append(defaultTasks, ResearchTask{
			Name:        "滑雪专项",
			Description: "搜索滑雪场推荐、装备租赁、滑雪课程信息",
			Query:       fmt.Sprintf("%s 滑雪场 装备租赁 滑雪课程", destination),
			Keywords:    []string{"滑雪", "雪场", "装备"},
		})
	}

	if strings.Contains(travelContext, "温泉") {
		defaultTasks = append(defaultTasks, ResearchTask{
			Name:        "温泉专项",
			Description: "搜索温泉旅馆、日式温泉体验、泡汤礼仪",
			Query:       fmt.Sprintf("%s 温泉 温泉旅馆 日式体验", destination),
			Keywords:    []string{"温泉", "旅馆", "体验"},
		})
	}

	log.Printf("🔄 使用默认研究任务模板，共 %d 个任务", len(defaultTasks))
	return defaultTasks
}

// CollectResults runs all site searches and returns raw results map and aggregated markdown
func (trs *TavilyResearchService) CollectResults(query string) (map[string][]tavily.Result, string) {
	siteToResults := map[string][]tavily.Result{}
	for _, d := range researchDomains {
		res, err := trs.client.SearchSite(query, d, 5)
		if err != nil {
			continue
		}
		siteToResults[d] = res
	}
	md := tavily.BuildMarkdown(query, siteToResults)
	return siteToResults, md
}

// CollectMultiDimensionResults performs research across multiple dimensions
func (trs *TavilyResearchService) CollectMultiDimensionResults(plan *models.DeepTravelPlan, baseQuery string) ([]ResearchTask, map[string]map[string][]tavily.Result, map[string]string) {
	tasks := trs.generateResearchTasks(plan, baseQuery)
	allResults := make(map[string]map[string][]tavily.Result)
	taskMarkdowns := make(map[string]string)

	for _, task := range tasks {
		taskResults := make(map[string][]tavily.Result)

		// Search across all domains for this task
		for _, domain := range researchDomains {
			results, err := trs.client.SearchSite(task.Query, domain, 3)
			if err != nil {
				continue
			}
			taskResults[domain] = results
		}

		// Generate markdown for this task
		if len(taskResults) > 0 {
			md := fmt.Sprintf("## %s\n\n**搜索策略**: %s\n\n", task.Name, task.Description)
			md += tavily.BuildMarkdown(task.Query, taskResults)
			taskMarkdowns[task.Name] = md
		}

		allResults[task.Name] = taskResults
	}

	return tasks, allResults, taskMarkdowns
}

// ComposeFinalPlan exposes building final plan markdown from results
func (trs *TavilyResearchService) ComposeFinalPlan(plan *models.DeepTravelPlan, query string, siteToResults map[string][]tavily.Result) string {
	return trs.buildPlanFromResults(plan, query, siteToResults)
}

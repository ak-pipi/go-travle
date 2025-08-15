package service

import (
	"testing"

	"go-gin-example/models"
)

// TestRequirementAnalysisService 测试需求分析服务
func TestRequirementAnalysisService(t *testing.T) {
	// 创建服务实例
	service := NewRequirementAnalysisService(nil, nil)

	// 测试需求提取
	userInput := "我想去日本旅游7天，预算15000元，和女朋友一起"
	requirements, err := service.ExtractRequirementsWithAI(userInput, false)
	if err != nil {
		t.Errorf("需求提取失败: %v", err)
	}

	// 验证提取结果
	if requirements["destination"] != "日本" {
		t.Errorf("目的地提取错误，期望：日本，实际：%v", requirements["destination"])
	}

	if requirements["duration"] != "7天" {
		t.Errorf("时长提取错误，期望：7天，实际：%v", requirements["duration"])
	}

	if requirements["budget"] != "15000元" {
		t.Errorf("预算提取错误，期望：15000元，实际：%v", requirements["budget"])
	}

	if requirements["group_type"] != "情侣" {
		t.Errorf("出行类型提取错误，期望：情侣，实际：%v", requirements["group_type"])
	}

	t.Logf("需求提取成功: %+v", requirements)
}

// TestInteractionService 测试交互管理服务
func TestInteractionService(t *testing.T) {
	// 创建服务实例
	service := NewInteractionService(nil, nil)

	// 测试进度计算
	plan := &models.DeepTravelPlan{
		Progress: 15,
	}
	progress := service.CalculateProgress(plan, 3)
	if progress != 30 {
		t.Errorf("进度计算错误，期望：30，实际：%d", progress)
	}

	// 测试计划时长估算
	duration := service.EstimatePlanDuration("detailed")
	if duration != 60 {
		t.Errorf("时长估算错误，期望：60，实际：%d", duration)
	}

	t.Logf("交互服务测试通过")
}

// TestDataParserService 测试数据解析服务
func TestDataParserService(t *testing.T) {
	// 创建服务实例
	service := NewDataParserService()

	// 测试目的地提取
	userInput := "我想去大理旅游"
	destination := service.ExtractDestination(userInput)
	if destination != "大理" {
		t.Errorf("目的地提取错误，期望：大理，实际：%s", destination)
	}

	// 测试时长提取
	durationInput := "计划5天行程"
	duration := service.ExtractDuration(durationInput)
	if duration != "5天" {
		t.Errorf("时长提取错误，期望：5天，实际：%s", duration)
	}

	// 测试出行人数提取
	travelersInput := "和家人一起去旅行"
	travelers := service.ExtractTravelers(travelersInput)
	if travelers != "家庭" {
		t.Errorf("出行人数提取错误，期望：家庭，实际：%s", travelers)
	}

	// 测试JSON序列化
	testData := map[string]interface{}{
		"test":   "value",
		"number": 123,
	}
	jsonStr := service.MarshalToJSON(testData)
	if jsonStr == "" {
		t.Errorf("JSON序列化失败")
	}

	t.Logf("数据解析服务测试通过")
}

// TestRequirementAnalysisService_GenerateInteractionQuestions 测试交互问题生成
func TestRequirementAnalysisService_GenerateInteractionQuestions(t *testing.T) {
	service := NewRequirementAnalysisService(nil, nil)

	requirements := map[string]interface{}{
		"destination": "日本",
		"group_type":  "情侣",
		"duration":    "7天",
		"budget":      "15000元",
	}

	questions, err := service.GenerateInteractionQuestions(requirements, "detailed")
	if err != nil {
		t.Errorf("生成交互问题失败: %v", err)
	}

	if len(questions) == 0 {
		t.Errorf("没有生成任何交互问题")
	}

	// 验证问题内容
	foundJapanQuestion := false
	for _, question := range questions {
		if question.ID == "japan_experience_preference" {
			foundJapanQuestion = true
			break
		}
	}

	if !foundJapanQuestion {
		t.Errorf("没有找到针对日本的特定问题")
	}

	t.Logf("成功生成 %d 个交互问题", len(questions))
}

// TestRequirementAnalysisService_GenerateAIInsights 测试AI洞察生成
func TestRequirementAnalysisService_GenerateAIInsights(t *testing.T) {
	service := NewRequirementAnalysisService(nil, nil)

	requirements := map[string]interface{}{
		"destination": "日本",
		"group_type":  "情侣",
		"interests":   []string{"温泉", "美食"},
	}

	insights, err := service.GenerateAIInsights("想去日本旅游", requirements)
	if err != nil {
		t.Errorf("生成AI洞察失败: %v", err)
	}

	if insights == "" {
		t.Errorf("AI洞察为空")
	}

	// 验证洞察内容包含关键词
	if !contains(insights, "日本") || !contains(insights, "情侣") {
		t.Errorf("AI洞察内容不符合预期: %s", insights)
	}

	t.Logf("AI洞察生成成功: %s", insights)
}

// TestDataParserService_GetStageIcon 测试阶段图标获取
func TestDataParserService_GetStageIcon(t *testing.T) {
	service := NewDataParserService()

	testCases := []struct {
		stageName string
		expected  string
	}{
		{"目的地分析", "🌍"},
		{"景点调研", "🏛️"},
		{"住宿研究", "🏨"},
		{"餐饮探索", "🍽️"},
		{"交通规划", "🚗"},
		{"AI分析", "🤖"},
		{"未知阶段", "📋"},
	}

	for _, tc := range testCases {
		icon := service.GetStageIcon(tc.stageName)
		if icon != tc.expected {
			t.Errorf("阶段 %s 的图标错误，期望：%s，实际：%s", tc.stageName, tc.expected, icon)
		}
	}

	t.Logf("阶段图标测试通过")
}

// TestDataParserService_ExtractBudgetInfo 测试预算信息提取
func TestDataParserService_ExtractBudgetInfo(t *testing.T) {
	service := NewDataParserService()

	// 测试包含预算信息的情况
	requirementsWithBudget := "预算10000元，去日本旅游"
	budgetInfo := service.ExtractBudgetInfo(requirementsWithBudget)
	if budgetInfo == nil {
		t.Errorf("应该提取到预算信息")
	}

	// 测试不包含预算信息的情况
	requirementsWithoutBudget := "去日本旅游"
	budgetInfo = service.ExtractBudgetInfo(requirementsWithoutBudget)
	if budgetInfo != nil {
		t.Errorf("不应该提取到预算信息")
	}

	t.Logf("预算信息提取测试通过")
}

// 辅助函数
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			func() bool {
				for i := 1; i <= len(s)-len(substr); i++ {
					if s[i:i+len(substr)] == substr {
						return true
					}
				}
				return false
			}())))
}

// BenchmarkRequirementAnalysisService 性能测试
func BenchmarkRequirementAnalysisService(b *testing.B) {
	service := NewRequirementAnalysisService(nil, nil)
	userInput := "我想去日本旅游7天，预算15000元，和女朋友一起"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := service.ExtractRequirementsWithAI(userInput, false)
		if err != nil {
			b.Errorf("需求提取失败: %v", err)
		}
	}
}

// BenchmarkDataParserService 数据解析服务性能测试
func BenchmarkDataParserService(b *testing.B) {
	service := NewDataParserService()
	userInput := "我想去大理旅游5天"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.ExtractDestination(userInput)
		service.ExtractDuration(userInput)
		service.ExtractTravelers(userInput)
	}
}

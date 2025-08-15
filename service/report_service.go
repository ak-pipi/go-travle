package service

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"strings"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/gemini"
)

// ReportService 报告生成服务
type ReportService struct {
	geminiClient *gemini.Client
}

// NewReportService 创建报告服务实例
func NewReportService() *ReportService {
	return &ReportService{
		geminiClient: gemini.NewClient(),
	}
}

// GenerateReport 生成旅行报告
func (rs *ReportService) GenerateReport(req models.ReportGenerationRequest) (*models.ReportGenerationResponse, error) {
	reportID := fmt.Sprintf("report_%d", time.Now().UnixNano())

	// 创建报告记录
	now := time.Now()
	report := &models.TravelReport{
		ReportID:     reportID,
		SessionID:    req.SessionID,
		Title:        rs.generateTitle(req),
		ContentType:  req.Format,
		TemplateType: req.TemplateStyle,
		Status:       "generating",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := models.CreateTravelReport(report); err != nil {
		return nil, fmt.Errorf("创建报告记录失败: %v", err)
	}

	// 异步生成报告内容
	go rs.generateReportContent(report, req)

	return &models.ReportGenerationResponse{
		ReportID:    reportID,
		SessionID:   req.SessionID,
		Title:       report.Title,
		Status:      "generating",
		GeneratedAt: time.Now(),
	}, nil
}

// generateReportContent 生成报告内容
func (rs *ReportService) generateReportContent(report *models.TravelReport, req models.ReportGenerationRequest) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("❌ 报告生成异常: %v", r)
			rs.updateReportStatus(report.ReportID, "error", fmt.Sprintf("生成异常: %v", r))
		}
	}()

	log.Printf("🚀 开始生成报告: %s", report.ReportID)

	// 获取会话信息
	session, err := models.GetTravelSessionByID(req.SessionID)
	if err != nil {
		log.Printf("❌ 获取会话信息失败: %v", err)
		rs.updateReportStatus(report.ReportID, "error", "无法获取用户需求信息")
		return
	}

	// 获取研究数据
	researchData := rs.getResearchData(req.SessionID)

	// 使用AI生成报告内容
	content, err := rs.generateContentWithAI(session, researchData, req)
	if err != nil {
		log.Printf("❌ AI生成报告内容失败: %v", err)
		rs.updateReportStatus(report.ReportID, "error", "AI生成失败")
		return
	}

	// 应用模板样式
	styledContent := rs.applyTemplate(content, req.TemplateStyle)

	// 保存报告内容
	updates := map[string]interface{}{
		"content":    styledContent,
		"file_size":  int64(len(styledContent)),
		"status":     "completed",
		"updated_at": time.Now(),
	}

	if err := models.UpdateTravelReport(report.ReportID, updates); err != nil {
		log.Printf("❌ 保存报告失败: %v", err)
		return
	}

	log.Printf("✅ 报告生成完成: %s", report.ReportID)
}

// generateContentWithAI 使用AI生成报告内容
func (rs *ReportService) generateContentWithAI(session *models.TravelSession, researchData map[string]interface{}, req models.ReportGenerationRequest) (string, error) {
	if rs.geminiClient == nil {
		return "", fmt.Errorf("AI服务不可用")
	}

	// 构建详细的报告生成提示词
	prompt := rs.buildReportPrompt(session, researchData, req)

	// 调用AI生成报告
	content, err := rs.geminiClient.GenerateContentSimple(prompt)
	if err != nil {
		return "", fmt.Errorf("AI生成失败: %v", err)
	}

	return content, nil
}

// buildReportPrompt 构建报告生成提示词
func (rs *ReportService) buildReportPrompt(session *models.TravelSession, researchData map[string]interface{}, req models.ReportGenerationRequest) string {
	var sections []string

	if len(req.IncludeSections) == 0 {
		// 默认包含所有章节
		sections = []string{
			"行程总览", "每日详细安排", "住宿推荐", "美食指南",
			"景点攻略", "交通指南", "预算明细", "实用贴士", "拍照建议",
		}
	} else {
		sections = req.IncludeSections
	}

	prompt := fmt.Sprintf(`
作为专业的旅行规划师，请为用户生成一份详细的旅行报告。

## 用户需求信息
原始需求：%s
最终描述：%s

## 研究数据
%s

## 报告要求
- 报告类型：%s
- 输出格式：%s
- 模板风格：%s
- 包含章节：%s

## 生成要求
1. 内容要详实具体，包含实用信息
2. 语言风格亲切自然，富有吸引力
3. 结构清晰，层次分明
4. 突出个性化和定制化特色
5. 包含具体的时间、地点、价格等信息
6. 提供实用的旅行建议和注意事项

请生成一份完整的旅行报告：
`,
		session.UserInput,
		session.FinalDescription,
		rs.formatResearchData(researchData),
		req.ReportType,
		req.Format,
		req.TemplateStyle,
		strings.Join(sections, "、"),
	)

	return prompt
}

// formatResearchData 格式化研究数据
func (rs *ReportService) formatResearchData(data map[string]interface{}) string {
	if len(data) == 0 {
		return "暂无详细研究数据"
	}

	formatted := make([]string, 0)
	for key, value := range data {
		if jsonData, err := json.Marshal(value); err == nil {
			formatted = append(formatted, fmt.Sprintf("%s: %s", key, string(jsonData)))
		}
	}

	return strings.Join(formatted, "\n")
}

// getResearchData 获取研究数据
func (rs *ReportService) getResearchData(sessionID string) map[string]interface{} {
	// 这里应该查询数据库获取相关的研究数据
	// 目前返回示例数据
	return map[string]interface{}{
		"destinations": map[string]interface{}{
			"overview": "目的地概况",
			"climate":  "气候信息",
			"culture":  "文化背景",
		},
		"attractions": []map[string]interface{}{
			{
				"name":        "热门景点",
				"description": "景点描述",
				"tips":        "游玩建议",
			},
		},
		"accommodation": map[string]interface{}{
			"recommendations": "住宿推荐",
			"price_range":     "价格区间",
		},
		"dining": map[string]interface{}{
			"local_cuisine": "当地美食",
			"restaurants":   "推荐餐厅",
		},
	}
}

// applyTemplate 应用模板样式
func (rs *ReportService) applyTemplate(content, templateStyle string) string {
	switch templateStyle {
	case "elegant":
		return rs.applyElegantTemplate(content)
	case "travel_magazine":
		return rs.applyMagazineTemplate(content)
	case "simple":
		return rs.applySimpleTemplate(content)
	default:
		return content
	}
}

// applyElegantTemplate 应用优雅模板
func (rs *ReportService) applyElegantTemplate(content string) string {
	tmpl := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>精美旅行计划</title>
    <style>
        body { 
            font-family: 'SF Pro Display', -apple-system, BlinkMacSystemFont, sans-serif;
            line-height: 1.8; 
            max-width: 800px; 
            margin: 0 auto; 
            padding: 40px 20px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
        }
        .container {
            background: white;
            border-radius: 20px;
            padding: 60px;
            box-shadow: 0 30px 60px rgba(0,0,0,0.1);
        }
        h1 { 
            color: #2d3748; 
            border-bottom: 3px solid #667eea; 
            padding-bottom: 20px;
            font-size: 2.5em;
            margin-bottom: 40px;
        }
        h2 { 
            color: #4a5568; 
            margin-top: 40px;
            font-size: 1.5em;
        }
        .highlight { 
            background: linear-gradient(120deg, #a8edea 0%, #fed6e3 100%); 
            padding: 2px 8px; 
            border-radius: 4px;
        }
        .section {
            margin: 30px 0;
            padding: 25px;
            background: #f7fafc;
            border-radius: 12px;
            border-left: 5px solid #667eea;
        }
    </style>
</head>
<body>
    <div class="container">
        {{.Content}}
    </div>
</body>
</html>`

	t, err := template.New("elegant").Parse(tmpl)
	if err != nil {
		return content
	}

	var result strings.Builder
	err = t.Execute(&result, map[string]interface{}{
		"Content": content,
	})
	if err != nil {
		return content
	}

	return result.String()
}

// applyMagazineTemplate 应用杂志模板
func (rs *ReportService) applyMagazineTemplate(content string) string {
	tmpl := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>旅行杂志风格报告</title>
    <style>
        body { 
            font-family: 'Georgia', serif;
            line-height: 1.6; 
            max-width: 900px; 
            margin: 0 auto; 
            padding: 20px;
            background: #f8f9fa;
        }
        .magazine-layout {
            background: white;
            box-shadow: 0 0 20px rgba(0,0,0,0.1);
            margin: 20px 0;
        }
        h1 { 
            background: #2c3e50;
            color: white;
            padding: 40px;
            margin: 0;
            font-size: 3em;
            text-align: center;
        }
        .content-area {
            padding: 40px;
            columns: 2;
            column-gap: 40px;
        }
        h2 { 
            color: #e74c3c; 
            font-size: 1.8em;
            border-bottom: 2px solid #e74c3c;
            margin-top: 30px;
            break-before: column;
        }
        .feature-box {
            background: #ecf0f1;
            padding: 20px;
            margin: 20px 0;
            border-left: 5px solid #e74c3c;
            break-inside: avoid;
        }
    </style>
</head>
<body>
    <div class="magazine-layout">
        <div class="content-area">
            {{.Content}}
        </div>
    </div>
</body>
</html>`

	t, err := template.New("magazine").Parse(tmpl)
	if err != nil {
		return content
	}

	var result strings.Builder
	err = t.Execute(&result, map[string]interface{}{
		"Content": content,
	})
	if err != nil {
		return content
	}

	return result.String()
}

// applySimpleTemplate 应用简洁模板
func (rs *ReportService) applySimpleTemplate(content string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>简洁旅行计划</title>
    <style>
        body { 
            font-family: system-ui, -apple-system, sans-serif;
            line-height: 1.6; 
            max-width: 700px; 
            margin: 0 auto; 
            padding: 20px;
            color: #333;
        }
        h1, h2 { color: #2c3e50; }
        h1 { border-bottom: 2px solid #3498db; padding-bottom: 10px; }
        .section { margin: 20px 0; padding: 15px; background: #f8f9fa; border-radius: 5px; }
    </style>
</head>
<body>
    %s
</body>
</html>`, content)
}

// generateTitle 生成报告标题
func (rs *ReportService) generateTitle(req models.ReportGenerationRequest) string {
	if req.CustomTitle != "" {
		return req.CustomTitle
	}

	switch req.ReportType {
	case "detailed":
		return "详细旅行计划报告"
	case "summary":
		return "旅行计划概要"
	case "custom":
		return "定制旅行方案"
	default:
		return "专属旅行计划"
	}
}

// updateReportStatus 更新报告状态
func (rs *ReportService) updateReportStatus(reportID, status, message string) {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	if message != "" {
		updates["error_message"] = message
	}

	models.UpdateTravelReport(reportID, updates)
}

// GetReport 获取报告
func (rs *ReportService) GetReport(reportID string) (*models.TravelReport, error) {
	return models.GetTravelReportByID(reportID)
}

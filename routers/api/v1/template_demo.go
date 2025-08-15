package v1

import (
	"net/http"

	"go-gin-example/pkg/template"

	"github.com/gin-gonic/gin"
)

// GetAvailableTemplates 获取所有可用模板
func GetAvailableTemplates(c *gin.Context) {
	templateManager := template.NewTemplateManager()
	templates := templateManager.GetAllTemplates()

	// 转换为响应格式
	result := make(map[string]interface{})
	for id, tmpl := range templates {
		result[id] = map[string]interface{}{
			"id":          tmpl.ID,
			"name":        tmpl.Name,
			"description": tmpl.Description,
			"category":    tmpl.Category,
			"style":       tmpl.Style,
			"colors":      tmpl.Colors,
			"fonts":       tmpl.Fonts,
			"sections":    tmpl.Sections,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "ok",
		"data": result,
	})
}

// GetTemplatesByCategory 按类别获取模板
func GetTemplatesByCategory(c *gin.Context) {
	category := c.Param("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "类别参数不能为空",
		})
		return
	}

	templateManager := template.NewTemplateManager()
	templates := templateManager.GetTemplatesByCategory(category)

	result := make([]interface{}, 0)
	for _, tmpl := range templates {
		result = append(result, map[string]interface{}{
			"id":          tmpl.ID,
			"name":        tmpl.Name,
			"description": tmpl.Description,
			"category":    tmpl.Category,
			"style":       tmpl.Style,
			"colors":      tmpl.Colors,
			"sections":    tmpl.Sections,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "ok",
		"data": map[string]interface{}{
			"category":  category,
			"templates": result,
		},
	})
}

// DemoTemplateSelection AI模板选择演示
func DemoTemplateSelection(c *gin.Context) {
	type DemoRequest struct {
		UserInput  string `json:"user_input" binding:"required"`
		TravelType string `json:"travel_type"`
		Budget     string `json:"budget"`
	}

	var req DemoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数无效: " + err.Error(),
		})
		return
	}

	templateManager := template.NewTemplateManager()
	selectedTemplate := templateManager.SelectBestTemplate(req.UserInput, req.TravelType, req.Budget)

	if selectedTemplate == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "没有找到合适的模板",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "AI模板选择完成",
		"data": map[string]interface{}{
			"selected_template": map[string]interface{}{
				"id":          selectedTemplate.ID,
				"name":        selectedTemplate.Name,
				"description": selectedTemplate.Description,
				"category":    selectedTemplate.Category,
				"style":       selectedTemplate.Style,
				"colors":      selectedTemplate.Colors,
				"fonts":       selectedTemplate.Fonts,
				"sections":    selectedTemplate.Sections,
			},
			"user_input":       req.UserInput,
			"travel_type":      req.TravelType,
			"budget":           req.Budget,
			"selection_reason": getSelectionReason(req.UserInput, selectedTemplate),
		},
	})
}

// DemoJSONReport 演示JSON格式报告生成
func DemoJSONReport(c *gin.Context) {
	type JSONReportRequest struct {
		TemplateID string                 `json:"template_id" binding:"required"`
		TravelData map[string]interface{} `json:"travel_data" binding:"required"`
	}

	var req JSONReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请求参数无效: " + err.Error(),
		})
		return
	}

	templateManager := template.NewTemplateManager()
	jsonReport, err := templateManager.GenerateTemplateJSON(req.TemplateID, req.TravelData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "生成JSON报告失败: " + err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "JSON报告生成成功",
		"data": map[string]interface{}{
			"template_id": req.TemplateID,
			"json_report": jsonReport,
		},
	})
}

// getSelectionReason 获取选择理由
func getSelectionReason(userInput string, template *template.TravelTemplate) string {
	switch template.Category {
	case "business":
		return "检测到商务旅行关键词，选择专业简洁的商务模板"
	case "family":
		return "检测到家庭旅行关键词，选择温馨友好的家庭模板"
	case "adventure":
		return "检测到冒险旅行关键词，选择动感活力的冒险模板"
	case "culture":
		return "检测到文化旅行关键词，选择经典优雅的文化模板"
	case "luxury":
		return "检测到高端旅行关键词，选择豪华尊享的模板"
	default:
		return "使用通用的经典优雅模板，适合大多数旅行类型"
	}
}

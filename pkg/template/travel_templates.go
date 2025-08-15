package template

import (
	"encoding/json"
	"fmt"
)

// TravelTemplate 旅行报告模板结构
type TravelTemplate struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Category    string                 `json:"category"` // business, leisure, adventure, culture, family
	Style       string                 `json:"style"`    // elegant, modern, classic, magazine
	Sections    []TemplateSection      `json:"sections"`
	Layout      map[string]interface{} `json:"layout"`
	Colors      ColorScheme            `json:"colors"`
	Fonts       FontConfig             `json:"fonts"`
}

// TemplateSection 模板章节
type TemplateSection struct {
	ID         string                 `json:"id"`
	Title      string                 `json:"title"`
	Type       string                 `json:"type"` // header, summary, itinerary, attractions, etc.
	Required   bool                   `json:"required"`
	Order      int                    `json:"order"`
	Config     map[string]interface{} `json:"config"`
	DataFields []DataField            `json:"data_fields"`
}

// DataField 数据字段定义
type DataField struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // text, list, object, number, date
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// ColorScheme 颜色方案
type ColorScheme struct {
	Primary    string `json:"primary"`
	Secondary  string `json:"secondary"`
	Accent     string `json:"accent"`
	Background string `json:"background"`
	Text       string `json:"text"`
	Highlight  string `json:"highlight"`
}

// FontConfig 字体配置
type FontConfig struct {
	Primary   string            `json:"primary"`
	Secondary string            `json:"secondary"`
	Size      map[string]string `json:"size"`
}

// TemplateManager 模板管理器
type TemplateManager struct {
	templates map[string]*TravelTemplate
}

// NewTemplateManager 创建模板管理器
func NewTemplateManager() *TemplateManager {
	tm := &TemplateManager{
		templates: make(map[string]*TravelTemplate),
	}
	tm.initializeDefaultTemplates()
	return tm
}

// GetTemplate 获取模板
func (tm *TemplateManager) GetTemplate(id string) (*TravelTemplate, error) {
	template, exists := tm.templates[id]
	if !exists {
		return nil, fmt.Errorf("模板不存在: %s", id)
	}
	return template, nil
}

// GetTemplatesByCategory 按类别获取模板
func (tm *TemplateManager) GetTemplatesByCategory(category string) []*TravelTemplate {
	var templates []*TravelTemplate
	for _, template := range tm.templates {
		if template.Category == category {
			templates = append(templates, template)
		}
	}
	return templates
}

// GetAllTemplates 获取所有模板
func (tm *TemplateManager) GetAllTemplates() map[string]*TravelTemplate {
	return tm.templates
}

// SelectBestTemplate AI选择最合适的模板
func (tm *TemplateManager) SelectBestTemplate(userInput, travelType, budget string) *TravelTemplate {
	// 根据用户输入和旅行类型选择最合适的模板

	// 商务旅行
	if containsKeywords(userInput, []string{"商务", "出差", "会议", "工作"}) {
		if template, exists := tm.templates["business_elegant"]; exists {
			return template
		}
	}

	// 家庭旅行
	if containsKeywords(userInput, []string{"家庭", "孩子", "亲子", "父母"}) {
		if template, exists := tm.templates["family_friendly"]; exists {
			return template
		}
	}

	// 冒险旅行
	if containsKeywords(userInput, []string{"冒险", "徒步", "登山", "探险", "户外"}) {
		if template, exists := tm.templates["adventure_dynamic"]; exists {
			return template
		}
	}

	// 文化旅行
	if containsKeywords(userInput, []string{"文化", "历史", "博物馆", "艺术", "古迹"}) {
		if template, exists := tm.templates["culture_classic"]; exists {
			return template
		}
	}

	// 豪华旅行
	if containsKeywords(userInput, []string{"豪华", "高端", "奢华", "五星"}) ||
		containsKeywords(budget, []string{"10000", "20000", "高预算"}) {
		if template, exists := tm.templates["luxury_premium"]; exists {
			return template
		}
	}

	// 默认返回经典优雅模板
	if template, exists := tm.templates["classic_elegant"]; exists {
		return template
	}

	// 如果都没有，返回第一个可用模板
	for _, template := range tm.templates {
		return template
	}

	return nil
}

// initializeDefaultTemplates 初始化默认模板
func (tm *TemplateManager) initializeDefaultTemplates() {
	// 1. 经典优雅模板
	tm.templates["classic_elegant"] = &TravelTemplate{
		ID:          "classic_elegant",
		Name:        "经典优雅",
		Description: "适合大多数旅行类型的经典优雅模板",
		Category:    "leisure",
		Style:       "elegant",
		Sections: []TemplateSection{
			{ID: "header", Title: "旅行概览", Type: "header", Required: true, Order: 1},
			{ID: "highlights", Title: "精彩亮点", Type: "highlights", Required: true, Order: 2},
			{ID: "itinerary", Title: "详细行程", Type: "itinerary", Required: true, Order: 3},
			{ID: "accommodation", Title: "住宿推荐", Type: "accommodation", Required: false, Order: 4},
			{ID: "dining", Title: "美食指南", Type: "dining", Required: false, Order: 5},
			{ID: "transport", Title: "交通信息", Type: "transport", Required: false, Order: 6},
			{ID: "budget", Title: "预算参考", Type: "budget", Required: true, Order: 7},
			{ID: "tips", Title: "实用贴士", Type: "tips", Required: true, Order: 8},
		},
		Colors: ColorScheme{
			Primary:    "#2c3e50",
			Secondary:  "#3498db",
			Accent:     "#e74c3c",
			Background: "#ffffff",
			Text:       "#2c3e50",
			Highlight:  "#f39c12",
		},
		Fonts: FontConfig{
			Primary:   "'Helvetica Neue', Arial, sans-serif",
			Secondary: "'Georgia', serif",
			Size: map[string]string{
				"h1": "2.5rem",
				"h2": "2rem",
				"h3": "1.5rem",
				"p":  "1rem",
			},
		},
	}

	// 2. 商务专业模板
	tm.templates["business_elegant"] = &TravelTemplate{
		ID:          "business_elegant",
		Name:        "商务专业",
		Description: "适合商务旅行的专业简洁模板",
		Category:    "business",
		Style:       "professional",
		Sections: []TemplateSection{
			{ID: "executive_summary", Title: "执行摘要", Type: "summary", Required: true, Order: 1},
			{ID: "schedule", Title: "行程安排", Type: "schedule", Required: true, Order: 2},
			{ID: "accommodation", Title: "商务住宿", Type: "accommodation", Required: true, Order: 3},
			{ID: "transport", Title: "交通安排", Type: "transport", Required: true, Order: 4},
			{ID: "meetings", Title: "会议信息", Type: "meetings", Required: false, Order: 5},
			{ID: "budget", Title: "费用明细", Type: "budget", Required: true, Order: 6},
			{ID: "contacts", Title: "紧急联系", Type: "contacts", Required: true, Order: 7},
		},
		Colors: ColorScheme{
			Primary:    "#1a365d",
			Secondary:  "#2d3748",
			Accent:     "#3182ce",
			Background: "#f7fafc",
			Text:       "#1a202c",
			Highlight:  "#4299e1",
		},
	}

	// 3. 家庭友好模板
	tm.templates["family_friendly"] = &TravelTemplate{
		ID:          "family_friendly",
		Name:        "家庭友好",
		Description: "适合家庭旅行的温馨活泼模板",
		Category:    "family",
		Style:       "friendly",
		Sections: []TemplateSection{
			{ID: "family_overview", Title: "家庭旅行概览", Type: "header", Required: true, Order: 1},
			{ID: "kid_activities", Title: "亲子活动", Type: "activities", Required: true, Order: 2},
			{ID: "family_itinerary", Title: "家庭行程", Type: "itinerary", Required: true, Order: 3},
			{ID: "family_accommodation", Title: "家庭住宿", Type: "accommodation", Required: true, Order: 4},
			{ID: "family_dining", Title: "家庭餐厅", Type: "dining", Required: true, Order: 5},
			{ID: "safety_tips", Title: "安全贴士", Type: "safety", Required: true, Order: 6},
			{ID: "emergency_info", Title: "应急信息", Type: "emergency", Required: true, Order: 7},
		},
		Colors: ColorScheme{
			Primary:    "#48bb78",
			Secondary:  "#38a169",
			Accent:     "#f56565",
			Background: "#f0fff4",
			Text:       "#1a202c",
			Highlight:  "#fbb6ce",
		},
	}

	// 4. 冒险动感模板
	tm.templates["adventure_dynamic"] = &TravelTemplate{
		ID:          "adventure_dynamic",
		Name:        "冒险动感",
		Description: "适合户外冒险旅行的动感模板",
		Category:    "adventure",
		Style:       "dynamic",
		Sections: []TemplateSection{
			{ID: "adventure_overview", Title: "冒险概览", Type: "header", Required: true, Order: 1},
			{ID: "routes", Title: "路线规划", Type: "routes", Required: true, Order: 2},
			{ID: "activities", Title: "冒险活动", Type: "activities", Required: true, Order: 3},
			{ID: "gear", Title: "装备清单", Type: "gear", Required: true, Order: 4},
			{ID: "accommodation", Title: "住宿选择", Type: "accommodation", Required: false, Order: 5},
			{ID: "weather", Title: "天气信息", Type: "weather", Required: true, Order: 6},
			{ID: "safety", Title: "安全须知", Type: "safety", Required: true, Order: 7},
			{ID: "emergency", Title: "紧急预案", Type: "emergency", Required: true, Order: 8},
		},
		Colors: ColorScheme{
			Primary:    "#c53030",
			Secondary:  "#2d3748",
			Accent:     "#f6ad55",
			Background: "#fffaf0",
			Text:       "#1a202c",
			Highlight:  "#fed7d7",
		},
	}

	// 5. 文化经典模板
	tm.templates["culture_classic"] = &TravelTemplate{
		ID:          "culture_classic",
		Name:        "文化经典",
		Description: "适合文化历史旅行的经典模板",
		Category:    "culture",
		Style:       "classic",
		Sections: []TemplateSection{
			{ID: "cultural_overview", Title: "文化概览", Type: "header", Required: true, Order: 1},
			{ID: "historical_sites", Title: "历史古迹", Type: "attractions", Required: true, Order: 2},
			{ID: "museums", Title: "博物馆指南", Type: "museums", Required: true, Order: 3},
			{ID: "cultural_events", Title: "文化活动", Type: "events", Required: false, Order: 4},
			{ID: "local_customs", Title: "当地习俗", Type: "customs", Required: true, Order: 5},
			{ID: "traditional_food", Title: "传统美食", Type: "dining", Required: true, Order: 6},
			{ID: "cultural_tips", Title: "文化贴士", Type: "tips", Required: true, Order: 7},
		},
		Colors: ColorScheme{
			Primary:    "#744210",
			Secondary:  "#975a16",
			Accent:     "#d69e2e",
			Background: "#fffbf0",
			Text:       "#1a202c",
			Highlight:  "#faf089",
		},
	}

	// 6. 豪华尊享模板
	tm.templates["luxury_premium"] = &TravelTemplate{
		ID:          "luxury_premium",
		Name:        "豪华尊享",
		Description: "适合高端豪华旅行的尊享模板",
		Category:    "luxury",
		Style:       "premium",
		Sections: []TemplateSection{
			{ID: "luxury_overview", Title: "尊享概览", Type: "header", Required: true, Order: 1},
			{ID: "premium_experiences", Title: "尊享体验", Type: "experiences", Required: true, Order: 2},
			{ID: "luxury_accommodation", Title: "豪华住宿", Type: "accommodation", Required: true, Order: 3},
			{ID: "fine_dining", Title: "精致餐饮", Type: "dining", Required: true, Order: 4},
			{ID: "private_transport", Title: "专属交通", Type: "transport", Required: true, Order: 5},
			{ID: "concierge_services", Title: "礼宾服务", Type: "services", Required: true, Order: 6},
			{ID: "exclusive_access", Title: "专属通道", Type: "access", Required: false, Order: 7},
			{ID: "investment_summary", Title: "投资概览", Type: "budget", Required: true, Order: 8},
		},
		Colors: ColorScheme{
			Primary:    "#1a365d",
			Secondary:  "#2c5282",
			Accent:     "#d69e2e",
			Background: "#f7fafc",
			Text:       "#1a202c",
			Highlight:  "#ffd700",
		},
	}
}

// containsKeywords 检查文本是否包含关键词
func containsKeywords(text string, keywords []string) bool {
	for _, keyword := range keywords {
		if contains(text, keyword) {
			return true
		}
	}
	return false
}

// contains 简单的字符串包含检查
func contains(text, substr string) bool {
	return len(text) >= len(substr) && (text == substr ||
		(len(text) > len(substr) &&
			(text[:len(substr)] == substr ||
				text[len(text)-len(substr):] == substr ||
				containsSubstring(text, substr))))
}

func containsSubstring(text, substr string) bool {
	for i := 0; i <= len(text)-len(substr); i++ {
		if text[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// GenerateTemplateJSON 生成模板的JSON数据
func (tm *TemplateManager) GenerateTemplateJSON(templateID string, data map[string]interface{}) (string, error) {
	template, err := tm.GetTemplate(templateID)
	if err != nil {
		return "", err
	}

	result := map[string]interface{}{
		"template_id":   template.ID,
		"template_name": template.Name,
		"style":         template.Style,
		"category":      template.Category,
		"colors":        template.Colors,
		"fonts":         template.Fonts,
		"sections":      []map[string]interface{}{},
	}

	// 根据模板章节生成数据
	for _, section := range template.Sections {
		sectionData := map[string]interface{}{
			"id":       section.ID,
			"title":    section.Title,
			"type":     section.Type,
			"order":    section.Order,
			"required": section.Required,
			"content":  generateSectionContent(section, data),
		}
		result["sections"] = append(result["sections"].([]map[string]interface{}), sectionData)
	}

	jsonData, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonData), nil
}

// generateSectionContent 生成章节内容
func generateSectionContent(section TemplateSection, data map[string]interface{}) interface{} {
	switch section.Type {
	case "header":
		return map[string]interface{}{
			"title":       data["title"],
			"destination": data["destination"],
			"duration":    data["duration"],
			"travelers":   data["travelers"],
		}
	case "itinerary":
		return map[string]interface{}{
			"days": data["itinerary_days"],
		}
	case "budget":
		return map[string]interface{}{
			"total":     data["total_budget"],
			"breakdown": data["budget_breakdown"],
			"currency":  data["currency"],
		}
	case "accommodation":
		return map[string]interface{}{
			"hotels":      data["hotels"],
			"price_range": data["accommodation_budget"],
		}
	case "dining":
		return map[string]interface{}{
			"restaurants":   data["restaurants"],
			"local_cuisine": data["local_food"],
			"dietary_notes": data["dietary_requirements"],
		}
	case "transport":
		return map[string]interface{}{
			"flights":         data["flights"],
			"local_transport": data["local_transport"],
			"transfers":       data["transfers"],
		}
	default:
		return data[section.ID]
	}
}

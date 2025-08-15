package models

import (
	"time"
)

// DeepTravelPlan 深度旅行计划主表
type DeepTravelPlan struct {
	Model
	PlanID       string `json:"plan_id" gorm:"unique_index;not null"` // 计划唯一ID
	UserID       *int   `json:"user_id" gorm:"index"`                 // 用户ID（可选）
	Status       string `json:"status"`                               // creating/researching/generating/completed/failed
	CurrentStage string `json:"current_stage"`                        // 当前阶段描述
	Progress     int    `json:"progress"`                             // 总体进度 0-100

	// 需求收集阶段
	UserInput             string `json:"user_input" gorm:"type:text"`             // 用户原始输入
	ExtractedRequirements string `json:"extracted_requirements" gorm:"type:text"` // AI提取的结构化需求
	InteractionQuestions  string `json:"interaction_questions" gorm:"type:text"`  // AI生成的交互问题
	UserResponses         string `json:"user_responses" gorm:"type:text"`         // 用户回答
	FinalRequirements     string `json:"final_requirements" gorm:"type:longtext"` // 最终需求总结

	// 深度研究阶段
	ResearchTaskID string `json:"research_task_id" gorm:"index"`      // 关联研究任务ID
	ResearchStatus string `json:"research_status"`                    // pending/running/completed/failed
	ResearchData   string `json:"research_data" gorm:"type:longtext"` // 研究数据JSON

	// 报告生成阶段
	ReportID      string `json:"report_id" gorm:"index"`              // 关联报告ID
	ReportStatus  string `json:"report_status"`                       // generating/completed/failed
	ReportContent string `json:"report_content" gorm:"type:longtext"` // 报告内容
	ReportURL     string `json:"report_url"`                          // 报告访问URL

	// AI分析结果
	AIInsights           string `json:"ai_insights" gorm:"type:text"` // AI洞察分析
	PersonalizationLevel string `json:"personalization_level"`        // 个性化程度: basic/detailed/comprehensive

	// 时间记录
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	CompletedAt       *time.Time `json:"completed_at"`       // 完成时间
	EstimatedDuration int        `json:"estimated_duration"` // 预计完成时间(分钟)
}

// DeepTravelInteraction 深度旅行交互记录表
type DeepTravelInteraction struct {
	Model
	PlanID          string    `json:"plan_id" gorm:"index;not null"`
	InteractionType string    `json:"interaction_type"`               // question/answer/clarification/confirmation
	Content         string    `json:"content" gorm:"type:text"`       // 交互内容
	AIGenerated     bool      `json:"ai_generated"`                   // 是否AI生成
	UserResponse    string    `json:"user_response" gorm:"type:text"` // 用户回应
	Timestamp       time.Time `json:"timestamp"`
	ProcessedBy     string    `json:"processed_by"` // 处理的AI模型
}

// 请求和响应结构体

// DeepTravelInitRequest 深度旅行计划初始化请求
type DeepTravelInitRequest struct {
	UserInput            string `json:"user_input" binding:"required"` // 用户需求描述
	PersonalizationLevel string `json:"personalization_level"`         // basic/detailed/comprehensive
	EnableThinking       bool   `json:"enable_thinking"`               // 是否启用AI思考过程
	PreferredLanguage    string `json:"preferred_language"`            // 首选语言
}

// DeepTravelInitResponse 深度旅行计划初始化响应
type DeepTravelInitResponse struct {
	PlanID                string                 `json:"plan_id"`
	Status                string                 `json:"status"`
	CurrentStage          string                 `json:"current_stage"`
	Progress              int                    `json:"progress"`
	ExtractedRequirements map[string]interface{} `json:"extracted_requirements,omitempty"`
	InteractionQuestions  []InteractionQuestion  `json:"interaction_questions,omitempty"`
	AIInsights            string                 `json:"ai_insights,omitempty"`
	NextStepURL           string                 `json:"next_step_url,omitempty"`
	EstimatedDuration     int                    `json:"estimated_duration,omitempty"`
	ErrorMessage          string                 `json:"error_message,omitempty"` // 🔥 新增：错误信息字段
	CreatedAt             time.Time              `json:"created_at"`
}

// InteractionQuestion AI生成的交互问题
type InteractionQuestion struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"` // single_choice/multiple_choice/text_input/range_slider
	Question    string                 `json:"question"`
	Description string                 `json:"description"`
	Options     []QuestionOption       `json:"options,omitempty"`
	Required    bool                   `json:"required"`
	Category    string                 `json:"category"` // accommodation/dining/activities/transport/budget
	Priority    int                    `json:"priority"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// QuestionOption 问题选项
type QuestionOption struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	ImageURL    string `json:"image_url,omitempty"`
}

// DeepTravelInteractionRequest 深度交互请求
type DeepTravelInteractionRequest struct {
	PlanID    string                `json:"plan_id" binding:"required"`
	Responses []InteractionResponse `json:"responses" binding:"required"`
	Action    string                `json:"action"` // continue/finalize/regenerate
}

// InteractionResponse 用户交互回答
type InteractionResponse struct {
	QuestionID string      `json:"question_id"`
	Answer     interface{} `json:"answer"`     // 可以是string, []string, number等
	Confidence int         `json:"confidence"` // 1-5, 用户对答案的确信程度
}

// DeepTravelInteractionResponse 深度交互响应
type DeepTravelInteractionResponse struct {
	PlanID              string                `json:"plan_id"`
	Status              string                `json:"status"`
	Progress            int                   `json:"progress"`
	ProcessedResponses  []InteractionResponse `json:"processed_responses"`
	AdditionalQuestions []InteractionQuestion `json:"additional_questions,omitempty"`
	RequirementsSummary string                `json:"requirements_summary,omitempty"`
	ReadyForResearch    bool                  `json:"ready_for_research"`
	NextAction          string                `json:"next_action"` // continue_interaction/start_research
	UpdatedAt           time.Time             `json:"updated_at"`
}

// DeepResearchRequest 深度研究请求
type DeepResearchRequest struct {
	PlanID                  string   `json:"plan_id" binding:"required"`
	ResearchScope           []string `json:"research_scope"`            // destinations/attractions/accommodations/dining/transport/activities
	ResearchDepth           string   `json:"research_depth"`            // basic/detailed/comprehensive
	EnableRealTimeData      bool     `json:"enable_real_time_data"`     // 是否启用实时数据
	EnableStreamingProgress bool     `json:"enable_streaming_progress"` // 是否启用流式进度推送
	DataSources             []string `json:"data_sources"`              // 指定数据源
}

// DeepResearchResponse 深度研究响应
type DeepResearchResponse struct {
	PlanID         string    `json:"plan_id"`
	ResearchTaskID string    `json:"research_task_id"`
	Status         string    `json:"status"`
	EstimatedTime  int       `json:"estimated_time"` // 预计研究时间(分钟)
	ResearchScope  []string  `json:"research_scope"`
	ProgressURL    string    `json:"progress_url"` // SSE进度推送URL
	Message        string    `json:"message"`
	StartedAt      time.Time `json:"started_at"`
}

// DeepReportRequest 深度报告生成请求
type DeepReportRequest struct {
	PlanID          string   `json:"plan_id" binding:"required"`
	ReportType      string   `json:"report_type"`      // executive_summary/detailed_itinerary/travel_guide/custom
	OutputFormat    string   `json:"output_format"`    // html/pdf/markdown
	IncludeSections []string `json:"include_sections"` // 包含的报告章节
	TemplateStyle   string   `json:"template_style"`   // elegant/modern/classic/travel_magazine
	Language        string   `json:"language"`         // zh-CN/en-US
	IncludeImages   bool     `json:"include_images"`   // 是否包含图片
	IncludeMaps     bool     `json:"include_maps"`     // 是否包含地图
	CustomTitle     string   `json:"custom_title"`     // 自定义报告标题
}

// DeepReportResponse 深度报告生成响应
type DeepReportResponse struct {
	PlanID      string     `json:"plan_id"`
	ReportID    string     `json:"report_id"`
	Status      string     `json:"status"`
	Title       string     `json:"title"`
	ReportURL   string     `json:"report_url,omitempty"`
	DownloadURL string     `json:"download_url,omitempty"`
	ShareURL    string     `json:"share_url,omitempty"`
	PreviewURL  string     `json:"preview_url,omitempty"`
	FileSize    int64      `json:"file_size,omitempty"`
	GeneratedAt time.Time  `json:"generated_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

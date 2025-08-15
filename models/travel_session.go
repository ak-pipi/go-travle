package models

import (
	"encoding/json"
	"time"
)

// TravelSession 旅行会话表
type TravelSession struct {
	Model
	SessionID           string    `json:"session_id" gorm:"unique_index;not null"`
	UserID              *int      `json:"user_id" gorm:"index"`
	Status              string    `json:"status"`                                // init/answered/confirmed/planning/completed
	UserInput           string    `json:"user_input" gorm:"type:text"`           // 用户原始输入
	BasicRequirements   string    `json:"basic_requirements" gorm:"type:text"`   // 提取的结构化信息（存储为TEXT）
	GeneratedQuestions  string    `json:"generated_questions" gorm:"type:text"`  // 生成的问题（TEXT类型）
	UserAnswers         string    `json:"user_answers" gorm:"type:text"`         // 用户答案（TEXT类型）
	RequirementsSummary string    `json:"requirements_summary" gorm:"type:text"` // 需求总结（TEXT类型）
	FinalDescription    string    `json:"final_description" gorm:"type:text"`    // 用户最终确认的描述（用于第三个接口）
	TravelPlan          string    `json:"travel_plan" gorm:"type:longtext"`      // 旅行计划（LONGTEXT类型）
	AIAnalysis          string    `json:"ai_analysis" gorm:"type:text"`          // AI分析结果
	ResearchTaskID      string    `json:"research_task_id" gorm:"index"`         // 关联的研究任务ID
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// TravelQuestionTemplate 旅行问题模板表
type TravelQuestionTemplate struct {
	Model
	QuestionType      string          `json:"question_type"` // accommodation/dining/activity/transport
	QuestionText      string          `json:"question_text"`
	Options           json.RawMessage `json:"options"`
	ApplicableRegions json.RawMessage `json:"applicable_regions"`
	Priority          int             `json:"priority"`
	IsActive          bool            `json:"is_active"`
}

// TravelPlanCache 旅行计划缓存表
type TravelPlanCache struct {
	Model
	SessionID   string    `json:"session_id" gorm:"index"`
	PlanContent string    `json:"plan_content" gorm:"type:longtext"`
	PlanHash    string    `json:"plan_hash" gorm:"index"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// InitRequirementsRequest 需求初始化请求结构
type InitRequirementsRequest struct {
	UserInput string `json:"user_input" binding:"required"`
}

// SummarizeRequirementsRequest 需求总结请求结构
type SummarizeRequirementsRequest struct {
	SessionID       string           `json:"session_id" binding:"required"`
	EnableThinking  bool             `json:"enable_thinking"`
	QuestionAnswers []QuestionAnswer `json:"question_answers" binding:"required"`
}

// QuestionAnswer 问题答案结构
type QuestionAnswer struct {
	QuestionID  string      `json:"question_id" binding:"required"`
	Answer      interface{} `json:"answer" binding:"required"` // 可以是string或[]string
	CustomInput string      `json:"custom_input"`
}

// ExtractedInfo 提取的基础信息
type ExtractedInfo struct {
	Departure       string   `json:"departure"`
	Destination     string   `json:"destination"`
	StartDate       string   `json:"start_date"`
	Duration        string   `json:"duration"`
	TravelersCount  int      `json:"travelers_count"`
	Relationship    string   `json:"relationship"`
	BudgetRange     string   `json:"budget_range"`
	Interests       []string `json:"interests"`
	TravelPace      string   `json:"travel_pace"`
	ConfidenceScore float64  `json:"confidence_score"`
}

// ThinkingStep 思考步骤
type ThinkingStep struct {
	Step                string   `json:"step"`
	Thought             string   `json:"thought"`
	Details             string   `json:"details"`
	ExtractedKeywords   []string `json:"extracted_keywords,omitempty"`
	DestinationFeatures []string `json:"destination_features,omitempty"`
	QuestionCategories  []string `json:"question_categories,omitempty"`
}

// ThinkingProcess 思考过程
type ThinkingProcess struct {
	AnalysisSteps    []ThinkingStep `json:"analysis_steps"`
	ReasoningSummary string         `json:"reasoning_summary"`
}

// Question 问题结构
type Question struct {
	QuestionID   string   `json:"question_id"`
	QuestionText string   `json:"question_text"`
	QuestionType string   `json:"question_type"`
	Options      []Option `json:"options"`
	AllowCustom  bool     `json:"allow_custom"`
	Required     bool     `json:"required"`
	Reason       string   `json:"reason"`
}

// Option 选项结构
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// InitRequirementsResponse 需求初始化响应结构
type InitRequirementsResponse struct {
	SessionID               string           `json:"session_id"`
	UserInput               string           `json:"user_input"`
	ThinkingProcess         *ThinkingProcess `json:"thinking_process,omitempty"`
	ExtractedInfo           ExtractedInfo    `json:"extracted_info"`
	Questions               []Question       `json:"questions"`
	EstimatedCompletionTime string           `json:"estimated_completion_time"`
	AIAnalysis              string           `json:"ai_analysis"`
	QuestionGenerationLogic string           `json:"question_generation_logic"`
}

// SummarizeRequirementsResponse 需求总结响应结构
type SummarizeRequirementsResponse struct {
	SessionID           string              `json:"session_id"`
	ThinkingProcess     *ThinkingProcess    `json:"thinking_process,omitempty"`
	RequirementsSummary RequirementsSummary `json:"requirements_summary"`
	SummaryDescription  string              `json:"summary_description"` // 用于前端展示的简洁描述（可修改）
	AIInsights          string              `json:"ai_insights"`
	NextStep            string              `json:"next_step"`
	IsPreview           bool                `json:"is_preview"` // 标识这是预览模式，用户可修改
}

// StartPlanningRequest 开始规划请求结构
type StartPlanningRequest struct {
	SessionID           string `json:"session_id" binding:"required"`
	FinalDescription    string `json:"final_description" binding:"required"` // 用户最终确认的描述
	EnableThinking      bool   `json:"enable_thinking"`
	EnableStreaming     bool   `json:"enable_streaming"`
	PlanningDepth       string `json:"planning_depth"` // basic/detailed/comprehensive
	IncludeAlternatives bool   `json:"include_alternatives"`
}

// RequirementsSummary 需求总结结构
type RequirementsSummary struct {
	TravelProfile      TravelProfile      `json:"travel_profile"`
	Accommodation      AccommodationPref  `json:"accommodation"`
	Dining             DiningPref         `json:"dining"`
	Activities         ActivitiesPref     `json:"activities"`
	Transportation     TransportationPref `json:"transportation"`
	SchedulePreference SchedulePref       `json:"schedule_preference"`
	BudgetAllocation   BudgetAllocation   `json:"budget_allocation"`
}

// TravelProfile 旅行档案
type TravelProfile struct {
	Type  string `json:"type"`
	Style string `json:"style"`
	Pace  string `json:"pace"`
}

// AccommodationPref 住宿偏好
type AccommodationPref struct {
	Type           string `json:"type"`
	Preference     string `json:"preference"`
	SpecialRequest string `json:"special_request"`
}

// DiningPref 餐饮偏好
type DiningPref struct {
	Focus       []string `json:"focus"`
	MustTry     []string `json:"must_try"`
	Description string   `json:"description"`
}

// ActivitiesPref 活动偏好
type ActivitiesPref struct {
	Cultural    []string `json:"cultural"`
	Photography []string `json:"photography"`
	Leisure     []string `json:"leisure"`
}

// TransportationPref 交通偏好
type TransportationPref struct {
	Primary     string `json:"primary"`
	Secondary   string `json:"secondary"`
	Description string `json:"description"`
}

// SchedulePref 时间安排偏好
type SchedulePref struct {
	Pace            string `json:"pace"`
	DailyActivities string `json:"daily_activities"`
	RestTime        string `json:"rest_time"`
}

// BudgetAllocation 预算分配
type BudgetAllocation struct {
	Total          string `json:"total"`
	Accommodation  string `json:"accommodation"`
	Dining         string `json:"dining"`
	Activities     string `json:"activities"`
	Transportation string `json:"transportation"`
	Shopping       string `json:"shopping"`
}

// CreateTravelSession 创建旅行会话
func CreateTravelSession(session *TravelSession) error {
	if err := db.Create(session).Error; err != nil {
		return err
	}
	return nil
}

// GetTravelSessionByID 根据SessionID获取旅行会话
func GetTravelSessionByID(sessionID string) (*TravelSession, error) {
	var session TravelSession
	err := db.Where("session_id = ? AND deleted_on = ?", sessionID, 0).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateTravelSession 更新旅行会话
func UpdateTravelSession(sessionID string, data interface{}) error {
	return db.Model(&TravelSession{}).Where("session_id = ?", sessionID).Updates(data).Error
}

// DeleteTravelSession 删除旅行会话
func DeleteTravelSession(sessionID string) error {
	return db.Where("session_id = ?", sessionID).Delete(&TravelSession{}).Error
}

// CreateTravelResearch 创建旅行研究任务
func CreateTravelResearch(research *TravelResearch) error {
	return db.Create(research).Error
}

// GetTravelResearchByTaskID 根据任务ID获取研究记录
func GetTravelResearchByTaskID(taskID string) (*TravelResearch, error) {
	var research TravelResearch
	err := db.Where("task_id = ?", taskID).First(&research).Error
	return &research, err
}

// UpdateTravelResearch 更新研究任务
func UpdateTravelResearch(taskID string, updates map[string]interface{}) error {
	return db.Model(&TravelResearch{}).Where("task_id = ?", taskID).Updates(updates).Error
}

// CreateTravelReport 创建旅行报告
func CreateTravelReport(report *TravelReport) error {
	return db.Create(report).Error
}

// GetTravelReportByID 根据报告ID获取报告
func GetTravelReportByID(reportID string) (*TravelReport, error) {
	var report TravelReport
	err := db.Where("report_id = ?", reportID).First(&report).Error
	return &report, err
}

// UpdateTravelReport 更新旅行报告
func UpdateTravelReport(reportID string, updates map[string]interface{}) error {
	return db.Model(&TravelReport{}).Where("report_id = ?", reportID).Updates(updates).Error
}

// CreateDeepTravelPlan 创建深度旅行计划
func CreateDeepTravelPlan(plan *DeepTravelPlan) error {
	return db.Create(plan).Error
}

// GetDeepTravelPlanByID 根据计划ID获取深度旅行计划
func GetDeepTravelPlanByID(planID string) (*DeepTravelPlan, error) {
	var plan DeepTravelPlan
	err := db.Where("plan_id = ?", planID).First(&plan).Error
	return &plan, err
}

// UpdateDeepTravelPlan 更新深度旅行计划
func UpdateDeepTravelPlan(planID string, updates map[string]interface{}) error {
	return db.Model(&DeepTravelPlan{}).Where("plan_id = ?", planID).Updates(updates).Error
}

// CreateDeepTravelInteraction 创建深度旅行交互记录
func CreateDeepTravelInteraction(interaction *DeepTravelInteraction) error {
	return db.Create(interaction).Error
}

// GetDeepTravelInteractionsByPlanID 根据计划ID获取交互记录
func GetDeepTravelInteractionsByPlanID(planID string) ([]DeepTravelInteraction, error) {
	var interactions []DeepTravelInteraction
	err := db.Where("plan_id = ?", planID).Order("created_on ASC").Find(&interactions).Error
	return interactions, err
}

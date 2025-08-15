package models

import (
	"time"
)

// TravelResearch 旅行研究任务表
type TravelResearch struct {
	Model
	TaskID        string     `json:"task_id" gorm:"unique_index;not null"`
	SessionID     string     `json:"session_id" gorm:"index;not null"`
	Status        string     `json:"status"`                              // pending/running/completed/failed
	ResearchType  string     `json:"research_type"`                       // destinations/attractions/hotels/restaurants/transport
	Progress      int        `json:"progress"`                            // 0-100进度百分比
	CurrentStage  string     `json:"current_stage"`                       // 当前研究阶段描述
	DataSources   string     `json:"data_sources" gorm:"type:json"`       // 已访问的数据源列表
	RawData       string     `json:"raw_data" gorm:"type:longtext"`       // 原始数据JSON
	ProcessedData string     `json:"processed_data" gorm:"type:longtext"` // AI处理后的数据
	ErrorMessage  string     `json:"error_message"`                       // 错误信息
	StartTime     time.Time  `json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	EstimatedTime int        `json:"estimated_time"` // 预计完成时间(秒)
}

// TravelReport 旅行报告表
type TravelReport struct {
	Model
	ReportID      string     `json:"report_id" gorm:"unique_index;not null"`
	SessionID     string     `json:"session_id" gorm:"index;not null"`
	Title         string     `json:"title"`
	Content       string     `json:"content" gorm:"type:longtext"` // 报告内容(HTML/Markdown)
	ContentType   string     `json:"content_type"`                 // html/markdown/pdf
	FileURL       string     `json:"file_url"`                     // 云存储文件URL
	FileSize      int64      `json:"file_size"`                    // 文件大小(字节)
	GeneratedBy   string     `json:"generated_by"`                 // AI模型标识
	TemplateType  string     `json:"template_type"`                // 使用的模板类型
	ShareURL      string     `json:"share_url"`                    // 分享链接
	ShareExpiry   *time.Time `json:"share_expiry"`                 // 分享链接过期时间
	DownloadCount int        `json:"download_count"`               // 下载次数
	Status        string     `json:"status"`                       // generating/completed/error
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ResearchProgress 研究进度推送数据结构
type ResearchProgress struct {
	TaskID    string                 `json:"task_id"`
	SessionID string                 `json:"session_id"`
	EventType string                 `json:"event_type"`     // PROGRESS_UPDATE/STAGE_CHANGE/DATA_FOUND/COMPLETED/ERROR
	Progress  int                    `json:"progress"`       // 0-100
	Stage     string                 `json:"stage"`          // 当前阶段描述
	Message   string                 `json:"message"`        // 详细消息
	Sources   []string               `json:"sources"`        // 当前访问的数据源
	Data      map[string]interface{} `json:"data,omitempty"` // 阶段性数据
	Timestamp time.Time              `json:"timestamp"`
}

// ResearchTask 研究任务请求
type ResearchTaskRequest struct {
	SessionID       string            `json:"session_id" binding:"required"`
	ResearchType    string            `json:"research_type" binding:"required"` // destinations/attractions/hotels/restaurants/transport/all
	Priority        string            `json:"priority"`                         // high/medium/low
	DataSources     []string          `json:"data_sources"`                     // 指定数据源
	Filters         map[string]string `json:"filters"`                          // 过滤条件
	EnableStreaming bool              `json:"enable_streaming"`                 // 是否启用流式推送
}

// ResearchTaskResponse 研究任务响应
type ResearchTaskResponse struct {
	TaskID        string    `json:"task_id"`
	SessionID     string    `json:"session_id"`
	Status        string    `json:"status"`
	EstimatedTime int       `json:"estimated_time"` // 预计完成时间(秒)
	Message       string    `json:"message"`
	ProgressURL   string    `json:"progress_url"` // SSE进度推送URL
	CreatedAt     time.Time `json:"created_at"`
}

// ReportGenerationRequest 报告生成请求
type ReportGenerationRequest struct {
	SessionID       string   `json:"session_id" binding:"required"`
	ReportType      string   `json:"report_type"`      // detailed/summary/custom
	Format          string   `json:"format"`           // html/pdf
	TemplateStyle   string   `json:"template_style"`   // elegant/simple/travel_magazine
	IncludeSections []string `json:"include_sections"` // 包含的章节
	CustomTitle     string   `json:"custom_title"`     // 自定义标题
}

// ReportGenerationResponse 报告生成响应
type ReportGenerationResponse struct {
	ReportID    string    `json:"report_id"`
	SessionID   string    `json:"session_id"`
	Title       string    `json:"title"`
	Status      string    `json:"status"`
	FileURL     string    `json:"file_url,omitempty"`
	ShareURL    string    `json:"share_url,omitempty"`
	PreviewURL  string    `json:"preview_url,omitempty"`
	FileSize    int64     `json:"file_size,omitempty"`
	GeneratedAt time.Time `json:"generated_at"`
}

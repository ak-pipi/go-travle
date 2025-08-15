package mcp

import (
	"context"
	"time"
)

// MCPMessage MCP 协议消息结构
type MCPMessage struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"` // request, response, notification
	Method    string                 `json:"method,omitempty"`
	Params    map[string]interface{} `json:"params,omitempty"`
	Result    interface{}            `json:"result,omitempty"`
	Error     *MCPError              `json:"error,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// MCPError MCP 错误结构
type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// MCPAgent MCP 智能体接口
type MCPAgent interface {
	// 基础信息
	GetID() string
	GetName() string
	GetDescription() string
	GetCapabilities() []string

	// 消息处理
	HandleMessage(ctx context.Context, msg *MCPMessage) (*MCPMessage, error)
	SendMessage(ctx context.Context, to string, msg *MCPMessage) error

	// 生命周期
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	GetStatus() AgentStatus
}

// AgentStatus 智能体状态
type AgentStatus string

const (
	StatusIdle       AgentStatus = "idle"
	StatusProcessing AgentStatus = "processing"
	StatusCompleted  AgentStatus = "completed"
	StatusError      AgentStatus = "error"
	StatusStopped    AgentStatus = "stopped"
)

// MCPBroker MCP 消息代理
type MCPBroker interface {
	RegisterAgent(agent MCPAgent) error
	UnregisterAgent(agentID string) error
	SendMessage(from, to string, msg *MCPMessage) error
	BroadcastMessage(from string, msg *MCPMessage) error
	GetAgent(agentID string) (MCPAgent, error)
	GetAllAgents() []MCPAgent
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// TaskDefinition 任务定义
type TaskDefinition struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Description  string                 `json:"description"`
	Type         string                 `json:"type"` // research, analysis, planning, etc.
	Priority     int                    `json:"priority"`
	Dependencies []string               `json:"dependencies"` // 依赖的其他任务ID
	Parameters   map[string]interface{} `json:"parameters"`
	Timeout      time.Duration          `json:"timeout"`
}

// TaskResult 任务结果
type TaskResult struct {
	TaskID    string                 `json:"task_id"`
	AgentID   string                 `json:"agent_id"`
	Status    string                 `json:"status"` // success, failed, timeout
	Result    interface{}            `json:"result"`
	Markdown  string                 `json:"markdown"`
	Metadata  map[string]interface{} `json:"metadata"`
	StartTime time.Time              `json:"start_time"`
	EndTime   time.Time              `json:"end_time"`
	Error     string                 `json:"error,omitempty"`
}

// AgentFactory 智能体工厂接口
type AgentFactory interface {
	CreateAgent(taskDef *TaskDefinition) (MCPAgent, error)
	GetSupportedTypes() []string
}

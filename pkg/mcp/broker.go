package mcp

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"go-gin-example/pkg/stream"

	"github.com/gin-gonic/gin"
)

// DefaultBroker 默认 MCP 消息代理实现
type DefaultBroker struct {
	agents     map[string]MCPAgent
	messages   chan *RoutedMessage
	mutex      sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
	sseManager *stream.SSEManager
	sessionID  string
}

// RoutedMessage 路由消息
type RoutedMessage struct {
	From string
	To   string
	Msg  *MCPMessage
}

// NewDefaultBroker 创建默认消息代理
func NewDefaultBroker(sessionID string, sseManager *stream.SSEManager) *DefaultBroker {
	ctx, cancel := context.WithCancel(context.Background())
	return &DefaultBroker{
		agents:     make(map[string]MCPAgent),
		messages:   make(chan *RoutedMessage, 1000),
		ctx:        ctx,
		cancel:     cancel,
		sseManager: sseManager,
		sessionID:  sessionID,
	}
}

// RegisterAgent 注册智能体
func (b *DefaultBroker) RegisterAgent(agent MCPAgent) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	agentID := agent.GetID()
	if _, exists := b.agents[agentID]; exists {
		return fmt.Errorf("agent %s already registered", agentID)
	}

	b.agents[agentID] = agent
	log.Printf("🤖 注册智能体: %s (%s)", agentID, agent.GetName())

	// 通知前端有新智能体注册
	b.notifyFrontend("agent_registered", gin.H{
		"agent_id":     agentID,
		"agent_name":   agent.GetName(),
		"description":  agent.GetDescription(),
		"capabilities": agent.GetCapabilities(),
	})

	return nil
}

// UnregisterAgent 注销智能体
func (b *DefaultBroker) UnregisterAgent(agentID string) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if _, exists := b.agents[agentID]; !exists {
		return fmt.Errorf("agent %s not found", agentID)
	}

	delete(b.agents, agentID)
	log.Printf("🚫 注销智能体: %s", agentID)

	b.notifyFrontend("agent_unregistered", gin.H{
		"agent_id": agentID,
	})

	return nil
}

// SendMessage 发送消息
func (b *DefaultBroker) SendMessage(from, to string, msg *MCPMessage) error {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	if to != "" && to != "broadcast" {
		if _, exists := b.agents[to]; !exists {
			return fmt.Errorf("target agent %s not found", to)
		}
	}

	routedMsg := &RoutedMessage{
		From: from,
		To:   to,
		Msg:  msg,
	}

	select {
	case b.messages <- routedMsg:
		return nil
	case <-b.ctx.Done():
		// broker已停止，返回错误但不panic
		return fmt.Errorf("broker is stopped")
	default:
		return fmt.Errorf("message queue full")
	}
}

// BroadcastMessage 广播消息
func (b *DefaultBroker) BroadcastMessage(from string, msg *MCPMessage) error {
	return b.SendMessage(from, "broadcast", msg)
}

// GetAgent 获取智能体
func (b *DefaultBroker) GetAgent(agentID string) (MCPAgent, error) {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	agent, exists := b.agents[agentID]
	if !exists {
		return nil, fmt.Errorf("agent %s not found", agentID)
	}

	return agent, nil
}

// GetAllAgents 获取所有智能体
func (b *DefaultBroker) GetAllAgents() []MCPAgent {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	agents := make([]MCPAgent, 0, len(b.agents))
	for _, agent := range b.agents {
		agents = append(agents, agent)
	}

	return agents
}

// Start 启动代理
func (b *DefaultBroker) Start(ctx context.Context) error {
	log.Printf("🚀 启动 MCP 消息代理")

	go b.messageLoop()

	return nil
}

// Stop 停止代理
func (b *DefaultBroker) Stop(ctx context.Context) error {
	log.Printf("🛑 停止 MCP 消息代理")

	// 首先停止所有智能体
	b.mutex.RLock()
	agents := make([]MCPAgent, 0, len(b.agents))
	for _, agent := range b.agents {
		agents = append(agents, agent)
	}
	b.mutex.RUnlock()

	for _, agent := range agents {
		if err := agent.Stop(ctx); err != nil {
			log.Printf("⚠️ 停止智能体失败 %s: %v", agent.GetID(), err)
		}
	}

	// 然后停止消息循环和关闭通道
	b.cancel()
	close(b.messages)

	return nil
}

// messageLoop 消息循环
func (b *DefaultBroker) messageLoop() {
	for {
		select {
		case <-b.ctx.Done():
			return
		case routedMsg := <-b.messages:
			if routedMsg == nil {
				return
			}
			b.handleRoutedMessage(routedMsg)
		}
	}
}

// handleRoutedMessage 处理路由消息
func (b *DefaultBroker) handleRoutedMessage(routedMsg *RoutedMessage) {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	// 记录消息传递
	b.notifyFrontend("message_sent", gin.H{
		"from":      routedMsg.From,
		"to":        routedMsg.To,
		"message":   routedMsg.Msg,
		"timestamp": time.Now().Format(time.RFC3339),
	})

	if routedMsg.To == "broadcast" {
		// 广播给所有智能体
		for agentID, agent := range b.agents {
			if agentID != routedMsg.From {
				go b.deliverMessage(agent, routedMsg.Msg)
			}
		}
	} else {
		// 发送给特定智能体
		if agent, exists := b.agents[routedMsg.To]; exists {
			go b.deliverMessage(agent, routedMsg.Msg)
		}
	}
}

// deliverMessage 投递消息给智能体
func (b *DefaultBroker) deliverMessage(agent MCPAgent, msg *MCPMessage) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("⚠️ 投递消息给智能体 %s 时发生panic: %v", agent.GetID(), r)
		}
	}()

	ctx, cancel := context.WithTimeout(b.ctx, 30*time.Second)
	defer cancel()

	response, err := agent.HandleMessage(ctx, msg)
	if err != nil {
		log.Printf("⚠️ 智能体 %s 处理消息失败: %v", agent.GetID(), err)
		b.notifyFrontend("agent_error", gin.H{
			"agent_id": agent.GetID(),
			"error":    err.Error(),
			"message":  msg,
		})
		return
	}

	if response != nil {
		log.Printf("📨 智能体 %s 生成响应", agent.GetID())
		b.notifyFrontend("agent_response", gin.H{
			"agent_id": agent.GetID(),
			"response": response,
		})
	}
}

// notifyFrontend 通知前端
func (b *DefaultBroker) notifyFrontend(eventType string, data gin.H) {
	if b.sseManager != nil {
		event := stream.SSEEvent{
			Event: eventType,
			Data:  data,
		}
		b.sseManager.SendToClient(b.sessionID, event)
	}
}

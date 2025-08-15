package stream

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"go-gin-example/models"

	"github.com/gin-gonic/gin"
)

// SSEEvent SSE事件结构
type SSEEvent struct {
	ID    string      `json:"id,omitempty"`
	Event string      `json:"event,omitempty"`
	Data  interface{} `json:"data"`
	Retry int         `json:"retry,omitempty"`
}

// SSEManager SSE连接管理器
type SSEManager struct {
	clients map[string]chan SSEEvent
}

// NewSSEManager 创建SSE管理器
func NewSSEManager() *SSEManager {
	return &SSEManager{
		clients: make(map[string]chan SSEEvent),
	}
}

// AddClient 添加客户端
func (sm *SSEManager) AddClient(clientID string) chan SSEEvent {
	ch := make(chan SSEEvent, 100)
	sm.clients[clientID] = ch
	return ch
}

// RemoveClient 移除客户端
func (sm *SSEManager) RemoveClient(clientID string) {
	if ch, exists := sm.clients[clientID]; exists {
		close(ch)
		delete(sm.clients, clientID)
	}
}

// SendToClient 发送消息给特定客户端
func (sm *SSEManager) SendToClient(clientID string, event SSEEvent) {
	if ch, exists := sm.clients[clientID]; exists {
		select {
		case ch <- event:
		default:
			log.Printf("⚠️ SSE通道已满，跳过消息: %s", clientID)
		}
	}
}

// SetupSSEHeaders 设置SSE响应头
func SetupSSEHeaders(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")
	c.Status(http.StatusOK)
}

// WriteSSEMessage 写入SSE消息
func WriteSSEMessage(c *gin.Context, event SSEEvent) error {
	if event.ID != "" {
		if _, err := c.Writer.WriteString(fmt.Sprintf("id: %s\n", event.ID)); err != nil {
			return err
		}
	}

	if event.Event != "" {
		if _, err := c.Writer.WriteString(fmt.Sprintf("event: %s\n", event.Event)); err != nil {
			return err
		}
	}

	if event.Retry > 0 {
		if _, err := c.Writer.WriteString(fmt.Sprintf("retry: %d\n", event.Retry)); err != nil {
			return err
		}
	}

	// 将数据序列化为JSON
	dataBytes, err := json.Marshal(event.Data)
	if err != nil {
		return err
	}

	// 写入数据
	if _, err := c.Writer.WriteString(fmt.Sprintf("data: %s\n\n", string(dataBytes))); err != nil {
		return err
	}

	// 刷新缓冲区
	c.Writer.Flush()
	return nil
}

// StreamResearchProgress 流式推送研究进度
func StreamResearchProgress(c *gin.Context, progressChan <-chan models.ResearchProgress) {
	SetupSSEHeaders(c)

	// 发送连接成功消息
	connectedEvent := SSEEvent{
		ID:    "connected",
		Event: "connected",
		Data: map[string]interface{}{
			"message":   "连接成功，开始接收研究进度",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	}

	if err := WriteSSEMessage(c, connectedEvent); err != nil {
		log.Printf("❌ 发送连接消息失败: %v", err)
		return
	}

	// 设置心跳
	heartbeatTicker := time.NewTicker(30 * time.Second)
	defer heartbeatTicker.Stop()

	for {
		select {
		case progress, ok := <-progressChan:
			if !ok {
				// 通道已关闭，发送完成消息
				completeEvent := SSEEvent{
					ID:    "stream_end",
					Event: "stream_end",
					Data: map[string]interface{}{
						"message":   "研究进度推送结束",
						"timestamp": time.Now().Format(time.RFC3339),
					},
				}
				WriteSSEMessage(c, completeEvent)
				return
			}

			// 发送进度更新
			progressEvent := SSEEvent{
				ID:    fmt.Sprintf("progress_%d", progress.Progress),
				Event: progress.EventType,
				Data:  progress,
			}

			if err := WriteSSEMessage(c, progressEvent); err != nil {
				log.Printf("❌ 发送进度消息失败: %v", err)
				return
			}

		case <-heartbeatTicker.C:
			// 发送心跳
			heartbeatEvent := SSEEvent{
				Event: "heartbeat",
				Data: map[string]interface{}{
					"timestamp": time.Now().Format(time.RFC3339),
				},
			}

			if err := WriteSSEMessage(c, heartbeatEvent); err != nil {
				log.Printf("❌ 发送心跳失败: %v", err)
				return
			}

		case <-c.Request.Context().Done():
			// 客户端断开连接
			log.Printf("🔌 客户端断开SSE连接")
			return
		}
	}
}

// StreamReportGeneration 流式推送报告生成进度
func StreamReportGeneration(c *gin.Context, reportID string, updateChan <-chan map[string]interface{}) {
	SetupSSEHeaders(c)

	// 发送开始消息
	startEvent := SSEEvent{
		ID:    "generation_start",
		Event: "generation_start",
		Data: map[string]interface{}{
			"report_id": reportID,
			"message":   "开始生成旅行报告",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	}

	if err := WriteSSEMessage(c, startEvent); err != nil {
		log.Printf("❌ 发送开始消息失败: %v", err)
		return
	}

	// 监听更新
	for {
		select {
		case update, ok := <-updateChan:
			if !ok {
				// 生成完成
				completeEvent := SSEEvent{
					ID:    "generation_complete",
					Event: "generation_complete",
					Data: map[string]interface{}{
						"report_id": reportID,
						"message":   "报告生成完成",
						"timestamp": time.Now().Format(time.RFC3339),
					},
				}
				WriteSSEMessage(c, completeEvent)
				return
			}

			// 发送更新
			updateEvent := SSEEvent{
				Event: "generation_update",
				Data:  update,
			}

			if err := WriteSSEMessage(c, updateEvent); err != nil {
				log.Printf("❌ 发送更新消息失败: %v", err)
				return
			}

		case <-c.Request.Context().Done():
			// 客户端断开连接
			log.Printf("🔌 客户端断开报告生成SSE连接")
			return
		}
	}
}

// SendErrorEvent 发送错误事件
func SendErrorEvent(c *gin.Context, err error) {
	errorEvent := SSEEvent{
		Event: "error",
		Data: map[string]interface{}{
			"error":     err.Error(),
			"timestamp": time.Now().Format(time.RFC3339),
		},
	}
	WriteSSEMessage(c, errorEvent)
}

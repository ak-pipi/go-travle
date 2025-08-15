package v1

import (
	"net/http"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"

	"github.com/gin-gonic/gin"
)

// @Summary 创建演示旅行会话
// @Description 创建一个演示用的旅行会话，用于测试深度研究功能
// @Accept json
// @Produce json
// @Success 200 {object} app.Response
// @Router /api/v1/demo/create-session [post]
func CreateDemoTravelSession(c *gin.Context) {
	appG := app.Gin{C: c}
	
	// 创建演示会话
	session := &models.TravelSession{
		SessionID:           "travel_session_demo123",
		Status:              "init",
		UserInput:           "我想去大理旅游3天，预算3000元，想体验当地文化和美食",
		BasicRequirements:   `{"destination":"大理","duration":"3天","budget":"3000元","interests":["文化体验","美食"]}`,
		GeneratedQuestions:  "[]",
		UserAnswers:         "[]",
		RequirementsSummary: "",
		FinalDescription:    "用户希望在大理进行为期3天的文化美食之旅，预算控制在3000元以内，重点体验当地白族文化和品尝地道美食。",
		TravelPlan:          "",
		AIAnalysis:          "",
		ResearchTaskID:      "",
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	
	// 检查是否已存在
	existingSession, _ := models.GetTravelSessionByID(session.SessionID)
	if existingSession != nil {
		appG.Response(http.StatusOK, e.SUCCESS, map[string]interface{}{
			"message":    "演示会话已存在",
			"session_id": session.SessionID,
			"status":     existingSession.Status,
		})
		return
	}
	
	// 创建会话
	if err := models.CreateTravelSession(session); err != nil {
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "创建演示会话失败: " + err.Error(),
		})
		return
	}
	
	appG.Response(http.StatusOK, e.SUCCESS, map[string]interface{}{
		"message":         "演示会话创建成功",
		"session_id":      session.SessionID,
		"user_input":      session.UserInput,
		"final_description": session.FinalDescription,
		"next_step":       "现在可以调用深度研究接口开始研究",
		"research_api":    "/api/v1/research/start",
	})
}
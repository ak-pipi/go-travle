package v1

import (
	"net/http"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"
	"go-gin-example/service"

	"github.com/gin-gonic/gin"
)

// @Summary 测试AI需求总结功能
// @Description 测试AI根据用户需求和交互回答生成智能需求总结
// @Accept json
// @Produce json
// @Success 200 {object} app.Response
// @Router /api/v1/test/ai-summary [post]
func TestAISummary(c *gin.Context) {
	appG := app.Gin{C: c}

	var req struct {
		UserInput string                       `json:"user_input" binding:"required"`
		Responses []models.InteractionResponse `json:"responses"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, map[string]string{
			"error": "请求参数无效: " + err.Error(),
		})
		return
	}

	// 创建深度旅行服务
	deepTravelService := service.NewDeepTravelService()

	// 1. 首先提取需求
	extractedRequirements, err := deepTravelService.ExtractRequirementsWithAI(req.UserInput, false)
	if err != nil {
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "需求提取失败: " + err.Error(),
		})
		return
	}

	// 2. 生成需求总结
	requirementsJSON := deepTravelService.MarshalToJSON(extractedRequirements)
	responsesJSON := deepTravelService.MarshalToJSON(req.Responses)

	summary := deepTravelService.GenerateRequirementsSummary(requirementsJSON, responsesJSON)

	// 构建响应
	response := map[string]interface{}{
		"user_input":             req.UserInput,
		"extracted_requirements": extractedRequirements,
		"user_responses":         req.Responses,
		"ai_generated_summary":   summary,
		"summary_length":         len(summary),
		"editable":               true,
		"message":                "AI已根据您的需求和偏好生成专属需求总结，您可以进行修改",
	}

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

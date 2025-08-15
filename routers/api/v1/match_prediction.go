package v1

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"
	"go-gin-example/pkg/gemini"
	"go-gin-example/service/football_service"

	"github.com/gin-gonic/gin"
)

// MatchPredictionRequest 比赛预测请求结构
type MatchPredictionRequest struct {
	Team1           string `json:"team1" binding:"required" example:"巴塞罗那"`
	Team2           string `json:"team2" binding:"required" example:"皇家马德里"`
	EnableThinking  bool   `json:"enable_thinking" example:"true"`  // 是否启用思考功能
	EnableStreaming bool   `json:"enable_streaming" example:"true"` // 是否启用流式响应
	ForceRefresh    bool   `json:"force_refresh" example:"false"`   // 是否强制刷新数据
}

// MatchPredictionResponse 比赛预测响应结构
type MatchPredictionResponse struct {
	Team1          string                `json:"team1"`
	Team2          string                `json:"team2"`
	Prediction     string                `json:"prediction"`
	MatchData      *models.FootballMatch `json:"match_data,omitempty"`
	EnableThinking bool                  `json:"enable_thinking"`
	RequestID      string                `json:"request_id"`
	Duration       string                `json:"duration"`
	APIDuration    string                `json:"api_duration"`
	DataFromCache  bool                  `json:"data_from_cache"`
	LotteryData    bool                  `json:"lottery_data"`
}

// @Summary 预测足球比赛结果
// @Description 基于两支球队的历史数据和当前状态，预测比赛结果。支持思考功能，可以看到AI的分析过程。会先查询数据库，如果没有数据则从体彩网获取。
// @Accept json
// @Produce json
// @Param team1 body string true "主队名称"
// @Param team2 body string true "客队名称"
// @Param enable_thinking body bool false "是否启用思考功能（默认true）"
// @Param enable_streaming body bool false "是否启用流式响应（默认true）"
// @Param force_refresh body bool false "是否强制刷新数据（默认false）"
// @Success 200 {object} app.Response
// @Failure 400 {object} app.Response
// @Failure 500 {object} app.Response
// @Router /api/v1/match-prediction [post]
func PredictMatch(c *gin.Context) {
	startTime := time.Now()
	requestID := fmt.Sprintf("req_%d", startTime.UnixNano())

	log.Printf("[%s] 🏈 开始处理比赛预测请求", requestID)
	log.Printf("[%s] 📍 客户端IP: %s", requestID, c.ClientIP())
	log.Printf("[%s] 📍 请求方法: %s", requestID, c.Request.Method)
	log.Printf("[%s] 📍 请求路径: %s", requestID, c.Request.URL.Path)

	appG := app.Gin{C: c}

	// 解析请求参数
	log.Printf("[%s] 🔍 开始解析请求参数", requestID)
	var req MatchPredictionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[%s] ❌ 参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, nil)
		return
	}

	// 设置默认值
	if req.EnableThinking == false && req.EnableStreaming == false {
		req.EnableThinking = true  // 默认启用思考功能
		req.EnableStreaming = true // 默认启用流式响应
	}

	log.Printf("[%s] ✅ 参数解析成功 - 主队: %s, 客队: %s, 思考功能: %v, 流式响应: %v, 强制刷新: %v",
		requestID, req.Team1, req.Team2, req.EnableThinking, req.EnableStreaming, req.ForceRefresh)

	// 获取比赛数据
	var matchData *models.FootballMatch
	var dataFromCache bool
	var lotteryData bool

	if !req.ForceRefresh {
		// 先尝试从数据库获取数据
		log.Printf("[%s] 🔍 查询数据库中的比赛数据", requestID)
		if dbMatch, err := models.GetMatchByTeams(req.Team1, req.Team2); err == nil {
			matchData = dbMatch
			dataFromCache = true
			log.Printf("[%s] ✅ 从数据库获取到比赛数据", requestID)
		} else {
			log.Printf("[%s] ⚠️ 数据库中未找到比赛数据: %v", requestID, err)
		}
	}

	// 如果数据库中没有数据或强制刷新，从体彩网获取
	if matchData == nil {
		log.Printf("[%s] 🌐 从体彩网获取比赛数据", requestID)
		footballService := football_service.NewFootballDataService()

		if lotteryMatch, err := footballService.GetMatchDataFromLottery(req.Team1, req.Team2); err == nil {
			matchData = lotteryMatch
			lotteryData = true

			// 保存到数据库
			log.Printf("[%s] 💾 保存比赛数据到数据库", requestID)
			if err := models.CreateMatch(matchData); err != nil {
				log.Printf("[%s] ⚠️ 保存到数据库失败: %v", requestID, err)
			} else {
				log.Printf("[%s] ✅ 比赛数据已保存到数据库", requestID)
			}
		} else {
			log.Printf("[%s] ❌ 从体彩网获取数据失败: %v", requestID, err)
		}
	}

	// 创建 Gemini 客户端
	log.Printf("[%s] 🔧 创建Gemini客户端", requestID)
	client := gemini.NewClient()
	log.Printf("[%s] ✅ Gemini客户端创建成功", requestID)

	// 构建增强的提示词
	enhancedPrompt := buildEnhancedPrompt(req.Team1, req.Team2, matchData)

	// 调用 Gemini API 生成预测
	log.Printf("[%s] 🚀 开始调用Gemini API生成预测", requestID)
	apiStartTime := time.Now()

	var prediction string
	var err error

	if req.EnableThinking {
		log.Printf("[%s] 🧠 使用思考模式生成预测", requestID)
		prediction, err = client.GenerateContent(enhancedPrompt)
	} else {
		log.Printf("[%s] ⚡ 使用简单模式生成预测", requestID)
		prediction, err = client.GenerateContentSimple(enhancedPrompt)
	}

	apiDuration := time.Since(apiStartTime)

	if err != nil {
		log.Printf("[%s] ❌ Gemini API调用失败: %v", requestID, err)
		log.Printf("[%s] ⏱️ API调用耗时: %v", requestID, apiDuration)
		appG.Response(http.StatusInternalServerError, e.ERROR, map[string]string{
			"error": "预测服务暂时不可用: " + err.Error(),
		})
		return
	}

	log.Printf("[%s] ✅ Gemini API调用成功", requestID)
	log.Printf("[%s] ⏱️ API调用耗时: %v", requestID, apiDuration)
	log.Printf("[%s] 📝 预测结果长度: %d字符", requestID, len(prediction))

	// 返回成功响应
	totalDuration := time.Since(startTime)
	log.Printf("[%s] 🎉 请求处理完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, totalDuration)

	response := MatchPredictionResponse{
		Team1:          req.Team1,
		Team2:          req.Team2,
		Prediction:     prediction,
		MatchData:      matchData,
		EnableThinking: req.EnableThinking,
		RequestID:      requestID,
		Duration:       totalDuration.String(),
		APIDuration:    apiDuration.String(),
		DataFromCache:  dataFromCache,
		LotteryData:    lotteryData,
	}

	appG.Response(http.StatusOK, e.SUCCESS, response)
}

// buildEnhancedPrompt 构建增强的提示词
func buildEnhancedPrompt(team1, team2 string, matchData *models.FootballMatch) string {
	basePrompt := fmt.Sprintf(`请分析%s和%s这两支足球队的比赛，并给出详细的预测结果。请考虑以下因素：
1. 两支球队的历史交锋记录
2. 最近的比赛状态和表现
3. 球员伤病情况
4. 主客场优势
5. 联赛排名和积分情况

请以JSON格式返回预测结果，包含以下字段：
{
  "prediction": "预测结果（如：主队胜/客队胜/平局）",
  "confidence": "置信度（0-100）",
  "score": "预测比分（如：2-1）",
  "analysis": "详细分析",
  "key_factors": ["关键因素1", "关键因素2", "关键因素3"]
}

请确保返回的是有效的JSON格式。`, team1, team2)

	// 如果有体彩数据，添加到提示词中
	if matchData != nil {
		enhancedPrompt := fmt.Sprintf(`%s

额外数据信息：
- 联赛：%s
- 比赛时间：%s
- 比赛状态：%s
- 主胜赔率：%.2f
- 平局赔率：%.2f
- 客胜赔率：%.2f
- 主队排名：%s
- 客队排名：%s
- 主队近期战绩：%s
- 客队近期战绩：%s
- 主队伤病：%s
- 客队伤病：%s
- 天气：%s
- 比赛场地：%s
- 数据来源：%s

请基于以上数据进行分析预测。`, basePrompt,
			matchData.LeagueName,
			matchData.MatchTime.Format("2006-01-02 15:04:05"),
			matchData.MatchStatus,
			matchData.HomeOdds,
			matchData.DrawOdds,
			matchData.AwayOdds,
			formatRank(matchData.HomeRank),
			formatRank(matchData.AwayRank),
			matchData.HomeForm,
			matchData.AwayForm,
			matchData.HomeInjuries,
			matchData.AwayInjuries,
			matchData.Weather,
			matchData.Stadium,
			matchData.DataSource)

		return enhancedPrompt
	}

	return basePrompt
}

// formatRank 格式化排名
func formatRank(rank *int) string {
	if rank == nil {
		return "未知"
	}
	return fmt.Sprintf("第%d名", *rank)
}

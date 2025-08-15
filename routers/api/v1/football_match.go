package v1

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"go-gin-example/models"
	"go-gin-example/pkg/app"
	"go-gin-example/pkg/e"
	"go-gin-example/service/football_service"

	"github.com/gin-gonic/gin"
)

// MatchQueryRequest 比赛查询请求结构
type MatchQueryRequest struct {
	HomeTeam     string `json:"home_team" form:"home_team" example:"巴塞罗那"`
	AwayTeam     string `json:"away_team" form:"away_team" example:"皇家马德里"`
	LeagueName   string `json:"league_name" form:"league_name" example:"西甲联赛"`
	MatchStatus  string `json:"match_status" form:"match_status" example:"未开始"`
	Limit        int    `json:"limit" form:"limit" example:"10"`
	ForceRefresh bool   `json:"force_refresh" form:"force_refresh" example:"false"`
}

// @Summary 查询足球比赛数据
// @Description 查询足球比赛数据，支持按球队、联赛、状态等条件筛选。会先查询数据库，如果没有数据则从体彩网获取。
// @Tags 足球比赛
// @Accept json
// @Produce json
// @Param home_team query string false "主队名称"
// @Param away_team query string false "客队名称"
// @Param league_name query string false "联赛名称"
// @Param match_status query string false "比赛状态"
// @Param limit query int false "返回数量限制" default(10)
// @Param force_refresh query bool false "强制刷新数据" default(false)
// @Success 200 {object} app.Response
// @Router /api/v1/football-matches [get]
func GetFootballMatches(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := fmt.Sprintf("req_%d", time.Now().UnixNano())

	log.Printf("[%s] 🏈 开始处理足球比赛数据查询请求", requestID)
	log.Printf("[%s] 📍 客户端IP: %s", requestID, c.ClientIP())

	startTime := time.Now()

	// 解析请求参数
	var req MatchQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("[%s] ❌ 参数解析失败: %v", requestID, err)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if req.Limit <= 0 {
		req.Limit = 10
	}

	log.Printf("[%s] ✅ 参数解析成功 - 主队: %s, 客队: %s, 联赛: %s, 状态: %s, 限制: %d, 强制刷新: %t",
		requestID, req.HomeTeam, req.AwayTeam, req.LeagueName, req.MatchStatus, req.Limit, req.ForceRefresh)

	// 构建查询条件
	query := models.GetDB().Model(&models.FootballMatch{})

	if req.HomeTeam != "" {
		query = query.Where("home_team LIKE ?", "%"+req.HomeTeam+"%")
	}
	if req.AwayTeam != "" {
		query = query.Where("away_team LIKE ?", "%"+req.AwayTeam+"%")
	}
	if req.LeagueName != "" {
		query = query.Where("league_name LIKE ?", "%"+req.LeagueName+"%")
	}
	if req.MatchStatus != "" {
		query = query.Where("match_status = ?", req.MatchStatus)
	}

	// 执行查询
	var matches []models.FootballMatch
	if err := query.Order("match_time DESC").Limit(req.Limit).Find(&matches).Error; err != nil {
		log.Printf("[%s] ❌ 数据库查询失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, gin.H{"error": "查询失败: " + err.Error()})
		return
	}

	log.Printf("[%s] 🔍 查询比赛列表", requestID)

	// 如果数据库中没有数据且不强制刷新，尝试从体彩网获取
	if len(matches) == 0 && !req.ForceRefresh {
		log.Printf("[%s] 🌐 数据库中无数据，从体彩网获取", requestID)
		footballService := football_service.NewFootballDataService()

		if lotteryMatches, err := footballService.GetMatchDataFromLottery(req.HomeTeam, req.AwayTeam); err == nil {
			// 保存到数据库
			if err := models.CreateMatch(lotteryMatches); err != nil {
				log.Printf("[%s] ⚠️ 保存到数据库失败: %v", requestID, err)
			} else {
				log.Printf("[%s] ✅ 数据已保存到数据库", requestID)
			}
			matches = append(matches, *lotteryMatches)
		} else {
			log.Printf("[%s] ❌ 从体彩网获取数据失败: %v", requestID, err)
		}
	}

	duration := time.Since(startTime)
	log.Printf("[%s] 🎉 请求处理完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, duration)
	log.Printf("[%s] 📊 返回 %d 条比赛数据", requestID, len(matches))

	appG.Response(http.StatusOK, e.SUCCESS, gin.H{
		"matches":    matches,
		"total":      len(matches),
		"request_id": requestID,
		"duration":   duration.String(),
	})
}

// @Summary 获取即将开始的比赛
// @Description 获取即将开始的足球比赛列表
// @Tags 足球比赛
// @Accept json
// @Produce json
// @Param limit query int false "返回数量限制" default(5)
// @Success 200 {object} app.Response
// @Router /api/v1/football-matches/upcoming [get]
func GetUpcomingMatches(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := fmt.Sprintf("req_%d", time.Now().UnixNano())

	log.Printf("[%s] 🏈 开始处理即将开始比赛查询请求", requestID)

	startTime := time.Now()

	// 获取限制参数
	limitStr := c.DefaultQuery("limit", "5")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 5
	}

	log.Printf("[%s] ✅ 参数解析成功 - 限制: %d", requestID, limit)

	// 查询即将开始的比赛
	matches, err := models.GetUpcomingMatches(limit)
	if err != nil {
		log.Printf("[%s] ❌ 查询失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, gin.H{"error": "查询失败: " + err.Error()})
		return
	}

	duration := time.Since(startTime)
	log.Printf("[%s] 🎉 请求处理完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, duration)
	log.Printf("[%s] 📊 返回 %d 条即将开始的比赛", requestID, len(matches))

	appG.Response(http.StatusOK, e.SUCCESS, gin.H{
		"matches":    matches,
		"total":      len(matches),
		"request_id": requestID,
		"duration":   duration.String(),
	})
}

// @Summary 根据比赛ID获取比赛详情
// @Description 根据比赛ID获取详细的比赛信息
// @Tags 足球比赛
// @Accept json
// @Produce json
// @Param id path string true "比赛ID"
// @Success 200 {object} app.Response
// @Router /api/v1/football-matches/detail/{id} [get]
func GetFootballMatchByID(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := fmt.Sprintf("req_%d", time.Now().UnixNano())

	log.Printf("[%s] 🏈 开始处理比赛详情查询请求", requestID)

	startTime := time.Now()

	// 获取比赛ID
	matchID := c.Param("id")
	if matchID == "" {
		log.Printf("[%s] ❌ 比赛ID不能为空", requestID)
		appG.Response(http.StatusBadRequest, e.INVALID_PARAMS, gin.H{"error": "比赛ID不能为空"})
		return
	}

	log.Printf("[%s] ✅ 参数解析成功 - 比赛ID: %s", requestID, matchID)

	// 查询比赛详情
	match, err := models.GetMatchByID(matchID)
	if err != nil {
		log.Printf("[%s] ❌ 查询失败: %v", requestID, err)
		appG.Response(http.StatusNotFound, e.ERROR, gin.H{"error": "比赛不存在: " + err.Error()})
		return
	}

	duration := time.Since(startTime)
	log.Printf("[%s] 🎉 请求处理完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, duration)

	appG.Response(http.StatusOK, e.SUCCESS, gin.H{
		"match":      match,
		"request_id": requestID,
		"duration":   duration.String(),
	})
}

// @Summary 获取当日可投注比赛
// @Description 获取当日可投注的足球比赛列表，数据直接从体彩网获取以保证时效性，同时保存到数据库
// @Tags 足球比赛
// @Accept json
// @Produce json
// @Param limit query int false "返回数量限制" default(10)
// @Success 200 {object} app.Response
// @Router /api/v1/football-matches/betting [get]
func GetBettingMatches(c *gin.Context) {
	appG := app.Gin{C: c}
	requestID := fmt.Sprintf("req_%d", time.Now().UnixNano())

	log.Printf("[%s] 🏈 开始处理可投注比赛查询请求", requestID)
	log.Printf("[%s] 📍 客户端IP: %s", requestID, c.ClientIP())

	startTime := time.Now()

	// 获取限制参数
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	log.Printf("[%s] ✅ 参数解析成功 - 限制: %d", requestID, limit)

	// 直接从体彩网获取可投注比赛数据
	log.Printf("[%s] 🌐 从体彩网获取可投注比赛数据", requestID)
	footballService := football_service.NewFootballDataService()

	lotteryMatches, err := footballService.GetBettingMatchesFromLottery()
	if err != nil {
		log.Printf("[%s] ❌ 从体彩网获取数据失败: %v", requestID, err)
		appG.Response(http.StatusInternalServerError, e.ERROR, gin.H{"error": "获取投注比赛数据失败: " + err.Error()})
		return
	}

	// 限制返回数量
	if len(lotteryMatches) > limit {
		lotteryMatches = lotteryMatches[:limit]
	}

	// 保存到数据库
	log.Printf("[%s] 💾 保存投注比赛数据到数据库", requestID)
	savedCount := 0
	for _, match := range lotteryMatches {
		// 检查是否已存在
		existingMatch, err := models.GetMatchByID(match.MatchID)
		if err != nil {
			// 不存在，创建新记录
			if err := models.CreateMatch(match); err != nil {
				log.Printf("[%s] ⚠️ 保存比赛 %s 失败: %v", requestID, match.MatchID, err)
			} else {
				savedCount++
			}
		} else {
			// 存在，更新记录
			match.ID = existingMatch.ID
			if err := models.UpdateMatch(match); err != nil {
				log.Printf("[%s] ⚠️ 更新比赛 %s 失败: %v", requestID, match.MatchID, err)
			} else {
				savedCount++
			}
		}
	}

	duration := time.Since(startTime)
	log.Printf("[%s] 🎉 请求处理完成", requestID)
	log.Printf("[%s] ⏱️ 总耗时: %v", requestID, duration)
	log.Printf("[%s] 📊 返回 %d 条可投注比赛，保存 %d 条到数据库", requestID, len(lotteryMatches), savedCount)

	appG.Response(http.StatusOK, e.SUCCESS, gin.H{
		"matches":     lotteryMatches,
		"total":       len(lotteryMatches),
		"saved_count": savedCount,
		"data_source": "体彩网",
		"request_id":  requestID,
		"duration":    duration.String(),
	})
}

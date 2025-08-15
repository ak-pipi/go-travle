package football_service

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go-gin-example/models"
)

// FootballDataService 足球数据服务
type FootballDataService struct {
	client *http.Client
}

// NewFootballDataService 创建新的足球数据服务
func NewFootballDataService() *FootballDataService {
	return &FootballDataService{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// MatchData 体彩网比赛数据结构
type MatchData struct {
	MatchID     string  `json:"match_id"`
	LeagueName  string  `json:"league_name"`
	HomeTeam    string  `json:"home_team"`
	AwayTeam    string  `json:"away_team"`
	MatchTime   string  `json:"match_time"`
	MatchStatus string  `json:"match_status"`
	HomeScore   *int    `json:"home_score"`
	AwayScore   *int    `json:"away_score"`
	HomeOdds    float64 `json:"home_odds"`
	DrawOdds    float64 `json:"draw_odds"`
	AwayOdds    float64 `json:"away_odds"`
	HomeRank    *int    `json:"home_rank"`
	AwayRank    *int    `json:"away_rank"`
}

// BettingMatchData 投注比赛数据结构
type BettingMatchData struct {
	MatchID             string             `json:"match_id"`
	LeagueName          string             `json:"league_name"`
	HomeTeam            string             `json:"home_team"`
	AwayTeam            string             `json:"away_team"`
	MatchTime           string             `json:"match_time"`
	BettingStatus       string             `json:"betting_status"`
	BettingDeadline     string             `json:"betting_deadline"`
	HomeOdds            float64            `json:"home_odds"`
	DrawOdds            float64            `json:"draw_odds"`
	AwayOdds            float64            `json:"away_odds"`
	HomeOddsChange      *float64           `json:"home_odds_change"`
	DrawOddsChange      *float64           `json:"draw_odds_change"`
	AwayOddsChange      *float64           `json:"away_odds_change"`
	OddsUpdateTime      string             `json:"odds_update_time"`
	ScoreOdds           map[string]float64 `json:"score_odds"`
	ScoreOddsUpdateTime string             `json:"score_odds_update_time"`
}

// GetMatchDataFromLottery 从体彩网获取比赛数据
func (s *FootballDataService) GetMatchDataFromLottery(homeTeam, awayTeam string) (*models.FootballMatch, error) {
	log.Printf("🔍 开始从体彩网获取比赛数据: %s vs %s", homeTeam, awayTeam)

	// 尝试多个体彩网数据源
	sources := []string{
		"https://www.lottery.gov.cn/api/lottery_kj_detail.jspx?_ltype=4&_term=%s",
		"https://www.500.com/static/info/kaijiang/xml/sfc/list.xml",
		"https://www.lottery.gov.cn/historykj/history.jspx?_ltype=4",
	}

	for _, source := range sources {
		match, err := s.fetchFromSource(source, homeTeam, awayTeam)
		if err == nil && match != nil {
			log.Printf("✅ 成功从体彩网获取数据")
			return match, nil
		}
		log.Printf("⚠️ 从 %s 获取数据失败: %v", source, err)
	}

	// 如果所有数据源都失败，创建模拟数据
	log.Printf("⚠️ 所有数据源都失败，创建模拟数据")
	return s.createMockData(homeTeam, awayTeam), nil
}

// GetBettingMatchesFromLottery 从体彩网获取当日可投注比赛
func (s *FootballDataService) GetBettingMatchesFromLottery() ([]*models.FootballMatch, error) {
	log.Printf("🔍 开始从体彩网获取当日可投注比赛数据")

	// 尝试多个体彩网数据源
	sources := []string{
		"https://www.lottery.gov.cn/api/lottery_betting_matches.jspx",
		"https://www.500.com/static/info/betting/matches.json",
		"https://www.lottery.gov.cn/api/lottery_today_matches.jspx",
	}

	for _, source := range sources {
		matches, err := s.fetchBettingMatchesFromSource(source)
		if err == nil && len(matches) > 0 {
			log.Printf("✅ 成功从体彩网获取 %d 场可投注比赛", len(matches))
			return matches, nil
		}
		log.Printf("⚠️ 从 %s 获取投注比赛数据失败: %v", source, err)
	}

	// 如果所有数据源都失败，创建模拟数据
	log.Printf("⚠️ 所有数据源都失败，创建模拟投注比赛数据")
	return s.createMockBettingMatches(), nil
}

// fetchBettingMatchesFromSource 从指定数据源获取投注比赛数据
func (s *FootballDataService) fetchBettingMatchesFromSource(sourceURL string) ([]*models.FootballMatch, error) {
	req, err := http.NewRequest("GET", sourceURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json, text/html, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Referer", "https://www.lottery.gov.cn/")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return s.parseBettingMatchesResponse(body)
}

// parseBettingMatchesResponse 解析投注比赛响应数据
func (s *FootballDataService) parseBettingMatchesResponse(body []byte) ([]*models.FootballMatch, error) {
	// 尝试解析JSON格式
	var data []BettingMatchData
	if err := json.Unmarshal(body, &data); err == nil {
		var matches []*models.FootballMatch
		for _, matchData := range data {
			if match := s.convertBettingDataToModel(matchData); match != nil {
				matches = append(matches, match)
			}
		}
		return matches, nil
	}

	// 尝试解析XML格式
	return s.parseBettingMatchesXML(body)
}

// parseBettingMatchesXML 解析XML格式的投注比赛数据
func (s *FootballDataService) parseBettingMatchesXML(body []byte) ([]*models.FootballMatch, error) {
	content := string(body)

	// 使用正则表达式提取比赛信息
	re := regexp.MustCompile(`<betting_match[^>]*>(.*?)</betting_match>`)
	matches := re.FindAllStringSubmatch(content, -1)

	var result []*models.FootballMatch
	for _, match := range matches {
		if len(match) > 1 {
			if model := s.extractBettingMatchFromXML(match[1]); model != nil {
				result = append(result, model)
			}
		}
	}

	if len(result) > 0 {
		return result, nil
	}

	return nil, fmt.Errorf("未找到投注比赛数据")
}

// extractBettingMatchFromXML 从XML中提取投注比赛数据
func (s *FootballDataService) extractBettingMatchFromXML(xmlContent string) *models.FootballMatch {
	match := &models.FootballMatch{
		DataSource:     "体彩网",
		LastUpdateTime: time.Now(),
		BettingStatus:  "可投注",
	}

	// 提取基本信息
	if re := regexp.MustCompile(`<match_id[^>]*>([^<]+)</match_id>`); re.MatchString(xmlContent) {
		match.MatchID = re.FindStringSubmatch(xmlContent)[1]
	}

	if re := regexp.MustCompile(`<league_name[^>]*>([^<]+)</league_name>`); re.MatchString(xmlContent) {
		match.LeagueName = re.FindStringSubmatch(xmlContent)[1]
	}

	if re := regexp.MustCompile(`<home_team[^>]*>([^<]+)</home_team>`); re.MatchString(xmlContent) {
		match.HomeTeam = re.FindStringSubmatch(xmlContent)[1]
	}

	if re := regexp.MustCompile(`<away_team[^>]*>([^<]+)</away_team>`); re.MatchString(xmlContent) {
		match.AwayTeam = re.FindStringSubmatch(xmlContent)[1]
	}

	// 提取比赛时间
	if re := regexp.MustCompile(`<match_time[^>]*>([^<]+)</match_time>`); re.MatchString(xmlContent) {
		timeStr := re.FindStringSubmatch(xmlContent)[1]
		if t, err := time.Parse("2006-01-02 15:04:05", timeStr); err == nil {
			match.MatchTime = t
		}
	}

	// 提取投注截止时间
	if re := regexp.MustCompile(`<betting_deadline[^>]*>([^<]+)</betting_deadline>`); re.MatchString(xmlContent) {
		timeStr := re.FindStringSubmatch(xmlContent)[1]
		if t, err := time.Parse("2006-01-02 15:04:05", timeStr); err == nil {
			match.BettingDeadline = &t
		}
	}

	// 提取赔率
	if re := regexp.MustCompile(`<home_odds[^>]*>([^<]+)</home_odds>`); re.MatchString(xmlContent) {
		if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.HomeOdds = odds
		}
	}

	if re := regexp.MustCompile(`<draw_odds[^>]*>([^<]+)</draw_odds>`); re.MatchString(xmlContent) {
		if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.DrawOdds = odds
		}
	}

	if re := regexp.MustCompile(`<away_odds[^>]*>([^<]+)</away_odds>`); re.MatchString(xmlContent) {
		if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.AwayOdds = odds
		}
	}

	// 提取赔率变化
	if re := regexp.MustCompile(`<home_odds_change[^>]*>([^<]+)</home_odds_change>`); re.MatchString(xmlContent) {
		if change, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.HomeOddsChange = &change
		}
	}

	if re := regexp.MustCompile(`<draw_odds_change[^>]*>([^<]+)</draw_odds_change>`); re.MatchString(xmlContent) {
		if change, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.DrawOddsChange = &change
		}
	}

	if re := regexp.MustCompile(`<away_odds_change[^>]*>([^<]+)</away_odds_change>`); re.MatchString(xmlContent) {
		if change, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.AwayOddsChange = &change
		}
	}

	// 提取比分赔率
	scoreOddsFields := []struct {
		field string
		ptr   **float64
	}{
		{"score_odds_1_0", &match.ScoreOdds10},
		{"score_odds_2_0", &match.ScoreOdds20},
		{"score_odds_2_1", &match.ScoreOdds21},
		{"score_odds_3_0", &match.ScoreOdds30},
		{"score_odds_3_1", &match.ScoreOdds31},
		{"score_odds_3_2", &match.ScoreOdds32},
		{"score_odds_0_0", &match.ScoreOdds00},
		{"score_odds_1_1", &match.ScoreOdds11},
		{"score_odds_2_2", &match.ScoreOdds22},
		{"score_odds_3_3", &match.ScoreOdds33},
		{"score_odds_0_1", &match.ScoreOdds01},
		{"score_odds_0_2", &match.ScoreOdds02},
		{"score_odds_1_2", &match.ScoreOdds12},
		{"score_odds_0_3", &match.ScoreOdds03},
		{"score_odds_1_3", &match.ScoreOdds13},
		{"score_odds_2_3", &match.ScoreOdds23},
	}

	for _, field := range scoreOddsFields {
		pattern := fmt.Sprintf(`<%s[^>]*>([^<]+)</%s>`, field.field, field.field)
		if re := regexp.MustCompile(pattern); re.MatchString(xmlContent) {
			if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
				*field.ptr = &odds
			}
		}
	}

	return match
}

// convertBettingDataToModel 将投注API数据转换为模型
func (s *FootballDataService) convertBettingDataToModel(data BettingMatchData) *models.FootballMatch {
	match := &models.FootballMatch{
		MatchID:        data.MatchID,
		LeagueName:     data.LeagueName,
		HomeTeam:       data.HomeTeam,
		AwayTeam:       data.AwayTeam,
		BettingStatus:  data.BettingStatus,
		HomeOdds:       data.HomeOdds,
		DrawOdds:       data.DrawOdds,
		AwayOdds:       data.AwayOdds,
		HomeOddsChange: data.HomeOddsChange,
		DrawOddsChange: data.DrawOddsChange,
		AwayOddsChange: data.AwayOddsChange,
		DataSource:     "体彩网",
		LastUpdateTime: time.Now(),
	}

	// 解析比赛时间
	if t, err := time.Parse("2006-01-02 15:04:05", data.MatchTime); err == nil {
		match.MatchTime = t
	} else {
		match.MatchTime = time.Now().Add(24 * time.Hour) // 默认明天
	}

	// 解析投注截止时间
	if data.BettingDeadline != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", data.BettingDeadline); err == nil {
			match.BettingDeadline = &t
		}
	}

	// 解析赔率更新时间
	if data.OddsUpdateTime != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", data.OddsUpdateTime); err == nil {
			match.OddsUpdateTime = &t
		}
	}

	// 解析比分赔率更新时间
	if data.ScoreOddsUpdateTime != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", data.ScoreOddsUpdateTime); err == nil {
			match.ScoreOddsUpdateTime = &t
		}
	}

	// 设置比分赔率
	if data.ScoreOdds != nil {
		if odds, ok := data.ScoreOdds["1-0"]; ok {
			match.ScoreOdds10 = &odds
		}
		if odds, ok := data.ScoreOdds["2-0"]; ok {
			match.ScoreOdds20 = &odds
		}
		if odds, ok := data.ScoreOdds["2-1"]; ok {
			match.ScoreOdds21 = &odds
		}
		if odds, ok := data.ScoreOdds["3-0"]; ok {
			match.ScoreOdds30 = &odds
		}
		if odds, ok := data.ScoreOdds["3-1"]; ok {
			match.ScoreOdds31 = &odds
		}
		if odds, ok := data.ScoreOdds["3-2"]; ok {
			match.ScoreOdds32 = &odds
		}
		if odds, ok := data.ScoreOdds["0-0"]; ok {
			match.ScoreOdds00 = &odds
		}
		if odds, ok := data.ScoreOdds["1-1"]; ok {
			match.ScoreOdds11 = &odds
		}
		if odds, ok := data.ScoreOdds["2-2"]; ok {
			match.ScoreOdds22 = &odds
		}
		if odds, ok := data.ScoreOdds["3-3"]; ok {
			match.ScoreOdds33 = &odds
		}
		if odds, ok := data.ScoreOdds["0-1"]; ok {
			match.ScoreOdds01 = &odds
		}
		if odds, ok := data.ScoreOdds["0-2"]; ok {
			match.ScoreOdds02 = &odds
		}
		if odds, ok := data.ScoreOdds["1-2"]; ok {
			match.ScoreOdds12 = &odds
		}
		if odds, ok := data.ScoreOdds["0-3"]; ok {
			match.ScoreOdds03 = &odds
		}
		if odds, ok := data.ScoreOdds["1-3"]; ok {
			match.ScoreOdds13 = &odds
		}
		if odds, ok := data.ScoreOdds["2-3"]; ok {
			match.ScoreOdds23 = &odds
		}
		if odds, ok := data.ScoreOdds["other"]; ok {
			match.ScoreOddsOther = &odds
		}
	}

	return match
}

// createMockBettingMatches 创建模拟投注比赛数据
func (s *FootballDataService) createMockBettingMatches() []*models.FootballMatch {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	matches := []*models.FootballMatch{
		{
			MatchID:             fmt.Sprintf("BETTING_%d_1", now.Unix()),
			LeagueName:          "西甲联赛",
			HomeTeam:            "巴塞罗那",
			AwayTeam:            "皇家马德里",
			MatchTime:           today.Add(20 * time.Hour),
			MatchStatus:         "未开始",
			BettingStatus:       "可投注",
			BettingDeadline:     &[]time.Time{today.Add(19*time.Hour + 45*time.Minute)}[0],
			HomeOdds:            2.50,
			DrawOdds:            3.20,
			AwayOdds:            2.80,
			HomeOddsChange:      &[]float64{0.05}[0],
			DrawOddsChange:      &[]float64{-0.10}[0],
			AwayOddsChange:      &[]float64{0.05}[0],
			OddsUpdateTime:      &now,
			ScoreOdds10:         &[]float64{8.50}[0],
			ScoreOdds20:         &[]float64{12.00}[0],
			ScoreOdds21:         &[]float64{9.20}[0],
			ScoreOdds30:         &[]float64{18.50}[0],
			ScoreOdds31:         &[]float64{15.80}[0],
			ScoreOdds32:         &[]float64{25.00}[0],
			ScoreOdds00:         &[]float64{12.50}[0],
			ScoreOdds11:         &[]float64{6.80}[0],
			ScoreOdds22:         &[]float64{15.20}[0],
			ScoreOdds33:         &[]float64{35.00}[0],
			ScoreOdds01:         &[]float64{9.80}[0],
			ScoreOdds02:         &[]float64{15.50}[0],
			ScoreOdds12:         &[]float64{12.20}[0],
			ScoreOdds03:         &[]float64{28.00}[0],
			ScoreOdds13:         &[]float64{22.50}[0],
			ScoreOdds23:         &[]float64{18.80}[0],
			ScoreOddsUpdateTime: &now,
			DataSource:          "模拟数据",
			LastUpdateTime:      now,
		},
		{
			MatchID:             fmt.Sprintf("BETTING_%d_2", now.Unix()),
			LeagueName:          "英超联赛",
			HomeTeam:            "曼城",
			AwayTeam:            "利物浦",
			MatchTime:           today.Add(19*time.Hour + 30*time.Minute),
			MatchStatus:         "未开始",
			BettingStatus:       "可投注",
			BettingDeadline:     &[]time.Time{today.Add(19*time.Hour + 15*time.Minute)}[0],
			HomeOdds:            1.85,
			DrawOdds:            3.50,
			AwayOdds:            4.20,
			HomeOddsChange:      &[]float64{-0.10}[0],
			DrawOddsChange:      &[]float64{0.05}[0],
			AwayOddsChange:      &[]float64{0.05}[0],
			OddsUpdateTime:      &now,
			ScoreOdds10:         &[]float64{6.20}[0],
			ScoreOdds20:         &[]float64{8.50}[0],
			ScoreOdds21:         &[]float64{7.80}[0],
			ScoreOdds30:         &[]float64{12.50}[0],
			ScoreOdds31:         &[]float64{10.20}[0],
			ScoreOdds32:         &[]float64{18.50}[0],
			ScoreOdds00:         &[]float64{15.80}[0],
			ScoreOdds11:         &[]float64{7.20}[0],
			ScoreOdds22:         &[]float64{12.50}[0],
			ScoreOdds33:         &[]float64{25.00}[0],
			ScoreOdds01:         &[]float64{12.50}[0],
			ScoreOdds02:         &[]float64{18.80}[0],
			ScoreOdds12:         &[]float64{15.20}[0],
			ScoreOdds03:         &[]float64{35.00}[0],
			ScoreOdds13:         &[]float64{28.50}[0],
			ScoreOdds23:         &[]float64{22.80}[0],
			ScoreOddsUpdateTime: &now,
			DataSource:          "模拟数据",
			LastUpdateTime:      now,
		},
		{
			MatchID:             fmt.Sprintf("BETTING_%d_3", now.Unix()),
			LeagueName:          "德甲联赛",
			HomeTeam:            "拜仁慕尼黑",
			AwayTeam:            "多特蒙德",
			MatchTime:           today.Add(21 * time.Hour),
			MatchStatus:         "未开始",
			BettingStatus:       "可投注",
			BettingDeadline:     &[]time.Time{today.Add(20*time.Hour + 45*time.Minute)}[0],
			HomeOdds:            1.65,
			DrawOdds:            3.80,
			AwayOdds:            5.10,
			HomeOddsChange:      &[]float64{0.05}[0],
			DrawOddsChange:      &[]float64{-0.15}[0],
			AwayOddsChange:      &[]float64{0.10}[0],
			OddsUpdateTime:      &now,
			ScoreOdds10:         &[]float64{5.50}[0],
			ScoreOdds20:         &[]float64{7.20}[0],
			ScoreOdds21:         &[]float64{6.80}[0],
			ScoreOdds30:         &[]float64{10.50}[0],
			ScoreOdds31:         &[]float64{8.80}[0],
			ScoreOdds32:         &[]float64{15.20}[0],
			ScoreOdds00:         &[]float64{18.50}[0],
			ScoreOdds11:         &[]float64{8.50}[0],
			ScoreOdds22:         &[]float64{10.80}[0],
			ScoreOdds33:         &[]float64{20.00}[0],
			ScoreOdds01:         &[]float64{15.20}[0],
			ScoreOdds02:         &[]float64{22.50}[0],
			ScoreOdds12:         &[]float64{18.80}[0],
			ScoreOdds03:         &[]float64{40.00}[0],
			ScoreOdds13:         &[]float64{32.50}[0],
			ScoreOdds23:         &[]float64{25.20}[0],
			ScoreOddsUpdateTime: &now,
			DataSource:          "模拟数据",
			LastUpdateTime:      now,
		},
	}

	return matches
}

// fetchFromSource 从指定数据源获取数据
func (s *FootballDataService) fetchFromSource(sourceURL, homeTeam, awayTeam string) (*models.FootballMatch, error) {
	// 设置代理
	if proxy := getProxyFromEnv(); proxy != "" {
		req, err := http.NewRequest("GET", sourceURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
		req.Header.Set("Accept", "application/json, text/html, */*")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
		req.Header.Set("Referer", "https://www.lottery.gov.cn/")

		resp, err := s.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		return s.parseResponse(body, homeTeam, awayTeam)
	}

	return nil, fmt.Errorf("无法获取数据")
}

// parseResponse 解析响应数据
func (s *FootballDataService) parseResponse(body []byte, homeTeam, awayTeam string) (*models.FootballMatch, error) {
	// 尝试解析JSON格式
	var data []MatchData
	if err := json.Unmarshal(body, &data); err == nil {
		for _, match := range data {
			if strings.Contains(match.HomeTeam, homeTeam) && strings.Contains(match.AwayTeam, awayTeam) {
				return s.convertToModel(match), nil
			}
		}
	}

	// 尝试解析XML格式
	return s.parseXMLResponse(body, homeTeam, awayTeam)
}

// parseXMLResponse 解析XML响应
func (s *FootballDataService) parseXMLResponse(body []byte, homeTeam, awayTeam string) (*models.FootballMatch, error) {
	content := string(body)

	// 使用正则表达式提取比赛信息
	pattern := fmt.Sprintf(`<match[^>]*>.*?<home_team[^>]*>%s</home_team>.*?<away_team[^>]*>%s</away_team>.*?</match>`,
		regexp.QuoteMeta(homeTeam), regexp.QuoteMeta(awayTeam))

	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(content)

	if len(matches) > 0 {
		return s.extractMatchFromXML(matches[0]), nil
	}

	return nil, fmt.Errorf("未找到匹配的比赛数据")
}

// extractMatchFromXML 从XML中提取比赛数据
func (s *FootballDataService) extractMatchFromXML(xmlContent string) *models.FootballMatch {
	match := &models.FootballMatch{
		DataSource:     "体彩网",
		LastUpdateTime: time.Now(),
	}

	// 提取比赛ID
	if re := regexp.MustCompile(`<match_id[^>]*>([^<]+)</match_id>`); re.MatchString(xmlContent) {
		match.MatchID = re.FindStringSubmatch(xmlContent)[1]
	}

	// 提取联赛名称
	if re := regexp.MustCompile(`<league_name[^>]*>([^<]+)</league_name>`); re.MatchString(xmlContent) {
		match.LeagueName = re.FindStringSubmatch(xmlContent)[1]
	}

	// 提取主队名称
	if re := regexp.MustCompile(`<home_team[^>]*>([^<]+)</home_team>`); re.MatchString(xmlContent) {
		match.HomeTeam = re.FindStringSubmatch(xmlContent)[1]
	}

	// 提取客队名称
	if re := regexp.MustCompile(`<away_team[^>]*>([^<]+)</away_team>`); re.MatchString(xmlContent) {
		match.AwayTeam = re.FindStringSubmatch(xmlContent)[1]
	}

	// 提取比赛时间
	if re := regexp.MustCompile(`<match_time[^>]*>([^<]+)</match_time>`); re.MatchString(xmlContent) {
		timeStr := re.FindStringSubmatch(xmlContent)[1]
		if t, err := time.Parse("2006-01-02 15:04:05", timeStr); err == nil {
			match.MatchTime = t
		}
	}

	// 提取赔率
	if re := regexp.MustCompile(`<home_odds[^>]*>([^<]+)</home_odds>`); re.MatchString(xmlContent) {
		if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.HomeOdds = odds
		}
	}

	if re := regexp.MustCompile(`<draw_odds[^>]*>([^<]+)</draw_odds>`); re.MatchString(xmlContent) {
		if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.DrawOdds = odds
		}
	}

	if re := regexp.MustCompile(`<away_odds[^>]*>([^<]+)</away_odds>`); re.MatchString(xmlContent) {
		if odds, err := strconv.ParseFloat(re.FindStringSubmatch(xmlContent)[1], 64); err == nil {
			match.AwayOdds = odds
		}
	}

	return match
}

// convertToModel 将API数据转换为模型
func (s *FootballDataService) convertToModel(data MatchData) *models.FootballMatch {
	match := &models.FootballMatch{
		MatchID:        data.MatchID,
		LeagueName:     data.LeagueName,
		HomeTeam:       data.HomeTeam,
		AwayTeam:       data.AwayTeam,
		MatchStatus:    data.MatchStatus,
		HomeScore:      data.HomeScore,
		AwayScore:      data.AwayScore,
		HomeOdds:       data.HomeOdds,
		DrawOdds:       data.DrawOdds,
		AwayOdds:       data.AwayOdds,
		HomeRank:       data.HomeRank,
		AwayRank:       data.AwayRank,
		DataSource:     "体彩网",
		LastUpdateTime: time.Now(),
	}

	// 解析比赛时间
	if t, err := time.Parse("2006-01-02 15:04:05", data.MatchTime); err == nil {
		match.MatchTime = t
	} else {
		match.MatchTime = time.Now().Add(24 * time.Hour) // 默认明天
	}

	return match
}

// createMockData 创建模拟数据
func (s *FootballDataService) createMockData(homeTeam, awayTeam string) *models.FootballMatch {
	return &models.FootballMatch{
		MatchID:        fmt.Sprintf("MOCK_%d", time.Now().Unix()),
		LeagueName:     "模拟联赛",
		HomeTeam:       homeTeam,
		AwayTeam:       awayTeam,
		MatchTime:      time.Now().Add(24 * time.Hour),
		MatchStatus:    "未开始",
		HomeOdds:       2.5,
		DrawOdds:       3.2,
		AwayOdds:       2.8,
		HomeRank:       intPtr(5),
		AwayRank:       intPtr(8),
		HomeForm:       "胜胜平负胜",
		AwayForm:       "胜负平胜负",
		HomeInjuries:   "无",
		AwayInjuries:   "无",
		Weather:        "晴天",
		Stadium:        "主队主场",
		Referee:        "待定",
		MatchType:      "联赛",
		Season:         "2024-2025",
		Round:          "第1轮",
		DataSource:     "模拟数据",
		LastUpdateTime: time.Now(),
	}
}

// getProxyFromEnv 从环境变量获取代理设置
func getProxyFromEnv() string {
	if proxy := os.Getenv("HTTP_PROXY"); proxy != "" {
		return proxy
	}
	return os.Getenv("HTTPS_PROXY")
}

// intPtr 创建int指针
func intPtr(i int) *int {
	return &i
}

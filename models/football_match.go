package models

import (
	"time"
)

// FootballMatch 足球比赛数据表
type FootballMatch struct {
	Model
	MatchID        string    `json:"match_id" gorm:"unique_index;not null"` // 比赛ID
	LeagueName     string    `json:"league_name" gorm:"index"`              // 联赛名称
	HomeTeam       string    `json:"home_team" gorm:"index"`                // 主队名称
	AwayTeam       string    `json:"away_team" gorm:"index"`                // 客队名称
	MatchTime      time.Time `json:"match_time" gorm:"index"`               // 比赛时间
	MatchStatus    string    `json:"match_status"`                          // 比赛状态：未开始/进行中/已结束
	HomeScore      *int      `json:"home_score"`                            // 主队得分
	AwayScore      *int      `json:"away_score"`                            // 客队得分
	HomeOdds       float64   `json:"home_odds"`                             // 主胜赔率
	DrawOdds       float64   `json:"draw_odds"`                             // 平局赔率
	AwayOdds       float64   `json:"away_odds"`                             // 客胜赔率
	HomeRank       *int      `json:"home_rank"`                             // 主队排名
	AwayRank       *int      `json:"away_rank"`                             // 客队排名
	HomeForm       string    `json:"home_form"`                             // 主队近期战绩
	AwayForm       string    `json:"away_form"`                             // 客队近期战绩
	HomeInjuries   string    `json:"home_injuries"`                         // 主队伤病情况
	AwayInjuries   string    `json:"away_injuries"`                         // 客队伤病情况
	Weather        string    `json:"weather"`                               // 天气情况
	Stadium        string    `json:"stadium"`                               // 比赛场地
	Referee        string    `json:"referee"`                               // 主裁判
	Attendance     *int      `json:"attendance"`                            // 观众人数
	MatchType      string    `json:"match_type"`                            // 比赛类型：联赛/杯赛/友谊赛
	Season         string    `json:"season"`                                // 赛季
	Round          string    `json:"round"`                                 // 轮次
	DataSource     string    `json:"data_source"`                           // 数据来源
	LastUpdateTime time.Time `json:"last_update_time"`                      // 最后更新时间

	// 投注相关字段
	BettingStatus       string     `json:"betting_status" gorm:"index"`   // 投注状态：可投注/停止投注/已开奖
	BettingDeadline     *time.Time `json:"betting_deadline" gorm:"index"` // 投注截止时间
	HomeOddsChange      *float64   `json:"home_odds_change"`              // 主胜赔率变化
	DrawOddsChange      *float64   `json:"draw_odds_change"`              // 平局赔率变化
	AwayOddsChange      *float64   `json:"away_odds_change"`              // 客胜赔率变化
	OddsUpdateTime      *time.Time `json:"odds_update_time"`              // 赔率更新时间
	ScoreOdds10         *float64   `json:"score_odds_1_0"`                // 比分赔率 1-0
	ScoreOdds20         *float64   `json:"score_odds_2_0"`                // 比分赔率 2-0
	ScoreOdds21         *float64   `json:"score_odds_2_1"`                // 比分赔率 2-1
	ScoreOdds30         *float64   `json:"score_odds_3_0"`                // 比分赔率 3-0
	ScoreOdds31         *float64   `json:"score_odds_3_1"`                // 比分赔率 3-1
	ScoreOdds32         *float64   `json:"score_odds_3_2"`                // 比分赔率 3-2
	ScoreOdds00         *float64   `json:"score_odds_0_0"`                // 比分赔率 0-0
	ScoreOdds11         *float64   `json:"score_odds_1_1"`                // 比分赔率 1-1
	ScoreOdds22         *float64   `json:"score_odds_2_2"`                // 比分赔率 2-2
	ScoreOdds33         *float64   `json:"score_odds_3_3"`                // 比分赔率 3-3
	ScoreOdds01         *float64   `json:"score_odds_0_1"`                // 比分赔率 0-1
	ScoreOdds02         *float64   `json:"score_odds_0_2"`                // 比分赔率 0-2
	ScoreOdds12         *float64   `json:"score_odds_1_2"`                // 比分赔率 1-2
	ScoreOdds03         *float64   `json:"score_odds_0_3"`                // 比分赔率 0-3
	ScoreOdds13         *float64   `json:"score_odds_1_3"`                // 比分赔率 1-3
	ScoreOdds23         *float64   `json:"score_odds_2_3"`                // 比分赔率 2-3
	ScoreOddsOther      *float64   `json:"score_odds_other"`              // 其他比分赔率
	ScoreOddsUpdateTime *time.Time `json:"score_odds_update_time"`        // 比分赔率更新时间
}

// TableName 指定表名
func (FootballMatch) TableName() string {
	return "football_matches" // 明确指定表名，不使用前缀
}

// GetMatchByTeams 根据球队名称获取比赛数据
func GetMatchByTeams(homeTeam, awayTeam string) (*FootballMatch, error) {
	var match FootballMatch
	err := db.Where("home_team = ? AND away_team = ?", homeTeam, awayTeam).
		Order("match_time DESC").
		First(&match).Error
	if err != nil {
		return nil, err
	}
	return &match, nil
}

// GetMatchByID 根据比赛ID获取比赛数据
func GetMatchByID(matchID string) (*FootballMatch, error) {
	var match FootballMatch
	err := db.Where("match_id = ?", matchID).First(&match).Error
	if err != nil {
		return nil, err
	}
	return &match, nil
}

// CreateMatch 创建新的比赛记录
func CreateMatch(match *FootballMatch) error {
	return db.Create(match).Error
}

// UpdateMatch 更新比赛记录
func UpdateMatch(match *FootballMatch) error {
	return db.Save(match).Error
}

// GetRecentMatches 获取最近的比赛
func GetRecentMatches(limit int) ([]FootballMatch, error) {
	var matches []FootballMatch
	err := db.Order("match_time DESC").Limit(limit).Find(&matches).Error
	return matches, err
}

// GetMatchesByLeague 根据联赛获取比赛
func GetMatchesByLeague(leagueName string, limit int) ([]FootballMatch, error) {
	var matches []FootballMatch
	err := db.Where("league_name = ?", leagueName).
		Order("match_time DESC").
		Limit(limit).
		Find(&matches).Error
	return matches, err
}

// GetUpcomingMatches 获取即将开始的比赛
func GetUpcomingMatches(limit int) ([]FootballMatch, error) {
	var matches []FootballMatch
	now := time.Now()
	err := db.Where("match_time > ? AND match_status = ?", now, "未开始").
		Order("match_time ASC").
		Limit(limit).
		Find(&matches).Error
	return matches, err
}

// GetBettingMatches 获取当日可投注的比赛
func GetBettingMatches() ([]FootballMatch, error) {
	var matches []FootballMatch
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrow := today.Add(24 * time.Hour)

	err := db.Where("match_time >= ? AND match_time < ? AND betting_status = ? AND (betting_deadline IS NULL OR betting_deadline > ?)",
		today, tomorrow, "可投注", now).
		Order("match_time ASC").
		Find(&matches).Error
	return matches, err
}

// DeleteOldMatches 删除过期的比赛数据（保留30天）
func DeleteOldMatches() error {
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	return db.Where("match_time < ?", thirtyDaysAgo).Delete(&FootballMatch{}).Error
}

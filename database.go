package main

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Team struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
	Group   string `json:"group"`
}

type Match struct {
	ID         int    `json:"id"`
	HomeTeamID int    `json:"home_team_id"`
	AwayTeamID int    `json:"away_team_id"`
	MatchDate  string `json:"match_date"`
	Venue      string `json:"venue"`
	Group      string `json:"group"`
	Status     string `json:"status"`
	HomeScore  int    `json:"home_score"`
	AwayScore  int    `json:"away_score"`
	HomeTeam   string `json:"home_team,omitempty"`
	AwayTeam   string `json:"away_team,omitempty"`
}

type StandingsItem struct {
	TeamID      int    `json:"team_id"`
	TeamName    string `json:"team_name"`
	Played      int    `json:"played"`
	Wins        int    `json:"wins"`
	Draws       int    `json:"draws"`
	Losses      int    `json:"losses"`
	GoalsFor    int    `json:"goals_for"`
	GoalsAgainst int   `json:"goals_against"`
	GoalDiff    int    `json:"goal_diff"`
	Points      int    `json:"points"`
}

type TeamRecord struct {
	Wins   int `json:"wins"`
	Draws  int `json:"draws"`
	Losses int `json:"losses"`
}

var validGroups = map[string]bool{
	"甲组":   true,
	"乙组":   true,
	"女子组": true,
}

var validStatuses = map[string]bool{
	"待赛":   true,
	"进行中": true,
	"已完赛": true,
	"延期":   true,
}

func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./basketball.db")
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS teams (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			contact TEXT NOT NULL,
			phone TEXT NOT NULL,
			`+"`group`"+` TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS matches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			home_team_id INTEGER NOT NULL,
			away_team_id INTEGER NOT NULL,
			match_date TEXT NOT NULL,
			venue TEXT NOT NULL,
			`+"`group`"+` TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '待赛',
			home_score INTEGER DEFAULT 0,
			away_score INTEGER DEFAULT 0,
			FOREIGN KEY (home_team_id) REFERENCES teams(id),
			FOREIGN KEY (away_team_id) REFERENCES teams(id)
		);
	`)
	if err != nil {
		return err
	}

	return nil
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

func CreateTeam(team *Team) error {
	if !validGroups[team.Group] {
		return errors.New("无效的参赛组别，只能是甲组、乙组或女子组")
	}
	if team.Name == "" || team.Contact == "" || team.Phone == "" {
		return errors.New("队名、联系人、手机不能为空")
	}

	result, err := db.Exec("INSERT INTO teams (name, contact, phone, `group`) VALUES (?, ?, ?, ?)",
		team.Name, team.Contact, team.Phone, team.Group)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	team.ID = int(id)
	return nil
}

func GetTeams() ([]Team, error) {
	rows, err := db.Query("SELECT id, name, contact, phone, `group` FROM teams ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []Team
	for rows.Next() {
		var t Team
		err := rows.Scan(&t.ID, &t.Name, &t.Contact, &t.Phone, &t.Group)
		if err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}
	return teams, nil
}

func GetTeamByID(id int) (*Team, error) {
	var t Team
	err := db.QueryRow("SELECT id, name, contact, phone, `group` FROM teams WHERE id = ?", id).
		Scan(&t.ID, &t.Name, &t.Contact, &t.Phone, &t.Group)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("球队不存在")
		}
		return nil, err
	}
	return &t, nil
}

func UpdateTeam(team *Team) error {
	if !validGroups[team.Group] {
		return errors.New("无效的参赛组别，只能是甲组、乙组或女子组")
	}
	if team.Name == "" || team.Contact == "" || team.Phone == "" {
		return errors.New("队名、联系人、手机不能为空")
	}

	result, err := db.Exec("UPDATE teams SET name = ?, contact = ?, phone = ?, `group` = ? WHERE id = ?",
		team.Name, team.Contact, team.Phone, team.Group, team.ID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("球队不存在")
	}
	return nil
}

func DeleteTeam(id int) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM matches WHERE home_team_id = ? OR away_team_id = ?", id, id).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该球队已有赛程安排，无法删除")
	}

	result, err := db.Exec("DELETE FROM teams WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("球队不存在")
	}
	return nil
}

func CreateMatch(match *Match) error {
	if !validGroups[match.Group] {
		return errors.New("无效的参赛组别，只能是甲组、乙组或女子组")
	}
	if !validStatuses[match.Status] {
		return errors.New("无效的比赛状态，只能是待赛、进行中、已完赛或延期")
	}
	if match.HomeTeamID == match.AwayTeamID {
		return errors.New("主队和客队不能相同")
	}

	homeTeam, err := GetTeamByID(match.HomeTeamID)
	if err != nil {
		return errors.New("主队不存在")
	}
	awayTeam, err := GetTeamByID(match.AwayTeamID)
	if err != nil {
		return errors.New("客队不存在")
	}
	if homeTeam.Group != match.Group || awayTeam.Group != match.Group {
		return errors.New("球队组别与比赛组别不一致")
	}
	if homeTeam.Group != awayTeam.Group {
		return errors.New("主队和客队必须属于同一组别")
	}

	if match.Status == "已完赛" && (match.HomeScore < 0 || match.AwayScore < 0) {
		return errors.New("比分不能为负数")
	}

	result, err := db.Exec("INSERT INTO matches (home_team_id, away_team_id, match_date, venue, `group`, status, home_score, away_score) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		match.HomeTeamID, match.AwayTeamID, match.MatchDate, match.Venue, match.Group, match.Status, match.HomeScore, match.AwayScore)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	match.ID = int(id)
	return nil
}

func GetMatches() ([]Match, error) {
	rows, err := db.Query(`
		SELECT m.id, m.home_team_id, m.away_team_id, m.match_date, m.venue, m.`+"`group`"+`, m.status, m.home_score, m.away_score,
		       ht.name as home_team, at.name as away_team
		FROM matches m
		JOIN teams ht ON m.home_team_id = ht.id
		JOIN teams at ON m.away_team_id = at.id
		ORDER BY m.match_date, m.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []Match
	for rows.Next() {
		var m Match
		err := rows.Scan(&m.ID, &m.HomeTeamID, &m.AwayTeamID, &m.MatchDate, &m.Venue, &m.Group, &m.Status, &m.HomeScore, &m.AwayScore, &m.HomeTeam, &m.AwayTeam)
		if err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	return matches, nil
}

func GetMatchByID(id int) (*Match, error) {
	var m Match
	err := db.QueryRow(`
		SELECT m.id, m.home_team_id, m.away_team_id, m.match_date, m.venue, m.`+"`group`"+`, m.status, m.home_score, m.away_score,
		       ht.name as home_team, at.name as away_team
		FROM matches m
		JOIN teams ht ON m.home_team_id = ht.id
		JOIN teams at ON m.away_team_id = at.id
		WHERE m.id = ?`, id).
		Scan(&m.ID, &m.HomeTeamID, &m.AwayTeamID, &m.MatchDate, &m.Venue, &m.Group, &m.Status, &m.HomeScore, &m.AwayScore, &m.HomeTeam, &m.AwayTeam)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("比赛不存在")
		}
		return nil, err
	}
	return &m, nil
}

func UpdateMatch(match *Match) error {
	if !validGroups[match.Group] {
		return errors.New("无效的参赛组别，只能是甲组、乙组或女子组")
	}
	if !validStatuses[match.Status] {
		return errors.New("无效的比赛状态，只能是待赛、进行中、已完赛或延期")
	}
	if match.HomeTeamID == match.AwayTeamID {
		return errors.New("主队和客队不能相同")
	}

	oldMatch, err := GetMatchByID(match.ID)
	if err != nil {
		return err
	}

	if oldMatch.Status == "已完赛" && match.Status != "已完赛" {
		return errors.New("已完赛的比赛不能修改为其他状态")
	}

	homeTeam, err := GetTeamByID(match.HomeTeamID)
	if err != nil {
		return errors.New("主队不存在")
	}
	awayTeam, err := GetTeamByID(match.AwayTeamID)
	if err != nil {
		return errors.New("客队不存在")
	}
	if homeTeam.Group != match.Group || awayTeam.Group != match.Group {
		return errors.New("球队组别与比赛组别不一致")
	}
	if homeTeam.Group != awayTeam.Group {
		return errors.New("主队和客队必须属于同一组别")
	}

	if match.Status != "已完赛" {
		match.HomeScore = 0
		match.AwayScore = 0
	} else if match.HomeScore < 0 || match.AwayScore < 0 {
		return errors.New("比分不能为负数")
	}

	result, err := db.Exec("UPDATE matches SET home_team_id = ?, away_team_id = ?, match_date = ?, venue = ?, `group` = ?, status = ?, home_score = ?, away_score = ? WHERE id = ?",
		match.HomeTeamID, match.AwayTeamID, match.MatchDate, match.Venue, match.Group, match.Status, match.HomeScore, match.AwayScore, match.ID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("比赛不存在")
	}
	return nil
}

func UpdateMatchScore(id int, homeScore, awayScore int) error {
	if homeScore < 0 || awayScore < 0 {
		return errors.New("比分不能为负数")
	}

	match, err := GetMatchByID(id)
	if err != nil {
		return err
	}
	if match.Status != "已完赛" {
		return errors.New("只有已完赛状态的比赛才能录入结果")
	}

	result, err := db.Exec("UPDATE matches SET home_score = ?, away_score = ? WHERE id = ?", homeScore, awayScore, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("比赛不存在")
	}
	return nil
}

func DeleteMatch(id int) error {
	result, err := db.Exec("DELETE FROM matches WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("比赛不存在")
	}
	return nil
}

func GetStandings(group string) ([]StandingsItem, error) {
	if !validGroups[group] {
		return nil, errors.New("无效的参赛组别，只能是甲组、乙组或女子组")
	}

	teams, err := GetTeams()
	if err != nil {
		return nil, err
	}

	matches, err := GetMatches()
	if err != nil {
		return nil, err
	}

	standingsMap := make(map[int]*StandingsItem)
	for _, team := range teams {
		if team.Group == group {
			standingsMap[team.ID] = &StandingsItem{
				TeamID:   team.ID,
				TeamName: team.Name,
			}
		}
	}

	for _, match := range matches {
		if match.Group != group || match.Status != "已完赛" {
			continue
		}

		homeItem, homeOk := standingsMap[match.HomeTeamID]
		awayItem, awayOk := standingsMap[match.AwayTeamID]
		if !homeOk || !awayOk {
			continue
		}

		homeItem.Played++
		awayItem.Played++
		homeItem.GoalsFor += match.HomeScore
		homeItem.GoalsAgainst += match.AwayScore
		awayItem.GoalsFor += match.AwayScore
		awayItem.GoalsAgainst += match.HomeScore

		if match.HomeScore > match.AwayScore {
			homeItem.Wins++
			homeItem.Points += 3
			awayItem.Losses++
		} else if match.HomeScore < match.AwayScore {
			homeItem.Losses++
			awayItem.Wins++
			awayItem.Points += 3
		} else {
			homeItem.Draws++
			homeItem.Points++
			awayItem.Draws++
			awayItem.Points++
		}
	}

	var standings []StandingsItem
	for _, item := range standingsMap {
		item.GoalDiff = item.GoalsFor - item.GoalsAgainst
		standings = append(standings, *item)
	}

	for i := 0; i < len(standings)-1; i++ {
		for j := i + 1; j < len(standings); j++ {
			if standings[i].Points < standings[j].Points ||
				(standings[i].Points == standings[j].Points && standings[i].GoalDiff < standings[j].GoalDiff) {
				standings[i], standings[j] = standings[j], standings[i]
			}
		}
	}

	return standings, nil
}

func GetTeamRecord(teamID int) (*TeamRecord, error) {
	_, err := GetTeamByID(teamID)
	if err != nil {
		return nil, err
	}

	matches, err := GetMatches()
	if err != nil {
		return nil, err
	}

	record := &TeamRecord{}
	for _, match := range matches {
		if match.Status != "已完赛" {
			continue
		}

		var teamScore, opponentScore int

		if match.HomeTeamID == teamID {
			teamScore = match.HomeScore
			opponentScore = match.AwayScore
		} else if match.AwayTeamID == teamID {
			teamScore = match.AwayScore
			opponentScore = match.HomeScore
		} else {
			continue
		}

		if teamScore > opponentScore {
			record.Wins++
		} else if teamScore < opponentScore {
			record.Losses++
		} else {
			record.Draws++
		}
	}

	return record, nil
}

func GetTeamMatches(teamID int) ([]Match, error) {
	_, err := GetTeamByID(teamID)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT m.id, m.home_team_id, m.away_team_id, m.match_date, m.venue, m.`+"`group`"+`, m.status, m.home_score, m.away_score,
		       ht.name as home_team, at.name as away_team
		FROM matches m
		JOIN teams ht ON m.home_team_id = ht.id
		JOIN teams at ON m.away_team_id = at.id
		WHERE m.home_team_id = ? OR m.away_team_id = ?
		ORDER BY m.match_date DESC, m.id DESC
	`, teamID, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []Match
	for rows.Next() {
		var m Match
		err := rows.Scan(&m.ID, &m.HomeTeamID, &m.AwayTeamID, &m.MatchDate, &m.Venue, &m.Group, &m.Status, &m.HomeScore, &m.AwayScore, &m.HomeTeam, &m.AwayTeam)
		if err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}

	if len(matches) == 0 {
		return []Match{}, nil
	}

	return matches, nil
}

package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func jsonResponse(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func TeamsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		teams, err := GetTeams()
		if err != nil {
			jsonResponse(w, http.StatusInternalServerError, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: teams})

	case "POST":
		var team Team
		if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "请求参数错误"})
			return
		}
		if err := CreateTeam(&team); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusCreated, Response{Success: true, Data: team})

	default:
		jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
	}
}

func TeamHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/teams/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "无效的球队ID"})
		return
	}

	switch r.Method {
	case "GET":
		team, err := GetTeamByID(id)
		if err != nil {
			jsonResponse(w, http.StatusNotFound, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: team})

	case "PUT":
		var team Team
		if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "请求参数错误"})
			return
		}
		team.ID = id
		if err := UpdateTeam(&team); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: team})

	case "DELETE":
		if err := DeleteTeam(id); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Message: "删除成功"})

	default:
		jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
	}
}

func MatchesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		matches, err := GetMatches()
		if err != nil {
			jsonResponse(w, http.StatusInternalServerError, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: matches})

	case "POST":
		var match Match
		if err := json.NewDecoder(r.Body).Decode(&match); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "请求参数错误"})
			return
		}
		if err := CreateMatch(&match); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusCreated, Response{Success: true, Data: match})

	default:
		jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
	}
}

func MatchHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/score") {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/matches/")
		idStr = strings.TrimSuffix(idStr, "/score")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "无效的比赛ID"})
			return
		}
		if r.Method != "PUT" {
			jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
			return
		}
		var scoreData struct {
			HomeScore int `json:"home_score"`
			AwayScore int `json:"away_score"`
		}
		if err := json.NewDecoder(r.Body).Decode(&scoreData); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "请求参数错误"})
			return
		}
		if err := UpdateMatchScore(id, scoreData.HomeScore, scoreData.AwayScore); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		match, err := GetMatchByID(id)
		if err != nil {
			jsonResponse(w, http.StatusInternalServerError, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: match})
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/matches/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "无效的比赛ID"})
		return
	}

	switch r.Method {
	case "GET":
		match, err := GetMatchByID(id)
		if err != nil {
			jsonResponse(w, http.StatusNotFound, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: match})

	case "PUT":
		var match Match
		if err := json.NewDecoder(r.Body).Decode(&match); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "请求参数错误"})
			return
		}
		match.ID = id
		if err := UpdateMatch(&match); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Data: match})

	case "DELETE":
		if err := DeleteMatch(id); err != nil {
			jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
			return
		}
		jsonResponse(w, http.StatusOK, Response{Success: true, Message: "删除成功"})

	default:
		jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
	}
}

func StandingsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
		return
	}

	groups := []string{"甲组", "乙组", "女子组"}
	result := make(map[string]interface{})

	for _, group := range groups {
		standings, err := GetStandings(group)
		if err != nil {
			jsonResponse(w, http.StatusInternalServerError, Response{Success: false, Message: err.Error()})
			return
		}
		result[group] = standings
	}

	jsonResponse(w, http.StatusOK, Response{Success: true, Data: result})
}

func TeamRecordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		jsonResponse(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "不支持的请求方法"})
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/teams/")
	idStr = strings.TrimSuffix(idStr, "/record")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, Response{Success: false, Message: "无效的球队ID"})
		return
	}

	record, err := GetTeamRecord(id)
	if err != nil {
		jsonResponse(w, http.StatusNotFound, Response{Success: false, Message: err.Error()})
		return
	}

	matches, err := GetTeamMatches(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, Response{Success: false, Message: err.Error()})
		return
	}

	team, err := GetTeamByID(id)
	if err != nil {
		jsonResponse(w, http.StatusNotFound, Response{Success: false, Message: err.Error()})
		return
	}

	result := map[string]interface{}{
		"team":    team,
		"record":  record,
		"matches": matches,
	}

	jsonResponse(w, http.StatusOK, Response{Success: true, Data: result})
}

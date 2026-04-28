package main

type State struct {
	Mode          string `json:"mode"`
	Status        string `json:"status"`
	TimeRemaining int    `json:"time_remaining"`
}

type Stats struct {
	TotalWorkSessions int            `json:"total_work_sessions"`
	TotalWorkSeconds  int            `json:"total_work_seconds"`
	DateStats         map[string]int `json:"date_stats_seconds"`
}

const (
	WorkDuration = 25 * 60
	RestDuration = 5 * 60
)

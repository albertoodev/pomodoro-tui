package session

import (
	"time"

	"waybar-pomodoro/internal/config"
)

type State struct {
	Mode              string `json:"mode"`
	Status            string `json:"status"`
	TimeRemaining     int    `json:"time_remaining"`
	SessionsThisCycle int    `json:"sessions_this_cycle"`
}

type Stats struct {
	TotalWorkSessions int            `json:"total_work_sessions"`
	TotalWorkSeconds  int            `json:"total_work_seconds"`
	DateStats         map[string]int `json:"date_stats_seconds"`
}

type Notification struct {
	Title string
	Body  string
}

type TickResult struct {
	Changed      bool
	StatsDirty   bool
	Notification *Notification
}

func DefaultState(cfg config.Config) State {
	return State{
		Mode:          "work",
		Status:        "paused",
		TimeRemaining: cfg.WorkDuration * 60,
	}
}

func DefaultStats() Stats {
	return Stats{DateStats: make(map[string]int)}
}

func modeDuration(mode string, cfg config.Config) int {
	switch mode {
	case "rest":
		return cfg.RestDuration * 60
	case "long-break":
		return cfg.LongBreakDuration * 60
	default:
		return cfg.WorkDuration * 60
	}
}

// Tick advances the timer by one second. No-op if paused.
func Tick(state *State, stats *Stats, cfg config.Config) TickResult {
	if state.Status != "running" {
		return TickResult{}
	}

	result := TickResult{Changed: true}
	state.TimeRemaining--

	if state.Mode == "work" {
		stats.TotalWorkSeconds++
		today := time.Now().Format("2006-01-02")
		stats.DateStats[today]++
		if stats.TotalWorkSeconds%60 == 0 {
			result.StatsDirty = true
		}
	}

	if state.TimeRemaining <= 0 {
		if state.Mode == "work" {
			stats.TotalWorkSessions++
			state.SessionsThisCycle++
			result.StatsDirty = true

			if state.SessionsThisCycle >= cfg.SessionsBeforeLongBreak {
				state.Mode = "long-break"
				state.TimeRemaining = cfg.LongBreakDuration * 60
				state.SessionsThisCycle = 0
				result.Notification = &Notification{
					Title: "Pomodoro",
					Body:  "Great work! Time for a long break.",
				}
			} else {
				state.Mode = "rest"
				state.TimeRemaining = cfg.RestDuration * 60
				result.Notification = &Notification{
					Title: "Pomodoro",
					Body:  "Work session complete! Time to rest.",
				}
			}
			state.Status = "running"
		} else {
			state.Mode = "work"
			state.TimeRemaining = cfg.WorkDuration * 60
			state.Status = "paused"
			result.Notification = &Notification{
				Title: "Pomodoro",
				Body:  "Rest is over. Ready to focus?",
			}
		}
	}

	return result
}

func Pause(state *State, cfg config.Config) {
	if state.Status == "running" {
		state.Status = "paused"
		return
	}
	state.Status = "running"
	if state.TimeRemaining <= 0 {
		state.TimeRemaining = modeDuration(state.Mode, cfg)
	}
}

func Skip(state *State, cfg config.Config) {
	if state.Mode == "work" {
		state.SessionsThisCycle++
		if state.SessionsThisCycle >= cfg.SessionsBeforeLongBreak {
			state.Mode = "long-break"
			state.TimeRemaining = cfg.LongBreakDuration * 60
			state.SessionsThisCycle = 0
		} else {
			state.Mode = "rest"
			state.TimeRemaining = cfg.RestDuration * 60
		}
		state.Status = "running"
	} else {
		state.Mode = "work"
		state.TimeRemaining = cfg.WorkDuration * 60
		state.Status = "paused"
	}
}

func Restart(state *State, cfg config.Config) {
	state.TimeRemaining = modeDuration(state.Mode, cfg)
	state.Status = "running"
}

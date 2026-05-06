package session

import (
	"testing"
	"waybar-pomodoro/internal/config"
)

func TestTick(t *testing.T) {
	cfg := config.Config{
		WorkDuration:            25,
		RestDuration:            5,
		LongBreakDuration:       15,
		SessionsBeforeLongBreak: 2,
		Notifications:           true,
	}

	t.Run("Normal countdown", func(t *testing.T) {
		state := State{Mode: "work", Status: "running", TimeRemaining: 10}
		stats := DefaultStats()
		res := Tick(&state, &stats, cfg)

		if !res.Changed {
			t.Error("Expected Changed to be true")
		}
		if state.TimeRemaining != 9 {
			t.Errorf("Expected TimeRemaining 9, got %d", state.TimeRemaining)
		}
	})

	t.Run("Transition to rest", func(t *testing.T) {
		state := State{Mode: "work", Status: "running", TimeRemaining: 1, SessionsThisCycle: 0}
		stats := DefaultStats()
		res := Tick(&state, &stats, cfg)

		if state.Mode != "rest" {
			t.Errorf("Expected mode rest, got %s", state.Mode)
		}
		if state.TimeRemaining != cfg.RestDuration*60 {
			t.Errorf("Expected TimeRemaining %d, got %d", cfg.RestDuration*60, state.TimeRemaining)
		}
		if state.SessionsThisCycle != 1 {
			t.Errorf("Expected SessionsThisCycle 1, got %d", state.SessionsThisCycle)
		}
		if res.Notification == nil || res.Notification.Body != "Work session complete! Time to rest." {
			t.Error("Expected rest notification")
		}
	})

	t.Run("Transition to long break", func(t *testing.T) {
		state := State{Mode: "work", Status: "running", TimeRemaining: 1, SessionsThisCycle: 1} // 1 already done, this completes the 2nd
		stats := DefaultStats()
		Tick(&state, &stats, cfg)

		if state.Mode != "long-break" {
			t.Errorf("Expected mode long-break, got %s", state.Mode)
		}
		if state.SessionsThisCycle != 0 {
			t.Errorf("Expected SessionsThisCycle 0, got %d", state.SessionsThisCycle)
		}
	})

	t.Run("Back to work after rest", func(t *testing.T) {
		state := State{Mode: "rest", Status: "running", TimeRemaining: 1}
		stats := DefaultStats()
		Tick(&state, &stats, cfg)

		if state.Mode != "work" {
			t.Errorf("Expected mode work, got %s", state.Mode)
		}
		if state.Status != "paused" {
			t.Errorf("Expected status paused, got %s", state.Status)
		}
	})
}

func TestPause(t *testing.T) {
	cfg := config.DefaultConfig()
	state := State{Status: "running", TimeRemaining: 100}

	Pause(&state, cfg)
	if state.Status != "paused" {
		t.Error("Expected status to be paused")
	}

	Pause(&state, cfg)
	if state.Status != "running" {
		t.Error("Expected status to be running")
	}
}

func TestSkip(t *testing.T) {
	cfg := config.Config{
		WorkDuration:            25,
		RestDuration:            5,
		LongBreakDuration:       15,
		SessionsBeforeLongBreak: 2,
	}

	t.Run("Skip work to rest", func(t *testing.T) {
		state := State{Mode: "work", Status: "paused", TimeRemaining: 100, SessionsThisCycle: 0}
		Skip(&state, cfg)
		if state.Mode != "rest" {
			t.Errorf("Expected rest, got %s", state.Mode)
		}
		if state.SessionsThisCycle != 1 {
			t.Errorf("Expected SessionsThisCycle 1, got %d", state.SessionsThisCycle)
		}
	})

	t.Run("Skip rest to work", func(t *testing.T) {
		state := State{Mode: "rest", Status: "running", TimeRemaining: 100}
		Skip(&state, cfg)
		if state.Mode != "work" {
			t.Errorf("Expected work, got %s", state.Mode)
		}
		if state.Status != "paused" {
			t.Errorf("Expected paused, got %s", state.Status)
		}
	})
}

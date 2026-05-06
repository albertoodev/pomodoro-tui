package store

import (
	"os"
	"path/filepath"
	"testing"
	"waybar-pomodoro/internal/config"
	"waybar-pomodoro/internal/session"
)

func TestStore(t *testing.T) {
	// Create a temp directory for testing
	tempDir, err := os.MkdirTemp("", "pomodoro-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	s := &Store{
		stateFile: filepath.Join(tempDir, "state.json"),
		statsFile: filepath.Join(tempDir, "stats.json"),
		pidFile:   filepath.Join(tempDir, "pid"),
	}

	cfg := config.DefaultConfig()

	t.Run("Save and Load State", func(t *testing.T) {
		st := session.State{Mode: "work", Status: "running", TimeRemaining: 123}
		s.SaveState(st)

		loaded := s.LoadState(cfg)
		if loaded.TimeRemaining != 123 {
			t.Errorf("Expected 123, got %d", loaded.TimeRemaining)
		}
	})

	t.Run("Save and Load Stats", func(t *testing.T) {
		stats := session.Stats{
			TotalWorkSessions: 5,
			DateStats:         map[string]int{"2023-01-01": 3600},
		}
		s.SaveStats(stats)

		loaded := s.LoadStats()
		if loaded.TotalWorkSessions != 5 {
			t.Errorf("Expected 5, got %d", loaded.TotalWorkSessions)
		}
		if loaded.DateStats["2023-01-01"] != 3600 {
			t.Errorf("Expected 3600, got %d", loaded.DateStats["2023-01-01"])
		}
	})

	t.Run("PID management", func(t *testing.T) {
		s.SavePID()
		pid := s.GetPID()
		if pid != os.Getpid() {
			t.Errorf("Expected %d, got %d", os.Getpid(), pid)
		}

		s.RemovePID()
		pid = s.GetPID()
		if pid != 0 {
			t.Errorf("Expected 0 after removal, got %d", pid)
		}
	})
}

package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"waybar-pomodoro/internal/config"
	"waybar-pomodoro/internal/session"
)

type Store struct {
	stateFile string
	statsFile string
	pidFile   string
}

func New() *Store {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".local", "state", "waybar-pomodoro")
	os.MkdirAll(dir, 0755)
	return &Store{
		stateFile: filepath.Join(dir, "state.json"),
		statsFile: filepath.Join(dir, "stats.json"),
		pidFile:   filepath.Join(dir, "pid"),
	}
}

func (s *Store) LoadState(cfg config.Config) session.State {
	b, err := os.ReadFile(s.stateFile)
	if err != nil {
		return session.DefaultState(cfg)
	}
	var st session.State
	if err := json.Unmarshal(b, &st); err != nil || st.Mode == "" {
		return session.DefaultState(cfg)
	}
	return st
}

func (s *Store) SaveState(st session.State) {
	b, _ := json.MarshalIndent(st, "", "  ")
	os.WriteFile(s.stateFile, b, 0644)
}

func (s *Store) LoadStats() session.Stats {
	b, err := os.ReadFile(s.statsFile)
	if err != nil {
		return session.DefaultStats()
	}
	var stats session.Stats
	if err := json.Unmarshal(b, &stats); err != nil {
		return session.DefaultStats()
	}
	if stats.DateStats == nil {
		stats.DateStats = make(map[string]int)
	}
	return stats
}

func (s *Store) SaveStats(stats session.Stats) {
	b, _ := json.MarshalIndent(stats, "", "  ")
	os.WriteFile(s.statsFile, b, 0644)
}

func (s *Store) SavePID() {
	os.WriteFile(s.pidFile, []byte(fmt.Sprintf("%d", os.Getpid())), 0644)
}

func (s *Store) RemovePID() {
	os.Remove(s.pidFile)
}

func (s *Store) GetPID() int {
	b, err := os.ReadFile(s.pidFile)
	if err != nil {
		return 0
	}
	var pid int
	fmt.Sscanf(string(b), "%d", &pid)
	return pid
}

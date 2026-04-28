package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

var (
	stateDir  string
	stateFile string
	statsFile string
	pidFile   string
	state     State
	stats     Stats
)

func initPaths() {
	home, _ := os.UserHomeDir()
	stateDir = filepath.Join(home, ".local", "state", "waybar-pomodoro")
	os.MkdirAll(stateDir, 0755)
	stateFile = filepath.Join(stateDir, "state.json")
	statsFile = filepath.Join(stateDir, "stats.json")
	pidFile = filepath.Join(stateDir, "pid")
}

func loadState() {
	b, err := ioutil.ReadFile(stateFile)
	if err == nil {
		json.Unmarshal(b, &state)
	}
	if state.Mode == "" {
		state.Mode = "work"
		state.Status = "paused"
		state.TimeRemaining = WorkDuration
	}
}

func saveState() {
	b, _ := json.MarshalIndent(state, "", "  ")
	ioutil.WriteFile(stateFile, b, 0644)
}

func loadStats() {
	b, err := ioutil.ReadFile(statsFile)
	if err == nil {
		json.Unmarshal(b, &stats)
	}
	if stats.DateStats == nil {
		stats.DateStats = make(map[string]int)
	}
}

func saveStats() {
	b, _ := json.MarshalIndent(stats, "", "  ")
	ioutil.WriteFile(statsFile, b, 0644)
}

func savePID() {
	ioutil.WriteFile(pidFile, []byte(fmt.Sprintf("%d", os.Getpid())), 0644)
}

func getDaemonPID() int {
	b, err := ioutil.ReadFile(pidFile)
	if err != nil {
		return 0
	}
	var pid int
	fmt.Sscanf(string(b), "%d", &pid)
	return pid
}

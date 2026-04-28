package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func sendNotification(title, body string) {
	exec.Command("notify-send", "-a", "Pomodoro", "-u", "critical", title, body).Run()
}

func printWaybarJSON(role string) {
	minutes := state.TimeRemaining / 60
	seconds := state.TimeRemaining % 60

	modeText := "W"
	if state.Mode == "rest" {
		modeText = "R"
	}
	if state.Status == "paused" {
		modeText = "P"
	}

	var text string
	if role == "mode" {
		text = modeText
	} else {
		text = fmt.Sprintf("%02d\n%02d", minutes, seconds)
	}

	today := time.Now().Format("2006-01-02")
	todaySecs := stats.DateStats[today]
	tooltip := fmt.Sprintf("Mode: %s\nStatus: %s\n\n-- Stats --\nToday's Focus: %02d:%02d:%02d\nTotal Focus: %02d:%02d:%02d\nTotal Sessions: %d\n\nClick: Toggle Pause",
	state.Mode, state.Status,
	todaySecs/3600, (todaySecs%3600)/60, todaySecs%60,
	stats.TotalWorkSeconds/3600, (stats.TotalWorkSeconds%3600)/60, stats.TotalWorkSeconds%60,
	stats.TotalWorkSessions,
)

class := state.Mode
if state.Status == "paused" {
	class += "-paused"
}

out := map[string]string{
	"text":    text,
	"tooltip": tooltip,
	"class":   class,
}

b, _ := json.Marshal(out)
fmt.Println(string(b))
}

func isDaemonRunning() bool {
	pid := getDaemonPID()
	if pid == 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Unix, FindProcess always succeeds. Need to send signal 0 to check if it exists.
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func runDaemon() {
	if isDaemonRunning() {
		// Just act as a client that refreshes periodically
		ticker := time.NewTicker(1 * time.Second)
		for {
			loadState()
			loadStats()
			printWaybarJSON("timer")
			<-ticker.C
		}
	}

	loadState()
	loadStats()
	savePID()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)

	ticker := time.NewTicker(1 * time.Second)

	printWaybarJSON("timer")

	for {
		select {
		case sig := <-sigs:
			switch sig {
			case syscall.SIGTERM, syscall.SIGINT:
				os.Remove(pidFile)
				os.Exit(0)
			case syscall.SIGUSR1:
				if state.Status == "running" {
					state.Status = "paused"
				} else {
					state.Status = "running"
					if state.TimeRemaining <= 0 {
						if state.Mode == "work" {
							state.TimeRemaining = WorkDuration
						} else {
							state.TimeRemaining = RestDuration
						}
					}
				}
			case syscall.SIGUSR2:
				if state.Mode == "work" {
					state.Mode = "rest"
					state.TimeRemaining = RestDuration
					state.Status = "running"
				} else {
					state.Mode = "work"
					state.TimeRemaining = WorkDuration
					state.Status = "paused"
				}
			case syscall.SIGHUP:
				if state.Mode == "work" {
					state.TimeRemaining = WorkDuration
				} else {
					state.TimeRemaining = RestDuration
				}
				state.Status = "running"
			}
			saveState()
			printWaybarJSON("timer")

		case <-ticker.C:
			if state.Status == "running" {
				state.TimeRemaining--

				if state.Mode == "work" {
					stats.TotalWorkSeconds++
					today := time.Now().Format("2006-01-02")
					stats.DateStats[today]++
					if stats.TotalWorkSeconds%60 == 0 {
						saveStats()
					}
				}

				if state.TimeRemaining <= 0 {
					if state.Mode == "work" {
						state.Mode = "rest"
						state.TimeRemaining = RestDuration
						stats.TotalWorkSessions++
						saveStats()
						sendNotification("Pomodoro", "Work session complete! Time to rest.")
					} else {
						state.Mode = "work"
						state.TimeRemaining = WorkDuration
						state.Status = "paused"
						sendNotification("Pomodoro", "Rest is over. Ready to focus?")
					}
				}
				saveState()
			}
			printWaybarJSON("timer")
		}
	}
}

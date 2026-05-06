package daemon

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"waybar-pomodoro/internal/config"
	"waybar-pomodoro/internal/session"
	"waybar-pomodoro/internal/store"
	"waybar-pomodoro/internal/waybar"
)

func sendNotification(title, body string) {
	exec.Command("notify-send", "-a", "Pomodoro", "-u", "critical", title, body).Run()
}

func IsRunning(st *store.Store) bool {
	pid := st.GetPID()
	if pid == 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return process.Signal(syscall.Signal(0)) == nil
}

func Run(st *store.Store, cfg config.Config) {
	// Act as a read-only client if another daemon is already running.
	if IsRunning(st) {
		ticker := time.NewTicker(1 * time.Second)
		for {
			waybar.PrintJSON("timer", st.LoadState(cfg), st.LoadStats())
			<-ticker.C
		}
	}

	state := st.LoadState(cfg)
	stats := st.LoadStats()
	st.SavePID()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)

	ticker := time.NewTicker(1 * time.Second)
	waybar.PrintJSON("timer", state, stats)

	for {
		select {
		case sig := <-sigs:
			switch sig {
			case syscall.SIGTERM, syscall.SIGINT:
				st.RemovePID()
				os.Exit(0)
			case syscall.SIGUSR1:
				session.Pause(&state, cfg)
			case syscall.SIGUSR2:
				session.Skip(&state, cfg)
			case syscall.SIGHUP:
				session.Restart(&state, cfg)
			}
			st.SaveState(state)
			waybar.PrintJSON("timer", state, stats)

		case <-ticker.C:
			result := session.Tick(&state, &stats, cfg)
			if result.Changed {
				if result.StatsDirty {
					st.SaveStats(stats)
				}
				if result.Notification != nil && cfg.Notifications {
					sendNotification(result.Notification.Title, result.Notification.Body)
				}
				st.SaveState(state)
			}
			waybar.PrintJSON("timer", state, stats)
		}
	}
}

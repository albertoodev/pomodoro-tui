package main

import (
	"fmt"
	"os"
	"syscall"

	"waybar-pomodoro/internal/config"
	"waybar-pomodoro/internal/daemon"
	"waybar-pomodoro/internal/store"
	"waybar-pomodoro/internal/tui"
	"waybar-pomodoro/internal/waybar"
)

func main() {
	role := "daemon"
	if len(os.Args) > 1 {
		role = os.Args[1]
	}

	cfg := config.Load()
	st := store.New()

	switch role {
	case "tui":
		tui.Run(st, cfg, false)
	case "tui-native":
		tui.Run(st, cfg, true)
	case "mode", "timer":
		waybar.PrintJSON(role, st.LoadState(cfg), st.LoadStats())
	case "daemon":
		daemon.Run(st, cfg)
	case "pause":
		sendSignal(st, syscall.SIGUSR1)
	case "skip":
		sendSignal(st, syscall.SIGUSR2)
	case "restart":
		sendSignal(st, syscall.SIGHUP)
	case "config":
		fmt.Print(config.DefaultTOML)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", role)
		os.Exit(1)
	}
}

func sendSignal(st *store.Store, sig syscall.Signal) {
	pid := st.GetPID()
	if pid == 0 {
		fmt.Fprintln(os.Stderr, "Daemon not running (no PID file)")
		return
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to find process %d: %v\n", pid, err)
		return
	}
	if err = process.Signal(sig); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to send signal: %v\n", err)
	}
}

package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	role := "daemon"
	if len(os.Args) > 1 {
		role = os.Args[1]
	}

	initPaths()

	switch role {
	case "tui":
		runTUI(false)
	case "tui-native":
		runTUI(true)
	case "mode", "timer":
		loadState()
		loadStats()
		printWaybarJSON(role)
	case "daemon":
		runDaemon()
	case "pause":
		sendSignal(syscall.SIGUSR1)
	case "skip":
		sendSignal(syscall.SIGUSR2)
	case "restart":
		sendSignal(syscall.SIGHUP)
	default:
		fmt.Printf("Unknown command: %s\n", role)
		os.Exit(1)
	}
}

func sendSignal(sig syscall.Signal) {
	pid := getDaemonPID()
	if pid == 0 {
		fmt.Println("Daemon not running (no PID file)")
		return
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Printf("Failed to find process %d: %v\n", pid, err)
		return
	}
	err = process.Signal(sig)
	if err != nil {
		fmt.Printf("Failed to send signal: %v\n", err)
	}
}

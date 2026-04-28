package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors (Terminal ANSI)
	red     = lipgloss.Color("1")
	green   = lipgloss.Color("2")
	blue    = lipgloss.Color("4")
	magenta = lipgloss.Color("5")
	gray    = lipgloss.Color("8")

	// Bold, Thick Block Font (5 rows) - Standard for beautiful terminal clocks
	bigFont = map[rune][]string{
		'0': {"██████", "██  ██", "██  ██", "██  ██", "██████"},
		'1': {"    ██", "    ██", "    ██", "    ██", "    ██"},
		'2': {"██████", "    ██", "██████", "██    ", "██████"},
		'3': {"██████", "    ██", "██████", "    ██", "██████"},
		'4': {"██  ██", "██  ██", "██████", "    ██", "    ██"},
		'5': {"██████", "██    ", "██████", "    ██", "██████"},
		'6': {"██████", "██    ", "██████", "██  ██", "██████"},
		'7': {"██████", "    ██", "    ██", "    ██", "    ██"},
		'8': {"██████", "██  ██", "██████", "██  ██", "██████"},
		'9': {"██████", "██  ██", "██████", "    ██", "██████"},
		':': {"  ", "██", "  ", "██", "  "},
	}
)

type tickMsg time.Time
type keyReleaseMsg struct{}

type model struct {
	mode          string
	status        string
	timeRemaining int
	totalSessions int
	todaySecs     int
	width         int
	height        int
	activeKey     string
	nativeMode    bool
}

func initialModel(native bool) model {
	loadState()
	loadStats()
	return model{nativeMode: native}
}

func (m model) Init() tea.Cmd {
	return tea.Tick(time.Second/2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		pid := getDaemonPID()
		s := msg.String()
		m.activeKey = s
		
		switch s {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "p", " ":
			if pid != 0 {
				syscall.Kill(pid, syscall.SIGUSR1)
			}
		case "r":
			if pid != 0 {
				syscall.Kill(pid, syscall.SIGHUP)
			}
		case "s":
			if pid != 0 {
				syscall.Kill(pid, syscall.SIGUSR2)
			}
		}
		return m, tea.Tick(time.Millisecond*150, func(t time.Time) tea.Msg {
			return keyReleaseMsg{}
		})

	case keyReleaseMsg:
		m.activeKey = ""

	case tickMsg:
		loadState()
		loadStats()
		today := time.Now().Format("2006-01-02")
		m.mode = state.Mode
		m.status = state.Status
		m.timeRemaining = state.TimeRemaining
		m.totalSessions = stats.TotalWorkSessions
		m.todaySecs = stats.DateStats[today]
		return m, tea.Tick(time.Second/2, func(t time.Time) tea.Msg {
			return tickMsg(t)
		})
	}

	return m, nil
}

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	themeColor := green
	if m.mode == "rest" { themeColor = blue }
	if m.status == "paused" { themeColor = red }

	minutes := m.timeRemaining / 60
	seconds := m.timeRemaining % 60
	timerStr := fmt.Sprintf("%02d:%02d", minutes, seconds)

	// 1. Header
	header := lipgloss.NewStyle().
		Foreground(themeColor).
		Bold(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		MarginBottom(1).
		Render("POMODORO SESSION: " + strings.ToUpper(m.mode))

	// 2. Timer Content
	var timerView string
	if m.nativeMode {
		timerView = lipgloss.NewStyle().Foreground(themeColor).Bold(true).Render(timerStr)
	} else {
		var bigRows [5]string
		for _, r := range timerStr {
			lines := bigFont[r]
			for i := 0; i < 5; i++ {
				bigRows[i] += lines[i] + "  "
			}
		}
		timerView = lipgloss.NewStyle().Foreground(themeColor).Bold(true).Render(strings.Join(bigRows[:], "\n"))
	}

	// 3. Progress Bar
	duration := WorkDuration
	if m.mode == "rest" { duration = RestDuration }
	prog := float64(duration-m.timeRemaining) / float64(duration)
	
	barWidth := m.width / 2
	if barWidth > 60 { barWidth = 60 }
	if barWidth < 20 { barWidth = 20 }

	filled := int(prog * float64(barWidth))
	if filled > barWidth { filled = barWidth }
	
	bar := lipgloss.NewStyle().Foreground(themeColor).Render(strings.Repeat("━", filled)) +
		lipgloss.NewStyle().Foreground(gray).Render(strings.Repeat("─", barWidth-filled))
	progressBar := fmt.Sprintf("\n%s  %d%%\n", bar, int(prog*100))

	// 4. Stats
	statsStr := lipgloss.NewStyle().Foreground(gray).Render(fmt.Sprintf("Today: %02d:%02d:%02d  •  Sessions: %d", 
		m.todaySecs/3600, (m.todaySecs%3600)/60, m.todaySecs%60, m.totalSessions))

	// 5. Help / Keys with Highlights
	keyStyle := lipgloss.NewStyle().Padding(0, 1).Foreground(gray)
	activeKeyStyle := keyStyle.Copy().Foreground(magenta).Bold(true).Underline(true)

	renderKey := func(key, label string) string {
		style := keyStyle
		if m.activeKey == key || (key == "p" && m.activeKey == " ") {
			style = activeKeyStyle
		}
		return style.Render(label)
	}

	help := lipgloss.JoinHorizontal(lipgloss.Center,
		renderKey("p", "[P] PAUSE"),
		renderKey("r", "[R] RESTART"),
		renderKey("s", "[S] SKIP"),
		renderKey("q", "[Q] QUIT"),
	)

	// Assembly
	content := lipgloss.JoinVertical(lipgloss.Center,
		header,
		timerView,
		progressBar,
		statsStr,
		"\n",
		help,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func runTUI(native bool) {
	// Ignore signals meant for the daemon
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGHUP)
	go func() {
		for range sigs {
			// Do nothing
		}
	}()

	p := tea.NewProgram(initialModel(native), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}

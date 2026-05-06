package tui

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"waybar-pomodoro/internal/config"
	"waybar-pomodoro/internal/store"
)

var (
	red     = lipgloss.Color("1")
	green   = lipgloss.Color("2")
	blue    = lipgloss.Color("4")
	cyan    = lipgloss.Color("6")
	magenta = lipgloss.Color("5")
	gray    = lipgloss.Color("8")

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
	store         *store.Store
	cfg           config.Config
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

func newModel(st *store.Store, cfg config.Config, native bool) model {
	state := st.LoadState(cfg)
	stats := st.LoadStats()
	today := time.Now().Format("2006-01-02")
	return model{
		store:         st,
		cfg:           cfg,
		mode:          state.Mode,
		status:        state.Status,
		timeRemaining: state.TimeRemaining,
		totalSessions: stats.TotalWorkSessions,
		todaySecs:     stats.DateStats[today],
		nativeMode:    native,
	}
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
		pid := m.store.GetPID()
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
		state := m.store.LoadState(m.cfg)
		stats := m.store.LoadStats()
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

func (m model) themeColor() lipgloss.Color {
	if m.status == "paused" {
		return red
	}
	switch m.mode {
	case "rest":
		return blue
	case "long-break":
		return cyan
	default:
		return green
	}
}

func (m model) sessionDuration() int {
	switch m.mode {
	case "rest":
		return m.cfg.RestDuration * 60
	case "long-break":
		return m.cfg.LongBreakDuration * 60
	default:
		return m.cfg.WorkDuration * 60
	}
}

func (m model) headerLabel() string {
	switch m.mode {
	case "rest":
		return "REST"
	case "long-break":
		return "LONG BREAK"
	default:
		return "WORK"
	}
}

func (m model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	color := m.themeColor()
	minutes := m.timeRemaining / 60
	seconds := m.timeRemaining % 60
	timerStr := fmt.Sprintf("%02d:%02d", minutes, seconds)

	header := lipgloss.NewStyle().
		Foreground(color).
		Bold(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		MarginBottom(1).
		Render("POMODORO SESSION: " + m.headerLabel())

	var timerView string
	if m.nativeMode {
		timerView = lipgloss.NewStyle().Foreground(color).Bold(true).Render(timerStr)
	} else {
		var bigRows [5]string
		for _, r := range timerStr {
			lines := bigFont[r]
			for i := 0; i < 5; i++ {
				bigRows[i] += lines[i] + "  "
			}
		}
		timerView = lipgloss.NewStyle().Foreground(color).Bold(true).Render(strings.Join(bigRows[:], "\n"))
	}

	duration := m.sessionDuration()
	prog := float64(duration-m.timeRemaining) / float64(duration)

	barWidth := m.width / 2
	if barWidth > 60 {
		barWidth = 60
	}
	if barWidth < 20 {
		barWidth = 20
	}
	filled := int(prog * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}

	bar := lipgloss.NewStyle().Foreground(color).Render(strings.Repeat("━", filled)) +
		lipgloss.NewStyle().Foreground(gray).Render(strings.Repeat("─", barWidth-filled))
	progressBar := fmt.Sprintf("\n%s  %d%%\n", bar, int(prog*100))

	statsStr := lipgloss.NewStyle().Foreground(gray).Render(fmt.Sprintf(
		"Today: %02d:%02d:%02d  •  Sessions: %d",
		m.todaySecs/3600, (m.todaySecs%3600)/60, m.todaySecs%60, m.totalSessions,
	))

	keyStyle := lipgloss.NewStyle().Padding(0, 1).Foreground(gray)
	activeKeyStyle := lipgloss.NewStyle().Padding(0, 1).Foreground(magenta).Bold(true).Underline(true)

	renderKey := func(key, label string) string {
		if m.activeKey == key || (key == "p" && m.activeKey == " ") {
			return activeKeyStyle.Render(label)
		}
		return keyStyle.Render(label)
	}

	help := lipgloss.JoinHorizontal(lipgloss.Center,
		renderKey("p", "[P] PAUSE"),
		renderKey("r", "[R] RESTART"),
		renderKey("s", "[S] SKIP"),
		renderKey("q", "[Q] QUIT"),
	)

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

func Run(st *store.Store, cfg config.Config, native bool) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGUSR1, syscall.SIGUSR2, syscall.SIGHUP)
	go func() {
		for range sigs {
		}
	}()

	p := tea.NewProgram(newModel(st, cfg, native), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}

package waybar

import (
	"encoding/json"
	"fmt"
	"time"

	"waybar-pomodoro/internal/session"
)

func PrintJSON(role string, st session.State, stats session.Stats) {
	minutes := st.TimeRemaining / 60
	seconds := st.TimeRemaining % 60

	modeText := "W"
	switch st.Mode {
	case "rest":
		modeText = "R"
	case "long-break":
		modeText = "L"
	}
	if st.Status == "paused" {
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
	tooltip := fmt.Sprintf(
		"Mode: %s\nStatus: %s\n\n-- Stats --\nToday's Focus: %02d:%02d:%02d\nTotal Focus: %02d:%02d:%02d\nTotal Sessions: %d\n\nClick: Toggle Pause",
		st.Mode, st.Status,
		todaySecs/3600, (todaySecs%3600)/60, todaySecs%60,
		stats.TotalWorkSeconds/3600, (stats.TotalWorkSeconds%3600)/60, stats.TotalWorkSeconds%60,
		stats.TotalWorkSessions,
	)

	class := st.Mode
	if st.Status == "paused" {
		class += "-paused"
	}

	b, _ := json.Marshal(map[string]string{
		"text":    text,
		"tooltip": tooltip,
		"class":   class,
	})
	fmt.Println(string(b))
}

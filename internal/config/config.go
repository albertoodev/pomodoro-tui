package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	WorkDuration            int  `toml:"work_duration"`
	RestDuration            int  `toml:"rest_duration"`
	LongBreakDuration       int  `toml:"long_break_duration"`
	SessionsBeforeLongBreak int  `toml:"sessions_before_long_break"`
	Notifications           bool `toml:"notifications"`
}

// DefaultConfig returns the standard Pomodoro technique settings.
func DefaultConfig() Config {
	return Config{
		WorkDuration:            25,
		RestDuration:            5,
		LongBreakDuration:       15,
		SessionsBeforeLongBreak: 4,
		Notifications:           true,
	}
}

// DefaultTOML is the default config file content with comments.
const DefaultTOML = `# waybar-pomodoro configuration

# Work session duration in minutes
work_duration = 25

# Short rest duration in minutes
rest_duration = 5

# Long break duration in minutes
long_break_duration = 15

# Number of work sessions before a long break
sessions_before_long_break = 4

# Send desktop notifications via notify-send
notifications = true
`

// Load reads config.toml from the current directory or ~/.config/waybar-pomodoro/config.toml,
// falling back to defaults if the file doesn't exist or can't be parsed.
func Load() Config {
	cfg := DefaultConfig()

	// 1. Check current directory
	path := "config.toml"
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, &cfg); err == nil {
			return cfg
		}
	}

	// 2. Check ~/.config/waybar-pomodoro/config.toml
	home, _ := os.UserHomeDir()
	path = filepath.Join(home, ".config", "waybar-pomodoro", "config.toml")

	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, &cfg); err == nil {
			return cfg
		}
	}

	return cfg
}

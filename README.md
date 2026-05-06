# waybar-pomodoro

A lightweight Pomodoro timer daemon for [Waybar](https://github.com/Alexays/Waybar) with a terminal UI.

## Features

- Background daemon tracks work/rest sessions
- Outputs JSON for Waybar (text, tooltip, CSS class)
- Interactive TUI with a big-digit clock and progress bar
- Desktop notifications via `notify-send`
- Persistent state and daily/total stats across reboots

## Configuration

Create `~/.config/waybar-pomodoro/config.toml` to customize durations and behavior. Generate the default config with:

```bash
mkdir -p ~/.config/waybar-pomodoro
waybar-pomodoro config > ~/.config/waybar-pomodoro/config.toml
```


| Option | Default | Description |
|---|---|---|
| `work_duration` | `25` | Work session length in minutes |
| `rest_duration` | `5` | Short rest length in minutes |
| `long_break_duration` | `15` | Long break length in minutes |
| `sessions_before_long_break` | `4` | Work sessions before a long break |
| `notifications` | `true` | Enable desktop notifications |

Example:

```toml
work_duration = 50
rest_duration = 10
long_break_duration = 30
sessions_before_long_break = 3
notifications = true
```

## Requirements

- Go 1.21+
- `notify-send` (optional, for desktop notifications)

## Installation

```bash
go install github.com/albertoodev/waybar-pomodoro@latest
```

Or build from source:

```bash
git clone https://github.com/albertoodev/waybar-pomodoro
cd waybar-pomodoro
go build -o waybar-pomodoro ./cmd/waybar-pomodoro
```

## Usage

| Command | Description |
|---|---|
| `waybar-pomodoro daemon` | Start the background daemon (default) |
| `waybar-pomodoro tui` | Open the interactive TUI |
| `waybar-pomodoro tui-native` | TUI with plain text timer (no block font) |
| `waybar-pomodoro pause` | Toggle pause/resume |
| `waybar-pomodoro skip` | Skip to the next session |
| `waybar-pomodoro restart` | Restart the current session |
| `waybar-pomodoro timer` | Print Waybar JSON for the timer module |
| `waybar-pomodoro mode` | Print Waybar JSON for the mode module |
| `waybar-pomodoro config` | Print default config to stdout |

### TUI keybindings

| Key | Action |
|---|---|
| `p` / `Space` | Pause / Resume |
| `r` | Restart current session |
| `s` | Skip to next session |
| `q` / `Ctrl+C` | Quit |

## Waybar integration

Add two modules to your Waybar config — one for the mode indicator and one for the timer:

```json
"custom/pomodoro-mode": {
    "exec": "waybar-pomodoro mode",
    "on-click": "waybar-pomodoro pause",
    "interval": 1,
    "return-type": "json"
},
"custom/pomodoro-timer": {
    "exec": "waybar-pomodoro timer",
    "on-click": "waybar-pomodoro tui",
    "interval": 1,
    "return-type": "json"
}
```

### CSS classes

The `class` field lets you style each state independently:

| Class | State |
|---|---|
| `work` | Working, timer running |
| `work-paused` | Working, timer paused |
| `rest` | Short rest, timer running |
| `rest-paused` | Short rest, timer paused |
| `long-break` | Long break, timer running |
| `long-break-paused` | Long break, timer paused |

Example CSS:

```css
#custom-pomodoro-mode,
#custom-pomodoro-timer {
    color: @green;
}
#custom-pomodoro-mode.rest,
#custom-pomodoro-timer.rest {
    color: @blue;
}
#custom-pomodoro-mode.long-break,
#custom-pomodoro-timer.long-break {
    color: @cyan;
}
#custom-pomodoro-mode.work-paused,
#custom-pomodoro-timer.work-paused,
#custom-pomodoro-mode.rest-paused,
#custom-pomodoro-timer.rest-paused,
#custom-pomodoro-mode.long-break-paused,
#custom-pomodoro-timer.long-break-paused {
    color: @red;
}
```

### Autostart

Add the daemon to your Hyprland/Sway config so it starts with your session:

```
# Hyprland
exec-once = waybar-pomodoro daemon

# Sway
exec waybar-pomodoro daemon
```

## State files

State is stored in `~/.local/state/waybar-pomodoro/`:

| File | Contents |
|---|---|
| `state.json` | Current mode, status, and time remaining |
| `stats.json` | Session counts and daily focus time |
| `pid` | Daemon PID (removed on clean exit) |

## Project structure

```
cmd/waybar-pomodoro/   # entrypoint
internal/
  config/              # config loading from TOML
  session/             # timer state machine (Tick, Pause, Skip, Restart)
  store/               # file persistence
  waybar/              # Waybar JSON output
  daemon/              # signal handling and tick loop
  tui/                 # bubbletea TUI
```

## License

MIT

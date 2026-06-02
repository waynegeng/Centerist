# Centerist

A lightweight Windows utility that centers the active window, or scales and centers it proportionally within the screen work area.

Forked from [ahmetb/RectangleWin](https://github.com/ahmetb/RectangleWin).

## Features

- **Center** (`Alt+C`) — keep window size, move to monitor center
- **Center & Resize** (`Alt+Enter`) — scale proportionally and center

## Usage

1. Run `Centerist.exe` — an icon appears in the system tray
2. Focus any window and press a hotkey
3. Right-click the tray icon to change hotkeys, scaling preset, startup behavior, or quit

## Scaling Presets

| Preset | Screen Coverage |
|--------|-----------------|
| Wide | 65% |
| Medium | 80% |
| Narrow | 95% |

The window always maintains the screen's aspect ratio and is centered.

## Build

```sh
go build -ldflags "-H=windowsgui" -o Centerist.exe .
```

Requires Go 1.17+.

# Centerist

A lightweight Windows utility that centers the active window, or scales and centers it proportionally within the screen work area.

Forked from [ahmetb/RectangleWin](https://github.com/ahmetb/RectangleWin).

## Features

- **Center** (`Alt+C`) — keep window size, move to monitor center
- **Center & Resize** (`Alt+Enter`) — scale proportionally and center

## Usage

1. Download `Centerist.exe` from [Releases](https://github.com/waynegeng/Centerist/releases) into a writable folder and run it — an icon appears in the system tray
2. Focus any window and press a hotkey
3. Right-click the tray icon to change hotkeys, scaling preset, startup behavior, or quit

Centerist is portable and requires no installation. Settings are stored in
`config.json` beside the executable. Move both files together to keep your
settings. If no portable configuration exists, Centerist imports the previous
configuration from `%APPDATA%\Centerist\config.json` when available.

The optional **Run on startup** setting registers the current executable path
for your Windows user. Disable it before moving or deleting the executable,
then enable it at the new location if needed.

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

## Licensing

[MITNC-1.0](LICENSE) (MIT + NO CLAUDE) applies to original work by waynegeng from this revision onward. Section 2 defines the excluded parties and uses. Earlier versions retain their original terms. Third-party material remains under its own terms.

[RectangleWin](https://github.com/ahmetb/RectangleWin) remains under [Apache-2.0](licenses/RectangleWin-Apache-2.0.txt). Include [NOTICE](NOTICE), both licenses and the applicable third-party notices when redistributing Centerist.

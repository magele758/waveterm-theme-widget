# ☢ Pip-Boy Theme Manager

A retro-futuristic terminal theme manager for [Wave Terminal](https://www.waveterm.dev/), featuring Fallout Pip-Boy and Cyberpunk styles with CRT scanline effects, Vault Boy ASCII art, and live preview.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)
![Wave Terminal](https://img.shields.io/badge/Wave_Terminal-v0.13+-58C142?logo=terminal&logoColor=white)

## Features

- **8 terminal themes** with live preview in a web widget
- **Fallout series** — monochrome phosphor CRT feel
- **Cyberpunk series** — neon multi-color terminal vibes
- **CRT effects** — scanlines, vignette, and flicker
- **ASCII art** — Vault Boy & cyber characters that change per theme
- **One-click apply** — writes to WaveTerm config, new tab to see changes
- **Safe restore** — only removes themes it installed, never touches your other settings

## Themes

### Fallout Series

| Theme | Color | Style |
|-------|-------|-------|
| ☢ Pip-Boy Green | `#20C20E` | Classic Fallout green phosphor |
| ⚡ Pip-Boy Amber | `#FFB000` | Warm amber phosphor terminal |
| ❄ Pip-Boy Blue | `#00BFFF` | Cool Institute terminal |
| 🥤 Nuka-Cola Red | `#FF3333` | Nuka-Cola quantum glow |

### Cyberpunk Series

| Theme | Color | Style |
|-------|-------|-------|
| 🌸 Neon Magenta | `#FF2D95` | Hot pink neon + cyan accents |
| ⚡ Electric Cyan | `#00FFFF` | Ghost in the Shell data stream |
| 🔮 Violet Haze | `#BD93F9` | Night City purple haze |
| ⚠ Acid Yellow | `#E5FF00` | Toxic neon warning signs |

## Quick Start

### 1. Build

```bash
git clone <this-repo>
cd fallout-theme
go build -o fallout-theme .
```

### 2. Register widget in WaveTerm sidebar

Create `~/.config/waveterm/widgets.json` (or add to existing):

```json
{
    "pipboy-theme": {
        "display:order": 10,
        "icon": "radiation",
        "label": "pip-boy",
        "blockdef": {
            "meta": {
                "view": "web",
                "url": "http://127.0.0.1:17420"
            }
        }
    }
}
```

### 3. Start the server

```bash
# Run in background
nohup ./fallout-theme > /tmp/fallout-theme.log 2>&1 &

# Or run in a WaveTerm block (visible logs)
wsh run -- /path/to/fallout-theme
```

### 4. Use it

Click the **☢ pip-boy** icon in Wave Terminal's right sidebar to open the theme manager.

- **Click a theme card** to preview (whole UI changes color)
- **Click "☢ APPLY THEME"** to write config
- **Open a new terminal tab** to see the applied theme
- **Click "RESTORE"** to revert to your original theme

## How it Works

The plugin runs a local HTTP server (default port `17420`) and embeds into WaveTerm as a web widget.

When you apply a theme, it writes to:

| File | What it does |
|------|-------------|
| `~/.config/waveterm/termthemes.json` | Adds the theme color definition |
| `~/.config/waveterm/settings.json` | Sets `term:theme` to the selected theme |

When you restore, it **only** removes entries prefixed with `fallout-` — your other settings are untouched.

## Custom Port

```bash
# Use a different port
./fallout-theme 18080
```

Remember to update the `url` in `widgets.json` accordingly.

## Project Structure

```
fallout-theme/
├── app.go        # Theme definitions + WaveTerm config read/write
├── main.go       # HTTP server, API routes, embedded HTML frontend
├── go.mod
├── .gitignore
└── README.md
```

## Requirements

- **Wave Terminal** v0.13+
- **Go** 1.21+ (for building)

## License

MIT

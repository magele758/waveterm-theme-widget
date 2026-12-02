# Pip-Boy Theme Manager — 10 秒换上绿磷光侧栏

10 秒内给 Wave Terminal 装上 Pip-Boy 绿磷光和赛博朋克侧边栏，点一下主题就变色，不喜欢就一键还原，只撤掉它自己写入的颜色，不动你原来的其它设置。

## 90 秒快速体验

用本页的 Code 按钮拿到源码后，在仓库根目录执行。`go.mod` 要求 Go 1.25.6，版本不够时编译会失败。

```bash
go build -o fallout-theme .
./fallout-theme
```

终端会打印 `http://127.0.0.1:17420`。打开它，点一张主题卡片，10 秒内能看到整页变色。这一步只改预览。

只保留一个出口。桥接尖刀：`agent-term`

https://github.com/magele758/agent-term

## 诚实对比（/vs）

| 维度 | 本项目 | 常见替代方案 / 旧工作流 |
| --- | --- | --- |
| 上色 | 点一下预览，再决定写不写进配置 | 手写几百行 JSON，改完重启终端试错 |
| 还原 | 只删除 `fallout-` 前缀的主题项 | 手改配置容易把别的键一起改掉 |
| 色值精细度 | 8 套预设，界面里不能调任意色 | 手写 JSON 可以写成任意色值。要像素级自定义时，手写仍然更合适 |
| 终端范围 | 只服务 Wave Terminal 的主题和侧栏预览 | 你用的是 Ghostty 或 iTerm2 时，它们自己的主题仍然更合适 |

## 不适用边界（When Not to Use）

- 不适合没有安装 Wave Terminal v0.13 或以上的人
- 不适合想给 Ghostty 或 iTerm2 换配色的人
- 不适合不能在本机监听 `127.0.0.1:17420`，或不能写 `~/.config/waveterm` 的人
- 不适合想用它代替终端本身，或代替「不点允许就不改文件」的人
- Limitations: 还原只删除 `fallout-` 前缀。主题文件里如果只剩这些项，整个 `termthemes.json` 会被删掉。换端口后要自己改 `widgets.json` 里的地址。服务只绑在本机回环地址上。
- When not to use: 你要任意色值，或根本不用 Wave Terminal 时，继续手写配置，或用那款终端自己的主题。

## 实机演示与验证

本仓库没有附带截图或 GIF。下面就是可复现的 60 秒体验。

```bash
go build -o fallout-theme .
./fallout-theme
```

打开进程打印的 `http://127.0.0.1:17420`，点一张主题卡片。整页颜色跟着变，配置文件还没被写入。确认要留下时再点 APPLY。不喜欢就点 RESTORE。

## 项目说明

A retro-futuristic terminal theme manager for [Wave Terminal](https://www.waveterm.dev/), featuring Fallout Pip-Boy and Cyberpunk styles with CRT scanline effects, Vault Boy ASCII art, and live preview.

![Go](https://img.shields.io/badge/Go-1.25.6-00ADD8?logo=go&logoColor=white)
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

在仓库根目录编译（见上面的 90 秒快速体验）。`go.mod` 当前声明 Go 1.25.6。

```bash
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

When you restore, it **only** removes entries prefixed with `fallout-` — your other settings are untouched. If `termthemes.json` contains nothing else, the file itself is removed. The server listens on `127.0.0.1` only.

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
- **Go** 1.25.6（以 `go.mod` 为准；旧说明里的 1.21+ 已经不够）

## License

MIT。仓库根目录目前没有单独的 LICENSE 文件，以上一句来自本说明。

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const defaultPort = 17420

func main() {
	port := defaultPort
	if len(os.Args) >= 2 {
		if p, err := strconv.Atoi(os.Args[1]); err == nil {
			port = p
		}
	}

	host := "127.0.0.1"
	if h := strings.TrimSpace(os.Getenv("FALLOUT_LISTEN_HOST")); h != "" {
		host = h
	}
	addr, err := buildListenAddr(host, port)
	if err != nil {
		log.Fatalf("listen address rejected: %v", err)
	}

	tok, err := loadOrCreateToken()
	if err != nil {
		log.Fatalf("token init: %v", err)
	}
	serverToken = tok

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/apply", handleApply)
	mux.HandleFunc("/api/restore", handleRestore)

	url := fmt.Sprintf("http://%s", addr)
	fmt.Printf("☢ Pip-Boy Theme Manager running at %s\n", url)
	fmt.Println("Click the ☢ widget icon in WaveTerm sidebar to open.")
	fmt.Println("Press Ctrl+C to stop.")
	server := &http.Server{Addr: addr, Handler: mux}
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	page := strings.ReplaceAll(indexHTML, "___FALLOUT_TOKEN___", serverToken)
	_, _ = w.Write([]byte(page))
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	currentTheme, err := getCurrentThemeName()
	if err != nil {
		writeAPIError(w, err)
		return
	}
	presetList := make([]map[string]any, len(falloutPresets))
	for i, p := range falloutPresets {
		presetList[i] = map[string]any{
			"name":        p.Name,
			"description": p.Description,
			"icon":        p.Icon,
			"primary":     p.Primary,
			"dim":         p.Dim,
			"bright":      p.Bright,
			"background":  p.Background,
			"key":         getThemeKeyName(p),
		}
	}
	writeOK(w, map[string]any{
		"currentTheme": currentTheme,
		"presets":      presetList,
	})
}

func handleApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if !tokenAuthorized(r) {
		writeUnauthorized(w)
		return
	}
	var req struct {
		Index int `json:"index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIStatus(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Index < 0 || req.Index >= len(falloutPresets) {
		writeAPIStatus(w, http.StatusBadRequest, "invalid index")
		return
	}
	preset := falloutPresets[req.Index]
	if err := installTheme(preset); err != nil {
		writeAPIError(w, err)
		return
	}
	writeOK(w, map[string]any{"ok": true, "theme": preset.Name})
}

func handleRestore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if !tokenAuthorized(r) {
		writeUnauthorized(w)
		return
	}
	if err := restoreDefault(); err != nil {
		writeAPIError(w, err)
		return
	}
	writeOK(w, map[string]any{"ok": true})
}

func writeOK(w http.ResponseWriter, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeAPIStatus(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	body := map[string]any{"ok": false, "error": msg}
	if status == http.StatusConflict || status == http.StatusInternalServerError {
		body["unchanged"] = true
	}
	_ = json.NewEncoder(w).Encode(body)
}

func writeAPIError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, errInvalidConfig) {
		status = http.StatusConflict
	}
	writeAPIStatus(w, status, err.Error())
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":    false,
		"error": "missing or invalid X-Fallout-Token",
	})
}

func restoreDefault() error {
	return withConfigLock(func() error {
		settings, err := readSettings()
		if err != nil {
			return err
		}
		themes, err := readTermThemes()
		if err != nil {
			return err
		}

		settingsChanged := false
		if v, ok := settings["term:theme"]; ok {
			if s, ok := v.(string); ok && strings.HasPrefix(s, "fallout-") {
				delete(settings, "term:theme")
				settingsChanged = true
			}
		}

		themesChanged := false
		for key := range themes {
			if strings.HasPrefix(key, "fallout-") {
				delete(themes, key)
				themesChanged = true
			}
		}

		if settingsChanged {
			if err := writeSettings(settings); err != nil {
				return err
			}
		}
		if themesChanged {
			path, err := configPath("termthemes.json")
			if err != nil {
				return err
			}
			if len(themes) == 0 {
				return removeConfigFile(path)
			}
			return writeTermThemes(themes)
		}
		return nil
	})
}

// Embed the HTML as a Go string constant
var indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Pip-Boy Theme Manager</title>
<style>
  @import url('https://fonts.googleapis.com/css2?family=Share+Tech+Mono&display=swap');

  * { margin: 0; padding: 0; box-sizing: border-box; }

  :root {
    --primary: #20C20E;
    --dim: #0A3D08;
    --bright: #39FF14;
    --bg: #0B0C0A;
  }

  body {
    background: var(--bg);
    color: var(--primary);
    font-family: 'Share Tech Mono', 'Courier New', monospace;
    min-height: 100vh;
    overflow-x: hidden;
    position: relative;
  }

  /* CRT scanline overlay */
  body::after {
    content: '';
    position: fixed;
    top: 0; left: 0; right: 0; bottom: 0;
    background: repeating-linear-gradient(
      0deg,
      rgba(0,0,0,0.15) 0px,
      transparent 1px,
      transparent 3px
    );
    pointer-events: none;
    z-index: 1000;
  }

  /* CRT flicker */
  @keyframes flicker {
    0%, 100% { opacity: 1; }
    92% { opacity: 1; }
    93% { opacity: 0.8; }
    94% { opacity: 1; }
  }
  body { animation: flicker 4s infinite; }

  /* CRT vignette */
  body::before {
    content: '';
    position: fixed;
    top: 0; left: 0; right: 0; bottom: 0;
    background: radial-gradient(ellipse at center, transparent 60%, rgba(0,0,0,0.6) 100%);
    pointer-events: none;
    z-index: 999;
  }

  .container {
    max-width: 560px;
    margin: 0 auto;
    padding: 20px 16px;
    position: relative;
    z-index: 1;
  }

  .header {
    text-align: center;
    border-bottom: 1px solid var(--dim);
    padding-bottom: 16px;
    margin-bottom: 16px;
  }
  .header h1 {
    font-size: 18px;
    letter-spacing: 3px;
    text-shadow: 0 0 10px var(--primary), 0 0 20px var(--dim);
    margin-bottom: 4px;
  }
  .header .subtitle {
    font-size: 10px;
    color: var(--dim);
    letter-spacing: 2px;
  }

  /* Vault Boy */
  .vault-boy {
    text-align: center;
    padding: 8px 0;
    line-height: 1;
    font-size: 11px;
    text-shadow: 0 0 6px var(--primary), 0 0 12px var(--dim);
    white-space: pre;
    transition: color 0.5s, text-shadow 0.5s;
  }

  /* Status bar */
  .status-bar {
    border: 1px solid var(--dim);
    border-radius: 4px;
    padding: 10px 12px;
    margin: 12px 0;
    background: rgba(255,255,255,0.02);
    font-size: 12px;
    transition: border-color 0.5s;
  }
  .status-bar .label {
    font-size: 10px;
    letter-spacing: 2px;
    margin-bottom: 6px;
    opacity: 0.7;
  }
  .status-row {
    display: flex;
    justify-content: space-between;
    margin: 2px 0;
  }
  .status-row .val { opacity: 0.8; }

  /* Section header */
  .section-title {
    font-size: 11px;
    letter-spacing: 2px;
    margin: 16px 0 10px;
    opacity: 0.8;
  }

  /* Theme cards */
  .theme-card {
    border: 1px solid var(--dim);
    border-radius: 4px;
    padding: 12px;
    margin: 8px 0;
    cursor: pointer;
    position: relative;
    transition: all 0.3s;
    background: rgba(0,0,0,0.3);
  }
  .theme-card:hover {
    border-color: var(--primary);
    background: rgba(255,255,255,0.03);
  }
  .theme-card.selected {
    border-color: var(--bright);
    box-shadow: 0 0 12px var(--dim), inset 0 0 12px rgba(255,255,255,0.02);
  }
  .theme-card.active-theme {
    border-left: 3px solid var(--bright);
  }

  .card-header {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 4px;
  }
  .card-icon { font-size: 16px; }
  .card-name {
    font-size: 13px;
    font-weight: bold;
    letter-spacing: 1px;
  }
  .card-desc {
    font-size: 11px;
    opacity: 0.6;
    margin-bottom: 8px;
  }
  .card-badge {
    position: absolute;
    top: 8px;
    right: 10px;
    font-size: 9px;
    letter-spacing: 1px;
    padding: 2px 6px;
    border: 1px solid;
    border-radius: 2px;
    opacity: 0.9;
  }

  /* Color bar */
  .color-bar {
    display: flex;
    gap: 3px;
    height: 4px;
    border-radius: 2px;
    overflow: hidden;
  }
  .color-bar .seg { border-radius: 1px; }
  .color-bar .seg-dim { flex: 1; }
  .color-bar .seg-primary { flex: 3; }
  .color-bar .seg-bright { flex: 1; }

  /* Preview terminal */
  .preview-box {
    border: 1px solid var(--dim);
    border-radius: 4px;
    padding: 10px;
    margin: 12px 0;
    background: #000;
    font-size: 12px;
    line-height: 1.5;
    transition: all 0.5s;
  }
  .preview-box .prompt { opacity: 0.7; }

  /* Buttons */
  .btn-row {
    display: flex;
    gap: 8px;
    margin: 16px 0;
  }
  .btn {
    flex: 1;
    padding: 10px 16px;
    border: 1px solid var(--primary);
    border-radius: 4px;
    background: transparent;
    color: var(--primary);
    font-family: inherit;
    font-size: 12px;
    letter-spacing: 1px;
    cursor: pointer;
    transition: all 0.3s;
    text-transform: uppercase;
  }
  .btn:hover {
    background: var(--primary);
    color: var(--bg);
    box-shadow: 0 0 12px var(--dim);
  }
  .btn-apply {
    border-color: var(--bright);
    color: var(--bright);
  }
  .btn-apply:hover {
    background: var(--bright);
    color: #000;
  }
  .btn-restore {
    border-color: #555;
    color: #888;
    flex: 0.6;
  }
  .btn-restore:hover {
    background: #333;
    color: #ccc;
    border-color: #888;
  }

  /* Toast */
  .toast {
    position: fixed;
    bottom: 20px;
    left: 50%;
    transform: translateX(-50%) translateY(100px);
    padding: 10px 20px;
    border-radius: 4px;
    font-size: 12px;
    z-index: 2000;
    transition: transform 0.3s ease;
    border: 1px solid;
  }
  .toast.show {
    transform: translateX(-50%) translateY(0);
  }
  .toast.success {
    background: #0A3D08;
    border-color: #20C20E;
    color: #39FF14;
  }
  .toast.error {
    background: #3D0A0A;
    border-color: #FF3333;
    color: #FF6666;
  }

  /* Footer */
  .footer {
    text-align: center;
    margin-top: 20px;
    padding-top: 12px;
    border-top: 1px solid var(--dim);
    font-size: 9px;
    opacity: 0.4;
    letter-spacing: 1px;
  }
</style>
</head>
<body>
<div class="container">
  <div class="header">
    <h1>☢ PIP-BOY THEME MANAGER</h1>
    <div class="subtitle">ROBCO INDUSTRIES (TM) TERMLINK PROTOCOL</div>
  </div>

  <div class="vault-boy" id="vaultBoy"></div>

  <div class="status-bar" id="statusBar">
    <div class="label">━━━ TERMINAL STATUS ━━━</div>
    <div class="status-row">
      <span>> ACTIVE THEME:</span>
      <span class="val" id="activeTheme">loading...</span>
    </div>
    <div class="status-row">
      <span>> SELECTED:</span>
      <span class="val" id="selectedTheme">—</span>
    </div>
  </div>

  <div class="section-title">━━━ PREVIEW ━━━</div>
  <div class="preview-box" id="previewBox">
    <div><span class="prompt" id="previewPrompt">user@vault13 ~ $</span> ls -la</div>
    <div id="previewLine1">drwxr-xr-x  vault  vault  4096  Jan 10  wasteland/</div>
    <div id="previewLine2">-rw-r--r--  vault  vault  2287  Oct 23  pip-boy.conf</div>
    <div id="previewLine3">-rwxr-xr-x  vault  vault  111   Nov 05  nuka-cola.sh</div>
    <div><span class="prompt" id="previewPrompt2">user@vault13 ~ $</span> <span id="previewCursor" style="animation: blink 1s step-end infinite;">█</span></div>
  </div>
  <style>@keyframes blink { 50% { opacity: 0; } }</style>

  <div class="section-title">━━━ SELECT THEME ━━━</div>
  <div id="themeList"></div>

  <div class="btn-row">
    <button class="btn btn-apply" id="btnApply" onclick="applyTheme()">☢ APPLY THEME</button>
    <button class="btn btn-restore" id="btnRestore" onclick="restoreDefault()">RESTORE</button>
  </div>

  <div class="footer">
    VAULT-TEC INDUSTRIES © 2287 — "PREPARE FOR THE FUTURE"
  </div>
</div>

<div class="toast" id="toast"></div>

<script>
const VAULT_BOYS = [
` + "`" + `        ██████████
      ██          ██
    ██   ▓▓   ▓▓   ██
    ██              ██
    ██   ████████   ██
      ██          ██
        ██████████
       ██    ██
    ████████████████
   ██  ██  ██  ██  ██
  ██   ██  ██  ██   ██
       ██  ██  ██
       ██  ██  ██
       ██      ██
      ████    ████` + "`" + `,
` + "`" + `        ██████████
      ██          ██
    ██   ●    ●   ██
    ██      ▼     ██
    ██   ╰────╯   ██
      ██          ██
        ██████████
       ████  ████
      ██ ██████ ██
     ██  ██  ██  ██
     ██  ██  ██  ██
         ██  ██
        ██    ██
       ██      ██
      ████    ████` + "`" + `,
` + "`" + `        ██████████
      ██          ██
    ██   ◉    ◉   ██
    ██      ▽     ██
    ██   ╰━━━━╯   ██
      ██          ██
        ██████████
      ████████████
     ██ ████████ ██
    ██  ██    ██  ██
        ██    ██
       ██      ██
      ██        ██
     ████      ████` + "`" + `,
` + "`" + `        ██████████
      ██          ██
    ██   ★    ★   ██
    ██              ██
    ██    ██████    ██
      ██          ██
        ██████████
       ████  ████
      ██ ██████ ██
     ██  ██  ██  ██
     ██  ██  ██  ██
         ██  ██
        ██    ██
       ██      ██
      ████    ████` + "`" + `,
` + "`" + `    ╔══════════════╗
    ║  ┌──┐  ┌──┐  ║
    ║  │◈◈│  │◈◈│  ║
    ║  └──┘  └──┘  ║
    ║    ╔══════╗   ║
    ║    ║ ≡≡≡≡ ║   ║
    ║    ╚══════╝   ║
    ╚══╦════════╦══╝
       ║ ██████ ║
    ╔══╩════════╩══╗
    ║  ░░░░░░░░░░  ║
    ║  ░░░░░░░░░░  ║
    ╚══════════════╝
       ██      ██
      ████    ████` + "`" + `,
` + "`" + `       ╱╲╱╲╱╲╱╲
      ╱  CYBER   ╲
     ╱   ◉    ◉   ╲
    │    ╱══════╲    │
    │   ║ ▓▓▓▓▓▓ ║   │
    │    ╲══════╱    │
     ╲   ╰━━━━╯   ╱
      ╲───────────╱
       ║ ████████ ║
      ╔╩══════════╩╗
      ║  ▒▒▒▒▒▒▒▒  ║
      ║  ▓▓▓▓▓▓▓▓  ║
      ╚════════════╝
        ██      ██
       ████    ████` + "`" + `,
` + "`" + `        ┌────────┐
       ╱│ NETRUN │╲
      ╱ └────────┘ ╲
     │  ╔══╗  ╔══╗  │
     │  ║▒▒║  ║▒▒║  │
     │  ╚══╝  ╚══╝  │
     │   ╲______╱   │
      ╲            ╱
    ╔══╧════════════╧══╗
    ║  ╔══╗ ████ ╔══╗  ║
    ║  ║░░║      ║░░║  ║
    ╚══╩══╩══════╩══╩══╝
         ██    ██
        ██      ██
       ████    ████` + "`" + `,
` + "`" + `      ╔════════════╗
      ║  ╔══════╗  ║
      ║  ║ ⚡⚡ ║  ║
      ║  ╚══════╝  ║
      ║    ╔══╗    ║
      ║    ║██║    ║
      ╚════╩══╩════╝
       ┃ ████████ ┃
    ╔══╩══════════╩══╗
    ║▓▓║ ▒▒▒▒▒▒ ║▓▓║
    ║▓▓║ ▒▒▒▒▒▒ ║▓▓║
    ╚══╩══════════╩══╝
        ██    ██
       ██      ██
      ████    ████` + "`" + `
];

let presets = [];
let selectedIndex = 0;
let currentThemeKey = '';
const FALLOUT_TOKEN = "___FALLOUT_TOKEN___";

async function loadStatus() {
  const res = await fetch('/api/status');
  const data = await res.json();
  presets = data.presets;
  currentThemeKey = data.currentTheme || '';

  document.getElementById('activeTheme').textContent =
    currentThemeKey ? currentThemeKey.toUpperCase() : '(DEFAULT)';

  renderThemeList();
  selectPreset(0);
}

function renderThemeList() {
  const container = document.getElementById('themeList');
  container.innerHTML = '';
  presets.forEach((p, i) => {
    const card = document.createElement('div');
    card.className = 'theme-card';
    card.id = 'card-' + i;
    if (p.key === currentThemeKey) card.classList.add('active-theme');
    card.onclick = () => selectPreset(i);
    card.innerHTML = ` + "`" + `
      <div class="card-header">
        <span class="card-icon">${p.icon}</span>
        <span class="card-name">${p.name.toUpperCase()}</span>
      </div>
      <div class="card-desc">${p.description}</div>
      <div class="color-bar">
        <div class="seg seg-dim" style="background:${p.dim}"></div>
        <div class="seg seg-primary" style="background:${p.primary};box-shadow:0 0 6px ${p.primary}88"></div>
        <div class="seg seg-bright" style="background:${p.bright};box-shadow:0 0 6px ${p.bright}66"></div>
      </div>
      ${p.key === currentThemeKey ? '<div class="card-badge">● ACTIVE</div>' : ''}
    ` + "`" + `;
    container.appendChild(card);
  });
}

function selectPreset(i) {
  selectedIndex = i;
  const p = presets[i];

  // Update card selection
  document.querySelectorAll('.theme-card').forEach((c, idx) => {
    c.classList.toggle('selected', idx === i);
  });

  document.getElementById('selectedTheme').textContent = p.name.toUpperCase();

  // Update CSS variables for whole page
  document.documentElement.style.setProperty('--primary', p.primary);
  document.documentElement.style.setProperty('--dim', p.dim);
  document.documentElement.style.setProperty('--bright', p.bright);
  document.documentElement.style.setProperty('--bg', p.background);
  document.body.style.background = p.background;

  // Update vault boy
  document.getElementById('vaultBoy').textContent = VAULT_BOYS[i % VAULT_BOYS.length];

  // Update preview
  const preview = document.getElementById('previewBox');
  preview.style.borderColor = p.dim;
  preview.style.color = p.primary;
  document.querySelectorAll('.prompt').forEach(el => el.style.color = p.bright);
  document.getElementById('previewCursor').style.color = p.bright;

  // Update apply button color
  const btn = document.getElementById('btnApply');
  btn.style.borderColor = p.bright;
  btn.style.color = p.bright;
}

async function applyTheme() {
  const btn = document.getElementById('btnApply');
  btn.textContent = 'APPLYING...';
  btn.disabled = true;

  try {
    const res = await fetch('/api/apply', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-Fallout-Token': FALLOUT_TOKEN },
      body: JSON.stringify({ index: selectedIndex })
    });
    const data = await res.json();
    if (res.ok && data.ok) {
      showToast('☢ THEME APPLIED: ' + presets[selectedIndex].name.toUpperCase() + ' — Open new tab to see changes', 'success');
      currentThemeKey = presets[selectedIndex].key;
      document.getElementById('activeTheme').textContent = currentThemeKey.toUpperCase();
      renderThemeList();
      selectPreset(selectedIndex);
    } else {
      showToast('未改动：' + (data.error || res.status), 'error');
    }
  } catch (e) {
    showToast('未改动：' + e.message, 'error');
  }

  btn.textContent = '☢ APPLY THEME';
  btn.disabled = false;
}

async function restoreDefault() {
  const btn = document.getElementById('btnRestore');
  btn.textContent = 'RESTORING...';
  btn.disabled = true;

  try {
    const res = await fetch('/api/restore', {
      method: 'POST',
      headers: { 'X-Fallout-Token': FALLOUT_TOKEN }
    });
    const data = await res.json();
    if (res.ok && data.ok) {
      showToast('RESTORED DEFAULT THEME — Open new tab to see changes', 'success');
      currentThemeKey = '';
      document.getElementById('activeTheme').textContent = '(DEFAULT)';
      renderThemeList();
    } else {
      showToast('未改动：' + (data.error || res.status), 'error');
    }
  } catch (e) {
    showToast('未改动：' + e.message, 'error');
  }

  btn.textContent = 'RESTORE';
  btn.disabled = false;
}

function showToast(msg, type) {
  const toast = document.getElementById('toast');
  toast.textContent = msg;
  toast.className = 'toast ' + type + ' show';
  setTimeout(() => toast.classList.remove('show'), 3500);
}

loadStatus();
</script>
</body>
</html>` + "\n"

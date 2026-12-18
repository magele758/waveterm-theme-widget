package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func authHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDirOverride = ""
	t.Cleanup(func() {
		configDirOverride = ""
		serverToken = ""
	})
	return home
}

func authWaveDir(home string) string {
	return filepath.Join(home, ".config", "waveterm")
}

func authToken(t *testing.T) string {
	t.Helper()
	tok, err := loadOrCreateToken()
	if err != nil {
		t.Fatal(err)
	}
	serverToken = tok
	return tok
}

func TestTokenFileModeAndReload(t *testing.T) {
	home := authHome(t)
	tok1, err := loadOrCreateToken()
	if err != nil {
		t.Fatal(err)
	}
	serverToken = tok1
	if len(tok1) != 64 {
		t.Fatalf("token length = %d, want 64", len(tok1))
	}
	if _, err := hex.DecodeString(tok1); err != nil {
		t.Fatalf("token is not hex: %v", err)
	}
	path := filepath.Join(authWaveDir(home), "fallout-theme.token")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode = %o, want 0600", info.Mode().Perm())
	}
	tok2, err := loadOrCreateToken()
	if err != nil {
		t.Fatal(err)
	}
	if tok2 != tok1 {
		t.Fatalf("reloaded token = %q, want %q", tok2, tok1)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != tok1 {
		t.Fatalf("token file = %q, want %q", strings.TrimSpace(string(data)), tok1)
	}
}

func TestConfigDirOverrideWinsOverHome(t *testing.T) {
	homeA := t.TempDir()
	t.Setenv("HOME", homeA)
	dirB := t.TempDir()
	configDirOverride = dirB
	t.Cleanup(func() {
		configDirOverride = ""
		serverToken = ""
	})
	if got := getWaveConfigDir(); got != dirB {
		t.Fatalf("getWaveConfigDir() = %q, want override %q", got, dirB)
	}
	if _, err := loadOrCreateToken(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dirB, "fallout-theme.token")); err != nil {
		t.Fatalf("override token file: %v", err)
	}
	homeToken := filepath.Join(homeA, ".config", "waveterm", "fallout-theme.token")
	if _, err := os.Stat(homeToken); !os.IsNotExist(err) {
		t.Fatalf("HOME token path = %s, stat err = %v", homeToken, err)
	}
	configDirOverride = ""
	want := filepath.Join(homeA, ".config", "waveterm")
	if got := getWaveConfigDir(); got != want {
		t.Fatalf("getWaveConfigDir() = %q, want %q", got, want)
	}
}

func TestUnauthorizedPostDoesNotTouchConfig(t *testing.T) {
	home := authHome(t)
	wave := authWaveDir(home)
	if err := os.MkdirAll(wave, 0o755); err != nil {
		t.Fatal(err)
	}
	tok := authToken(t)

	settingsPath := filepath.Join(wave, "settings.json")
	themesPath := filepath.Join(wave, "termthemes.json")
	settingsBytes := []byte("{\"term:theme\":\"fallout-pip-boy-green\",\"keep\":\"safe\"}\n")
	themesBytes := []byte("{\"fallout-pip-boy-green\":{\"foreground\":\"#20C20E\"},\"user-dark\":{\"foreground\":\"#fff\"}}\n")
	if err := os.WriteFile(settingsPath, settingsBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(themesPath, themesBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	stamp := time.Unix(1700000000, 0)
	if err := os.Chtimes(settingsPath, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(themesPath, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	settingsSnap, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	themesSnap, err := os.ReadFile(themesPath)
	if err != nil {
		t.Fatal(err)
	}
	settingsInfo, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	themesInfo, err := os.Stat(themesPath)
	if err != nil {
		t.Fatal(err)
	}
	settingsMTime := settingsInfo.ModTime()
	themesMTime := themesInfo.ModTime()

	wrong := "0000000000000000000000000000000000000000000000000000000000000000"
	type post struct {
		path      string
		header    string
		setHeader bool
	}
	posts := []post{
		{path: "/api/apply"},
		{path: "/api/restore"},
		{path: "/api/apply", header: wrong, setHeader: true},
		{path: "/api/restore", header: wrong, setHeader: true},
	}
	for _, tc := range posts {
		var body *strings.Reader
		var handler func(http.ResponseWriter, *http.Request)
		if tc.path == "/api/apply" {
			body = strings.NewReader(`{"index":0}`)
			handler = handleApply
		} else {
			body = strings.NewReader(`{}`)
			handler = handleRestore
		}
		req := httptest.NewRequest(http.MethodPost, tc.path, body)
		req.Header.Set("Content-Type", "application/json")
		if tc.setHeader {
			req.Header.Set("X-Fallout-Token", tc.header)
		}
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST %s setHeader=%v: status = %d, body = %s", tc.path, tc.setHeader, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), tok) {
			t.Fatalf("POST %s body contains token", tc.path)
		}
	}

	gotSettings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	gotThemes, err := os.ReadFile(themesPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotSettings, settingsSnap) {
		t.Fatalf("settings.json bytes changed: got %q want %q", gotSettings, settingsSnap)
	}
	if !bytes.Equal(gotThemes, themesSnap) {
		t.Fatalf("termthemes.json bytes changed: got %q want %q", gotThemes, themesSnap)
	}
	gotSettingsInfo, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	gotThemesInfo, err := os.Stat(themesPath)
	if err != nil {
		t.Fatal(err)
	}
	if !gotSettingsInfo.ModTime().Equal(settingsMTime) {
		t.Fatalf("settings.json mtime = %v, want %v", gotSettingsInfo.ModTime(), settingsMTime)
	}
	if !gotThemesInfo.ModTime().Equal(themesMTime) {
		t.Fatalf("termthemes.json mtime = %v, want %v", gotThemesInfo.ModTime(), themesMTime)
	}

	mustAbsent := func(name string) {
		t.Helper()
		if _, err := os.Stat(filepath.Join(wave, name)); !os.IsNotExist(err) {
			t.Fatalf("%s present or stat error: %v", name, err)
		}
	}
	mustAbsent(".fallout-theme.lock")
	mustAbsent("settings.json.bak")
	mustAbsent("termthemes.json.bak")
	mustAbsent("settings.json.tmp")
	mustAbsent("termthemes.json.tmp")
	entries, err := os.ReadDir(wave)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".bak") || strings.HasSuffix(name, ".tmp") {
			t.Fatalf("unexpected sidecar %s", name)
		}
	}
}

func TestAuthorizedApplyAndStatusHidesToken(t *testing.T) {
	home := authHome(t)
	wave := authWaveDir(home)
	if err := os.MkdirAll(wave, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wave, "settings.json"), []byte("{\"keep\":\"safe\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wave, "termthemes.json"), []byte("{\"user-dark\":{\"foreground\":\"#fff\"}}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tok := authToken(t)

	applyReq := httptest.NewRequest(http.MethodPost, "/api/apply", strings.NewReader(`{"index":0}`))
	applyReq.Header.Set("Content-Type", "application/json")
	applyReq.Header.Set("X-Fallout-Token", tok)
	applyRec := httptest.NewRecorder()
	handleApply(applyRec, applyReq)
	if applyRec.Code != http.StatusOK {
		t.Fatalf("apply status = %d, body = %s", applyRec.Code, applyRec.Body.String())
	}
	var applyBody struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(applyRec.Body.Bytes(), &applyBody); err != nil {
		t.Fatalf("apply json: %v body = %s", err, applyRec.Body.String())
	}
	if !applyBody.OK {
		t.Fatalf("apply ok = false, body = %s", applyRec.Body.String())
	}

	statusReq := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	statusRec := httptest.NewRecorder()
	handleStatus(statusRec, statusReq)
	if statusRec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", statusRec.Code, statusRec.Body.String())
	}
	statusText := statusRec.Body.String()
	if strings.Contains(statusText, tok) {
		t.Fatal("status body contains token")
	}
	if statusRec.Header().Get("X-Fallout-Token") != "" {
		t.Fatal("status sets X-Fallout-Token")
	}
	for key, vals := range statusRec.Header() {
		if strings.Contains(key, tok) || strings.Contains(key, "fallout-theme.token") {
			t.Fatalf("header name %q contains token material", key)
		}
		for _, v := range vals {
			if strings.Contains(v, tok) || strings.Contains(v, "fallout-theme.token") {
				t.Fatalf("header %s contains token material", key)
			}
		}
	}
	if strings.Contains(statusText, "fallout-theme.token") {
		t.Fatal("status body contains fallout-theme.token")
	}
	var statusBody map[string]any
	if err := json.Unmarshal(statusRec.Body.Bytes(), &statusBody); err != nil {
		t.Fatalf("status json: %v body = %s", err, statusText)
	}
	var walk func(any)
	walk = func(v any) {
		t.Helper()
		switch x := v.(type) {
		case map[string]any:
			if _, ok := x["token"]; ok {
				t.Fatal("status JSON contains token key")
			}
			if _, ok := x["falloutToken"]; ok {
				t.Fatal("status JSON contains falloutToken key")
			}
			for _, child := range x {
				walk(child)
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(statusBody)
	theme, ok := statusBody["currentTheme"].(string)
	if !ok || theme == "" {
		t.Fatalf("currentTheme = %#v, want non-empty string", statusBody["currentTheme"])
	}

	indexReq := httptest.NewRequest(http.MethodGet, "/", nil)
	indexRec := httptest.NewRecorder()
	handleIndex(indexRec, indexReq)
	indexText := indexRec.Body.String()
	if !strings.Contains(indexText, tok) {
		t.Fatal("index body does not contain token")
	}
	if !strings.Contains(indexText, "未改动") {
		t.Fatal("index body does not contain 未改动")
	}
}

func TestLoopbackListenRejected(t *testing.T) {
	if err := validateListenHost("0.0.0.0"); err == nil {
		t.Fatal("validateListenHost(0.0.0.0) succeeded")
	}
	if _, err := buildListenAddr("0.0.0.0", 17420); err == nil {
		t.Fatal(`buildListenAddr("0.0.0.0", 17420) succeeded`)
	}
	for _, host := range []string{"", "::", "192.168.1.10", "0.0.0.0:17420"} {
		if err := validateListenHost(host); err == nil {
			t.Fatalf("validateListenHost(%q) succeeded", host)
		}
	}
	for _, host := range []string{"127.0.0.1", "localhost", "LOCALHOST", "::1", "[::1]"} {
		if err := validateListenHost(host); err != nil {
			t.Fatalf("validateListenHost(%q) error = %v", host, err)
		}
	}
	got, err := buildListenAddr("127.0.0.1", 17420)
	if err != nil {
		t.Fatal(err)
	}
	if got != "127.0.0.1:17420" {
		t.Fatalf("buildListenAddr(127.0.0.1, 17420) = %q", got)
	}
	got, err = buildListenAddr("localhost", 17420)
	if err != nil {
		t.Fatal(err)
	}
	if got != "localhost:17420" {
		t.Fatalf("buildListenAddr(localhost, 17420) = %q", got)
	}
	got, err = buildListenAddr("::1", 17420)
	if err != nil {
		t.Fatal(err)
	}
	if got != "[::1]:17420" {
		t.Fatalf("buildListenAddr(::1, 17420) = %q", got)
	}
}

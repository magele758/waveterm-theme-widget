package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func isolateConfigHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	configDirOverride = ""
	t.Cleanup(func() {
		configDirOverride = ""
		serverToken = ""
	})
	if got := getWaveConfigDir(); got != waveDirOf(home) {
		t.Fatalf("getWaveConfigDir() = %q, want %q", got, waveDirOf(home))
	}
	return home
}

func waveDirOf(home string) string { return filepath.Join(home, ".config", "waveterm") }

func useServerToken(t *testing.T) string {
	t.Helper()
	tok, err := loadOrCreateToken()
	if err != nil {
		t.Fatal(err)
	}
	serverToken = tok
	return tok
}

func postApply(t *testing.T, index int, token string) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(struct {
		Index int `json:"index"`
	}{Index: index})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, "/api/apply", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.RequestURI = "/api/apply"
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-Fallout-Token", token)
	}
	rr := httptest.NewRecorder()
	handleApply(rr, req)
	return rr
}

func postRestore(t *testing.T, token string) *httptest.ResponseRecorder {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/api/restore", bytes.NewReader(nil))
	if err != nil {
		t.Fatal(err)
	}
	req.RequestURI = "/api/restore"
	if token != "" {
		req.Header.Set("X-Fallout-Token", token)
	}
	rr := httptest.NewRecorder()
	handleRestore(rr, req)
	return rr
}

func TestReadMissingAndInvalid(t *testing.T) {
	home := isolateConfigHome(t)
	wave := waveDirOf(home)
	if _, err := os.Stat(wave); !os.IsNotExist(err) {
		t.Fatalf("wave dir %s should be missing, stat err=%v", wave, err)
	}

	settings, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings == nil || len(settings) != 0 {
		t.Fatalf("readSettings() = %#v, want non-nil empty map", settings)
	}
	themes, err := readTermThemes()
	if err != nil {
		t.Fatal(err)
	}
	if themes == nil || len(themes) != 0 {
		t.Fatalf("readTermThemes() = %#v, want non-nil empty map", themes)
	}

	if err := os.MkdirAll(wave, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wave, "settings.json"), []byte("{ this is not json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wave, "termthemes.json"), []byte("not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = readSettings()
	requireInvalidConfig(t, err)
	_, err = readTermThemes()
	requireInvalidConfig(t, err)

	if err := os.WriteFile(filepath.Join(wave, "settings.json"), []byte("null"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = readSettings()
	requireInvalidConfig(t, err)
}

func TestApplyInvalidSettingsUnchanged(t *testing.T) {
	home := isolateConfigHome(t)
	dir := mkdirWave(t, home)
	original := []byte("{ this is not json\n")
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	tok := useServerToken(t)
	before := readFile(t, settingsPath)

	rr := postApply(t, 0, tok)
	body := rr.Body.String()
	if rr.Code != http.StatusConflict || !strings.Contains(compactJSON(body), `"ok":false`) {
		t.Fatal(fmt.Sprintf("status=%d body=%s", rr.Code, body))
	}
	after := readFile(t, settingsPath)
	if !bytes.Equal(before, original) || !bytes.Equal(after, original) {
		t.Fatalf("settings.json changed: before=%q after=%q", before, after)
	}
	mustNotExist(t, settingsPath+".bak")
	mustNotExist(t, filepath.Join(dir, "termthemes.json"))
	mustNotExist(t, settingsPath+".tmp")
}

func TestApplyInvalidTermThemesDoesNotTouchSettings(t *testing.T) {
	home := isolateConfigHome(t)
	dir := mkdirWave(t, home)
	snapSettings := []byte(`{"keep":"yes","term:fontsize":12}`)
	snapThemes := []byte("<<<not-json")
	settingsPath := filepath.Join(dir, "settings.json")
	themesPath := filepath.Join(dir, "termthemes.json")
	writeFile(t, settingsPath, snapSettings)
	writeFile(t, themesPath, snapThemes)
	tok := useServerToken(t)

	rr := postApply(t, 0, tok)
	if rr.Code != http.StatusConflict {
		t.Fatal(fmt.Sprintf("status=%d body=%s", rr.Code, rr.Body.String()))
	}
	if got := readFile(t, settingsPath); !bytes.Equal(got, snapSettings) {
		t.Fatalf("settings.json = %q", got)
	}
	if got := readFile(t, themesPath); !bytes.Equal(got, snapThemes) {
		t.Fatalf("termthemes.json = %q", got)
	}
	mustNotExist(t, settingsPath+".bak")
	mustNotExist(t, themesPath+".bak")
}

func TestApplyRestorePreservesForeignKeysAndBackup(t *testing.T) {
	home := isolateConfigHome(t)
	dir := mkdirWave(t, home)
	settingsOriginal := []byte(strings.Join([]string{
		"{",
		`  "term:fontsize": 14,`,
		`  "web:defaulturl": "https://vault.example",`,
		`  "customFlag": true,`,
		`  "nested": {"owner": "vault-tec"},`,
		`  "tags": ["vault", "pip"]`,
		"}",
	}, "\n"))
	themesOriginal := []byte(strings.Join([]string{
		"{",
		`  "user-dark": {`,
		`    "foreground": "#ffffff",`,
		`    "background": "#000000"`,
		"  }",
		"}",
	}, "\n"))
	settingsPath := filepath.Join(dir, "settings.json")
	themesPath := filepath.Join(dir, "termthemes.json")
	writeFile(t, settingsPath, settingsOriginal)
	writeFile(t, themesPath, themesOriginal)
	tok := useServerToken(t)

	rr := postApply(t, 0, tok)
	requireOK(t, rr)
	if got := readFile(t, settingsPath+".bak"); !bytes.Equal(got, settingsOriginal) {
		t.Fatalf("settings.json.bak = %q", got)
	}
	if got := readFile(t, themesPath+".bak"); !bytes.Equal(got, themesOriginal) {
		t.Fatalf("termthemes.json.bak = %q", got)
	}

	settings := decodeSettings(t, readFile(t, settingsPath))
	requireForeignSettings(t, settings)
	wantTheme := getThemeKeyName(falloutPresets[0])
	if got, ok := settings["term:theme"].(string); !ok || got != wantTheme {
		t.Fatalf("term:theme = %#v, want %q", settings["term:theme"], wantTheme)
	}
	themes := decodeThemes(t, readFile(t, themesPath))
	if themes["user-dark"]["foreground"] != "#ffffff" {
		t.Fatalf("user-dark = %#v", themes["user-dark"])
	}
	if _, ok := themes[wantTheme]; !ok {
		t.Fatalf("missing theme %s in %#v", wantTheme, themes)
	}

	rr = postRestore(t, tok)
	requireOK(t, rr)
	settingsRaw := readFile(t, settingsPath)
	themesRaw := readFile(t, themesPath)
	if !json.Valid(settingsRaw) {
		t.Fatalf("settings.json invalid: %s", settingsRaw)
	}
	if !json.Valid(themesRaw) {
		t.Fatalf("termthemes.json invalid: %s", themesRaw)
	}
	settings = decodeSettings(t, settingsRaw)
	if _, ok := settings["term:theme"]; ok {
		t.Fatalf("term:theme still present: %#v", settings["term:theme"])
	}
	requireForeignSettings(t, settings)
	themes = decodeThemes(t, themesRaw)
	if _, ok := themes["user-dark"]; !ok || themes["user-dark"]["foreground"] != "#ffffff" {
		t.Fatalf("user-dark = %#v", themes["user-dark"])
	}
	for key := range themes {
		if strings.HasPrefix(key, "fallout-") {
			t.Fatalf("fallout theme remains: %s", key)
		}
	}
	mustExist(t, settingsPath+".bak")
	mustExist(t, themesPath+".bak")
}

func TestConcurrentApplyKeepsValidJSON(t *testing.T) {
	home := isolateConfigHome(t)
	dir := mkdirWave(t, home)
	settingsPath := filepath.Join(dir, "settings.json")
	themesPath := filepath.Join(dir, "termthemes.json")
	writeFile(t, settingsPath, []byte(`{"keep":"yes","n":1}`))
	writeFile(t, themesPath, []byte(`{"user-dark":{"foreground":"#fff"}}`))
	tok := useServerToken(t)

	var wg sync.WaitGroup
	recs := make([]*httptest.ResponseRecorder, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		recs[0] = postApply(t, 0, tok)
	}()
	go func() {
		defer wg.Done()
		recs[1] = postApply(t, 1, tok)
	}()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	timer := time.NewTimer(20 * time.Second)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		t.Fatal("concurrent apply timed out")
	}

	for i, rr := range recs {
		if rr == nil {
			t.Fatalf("apply %d produced no response", i)
		}
		body := rr.Body.String()
		if rr.Code != http.StatusOK || !strings.Contains(compactJSON(body), `"ok":true`) {
			t.Fatal(fmt.Sprintf("apply %d: status=%d body=%s", i, rr.Code, body))
		}
	}

	settingsRaw := readFile(t, settingsPath)
	themesRaw := readFile(t, themesPath)
	if !json.Valid(settingsRaw) {
		t.Fatalf("settings.json invalid: %s", settingsRaw)
	}
	if !json.Valid(themesRaw) {
		t.Fatalf("termthemes.json invalid: %s", themesRaw)
	}
	settings := decodeSettings(t, settingsRaw)
	themes := decodeThemes(t, themesRaw)
	if settings["keep"] != "yes" {
		t.Fatalf("keep = %#v", settings["keep"])
	}
	if themes["user-dark"]["foreground"] != "#fff" {
		t.Fatalf("user-dark = %#v", themes["user-dark"])
	}
	themeName, ok := settings["term:theme"].(string)
	if !ok || !strings.HasPrefix(themeName, "fallout-") {
		t.Fatalf("term:theme = %#v", settings["term:theme"])
	}
	sawFallout := false
	for key := range themes {
		if strings.HasPrefix(key, "fallout-") {
			sawFallout = true
			break
		}
	}
	if !sawFallout {
		t.Fatalf("no fallout- theme key in %#v", themes)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("leftover temp file %s", entry.Name())
		}
	}
}

func mkdirWave(t *testing.T, home string) string {
	t.Helper()
	dir := waveDirOf(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mustNotExist(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Fatalf("%s exists", path)
}

func mustExist(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func requireInvalidConfig(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, errInvalidConfig) {
		t.Fatalf("got %v, want errors.Is errInvalidConfig", err)
	}
}

func requireOK(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	body := rr.Body.String()
	if rr.Code != http.StatusOK || !strings.Contains(compactJSON(body), `"ok":true`) {
		t.Fatal(fmt.Sprintf("status=%d body=%s", rr.Code, body))
	}
}

func compactJSON(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, s)
}

func decodeSettings(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	if settings == nil {
		t.Fatal("settings decoded to nil")
	}
	return settings
}

func decodeThemes(t *testing.T, data []byte) map[string]map[string]string {
	t.Helper()
	var themes map[string]map[string]string
	if err := json.Unmarshal(data, &themes); err != nil {
		t.Fatal(err)
	}
	if themes == nil {
		t.Fatal("themes decoded to nil")
	}
	return themes
}

func requireForeignSettings(t *testing.T, settings map[string]any) {
	t.Helper()
	if got, ok := settings["term:fontsize"].(float64); !ok || got != float64(14) {
		t.Fatalf("term:fontsize = %#v", settings["term:fontsize"])
	}
	if settings["web:defaulturl"] != "https://vault.example" {
		t.Fatalf("web:defaulturl = %#v", settings["web:defaulturl"])
	}
	if settings["customFlag"] != true {
		t.Fatalf("customFlag = %#v", settings["customFlag"])
	}
	nested, ok := settings["nested"].(map[string]any)
	if !ok || nested["owner"] != "vault-tec" {
		t.Fatalf("nested = %#v", settings["nested"])
	}
	tags, ok := settings["tags"].([]any)
	if !ok || len(tags) != 2 || tags[0] != "vault" || tags[1] != "pip" {
		t.Fatalf("tags = %#v", settings["tags"])
	}
}

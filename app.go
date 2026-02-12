package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// ============================================================
// Theme definitions - Fallout style terminal themes
// ============================================================

type FalloutPreset struct {
	Name        string
	Description string
	Icon        string
	Primary     string
	Dim         string
	Bright      string
	Background  string
	TermTheme   map[string]string
}

var falloutPresets = []FalloutPreset{
	{
		Name:        "Pip-Boy Green",
		Description: "Classic Fallout green phosphor CRT",
		Icon:        "☢",
		Primary:     "#20C20E",
		Dim:         "#0A3D08",
		Bright:      "#39FF14",
		Background:  "#0B0C0A",
		TermTheme: map[string]string{
			"display:name":        "Fallout Pip-Boy Green",
			"display:order":       "100",
			"black":               "#0B0C0A",
			"red":                 "#20C20E",
			"green":               "#20C20E",
			"yellow":              "#39FF14",
			"blue":                "#18A308",
			"magenta":             "#39FF14",
			"cyan":                "#20C20E",
			"white":               "#39FF14",
			"brightBlack":         "#0A3D08",
			"brightRed":           "#39FF14",
			"brightGreen":         "#39FF14",
			"brightYellow":        "#7FFF00",
			"brightBlue":          "#20C20E",
			"brightMagenta":       "#39FF14",
			"brightCyan":          "#39FF14",
			"brightWhite":         "#7FFF00",
			"gray":                "#0F5F0B",
			"cmdtext":             "#20C20E",
			"foreground":          "#20C20E",
			"background":          "#0B0C0A",
			"cursor":              "#39FF14",
			"selectionBackground": "#20C20E44",
		},
	},
	{
		Name:        "Pip-Boy Amber",
		Description: "Warm amber phosphor terminal",
		Icon:        "⚡",
		Primary:     "#FFB000",
		Dim:         "#3D2B00",
		Bright:      "#FFC940",
		Background:  "#0C0A08",
		TermTheme: map[string]string{
			"display:name":        "Fallout Pip-Boy Amber",
			"display:order":       "101",
			"black":               "#0C0A08",
			"red":                 "#FFB000",
			"green":               "#FFB000",
			"yellow":              "#FFC940",
			"blue":                "#CC8C00",
			"magenta":             "#FFC940",
			"cyan":                "#FFB000",
			"white":               "#FFC940",
			"brightBlack":         "#3D2B00",
			"brightRed":           "#FFC940",
			"brightGreen":         "#FFC940",
			"brightYellow":        "#FFE066",
			"brightBlue":          "#FFB000",
			"brightMagenta":       "#FFC940",
			"brightCyan":          "#FFC940",
			"brightWhite":         "#FFE066",
			"gray":                "#5F4400",
			"cmdtext":             "#FFB000",
			"foreground":          "#FFB000",
			"background":          "#0C0A08",
			"cursor":              "#FFC940",
			"selectionBackground": "#FFB00044",
		},
	},
	{
		Name:        "Pip-Boy Blue",
		Description: "Cool blue Institute terminal",
		Icon:        "❄",
		Primary:     "#00BFFF",
		Dim:         "#003050",
		Bright:      "#40D9FF",
		Background:  "#080A0C",
		TermTheme: map[string]string{
			"display:name":        "Fallout Pip-Boy Blue",
			"display:order":       "102",
			"black":               "#080A0C",
			"red":                 "#00BFFF",
			"green":               "#00BFFF",
			"yellow":              "#40D9FF",
			"blue":                "#0099CC",
			"magenta":             "#40D9FF",
			"cyan":                "#00BFFF",
			"white":               "#40D9FF",
			"brightBlack":         "#003050",
			"brightRed":           "#40D9FF",
			"brightGreen":         "#40D9FF",
			"brightYellow":        "#80E5FF",
			"brightBlue":          "#00BFFF",
			"brightMagenta":       "#40D9FF",
			"brightCyan":          "#40D9FF",
			"brightWhite":         "#80E5FF",
			"gray":                "#00506A",
			"cmdtext":             "#00BFFF",
			"foreground":          "#00BFFF",
			"background":          "#080A0C",
			"cursor":              "#40D9FF",
			"selectionBackground": "#00BFFF44",
		},
	},
	{
		Name:        "Nuka-Cola Red",
		Description: "Nuka-Cola quantum terminal glow",
		Icon:        "🥤",
		Primary:     "#FF3333",
		Dim:         "#3D0A0A",
		Bright:      "#FF6666",
		Background:  "#0C0808",
		TermTheme: map[string]string{
			"display:name":        "Fallout Nuka-Cola Red",
			"display:order":       "103",
			"black":               "#0C0808",
			"red":                 "#FF3333",
			"green":               "#FF3333",
			"yellow":              "#FF6666",
			"blue":                "#CC2828",
			"magenta":             "#FF6666",
			"cyan":                "#FF3333",
			"white":               "#FF6666",
			"brightBlack":         "#3D0A0A",
			"brightRed":           "#FF6666",
			"brightGreen":         "#FF6666",
			"brightYellow":        "#FF9999",
			"brightBlue":          "#FF3333",
			"brightMagenta":       "#FF6666",
			"brightCyan":          "#FF6666",
			"brightWhite":         "#FF9999",
			"gray":                "#5F1A1A",
			"cmdtext":             "#FF3333",
			"foreground":          "#FF3333",
			"background":          "#0C0808",
			"cursor":              "#FF6666",
			"selectionBackground": "#FF333344",
		},
	},

	// ============================================================
	// Cyberpunk series
	// ============================================================
	{
		Name:        "Neon Magenta",
		Description: "Hot pink neon signs in the rain",
		Icon:        "🌸",
		Primary:     "#FF2D95",
		Dim:         "#3D0A24",
		Bright:      "#FF6EB4",
		Background:  "#0A0A12",
		TermTheme: map[string]string{
			"display:name":        "Cyberpunk Neon Magenta",
			"display:order":       "110",
			"black":               "#0A0A12",
			"red":                 "#FF2D95",
			"green":               "#00FFC8",
			"yellow":              "#FFE156",
			"blue":                "#6E5AFF",
			"magenta":             "#FF2D95",
			"cyan":                "#00FFC8",
			"white":               "#EAE0FF",
			"brightBlack":         "#3D3555",
			"brightRed":           "#FF6EB4",
			"brightGreen":         "#56FFD6",
			"brightYellow":        "#FFF07A",
			"brightBlue":          "#9D8CFF",
			"brightMagenta":       "#FF8CCE",
			"brightCyan":          "#80FFE0",
			"brightWhite":         "#FFFFFF",
			"gray":                "#5A4D6E",
			"cmdtext":             "#FF2D95",
			"foreground":          "#EAE0FF",
			"background":          "#0A0A12",
			"cursor":              "#FF2D95",
			"selectionBackground": "#FF2D9544",
		},
	},
	{
		Name:        "Electric Cyan",
		Description: "Ghost in the Shell data stream",
		Icon:        "⚡",
		Primary:     "#00FFFF",
		Dim:         "#003344",
		Bright:      "#80FFFF",
		Background:  "#08090E",
		TermTheme: map[string]string{
			"display:name":        "Cyberpunk Electric Cyan",
			"display:order":       "111",
			"black":               "#08090E",
			"red":                 "#FF4C6A",
			"green":               "#00FFAA",
			"yellow":              "#FFDD57",
			"blue":                "#00BBFF",
			"magenta":             "#D57BFF",
			"cyan":                "#00FFFF",
			"white":               "#D0F0FF",
			"brightBlack":         "#2A3545",
			"brightRed":           "#FF7A8F",
			"brightGreen":         "#56FFC4",
			"brightYellow":        "#FFE87A",
			"brightBlue":          "#56CFFF",
			"brightMagenta":       "#E5A5FF",
			"brightCyan":          "#80FFFF",
			"brightWhite":         "#FFFFFF",
			"gray":                "#3D5566",
			"cmdtext":             "#00FFFF",
			"foreground":          "#D0F0FF",
			"background":          "#08090E",
			"cursor":              "#00FFFF",
			"selectionBackground": "#00FFFF33",
		},
	},
	{
		Name:        "Violet Haze",
		Description: "Night City purple haze glow",
		Icon:        "🔮",
		Primary:     "#BD93F9",
		Dim:         "#2A1A4E",
		Bright:      "#D6BCFA",
		Background:  "#0C0B14",
		TermTheme: map[string]string{
			"display:name":        "Cyberpunk Violet Haze",
			"display:order":       "112",
			"black":               "#0C0B14",
			"red":                 "#FF5555",
			"green":               "#50FA7B",
			"yellow":              "#F1FA8C",
			"blue":                "#BD93F9",
			"magenta":             "#FF79C6",
			"cyan":                "#8BE9FD",
			"white":               "#E0D0FF",
			"brightBlack":         "#3D3558",
			"brightRed":           "#FF7777",
			"brightGreen":         "#70FF98",
			"brightYellow":        "#F5FCA0",
			"brightBlue":          "#D6BCFA",
			"brightMagenta":       "#FF99D6",
			"brightCyan":          "#A5F0FF",
			"brightWhite":         "#FFFFFF",
			"gray":                "#544D6E",
			"cmdtext":             "#BD93F9",
			"foreground":          "#E0D0FF",
			"background":          "#0C0B14",
			"cursor":              "#BD93F9",
			"selectionBackground": "#BD93F944",
		},
	},
	{
		Name:        "Acid Yellow",
		Description: "Toxic neon warning signs",
		Icon:        "⚠",
		Primary:     "#E5FF00",
		Dim:         "#3A3D00",
		Bright:      "#F0FF66",
		Background:  "#0A0B08",
		TermTheme: map[string]string{
			"display:name":        "Cyberpunk Acid Yellow",
			"display:order":       "113",
			"black":               "#0A0B08",
			"red":                 "#FF3366",
			"green":               "#00FF9F",
			"yellow":              "#E5FF00",
			"blue":                "#00AAFF",
			"magenta":             "#FF00FF",
			"cyan":                "#00FFCC",
			"white":               "#F0FFD0",
			"brightBlack":         "#3D3E2A",
			"brightRed":           "#FF6688",
			"brightGreen":         "#56FFC0",
			"brightYellow":        "#F0FF66",
			"brightBlue":          "#56CCFF",
			"brightMagenta":       "#FF66FF",
			"brightCyan":          "#66FFD9",
			"brightWhite":         "#FFFFFF",
			"gray":                "#5A5C3A",
			"cmdtext":             "#E5FF00",
			"foreground":          "#F0FFD0",
			"background":          "#0A0B08",
			"cursor":              "#E5FF00",
			"selectionBackground": "#E5FF0033",
		},
	},
}

// ============================================================
// WaveTerm config read/write
// ============================================================

func getWaveConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("Error getting home dir: %v", err)
		return ""
	}
	return filepath.Join(home, ".config", "waveterm")
}

func readTermThemes() map[string]map[string]string {
	configDir := getWaveConfigDir()
	if configDir == "" {
		return nil
	}
	filePath := filepath.Join(configDir, "termthemes.json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return make(map[string]map[string]string)
	}
	var themes map[string]map[string]string
	if err := json.Unmarshal(data, &themes); err != nil {
		return make(map[string]map[string]string)
	}
	return themes
}

func writeTermThemes(themes map[string]map[string]string) error {
	configDir := getWaveConfigDir()
	if configDir == "" {
		return fmt.Errorf("cannot find wave config directory")
	}
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(themes, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, "termthemes.json"), data, 0644)
}

func readSettings() map[string]any {
	configDir := getWaveConfigDir()
	if configDir == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(configDir, "settings.json"))
	if err != nil {
		return make(map[string]any)
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		return make(map[string]any)
	}
	return settings
}

func writeSettings(settings map[string]any) error {
	configDir := getWaveConfigDir()
	if configDir == "" {
		return fmt.Errorf("cannot find wave config directory")
	}
	data, err := json.MarshalIndent(settings, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, "settings.json"), data, 0644)
}

func getCurrentThemeName() string {
	settings := readSettings()
	if settings == nil {
		return ""
	}
	if v, ok := settings["term:theme"]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getThemeKeyName(preset FalloutPreset) string {
	name := strings.ToLower(preset.Name)
	name = strings.ReplaceAll(name, " ", "-")
	return "fallout-" + name
}

func installTheme(preset FalloutPreset) error {
	themeName := getThemeKeyName(preset)

	// Write theme definition to termthemes.json
	themes := readTermThemes()
	if themes == nil {
		themes = make(map[string]map[string]string)
	}
	themes[themeName] = preset.TermTheme
	if err := writeTermThemes(themes); err != nil {
		return fmt.Errorf("failed to write theme: %w", err)
	}

	// Apply theme in settings.json
	settings := readSettings()
	if settings == nil {
		settings = make(map[string]any)
	}
	settings["term:theme"] = themeName
	if err := writeSettings(settings); err != nil {
		return fmt.Errorf("failed to write settings: %w", err)
	}

	return nil
}

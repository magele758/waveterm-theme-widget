package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// configDirOverride, when non-empty, replaces ~/.config/waveterm.
// Tests may set this or HOME. os.UserHomeDir honors HOME.
var configDirOverride string

// errInvalidConfig marks a config file that exists but is not a JSON object.
// Callers must not overwrite the original bytes.
var errInvalidConfig = errors.New("invalid config json")

const configLockFile = ".fallout-theme.lock"

func getWaveConfigDir() string {
	if configDirOverride != "" {
		return configDirOverride
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "waveterm")
}

func requireConfigDir() (string, error) {
	dir := getWaveConfigDir()
	if dir == "" {
		return "", fmt.Errorf("cannot find wave config directory")
	}
	return dir, nil
}

func configPath(name string) (string, error) {
	dir, err := requireConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func readSettings() (map[string]any, error) {
	path, err := configPath("settings.json")
	if err != nil {
		return nil, err
	}
	return readObjectFile(path, "settings.json")
}

func readTermThemes() (map[string]map[string]string, error) {
	path, err := configPath("termthemes.json")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]map[string]string{}, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%w: termthemes.json 为空，拒绝覆盖，配置未改动", errInvalidConfig)
	}
	var themes map[string]map[string]string
	if err := json.Unmarshal(data, &themes); err != nil {
		return nil, fmt.Errorf("%w: 拒绝覆盖 termthemes.json：JSON 解析失败，配置未改动: %v", errInvalidConfig, err)
	}
	if themes == nil {
		return nil, fmt.Errorf("%w: termthemes.json 不是 JSON 对象，拒绝覆盖，配置未改动", errInvalidConfig)
	}
	return themes, nil
}

func readObjectFile(path, name string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]any{}, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%w: %s 为空，拒绝覆盖，配置未改动", errInvalidConfig, name)
	}
	var obj map[string]any
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, fmt.Errorf("%w: 拒绝覆盖 %s：JSON 解析失败，配置未改动: %v", errInvalidConfig, name, err)
	}
	if obj == nil {
		return nil, fmt.Errorf("%w: %s 不是 JSON 对象，拒绝覆盖，配置未改动", errInvalidConfig, name)
	}
	return obj, nil
}

// withConfigLock exclusively locks a lock file in the config directory
// for the whole read-modify-write. Do not call it reentrantly on the same goroutine.
func withConfigLock(fn func() error) error {
	dir, err := requireConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, configLockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open config lock: %w", err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock config dir: %w", err)
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return fn()
}

func writeSettings(settings map[string]any) error {
	path, err := configPath("settings.json")
	if err != nil {
		return err
	}
	return atomicWriteJSON(path, settings)
}

func writeTermThemes(themes map[string]map[string]string) error {
	path, err := configPath("termthemes.json")
	if err != nil {
		return err
	}
	return atomicWriteJSON(path, themes)
}

func atomicWriteJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return atomicWriteBytes(path, data, 0o644)
}

func atomicWriteBytes(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := backupExisting(path); err != nil {
		return fmt.Errorf("backup %s: %w", filepath.Base(path), err)
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	committed = true
	return nil
}

// backupExisting copies the current file to <file>.bak, keeping only the previous copy.
// Missing files are not an error and do not create a bak.
func backupExisting(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.WriteFile(path+".bak", data, 0o644)
}

func removeConfigFile(path string) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := backupExisting(path); err != nil {
		return err
	}
	return os.Remove(path)
}

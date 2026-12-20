package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Settings stores lightweight user preferences in settings.json inside ConfigDir.
type Settings struct {
	Theme string `json:"theme"`
}

const settingsFileName = "settings.json"

// LoadSettings reads user preferences from cfg.ConfigDir/settings.json.
// Missing or unreadable files return an empty Settings struct with defaults.
func LoadSettings(configDir string) Settings {
	var s Settings
	if strings.TrimSpace(configDir) == "" {
		return s
	}
	data, err := os.ReadFile(filepath.Join(configDir, settingsFileName))
	if err != nil {
		return s
	}
	_ = json.Unmarshal(data, &s)
	s.Theme = strings.TrimSpace(s.Theme)
	return s
}

// SaveSettings writes user preferences atomically to cfg.ConfigDir/settings.json
// with 0600 permissions.
func SaveSettings(configDir string, s Settings) error {
	if strings.TrimSpace(configDir) == "" {
		return nil
	}
	if err := ensureSecureDir(configDir); err != nil {
		return err
	}
	s.Theme = strings.TrimSpace(s.Theme)
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dst := filepath.Join(configDir, settingsFileName)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

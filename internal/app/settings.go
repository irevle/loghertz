package app

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const maxDelay = 5000

type settings struct {
	Theme                                 string
	SoundDelay                            int
	HideSpectrum, HideScope, HideWaveform bool
}

// configPath is a file in ~/.config/loghertz on Linux, and in the matching
// place on Windows and macOS
func configPath(name string) (string, error) {
	folder, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(folder, "loghertz", name), nil
}

func loadSettings() settings {
	var s settings
	path, err := configPath("settings.json")
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return settings{}
	}
	s.SoundDelay = min(max(s.SoundDelay, -maxDelay), maxDelay)
	return s
}

func (s settings) save() error {
	path, err := configPath("settings.json")
	if err != nil {
		return err
	}
	return writeJSON(path, s)
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

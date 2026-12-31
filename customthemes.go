package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
)

func loadThemes(path string) ([]Theme, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var loaded []Theme
	if err := json.Unmarshal(data, &loaded); err != nil {
		if moveErr := os.Rename(path, path+".broken"); moveErr != nil {
			return nil, moveErr
		}
		return nil, fmt.Errorf("custom themes are damaged, kept as %s.broken", path)
	}
	for i := range loaded {
		loaded[i].custom = true
	}
	return loaded, nil
}

func saveThemes(path string) error {
	custom := []Theme{}
	for _, t := range themes {
		if t.custom {
			custom = append(custom, t)
		}
	}
	return writeJSON(path, custom)
}

func copyTheme(original Theme) Theme {
	theme := original
	theme.Name = freeName()
	theme.Heat = slices.Clone(original.Heat)
	theme.custom = true
	return theme
}

func freeName() string {
	for n := 1; ; n++ {
		name := fmt.Sprintf("Custom %d", n)
		taken := slices.ContainsFunc(themes, func(t Theme) bool { return t.Name == name })
		if !taken {
			return name
		}
	}
}

func (a *App) newTheme() {
	themes = append(themes, copyTheme(themes[a.theme]))
	if a.setTheme(len(themes) - 1) {
		a.openEditor()
	}
	a.saveCustom()
}

func (a *App) saveCustom() {
	path, err := configPath("themes.json")
	if err == nil {
		err = saveThemes(path)
	}
	if err != nil {
		a.show("Could not save your themes: " + err.Error())
	}
}

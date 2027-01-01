package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// keepThemes puts the theme list back after a test that changes it.
func keepThemes(t *testing.T) {
	before := slices.Clone(themes)
	t.Cleanup(func() { themes = before })
}

func TestCustomThemesSurviveSaving(t *testing.T) {
	keepThemes(t)
	path := filepath.Join(t.TempDir(), "loghertz", "themes.json")

	first := copyTheme(themes[1])
	themes = append(themes, first)
	second := copyTheme(themes[2])
	themes = append(themes, second)
	if first.Name != "Custom 1" || second.Name != "Custom 2" {
		t.Errorf("got names %q and %q", first.Name, second.Name)
	}

	if err := saveThemes(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadThemes(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded, []Theme{first, second}) {
		t.Errorf("got %v", loaded)
	}
}

func TestCopyDoesNotChangeOriginal(t *testing.T) {
	theme := copyTheme(themes[0])
	theme.Heat[0] = "#123456"
	if themes[0].Heat[0] == "#123456" {
		t.Error("changing the copy also changed the original")
	}
}

func TestDamagedThemesAreKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "themes.json")
	if loaded, err := loadThemes(path); err != nil || loaded != nil {
		t.Errorf("no file yet: got %v, %v", loaded, err)
	}

	if err := os.WriteFile(path, []byte("[{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadThemes(path); err == nil {
		t.Error("expected an error")
	}
	if kept, err := os.ReadFile(path + ".broken"); err != nil || string(kept) != "[{oops" {
		t.Errorf("the damaged file was not kept: %q, %v", kept, err)
	}
}

func TestRenameTheme(t *testing.T) {
	keepThemes(t)
	themes = append(themes, copyTheme(themes[0]))
	last := len(themes) - 1

	if err := renameTheme("Custom 1", "夜 Night"); err != nil || themes[last].Name != "夜 Night" {
		t.Errorf("got name %q, %v", themes[last].Name, err)
	}
	if err := renameTheme("夜 Night", "Ocean"); err == nil {
		t.Error("two themes can't have the same name")
	}
	if renameTheme("Sunset", "Mine"); themes[0].Name != "Sunset" {
		t.Error("a built-in theme was renamed")
	}
	if renameTheme("夜 Night", ""); themes[last].Name != "夜 Night" {
		t.Error("an empty name was accepted")
	}
}

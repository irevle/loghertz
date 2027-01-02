package main

import "testing"

func TestSettings(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	a := &App{settings: settings{SoundDelay: 200}}
	a.rememberTheme()
	if got := loadSettings(); got.SoundDelay != 200 || got.Theme != themes[0].Name {
		t.Errorf("changing the theme saved %+v", got)
	}

	if err := (settings{SoundDelay: -99999}).save(); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings().SoundDelay; got != -maxDelay {
		t.Errorf("a huge delay became %d, want %d", got, -maxDelay)
	}
}

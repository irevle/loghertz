package app

import (
	"image"
	"os"
	"testing"
)

func TestSplitAreas(t *testing.T) {
	for _, size := range []image.Point{{480, 320}, {1900, 1028}, {300, 60}} {
		for combination := range 8 {
			s := settings{
				HideSpectrum: combination&1 != 0,
				HideScope:    combination&2 != 0,
				HideWaveform: combination&4 != 0,
			}
			spectrum, scope, wave := splitAreas(s, size.X, size.Y)
			space := image.Rect(0, titleHeight, size.X, max(size.Y-controlsHeight, titleHeight))
			for _, area := range []image.Rectangle{spectrum, scope, wave} {
				if !area.In(space) {
					t.Errorf("%v %+v: %v is outside %v", size, s, area, space)
				}
			}
			if spectrum.Overlaps(scope) || scope.Overlaps(wave) || spectrum.Overlaps(wave) {
				t.Errorf("%v %+v: views overlap", size, s)
			}
			if s.HideSpectrum != spectrum.Empty() && !space.Empty() {
				t.Errorf("%v %+v: wrong spectrum %v", size, s, spectrum)
			}
			if s.HideScope != scope.Empty() && !space.Empty() {
				t.Errorf("%v %+v: wrong oscilloscope %v", size, s, scope)
			}
			if wave.Empty() && !space.Empty() {
				t.Errorf("%v %+v: nothing to drag", size, s)
			}
			covered := spectrum.Dy() + scope.Dy() + wave.Dy()
			if combination != 7 && covered != space.Dy() {
				t.Errorf("%v %+v: %d of %d pixels used", size, s, covered, space.Dy())
			}
		}
	}
}

func TestViewsPanelFitsInWindow(t *testing.T) {
	for _, size := range []image.Point{{480, 320}, {960, 540}} {
		button := image.Rect(size.X/2+60, size.Y-50, size.X/2+96, size.Y-14)
		panel := newViewsPanel(button, 3, size.X)
		if !panel.area.In(image.Rectangle{Max: size}) || panel.area.Overlaps(button) {
			t.Errorf("%v window: bad place for the panel: %v", size, panel.area)
		}
		for i, row := range panel.rows {
			if !row.In(panel.area) || i > 0 && row.Overlaps(panel.rows[i-1]) {
				t.Errorf("%v window: bad place for row %d", size, i)
			}
		}
	}
}

func TestOldSettingsShowEverything(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := (settings{}).save(); err != nil {
		t.Fatal(err)
	}
	path, err := configPath("settings.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"Theme": "Ocean", "SoundDelay": 200}`), 0o644); err != nil {
		t.Fatal(err)
	}
	want := settings{Theme: "Ocean", SoundDelay: 200}
	if got := loadSettings(); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

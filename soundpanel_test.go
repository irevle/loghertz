package main

import (
	"image"
	"testing"
)

func TestSoundPanelFitsInWindow(t *testing.T) {
	for _, size := range []image.Point{{480, 320}, {960, 540}, {1920, 1080}} {
		button := image.Rect(size.X/2+60, size.Y-50, size.X/2+96, size.Y-14)
		panel := newSoundPanel(button, size.X)
		if !panel.area.In(image.Rectangle{Max: size}) || panel.area.Overlaps(button) {
			t.Errorf("%v window: bad place for the panel: %v", size, panel.area)
		}
		if size.X >= 960 && panel.area.Min.X+menuWidth/2 != button.Min.X+button.Dx()/2 {
			t.Errorf("%v window: the panel isn't centered above its button", size)
		}
		parts := []image.Rectangle{panel.reset, panel.box, panel.minus, panel.plus, panel.track.Inset(-10)}
		for i, part := range parts {
			if !part.In(panel.area) {
				t.Errorf("%v window: part %d sticks out", size, i)
			}
			for j := range i {
				if part.Overlaps(parts[j]) {
					t.Errorf("%v window: parts %d and %d overlap", size, j, i)
				}
			}
		}
	}
}

func TestDelaySlider(t *testing.T) {
	panel := newSoundPanel(image.Rect(500, 490, 536, 526), 960)
	for delay := -sliderLimit; delay <= sliderLimit; delay += delayStep {
		if got := panel.delayAt(panel.knobX(delay)); got != delay {
			t.Errorf("the knob for %d ms gives back %d", delay, got)
		}
	}
	if panel.delayAt(-9999) != -sliderLimit || panel.delayAt(9999) != sliderLimit {
		t.Error("dragging outside the slider should stop at its ends")
	}
	if panel.knobX(2000) != panel.knobX(sliderLimit) {
		t.Error("a big delay should keep the knob at the end")
	}
}

func TestTypingDelay(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := &App{}
	for _, test := range []struct {
		typed string
		want  int
	}{{"200 ms", 200}, {"-35", -35}, {"9999", maxDelay}, {"-", maxDelay}} {
		a.sound.box.allowed = "-0123456789"
		a.sound.box.open("0", image.Rect(0, 0, 90, 28))
		a.sound.box.typing(test.typed)
		a.finishDelay()
		if a.settings.SoundDelay != test.want {
			t.Errorf("typing %q gives %d, want %d", test.typed, a.settings.SoundDelay, test.want)
		}
	}
	if got := loadSettings().SoundDelay; got != maxDelay {
		t.Errorf("saved %d", got)
	}
}

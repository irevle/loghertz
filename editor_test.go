package main

import (
	"image"
	"testing"
)

func TestEditorFitsInWindow(t *testing.T) {
	// The smallest window we allow, and the size it starts with.
	for _, size := range []image.Point{{480, 320}, {960, 540}} {
		bottom := size.Y - controlsHeight/2 + buttonSize/2
		button := image.Rect(size.X/2, bottom-buttonSize, size.X/2+buttonSize, bottom)
		panel := newEditorPanel(button, 6, size.X)

		if !panel.area.In(image.Rectangle{Max: size}) || panel.area.Overlaps(button) {
			t.Errorf("%v window: bad place for the editor: %v", size, panel.area)
		}

		if panel.cancel.Overlaps(panel.confirm) || !panel.cancel.In(panel.area) || !panel.confirm.In(panel.area) {
			t.Errorf("%v window: bad place for Cancel or Delete", size)
		}
		if panel.confirm.Overlaps(panel.trash) {
			t.Errorf("%v window: a double-click on the trash would delete", size)
		}
		parts := append([]image.Rectangle{panel.back, panel.name, panel.trash, panel.square, panel.hue}, panel.swatches...)
		for i, part := range parts {
			if part.Empty() || !part.In(panel.area) {
				t.Errorf("%v window: part %d is outside the editor: %v", size, i, part)
			}
			for j := range i {
				if part.Overlaps(parts[j]) {
					t.Errorf("%v window: parts %d and %d overlap", size, i, j)
				}
			}
		}
	}
}

func TestSlotsChangeTheTheme(t *testing.T) {
	theme := copyTheme(themes[0])
	slots := theme.slots()
	if len(slots) != len(theme.Heat)+len(slotLabels) {
		t.Fatalf("got %d slots", len(slots))
	}
	*slots[0] = "#111111"
	*slots[len(slots)-1] = "#222222"
	if theme.Heat[0] != "#111111" || theme.Unplayed != "#222222" {
		t.Errorf("the theme did not change: %v", theme)
	}
}

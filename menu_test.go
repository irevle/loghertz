package main

import (
	"image"
	"testing"
)

func TestThemeMenuFitsInWindow(t *testing.T) {
	const windowWidth = 480
	for _, x := range []int{0, 222, windowWidth - buttonSize} {
		button := image.Rect(x, 270, x+buttonSize, 270+buttonSize)
		menu := newThemeMenu(button, len(themes), windowWidth)

		window := image.Rect(0, 0, windowWidth, 320)
		if !menu.area.In(window) {
			t.Errorf("button at %d: menu %v is outside the window", x, menu.area)
		}
		if menu.area.Overlaps(button) {
			t.Errorf("button at %d: menu covers its own button", x)
		}
		for i, row := range menu.rows {
			if !row.In(menu.area) {
				t.Errorf("row %d is outside the menu", i)
			}
			if i > 0 && row.Overlaps(menu.rows[i-1]) {
				t.Errorf("row %d overlaps the one above", i)
			}
		}
	}
}

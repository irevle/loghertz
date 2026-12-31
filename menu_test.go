package main

import (
	"image"
	"testing"
)

func TestThemeMenuFitsInWindow(t *testing.T) {
	const windowWidth = 480
	window := image.Rect(0, 0, windowWidth, 320)

	for _, count := range []int{1, 5, 40} {
		for _, x := range []int{0, 222, windowWidth - buttonSize} {
			button := image.Rect(x, 270, x+buttonSize, 270+buttonSize)
			menu := newThemeMenu(button, count, windowWidth, 0)

			if !menu.area.In(window) || menu.area.Overlaps(button) {
				t.Errorf("%d themes, button at %d: bad place for the menu: %v", count, x, menu.area)
			}
			if !menu.list.In(menu.area) || !menu.create.In(menu.area) || menu.list.Overlaps(menu.create) {
				t.Errorf("%d themes: list %v and new theme %v don't fit in %v", count, menu.list, menu.create, menu.area)
			}
			for i := 1; i < count; i++ {
				if menu.rows[i].Overlaps(menu.rows[i-1]) {
					t.Errorf("%d themes: row %d overlaps the one above", count, i)
				}
			}
		}
	}
}

func TestThemeMenuScrolls(t *testing.T) {
	button := image.Rect(500, 900, 500+buttonSize, 900+buttonSize)

	if menu := newThemeMenu(button, menuMaxRows, 1000, 50); menu.scroll != 0 || !menu.bar.Empty() {
		t.Errorf("%d themes should fit without scrolling", menuMaxRows)
	}

	// Scrolling far too much must stop at each end.
	top := newThemeMenu(button, 40, 1000, -999)
	if top.rows[0].Min.Y != top.list.Min.Y || top.bar.Min.Y != top.list.Min.Y {
		t.Error("the first theme is not at the top")
	}
	bottom := newThemeMenu(button, 40, 1000, 99999)
	if bottom.rows[39].Max.Y != bottom.list.Max.Y || bottom.bar.Max.Y != bottom.list.Max.Y {
		t.Error("the last theme is not at the bottom")
	}
	if got := bottom.scrollAt(bottom.bar.Min.Y); got != bottom.maxScroll {
		t.Errorf("dragging the bar to the end scrolls to %d, want %d", got, bottom.maxScroll)
	}
}

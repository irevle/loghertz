package main

import (
	"image/color"
	"testing"
)

// brightness is how light a color looks, from 0 to 255
func brightness(c color.RGBA) float64 {
	return 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
}

func TestThemesGetClearerWithLoudness(t *testing.T) {
	for _, theme := range themes {
		if err := useTheme(theme); err != nil {
			t.Errorf("%s: %v", theme.Name, err)
			continue
		}

		// on a dark background louder means lighter, on a light one darker
		direction := 1.0
		if brightness(backgroundColor) > 128 {
			direction = -1
		}
		previous := brightness(backgroundColor)
		for i, step := range heat {
			current := brightness(step)
			if (current-previous)*direction < 5 {
				t.Errorf("%s: heat color %d does not stand out from the one before", theme.Name, i+1)
			}
			previous = current
		}
	}
}

func TestBrokenThemeChangesNothing(t *testing.T) {
	if err := useTheme(themes[0]); err != nil {
		t.Fatal(err)
	}
	before := backgroundColor

	broken := themes[1]
	broken.Played = "blue"
	if err := useTheme(broken); err == nil {
		t.Error("expected an error")
	}
	if backgroundColor != before {
		t.Error("a broken theme changed the background")
	}
}

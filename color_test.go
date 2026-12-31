package main

import (
	"image/color"
	"math"
	"testing"
)

func TestHSVKnownColors(t *testing.T) {
	want := map[color.RGBA]hsv{
		{255, 0, 0, 255}:     {0, 1, 1},
		{0, 255, 0, 255}:     {1.0 / 3, 1, 1},
		{0, 0, 255, 255}:     {2.0 / 3, 1, 1},
		{255, 255, 255, 255}: {0, 0, 1},
		{0, 0, 0, 255}:       {0, 0, 0},
	}
	for clr, wanted := range want {
		got := toHSV(clr)
		if math.Abs(got.hue-wanted.hue) > 1e-9 || got.saturation != wanted.saturation || got.value != wanted.value {
			t.Errorf("%v: got %v, want %v", clr, got, wanted)
		}
	}
}

func TestHSVRoundTrip(t *testing.T) {
	for r := 0; r < 256; r += 15 {
		for g := 0; g < 256; g += 15 {
			for b := 0; b < 256; b += 15 {
				clr := color.RGBA{uint8(r), uint8(g), uint8(b), 255}
				if got := toHSV(clr).rgb(); got != clr {
					t.Fatalf("%v came back as %v", clr, got)
				}
				if got, err := parseColor(formatColor(clr)); err != nil || got != clr {
					t.Fatalf("%v came back as %v, %v", clr, got, err)
				}
			}
		}
	}
}

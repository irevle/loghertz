package main

import (
	"fmt"
	"image/color"
	"math"
)

type hsv struct {
	hue, saturation, value float64
}

func (c hsv) rgb() color.RGBA {
	channel := func(offset float64) uint8 {
		k := math.Mod(offset+c.hue*6, 6)
		strength := 1 - c.saturation*max(0, min(k, 4-k, 1))
		return uint8(math.Round(c.value * strength * 255))
	}
	return color.RGBA{channel(5), channel(3), channel(1), 255}
}

func toHSV(clr color.RGBA) hsv {
	r, g, b := float64(clr.R)/255, float64(clr.G)/255, float64(clr.B)/255
	high, low := max(r, g, b), min(r, g, b)
	spread := high - low
	if spread == 0 {
		return hsv{value: high}
	}

	var hue float64
	switch high {
	case r:
		hue = (g - b) / spread
	case g:
		hue = (b-r)/spread + 2
	default:
		hue = (r-g)/spread + 4
	}
	return hsv{hue: math.Mod(hue/6+1, 1), saturation: spread / high, value: high}
}

func formatColor(clr color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", clr.R, clr.G, clr.B)
}

func inkOn(bg color.RGBA) color.RGBA {
	brightness := 0.2126*float64(bg.R) + 0.7152*float64(bg.G) + 0.0722*float64(bg.B)
	if brightness > 128 {
		return color.RGBA{0, 0, 0, 255}
	}
	return color.RGBA{255, 255, 255, 255}
}

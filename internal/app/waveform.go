package app

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// lowest and highest sample within one pixel column
type peak struct {
	min, max float32
}

// findPeaks squeezes all samples into the given number of columns
func findPeaks(left, right []float32, columns int) []peak {
	peaks := make([]peak, columns)
	for x := range peaks {
		start := x * len(left) / columns
		end := (x + 1) * len(left) / columns
		for i := start; i < end; i++ {
			peaks[x].min = min(peaks[x].min, left[i], right[i])
			peaks[x].max = max(peaks[x].max, left[i], right[i])
		}
	}
	return peaks
}

func makeWaveform(size image.Point, peaks []peak) *ebiten.Image {
	picture := ebiten.NewImage(size.X, size.Y)
	half := float32(size.Y) / 2
	for x, p := range peaks {
		vector.FillRect(picture, float32(x), half-p.max*half, 1, (p.max-p.min)*half+1, color.White, false)
	}
	return picture
}

func drawWaveform(screen *ebiten.Image, area image.Rectangle, picture *ebiten.Image, progress float64) {
	width, height := area.Dx(), area.Dy()
	split := int(math.Round(progress * float64(width)))

	draw := func(from, to int, clr color.Color) {
		options := &ebiten.DrawImageOptions{}
		options.GeoM.Translate(float64(area.Min.X+from), float64(area.Min.Y))
		options.ColorScale.ScaleWithColor(clr)
		screen.DrawImage(picture.SubImage(image.Rect(from, 0, to, height)).(*ebiten.Image), options)
	}
	draw(0, split, playedColor)
	draw(split, width, unplayedColor)

	playhead := float32(area.Min.X) + float32(progress)*float32(width)
	vector.StrokeLine(screen, playhead, float32(area.Min.Y), playhead, float32(area.Max.Y), 2, brightColor, false)
}

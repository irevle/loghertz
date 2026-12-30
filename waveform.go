package main

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	waveColor     = color.RGBA{90, 200, 250, 255}
	playheadColor = color.RGBA{255, 255, 255, 255}
)

// lowest and highest sample within one pixel column
type peak struct {
	min, max float32
}

// SplitStereo turns raw stereo float32 bytes into one sample per frame
func SplitStereo(data []byte) (left, right []float32) {
	left = make([]float32, len(data)/8)
	right = make([]float32, len(data)/8)
	for i := range left {
		left[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[i*8:]))
		right[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[i*8+4:]))
	}
	return left, right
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

func drawWaveform(screen *ebiten.Image, area image.Rectangle, peaks []peak, progress float64) {
	half := float32(area.Dy()) / 2
	middle := float32(area.Min.Y) + half

	for i, p := range peaks {
		x := float32(area.Min.X+i) + 0.5
		top := middle - p.max*half
		bottom := middle - p.min*half + 1
		vector.StrokeLine(screen, x, top, x, bottom, 1, waveColor, false)
	}

	x := float32(area.Min.X) + float32(progress)*float32(area.Dx())
	vector.StrokeLine(screen, x, float32(area.Min.Y), x, float32(area.Max.Y), 2, playheadColor, false)
}

package main

import (
	"encoding/binary"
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

// toMono turns raw stereo float32 bytes into one sample per frame
func ToMono(data []byte) []float32 {
	samples := make([]float32, len(data)/8)
	for i := range samples {
		left := math.Float32frombits(binary.LittleEndian.Uint32(data[i*8:]))
		right := math.Float32frombits(binary.LittleEndian.Uint32(data[i*8+4:]))
		samples[i] = (left + right) / 2
	}
	return samples
}

// findPeaks squeezes all samples into the given number of columns
func findPeaks(samples []float32, columns int) []peak {
	peaks := make([]peak, columns)
	for x := range peaks {
		start := x * len(samples) / columns
		end := (x + 1) * len(samples) / columns
		for _, s := range samples[start:end] {
			peaks[x].min = min(peaks[x].min, s)
			peaks[x].max = max(peaks[x].max, s)
		}
	}
	return peaks
}

func drawWaveform(screen *ebiten.Image, peaks []peak, progress float64) {
	width := float32(screen.Bounds().Dx())
	height := float32(screen.Bounds().Dy())
	middle := height / 2

	for i, p := range peaks {
		x := float32(i) + 0.5
		top := middle - p.max*middle
		bottom := middle - p.min*middle
		vector.StrokeLine(screen, x, top, x, bottom+1, 1, waveColor, false)
	}

	x := float32(progress) * width
	vector.StrokeLine(screen, x, 0, x, height, 2, playheadColor, false)
}

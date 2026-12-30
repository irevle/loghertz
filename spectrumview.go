package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/irevle/loghertz/internal/spectrum"
)

const (
	topDB     = 0.0
	bottomDB  = -90.0
	levelFall = 60.0
	peakFall  = 12.0
)

var (
	gridColor     = color.RGBA{40, 40, 50, 255}
	spectrumColor = color.RGBA{250, 140, 80, 255}
	peakColor     = color.RGBA{190, 180, 220, 255}
)

// spectrumView remembers the shape between frames so it can fall smoothly.
type spectrumView struct {
	levels []float64
	peaks  []float64
}

// update jumps up to louder levels at once and falls slowly to quieter ones
func (v *spectrumView) update(columns []float64, seconds float64) {
	if len(v.levels) != len(columns) {
		v.levels = append([]float64(nil), columns...)
		v.peaks = append([]float64(nil), columns...)
		return
	}
	for x, level := range columns {
		v.levels[x] = max(level, v.levels[x]-levelFall*seconds)
		v.peaks[x] = max(level, v.peaks[x]-peakFall*seconds)
	}
}

// levelY returns how far down the screen a level belong
func levelY(area image.Rectangle, db float64) float32 {
	db = min(max(db, bottomDB), topDB)
	return float32(area.Min.Y) + float32((topDB-db)/(topDB-bottomDB))*float32(area.Dy())
}

func (v *spectrumView) draw(screen *ebiten.Image, area image.Rectangle) {
	left, right := float32(area.Min.X), float32(area.Max.X)
	top, bottom := float32(area.Min.Y), float32(area.Max.Y)

	for x, level := range v.levels {
		px := left + float32(x) + 0.5
		vector.StrokeLine(screen, px, levelY(area, level), px, bottom, 1, spectrumColor, false)
		if x > 0 {
			vector.StrokeLine(screen, px-1, levelY(area, v.peaks[x-1]), px, levelY(area, v.peaks[x]), 1, peakColor, true)
		}
	}

	for db := topDB - 15; db > bottomDB; db -= 15 {
		y := levelY(area, db)
		vector.StrokeLine(screen, left, y, right, y, 1, gridColor, false)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%.0f", db), area.Min.X+4, int(y)-16)
	}
	for _, hz := range []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000} {
		x := left + float32(spectrum.PositionOf(hz))*float32(area.Dx())
		vector.StrokeLine(screen, x, top, x, bottom, 1, gridColor, false)
		label := fmt.Sprintf("%.0f", hz)
		if hz >= 1000 {
			label = fmt.Sprintf("%.0fk", hz/1000)
		}
		ebitenutil.DebugPrintAt(screen, label, int(x)+4, area.Max.Y-18)
	}
}

func (v *spectrumView) drawHover(screen *ebiten.Image, area image.Rectangle) {
	mouse := image.Pt(ebiten.CursorPosition())
	if !mouse.In(area) || len(v.levels) != area.Dx() {
		return
	}
	column := mouse.X - area.Min.X
	x := float32(mouse.X) + 0.5
	vector.StrokeLine(screen, x, float32(area.Min.Y), x, float32(area.Max.Y), 1, playheadColor, false)

	hz := spectrum.HzAt((float64(column) + 0.5) / float64(area.Dx()))
	text := fmt.Sprintf("%.0f Hz %s %.1f dB", hz, spectrum.NoteName(hz), v.levels[column])

	textX := mouse.X + 8
	if width := len(text) * 6; textX+width > area.Max.X {
		textX = mouse.X - 8 - width
	}
	ebitenutil.DebugPrintAt(screen, text, textX, area.Min.Y+4)
}

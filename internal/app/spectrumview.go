package app

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/irevle/loghertz/internal/spectrum"
)

const (
	topDB       = 0.0
	bottomDB    = -90.0
	brightestDB = -12.00
	levelFall   = 60.0
	peakFall    = 12.0
)

// spectrumView remembers the shape between frames so it can fall smoothly.
type spectrumView struct {
	levels   []float64
	peaks    []float64
	gradient *ebiten.Image
	shape    mesh
}

var whitePicture = newWhitePicture()

func newWhitePicture() *ebiten.Image {
	pic := ebiten.NewImage(3, 3)
	pic.Fill(color.White)
	return pic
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

// makeGradient builds a one pixel wide strip with the loudest color on top
func makeGradient(height int) *ebiten.Image {
	strip := ebiten.NewImage(1, height)
	for y := range height {
		db := topDB - (topDB-bottomDB)*float64(y)/float64(height)
		strip.Set(0, y, heatAt((db-bottomDB)/(brightestDB-bottomDB)))
	}
	return strip
}

func (v *spectrumView) draw(screen *ebiten.Image, area image.Rectangle) {
	if area.Empty() {
		return
	}
	v.drawShape(screen, area)
	drawGrid(screen, area)
}

func (v *spectrumView) drawShape(screen *ebiten.Image, area image.Rectangle) {
	if v.gradient == nil || v.gradient.Bounds().Dy() != area.Dy() {
		v.gradient = makeGradient(area.Dy())
	}

	// every column goes from its level down to the bottom, colored by the gradient
	left, top, bottom := float32(area.Min.X), float32(area.Min.Y), float32(area.Max.Y)
	white := color.NRGBA{255, 255, 255, 255}
	v.shape.clear()
	for i, level := range v.levels {
		x, y := left+float32(i), levelY(area, level)
		n := len(v.shape.corners)
		v.shape.add(x, y, 0.5, y-top, white)
		v.shape.add(x, bottom, 0.5, bottom-top, white)
		v.shape.add(x+1, y, 0.5, y-top, white)
		v.shape.add(x+1, bottom, 0.5, bottom-top, white)
		v.shape.join(n, n+1, n+2, n+3)
	}
	v.shape.draw(screen, v.gradient)
	v.drawPeaks(screen, area)
}

// draws the thin line on top. Solid in the middle and fades out above and below
func (v *spectrumView) drawPeaks(screen *ebiten.Image, area image.Rectangle) {
	edge := peakColor
	edge.A = 0
	v.shape.clear()
	for i, db := range v.peaks {
		x, y := float32(area.Min.X+i)+0.5, levelY(area, db)
		before := levelY(area, v.peaks[max(i-1, 0)])
		after := levelY(area, v.peaks[min(i+1, len(v.peaks)-1)])

		// Steep parts have to be taller to look equally thick.
		slope := max(math.Abs(float64(y-before)), math.Abs(float64(after-y)))
		reach := float32(math.Hypot(1, slope))

		n := len(v.shape.corners)
		v.shape.add(x, y-reach, 1, 1, edge)
		v.shape.add(x, y, 1, 1, peakColor)
		v.shape.add(x, y+reach, 1, 1, edge)
		if i > 0 {
			v.shape.join(n-3, n-2, n, n+1)
			v.shape.join(n-2, n-1, n+1, n+2)
		}
	}
	v.shape.draw(screen, whitePicture)
}

func drawGrid(screen *ebiten.Image, area image.Rectangle) {
	left, right := float32(area.Min.X), float32(area.Max.X)
	top, bottom := float32(area.Min.Y), float32(area.Max.Y)
	labelY := float64(area.Max.Y) - 20

	for db := topDB - 15; db > bottomDB; db -= 15 {
		y := levelY(area, db)
		vector.StrokeLine(screen, left, y, right, y, 1, gridColor, false)
		drawText(screen, fmt.Sprintf("%.0f", db), float64(left)+6, float64(y)+2, labelColor, text.AlignStart)
	}

	for _, hz := range []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000} {
		x := left + float32(spectrum.PositionOf(hz))*float32(area.Dx())
		vector.StrokeLine(screen, x, top, x, bottom, 1, gridColor, false)
		drawText(screen, hzLabel(hz), float64(x)+5, labelY, labelColor, text.AlignStart)
	}
	drawText(screen, hzLabel(spectrum.MinHz), float64(left)+6, labelY, labelColor, text.AlignStart)
	drawText(screen, hzLabel(spectrum.MaxHz), float64(right)-6, labelY, labelColor, text.AlignEnd)
}

func hzLabel(hz float64) string {
	if hz >= 1000 {
		return fmt.Sprintf("%.0fk", hz/1000)
	}
	return fmt.Sprintf("%.0f", hz)
}

func (v *spectrumView) drawHover(screen *ebiten.Image, area image.Rectangle) {
	mouse := image.Pt(ebiten.CursorPosition())
	if !mouse.In(area) || len(v.levels) != area.Dx() {
		return
	}
	column := mouse.X - area.Min.X
	x := float32(mouse.X) + 0.5
	vector.StrokeLine(screen, x, float32(area.Min.Y), x, float32(area.Max.Y), 1, labelColor, false)

	hz := spectrum.HzAt((float64(column) + 0.5) / float64(area.Dx()))
	message := fmt.Sprintf("%.0f Hz  %s  %.1f dB", hz, spectrum.NoteName(hz), v.levels[column])

	// Flip to the left side of the line when there is no room on the right.
	textX, align := float64(mouse.X)+10, text.AlignStart
	if textX+text.AdvanceAt(message, len(message), labelFont) > float64(area.Max.X) {
		textX, align = float64(mouse.X)-10, text.AlignEnd
	}
	drawText(screen, message, textX, float64(area.Min.Y)+8, brightColor, align)
}

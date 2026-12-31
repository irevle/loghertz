package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// button is something to click. It shows an icon if it has one, or its label
type button struct {
	label string
	hint  string // shown while the mouse is over it
	icon  func(screen *ebiten.Image, area image.Rectangle, clr color.Color)
	area  image.Rectangle
	press func() error
}

func (b button) draw(screen *ebiten.Image) {
	hovered := image.Pt(ebiten.CursorPosition()).In(b.area)
	background := uint8(20)
	if hovered {
		background = 50
	}
	fillArea(screen, b.area, fade(brightColor, background))

	if b.icon != nil {
		b.icon(screen, b.area, brightColor)
	} else {
		drawCentered(screen, b.label, labelFont, b.area, brightColor)
	}
	if hovered && b.hint != "" {
		drawHint(screen, b.hint, b.area)
	}
}

// drawHint shows a small label above a button, kept inside the window
func drawHint(screen *ebiten.Image, hint string, over image.Rectangle) {
	width := int(text.AdvanceAt(hint, len(hint), labelFont)) + 16
	left := over.Min.X + (over.Dx()-width)/2
	left = max(min(left, screen.Bounds().Dx()-width-6), 6)

	area := image.Rect(left, over.Min.Y-34, left+width, over.Min.Y-10)
	fillArea(screen, area, brightColor)
	drawCentered(screen, hint, labelFont, area, backgroundColor)
}

func fillArea(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	vector.FillRect(screen, float32(area.Min.X), float32(area.Min.Y), float32(area.Dx()), float32(area.Dy()), clr, false)
}

// middle returns the center of an area
func middle(area image.Rectangle) (x, y float32) {
	return float32(area.Min.X+area.Max.X) / 2, float32(area.Min.Y+area.Max.Y) / 2
}

func playIcon(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	x, y := middle(area)
	fillTriangle(screen, x-5, y-8, x-5, y+8, x+8, y, clr)
}

func pauseIcon(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	x, y := middle(area)
	vector.FillRect(screen, x-6, y-7, 4, 14, clr, false)
	vector.FillRect(screen, x+2, y-7, 4, 14, clr, false)
}

func restartIcon(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	x, y := middle(area)
	vector.FillRect(screen, x-8, y-7, 3, 14, clr, false)
	fillTriangle(screen, x+7, y-7, x+7, y+7, x-4, y, clr)
}

func fillTriangle(screen *ebiten.Image, x1, y1, x2, y2, x3, y3 float32, clr color.Color) {
	var path vector.Path
	path.MoveTo(x1, y1)
	path.LineTo(x2, y2)
	path.LineTo(x3, y3)
	path.Close()

	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(clr)
	vector.FillPath(screen, &path, nil, options)
}

// shorten cuts the middle out of a name that is too wide, so that the file
// format at the end stays visible
func shorten(name string, width float64, font text.Face) string {
	if text.AdvanceAt(name, len(name), font) <= width {
		return name
	}
	letters := []rune(name)
	for keep := len(letters) - 1; keep > 0; keep-- {
		end := keep / 2
		start := keep - end
		short := string(letters[:start]) + "..." + string(letters[len(letters)-end:])
		if text.AdvanceAt(short, len(short), font) <= width {
			return short
		}
	}
	return "..."
}

// formatTime writes seconds like "1:46"
func formatTime(seconds float64) string {
	whole := int(seconds)
	return fmt.Sprintf("%d:%02d", whole/60, whole%60)
}

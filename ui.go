package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	pillHeight = 48
	buttonSize = 36
	buttonGap  = 4
	groupGap   = 20
	fullRadius = 1000
)

// button is something to click. It shows an icon if it has one, or its label
type button struct {
	label string
	key   string // kb shortcut
	icon  *ebiten.Image
	badge string // tiny text inside the icon
	main  bool   // filled with the accent color
	area  image.Rectangle
	press func() error
}

func (b button) draw(screen *ebiten.Image, glow float64) {
	clr := inkColor
	if b.main {
		clr = inkOn(playedColor)
		// The main button grows a little.
		fillRound(screen, b.area.Inset(-int(glow*2+0.5)), playedColor)
	} else {
		fillRound(screen, b.area, fade(inkColor, uint8(glow*36)))
	}

	if b.icon == nil {
		drawCentered(screen, b.label, labelFont, b.area, clr)
		return
	}
	drawIcon(screen, b.icon, b.area, clr)
	if b.badge != "" {
		drawCentered(screen, b.badge, badgeFont, b.area, clr)
	}
}

// drawHint shows what a button does in a small label above it
func (b button) drawHint(screen *ebiten.Image) {
	hint := b.label + " (" + b.key + ")"
	width := int(text.AdvanceAt(hint, len(hint), labelFont)) + 24
	left := b.area.Min.X + (b.area.Dx()-width)/2
	left = max(min(left, screen.Bounds().Dx()-width-6), 6)

	area := image.Rect(left, b.area.Min.Y-42, left+width, b.area.Min.Y-14)
	fillRound(screen, area, backgroundColor)
	strokeRound(screen, area, fade(inkColor, 60))
	drawCentered(screen, hint, labelFont, area, inkColor)
}

type pill struct {
	area    image.Rectangle
	buttons []button
	lines   []int
}

func newPill(center image.Point, groups ...[]button) pill {
	width := groupGap * (len(groups) - 1)
	for _, group := range groups {
		width += len(group)*(buttonSize+buttonGap) - buttonGap
	}

	var p pill
	x := center.X - width/2
	top := center.Y - buttonSize/2
	p.area = image.Rect(x-10, center.Y-pillHeight/2, x+width+10, center.Y+pillHeight/2)
	for i, group := range groups {
		if i > 0 {
			p.lines = append(p.lines, x+groupGap/2)
			x += groupGap
		}
		for j, b := range group {
			if j > 0 {
				x += buttonGap
			}
			b.area = image.Rect(x, top, x+buttonSize, top+buttonSize)
			p.buttons = append(p.buttons, b)
			x += buttonSize
		}
	}
	return p
}

// only draw the bar
func (p pill) draw(screen *ebiten.Image) {
	fillRound(screen, p.area, fade(inkColor, 14))
	strokeRound(screen, p.area, fade(inkColor, 36))
	for _, x := range p.lines {
		line := image.Rect(x, p.area.Min.Y+14, x+1, p.area.Max.Y-14)
		fillRound(screen, line, fade(inkColor, 50))
	}
}

func roundPath(area image.Rectangle, radius float32) *vector.Path {
	left, top := float32(area.Min.X), float32(area.Min.Y)
	right, bottom := float32(area.Max.X), float32(area.Max.Y)
	radius = min(radius, (right-left)/2, (bottom-top)/2)

	path := &vector.Path{}
	path.MoveTo(left+radius, top)
	path.ArcTo(right, top, right, bottom, radius)
	path.ArcTo(right, bottom, left, bottom, radius)
	path.ArcTo(left, bottom, left, top, radius)
	path.ArcTo(left, top, right, top, radius)
	path.Close()
	return path
}

// drawPanel is the background of everything that opens above the controls
func drawPanel(screen *ebiten.Image, area image.Rectangle) {
	fillCard(screen, area, menuRadius, backgroundColor)
	fillCard(screen, area, menuRadius, fade(inkColor, 14))
	strokeCard(screen, area, menuRadius, fade(inkColor, 50))
}

func fillRound(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	fillCard(screen, area, fullRadius, clr)
}

func strokeRound(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	strokeCard(screen, area, fullRadius, clr)
}

func fillCard(screen *ebiten.Image, area image.Rectangle, radius float32, clr color.Color) {
	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(clr)
	vector.FillPath(screen, roundPath(area, radius), nil, options)
}

func strokeCard(screen *ebiten.Image, area image.Rectangle, radius float32, clr color.Color) {
	options := &vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(clr)
	vector.StrokePath(screen, roundPath(area, radius), &vector.StrokeOptions{Width: 1}, options)
}

func fillArea(screen *ebiten.Image, area image.Rectangle, clr color.Color) {
	vector.FillRect(screen, float32(area.Min.X), float32(area.Min.Y), float32(area.Dx()), float32(area.Dy()), clr, false)
}

// middle returns the center of an area.
func middle(area image.Rectangle) (x, y float32) {
	return float32(area.Min.X+area.Max.X) / 2, float32(area.Min.Y+area.Max.Y) / 2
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

var lookalikes = strings.NewReplacer("\u29f8", "/", "\u29f9", "\\")

func displayName(name string) string {
	return lookalikes.Replace(name)
}

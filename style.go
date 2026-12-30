package main

import (
	"bytes"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
)

var (
	backgroundColor = color.RGBA{13, 11, 18, 255}
	gridColor       = color.NRGBA{255, 255, 255, 18}
	labelColor      = color.NRGBA{255, 255, 255, 120}
	brightColor     = color.RGBA{255, 255, 255, 255}
	peakColor       = color.NRGBA{235, 215, 245, 150}
	playedColor     = color.RGBA{240, 105, 125, 255}
	unplayedColor   = color.RGBA{82, 48, 98, 255}
)

// heat goes from quiet to loud, in evenly spaced steps
var heat = []color.RGBA{
	{28, 16, 48, 255},
	{84, 28, 110, 255},
	{170, 45, 120, 255},
	{240, 95, 100, 255},
	{253, 170, 115, 255},
	{252, 240, 180, 255},
}

// heatAt returns the color for loudness
func heatAt(loudness float64) color.RGBA {
	pos := min(max(loudness, 0), 1) * float64(len(heat)-1)
	i := min(int(pos), len(heat)-2)
	blend := pos - float64(i)

	mix := func(from, to uint8) uint8 {
		return uint8(float64(from)*(1-blend) + float64(to)*blend)
	}
	from, to := heat[i], heat[i+1]
	return color.RGBA{mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), 255}
}

var labelFont = loadFont(13)

func loadFont(size float64) *text.GoTextFace {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		log.Fatal(err)
	}
	return &text.GoTextFace{Source: source, Size: size}
}

// writes text that starts at x or ends at x text.AlignEnd
func drawText(screen *ebiten.Image, message string, x, y float64, clr color.Color, align text.Align) {
	options := &text.DrawOptions{}
	options.GeoM.Translate(x, y)
	options.ColorScale.ScaleWithColor(clr)
	options.PrimaryAlign = align
	text.Draw(screen, message, labelFont, options)
}

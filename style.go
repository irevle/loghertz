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
	backgroundColor color.RGBA
	brightColor     color.RGBA
	playedColor     color.RGBA
	unplayedColor   color.RGBA
	gridColor       color.NRGBA
	labelColor      color.NRGBA
	peakColor       color.NRGBA

	heat []color.RGBA
)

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

package app

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// The icons are from lucide.dev. Their license is in the icons folder.
//
//go:embed icons/*.svg
var iconFiles embed.FS

var (
	restartIcon   = loadIcon("skip-back", 18, true)
	backIcon      = loadIcon("rotate-ccw", 22, false)
	forwardIcon   = loadIcon("rotate-cw", 22, false)
	playIcon      = loadIcon("play", 18, true)
	pauseIcon     = loadIcon("pause", 18, true)
	themeIcon     = loadIcon("palette", 18, false)
	openIcon      = loadIcon("folder-open", 18, false)
	plusIcon      = loadIcon("plus", 16, false)
	minusIcon     = loadIcon("minus", 16, false)
	soundIcon     = loadIcon("timer", 18, false)
	pencilIcon    = loadIcon("pencil", 14, false)
	backArrowIcon = loadIcon("chevron-left", 18, false)
	trashIcon     = loadIcon("trash", 16, false)
	resetIcon     = loadIcon("rotate-ccw", 14, false)
	viewsIcon     = loadIcon("eye", 18, false)
	checkIcon     = loadIcon("check", 14, false)
)

func loadIcon(name string, size int, filled bool) *ebiten.Image {
	data, err := iconFiles.ReadFile("icons/" + name + ".svg")
	if err != nil {
		log.Fatal(err)
	}
	data = bytes.ReplaceAll(data, []byte("currentColor"), []byte("#ffffff"))
	if filled {
		data = bytes.ReplaceAll(data, []byte(`fill="none"`), []byte(`fill="#ffffff"`))
	}

	svg, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	svg.SetTarget(0, 0, float64(size), float64(size))
	pic := image.NewRGBA(image.Rect(0, 0, size, size))
	scan := rasterx.NewScannerGV(size, size, pic, pic.Bounds())
	svg.Draw(rasterx.NewDasher(size, size, scan), 1)
	return ebiten.NewImageFromImage(pic)
}

func drawIcon(screen, icon *ebiten.Image, area image.Rectangle, clr color.Color) {
	size := icon.Bounds().Size()
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(float64(area.Min.X+(area.Dx()-size.X)/2), float64(area.Min.Y+(area.Dy()-size.Y)/2))
	options.ColorScale.ScaleWithColor(clr)
	screen.DrawImage(icon, options)
}

package main

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	menuWidth     = 236
	menuPadding   = 6
	menuRowHeight = 36
	menuRadius    = 14
)

type themeMenu struct {
	area image.Rectangle
	rows []image.Rectangle
}

func newThemeMenu(button image.Rectangle, count, windowWidth int) themeMenu {
	left := button.Min.X + (button.Dx()-menuWidth)/2
	left = max(min(left, windowWidth-menuWidth-8), 8)
	bottom := button.Min.Y - 16
	top := bottom - count*menuRowHeight - 2*menuPadding

	menu := themeMenu{area: image.Rect(left, top, left+menuWidth, bottom)}
	for i := range count {
		y := top + menuPadding + i*menuRowHeight
		menu.rows = append(menu.rows, image.Rect(left+menuPadding, y, left+menuWidth-menuPadding, y+menuRowHeight))
	}
	return menu
}

func (a *App) themeMenu() themeMenu {
	if a.song == nil || !a.menuOpen {
		return themeMenu{}
	}
	for _, b := range a.controls().buttons {
		if b.icon == themeIcon {
			return newThemeMenu(b.area, len(themes), a.width)
		}
	}
	return themeMenu{}
}

func (a *App) toggleMenu() error {
	a.menuOpen = !a.menuOpen
	return nil
}

func (a *App) updateMenu(clicked bool) (used bool) {
	if !a.menuOpen {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.menuOpen = false
		return false
	}

	mouse := image.Pt(ebiten.CursorPosition())
	menu := a.themeMenu()
	if !mouse.In(menu.area) {
		if clicked {
			a.menuOpen = false
		}
		return clicked
	}
	for i, row := range menu.rows {
		if mouse.In(row) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
			if clicked {
				a.setTheme(i)
			}
		}
	}
	return clicked
}

func (a *App) drawMenu(screen *ebiten.Image) {
	menu := a.themeMenu()
	if menu.area.Empty() {
		return
	}
	fillCard(screen, menu.area, menuRadius, backgroundColor)
	fillCard(screen, menu.area, menuRadius, fade(brightColor, 14))
	strokeCard(screen, menu.area, menuRadius, fade(brightColor, 50))

	mouse := image.Pt(ebiten.CursorPosition())
	for i, row := range menu.rows {
		if mouse.In(row) {
			fillCard(screen, row, menuRadius-menuPadding, fade(brightColor, 24))
		}

		clr := fade(brightColor, 170)
		if i == a.theme {
			clr = fade(brightColor, 255)
			vector.FillCircle(screen, float32(row.Min.X+14), float32(row.Min.Y+menuRowHeight/2), 3, playedColor, true)
		}
		drawText(screen, themes[i].Name, float64(row.Min.X+28), float64(row.Min.Y+7), clr, text.AlignStart)
		drawPreview(screen, themes[i], image.Rect(row.Max.X-112, row.Min.Y+11, row.Max.X-10, row.Max.Y-11))
	}
}

func drawPreview(screen *ebiten.Image, theme Theme, area image.Rectangle) {
	if bg, err := parseColor(theme.Background); err == nil {
		fillCard(screen, area.Inset(-3), 6, bg)
		strokeCard(screen, area.Inset(-3), 6, fade(brightColor, 40))
	}
	for i, step := range theme.Heat {
		clr, err := parseColor(step)
		if err != nil {
			continue
		}
		left := area.Min.X + i*area.Dx()/len(theme.Heat)
		right := area.Min.X + (i+1)*area.Dx()/len(theme.Heat)
		fillArea(screen, image.Rect(left, area.Min.Y, right, area.Max.Y), clr)
	}
}

package app

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	menuWidth     = 264
	menuPadding   = 6
	menuRowHeight = 36
	menuRadius    = 14
	menuMaxRows   = 7
	menuFooter    = menuRowHeight + menuPadding
	menuBarWidth  = 4
)

type themeMenu struct {
	area              image.Rectangle
	list              image.Rectangle
	rows              []image.Rectangle
	create            image.Rectangle
	bar               image.Rectangle
	scroll, maxScroll int
}

func (a *App) themeMenu() themeMenu {
	if a.song == nil || !a.menuOpen {
		return themeMenu{}
	}
	return newThemeMenu(a.buttonArea(themeIcon), len(themes), a.width, a.menuScroll)
}

// newThemeMenu places the panel above a button, kept inside the window
func newThemeMenu(button image.Rectangle, count, windowWidth, scroll int) themeMenu {
	left := button.Min.X + (button.Dx()-menuWidth)/2
	left = max(min(left, windowWidth-menuWidth-8), 8)
	bottom := button.Min.Y - 16

	// if there are too many rows, cut the last one in half, so it's clear
	// that the list goes on
	content := count * menuRowHeight
	space := bottom - titleHeight - 8 - menuFooter - 2*menuPadding
	fits := max(min(space/menuRowHeight, menuMaxRows), 1)
	height := content
	if count > fits {
		height = fits*menuRowHeight - menuRowHeight/2
	}

	inside := image.Rect(left+menuPadding, 0, left+menuWidth-menuPadding, 0)
	createTop := bottom - menuPadding - menuRowHeight
	listTop := bottom - menuPadding - menuFooter - height

	var menu themeMenu
	menu.area = image.Rect(left, listTop-menuPadding, left+menuWidth, bottom)
	menu.list = image.Rect(inside.Min.X, listTop, inside.Max.X, listTop+height)
	menu.create = image.Rect(inside.Min.X, createTop, inside.Max.X, createTop+menuRowHeight)
	menu.maxScroll = content - height
	menu.scroll = max(min(scroll, menu.maxScroll), 0)

	rowRight := inside.Max.X
	if menu.maxScroll > 0 {
		rowRight -= menuBarWidth + 6
		barHeight := max(height*height/content, 24)
		barTop := listTop + (height-barHeight)*menu.scroll/menu.maxScroll
		menu.bar = image.Rect(inside.Max.X-menuBarWidth, barTop, inside.Max.X, barTop+barHeight)
	}
	for i := range count {
		y := listTop + i*menuRowHeight - menu.scroll
		menu.rows = append(menu.rows, image.Rect(inside.Min.X, y, rowRight, y+menuRowHeight))
	}
	return menu
}

func (m themeMenu) scrollAt(y int) int {
	return (y - m.list.Min.Y) * m.maxScroll / (m.list.Dy() - m.bar.Dy())
}

func (a *App) buttonArea(icon *ebiten.Image) image.Rectangle {
	for _, b := range a.controls().buttons {
		if b.icon == icon {
			return b.area
		}
	}
	return image.Rectangle{}
}

func (a *App) panelArea() image.Rectangle {
	if a.viewsOpen {
		return a.viewsPanel().area
	}
	if a.sound.open {
		return a.soundPanel().area
	}
	if a.song != nil && a.menuOpen && a.edit.open {
		return a.editorPanel().area
	}
	return a.themeMenu().area
}

func (a *App) toggleMenu() error {
	a.closeEditor()
	a.closeSound()
	a.viewsOpen = false
	a.menuOpen = !a.menuOpen
	a.menuDragging = false
	a.centerMenu()
	return nil
}

func (a *App) centerMenu() {
	list := a.themeMenu().list
	a.menuScroll = a.theme*menuRowHeight + menuRowHeight/2 - list.Dy()/2
}

func (a *App) updateMenu(clicked bool) (used bool) {
	if !a.menuOpen {
		return false
	}
	if a.edit.open {
		return a.updateEditor(clicked)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.menuOpen = false
		a.menuDragging = false
		return false
	}

	mouse := image.Pt(ebiten.CursorPosition())
	menu := a.themeMenu()
	a.menuScroll = menu.scroll // now within limits

	if a.menuDragging {
		a.menuScroll = menu.scrollAt(mouse.Y - a.menuGrab)
		a.menuDragging = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		return clicked
	}
	if !mouse.In(menu.area) {
		if clicked {
			a.menuOpen = false
		}
		return clicked
	}

	_, wheel := ebiten.Wheel()
	a.menuScroll -= int(wheel * menuRowHeight)

	if mouse.In(menu.create) {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
		if clicked {
			a.newTheme()
		}
		return clicked
	}
	if !mouse.In(menu.list) {
		return clicked
	}
	for i, row := range menu.rows {
		if mouse.In(row) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
			if clicked && a.setTheme(i) && themes[i].custom && mouse.In(pencilArea(row)) {
				a.openEditor()
			}
			return clicked
		}
	}
	// Right of the rows is the scrollbar.
	if clicked && !menu.bar.Empty() {
		a.menuDragging = true
		a.menuGrab = menu.bar.Dy() / 2
		if mouse.Y >= menu.bar.Min.Y && mouse.Y < menu.bar.Max.Y {
			a.menuGrab = mouse.Y - menu.bar.Min.Y
		}
	}
	return clicked
}

func (a *App) drawMenu(screen *ebiten.Image) {
	menu := a.themeMenu()
	if menu.area.Empty() {
		return
	}
	if a.edit.open {
		a.drawEditor(screen)
		return
	}
	drawPanel(screen, menu.area)

	// Drawing on a part of the screen cuts off whatever sticks out of it.
	list := screen.SubImage(menu.list).(*ebiten.Image)
	mouse := image.Pt(ebiten.CursorPosition())
	for i, row := range menu.rows {
		if !row.Overlaps(menu.list) {
			continue
		}
		hovered := mouse.In(row) && mouse.In(menu.list) && !a.menuDragging
		drawThemeRow(list, themes[i], row, hovered, i == a.theme)
	}
	if !menu.bar.Empty() {
		alpha := uint8(60)
		if a.menuDragging || mouse.In(menu.bar.Inset(-4)) {
			alpha = 120
		}
		fillRound(screen, menu.bar, fade(inkColor, alpha))
	}

	line := image.Rect(menu.create.Min.X+8, menu.list.Max.Y+menuPadding/2, menu.create.Max.X-8, menu.list.Max.Y+menuPadding/2+1)
	fillArea(screen, line, fade(inkColor, 30))
	clr := fade(inkColor, 170)
	if mouse.In(menu.create) {
		clr = fade(inkColor, 255)
		fillCard(screen, menu.create, menuRadius-menuPadding, fade(inkColor, 24))
	}
	left := menu.create.Min.X
	drawIcon(screen, plusIcon, image.Rect(left+6, menu.create.Min.Y, left+22, menu.create.Max.Y), clr)
	drawText(screen, "New theme", float64(left+28), float64(menu.create.Min.Y+7), clr, text.AlignStart)
}

func pencilArea(row image.Rectangle) image.Rectangle {
	right := row.Max.X - 124
	return image.Rect(right-26, row.Min.Y+5, right, row.Max.Y-5)
}

func drawThemeRow(screen *ebiten.Image, theme Theme, row image.Rectangle, hovered, current bool) {
	if hovered {
		fillCard(screen, row, menuRadius-menuPadding, fade(inkColor, 24))
	}
	clr := fade(inkColor, 170)
	if current {
		clr = fade(inkColor, 255)
		vector.FillCircle(screen, float32(row.Min.X+14), float32(row.Min.Y+menuRowHeight/2), 3, playedColor, true)
	}

	nameRight := row.Max.X - 118
	if theme.custom && (hovered || current) {
		pencil := pencilArea(row)
		nameRight = pencil.Min.X - 2
		if image.Pt(ebiten.CursorPosition()).In(pencil) && hovered {
			fillCard(screen, pencil, 8, fade(inkColor, 40))
		}
		drawIcon(screen, pencilIcon, pencil, clr)
	}
	name := shorten(theme.Name, float64(nameRight-row.Min.X-28), labelFont)
	drawText(screen, name, float64(row.Min.X+28), float64(row.Min.Y+7), clr, text.AlignStart)
	drawPreview(screen, theme, image.Rect(row.Max.X-106, row.Min.Y+11, row.Max.X-10, row.Max.Y-11))
}
func drawPreview(screen *ebiten.Image, theme Theme, area image.Rectangle) {
	if bg, err := parseColor(theme.Background); err == nil {
		fillCard(screen, area.Inset(-3), 6, bg)
		strokeCard(screen, area.Inset(-3), 6, fade(inkColor, 40))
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

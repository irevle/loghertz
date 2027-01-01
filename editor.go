package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type dragTarget int

const (
	dragNothing dragTarget = iota
	dragSquare
	dragHue
)

// state of color editor
type editor struct {
	open      bool
	slot      int
	pick      hsv
	drag      dragTarget
	name      textBox
	asking    bool
	square    *ebiten.Image
	squareHue float64
}

func (t *Theme) slots() []*string {
	var slots []*string
	for i := range t.Heat {
		slots = append(slots, &t.Heat[i])
	}
	return append(slots, &t.Background, &t.Text, &t.Played, &t.Unplayed)
}

var slotLabels = []string{"Background", "Text", "Played", "Not played"}

type editorPanel struct {
	area     image.Rectangle
	back     image.Rectangle
	name     image.Rectangle
	trash    image.Rectangle
	cancel   image.Rectangle
	confirm  image.Rectangle
	swatches []image.Rectangle
	square   image.Rectangle
	hue      image.Rectangle
}

func newEditorPanel(button image.Rectangle, heatCount, windowWidth int) editorPanel {
	const (
		margin     = 14
		header     = 40
		heatLabel  = 22
		swatch     = 22
		lineHeight = 30
		hueHeight  = 12
	)
	left := button.Min.X + (button.Dx()-menuWidth)/2
	left = max(min(left, windowWidth-menuWidth-8), 8)
	bottom := button.Min.Y - 16

	// The color square shrinks when the window is small.
	fixed := header + heatLabel + swatch + 12 + 2*lineHeight + 6 + 10 + hueHeight + margin
	squareHeight := max(min(bottom-8-fixed, 120), 24)
	top := bottom - fixed - squareHeight

	var p editorPanel
	p.area = image.Rect(left, top, left+menuWidth, bottom)
	p.back = image.Rect(left+6, top+6, left+34, top+34)
	p.trash = image.Rect(p.area.Max.X-34, top+6, p.area.Max.X-6, top+34)
	p.name = image.Rect(p.back.Max.X+2, top+6, p.trash.Min.X-2, top+34)

	p.cancel = image.Rect(p.area.Max.X-68, top+6, p.area.Max.X-8, top+34)
	p.confirm = p.cancel.Sub(image.Pt(66, 0))
	x, right := left+margin, left+menuWidth-margin
	y := top + header + heatLabel
	for i := range heatCount {
		from := x + i*(right-x+4)/heatCount
		to := x + (i+1)*(right-x+4)/heatCount - 4
		p.swatches = append(p.swatches, image.Rect(from, y, to, y+swatch))
	}
	y += swatch + 12
	for i := range slotLabels {
		column, row := i%2, i/2
		from := image.Pt(x+column*(right-x)/2, y+row*lineHeight)
		p.swatches = append(p.swatches, image.Rectangle{from, from.Add(image.Pt(swatch, swatch))})
	}
	y += 2*lineHeight + 6
	p.square = image.Rect(x, y, right, y+squareHeight)
	y += squareHeight + 10
	p.hue = image.Rect(x, y, right, y+hueHeight)
	return p
}

func (a *App) editorPanel() editorPanel {
	return newEditorPanel(a.themeButton(), len(themes[a.theme].Heat), a.width)
}

// openEditor starts editing the current theme, which must be a custom one.
func (a *App) openEditor() {
	a.edit.open = true
	a.selectSlot(0)
}

// closeEditor goes back to the list, and saves if a color was still moving.
func (a *App) closeEditor() {
	if a.edit.drag != dragNothing {
		a.saveCustom()
	}
	if a.edit.name.active {
		a.finishRename()
	}
	a.edit.drag = dragNothing
	a.edit.asking = false
	a.edit.open = false
}

func (a *App) selectSlot(slot int) {
	a.edit.slot = slot
	clr, _ := parseColor(*themes[a.theme].slots()[slot])
	pick := toHSV(clr)
	if pick.saturation == 0 {
		pick.hue = a.edit.pick.hue // gray has no hue, so leave the slider alone
	}
	a.edit.pick = pick
}

// applyPick puts the picked color in the theme and shows it right away.
func (a *App) applyPick() {
	theme := &themes[a.theme]
	*theme.slots()[a.edit.slot] = formatColor(a.edit.pick.rgb())
	if err := useTheme(*theme); err != nil {
		a.show("Broken theme: " + err.Error())
	}
	a.view.gradient = nil
}

func (a *App) updateEditor(clicked bool) (used bool) {
	mouse := image.Pt(ebiten.CursorPosition())
	panel := a.editorPanel()
	if a.edit.asking {
		return a.updateQuestion(clicked, panel, mouse)
	}

	if a.edit.name.active {
		result, err := a.edit.name.update()
		if err != nil {
			a.show("Typing does not work: " + err.Error())
		}
		switch {
		case result == typingCanceled || err != nil:
			a.edit.name.close()
			return clicked
		case result == typingDone:
			a.finishRename()
			return clicked
		case clicked && !mouse.In(panel.name):
			a.finishRename() // and let the click do its job below
		}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.closeEditor()
		a.centerMenu()
		return clicked
	}

	if clicked {
		switch {
		case mouse.In(panel.back):
			a.closeEditor()
			a.centerMenu()
			return true
		case mouse.In(panel.trash):
			a.edit.asking = true
			return true
		case mouse.In(panel.name):
			if !a.edit.name.active {
				a.edit.name.open(themes[a.theme].Name, panel.name)
			}
		case mouse.In(panel.square):
			a.edit.drag = dragSquare
		case mouse.In(panel.hue.Inset(-4)):
			a.edit.drag = dragHue
		case !mouse.In(panel.area):
			a.closeEditor()
			a.menuOpen = false
			return true
		}
		for i, swatch := range panel.swatches {
			if mouse.In(swatch) {
				a.selectSlot(i)
			}
		}
	}

	if a.edit.drag != dragNothing {
		a.dragPick(panel, mouse)
	}
	for _, area := range append(panel.swatches, panel.back, panel.name, panel.trash) {
		if mouse.In(area) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
		}
	}
	return clicked
}

// updateQuestion waits for an answer to "Delete theme?"
func (a *App) updateQuestion(clicked bool, panel editorPanel, mouse image.Point) (used bool) {
	if mouse.In(panel.cancel) || mouse.In(panel.confirm) {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape), clicked && mouse.In(panel.cancel):
		a.edit.asking = false
	case clicked && mouse.In(panel.confirm):
		a.deleteTheme()
	case clicked && !mouse.In(panel.area):
		a.closeEditor()
		a.menuOpen = false
	}
	return clicked
}

// dragPick follows the mouse while it holds the square or the slider.
func (a *App) dragPick(panel editorPanel, mouse image.Point) {
	// part is how far a position is between two edges, from 0 to 1.
	part := func(position, from, to int) float64 {
		return min(max(float64(position-from)/float64(to-1-from), 0), 1)
	}
	switch a.edit.drag {
	case dragSquare:
		a.edit.pick.saturation = part(mouse.X, panel.square.Min.X, panel.square.Max.X)
		a.edit.pick.value = 1 - part(mouse.Y, panel.square.Min.Y, panel.square.Max.Y)
	case dragHue:
		a.edit.pick.hue = part(mouse.X, panel.hue.Min.X, panel.hue.Max.X)
	}
	a.applyPick()

	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		a.edit.drag = dragNothing
		a.saveCustom()
	}
}

func (a *App) drawEditor(screen *ebiten.Image) {
	panel := a.editorPanel()
	theme := themes[a.theme]
	fillCard(screen, panel.area, menuRadius, backgroundColor)
	fillCard(screen, panel.area, menuRadius, fade(inkColor, 14))
	strokeCard(screen, panel.area, menuRadius, fade(inkColor, 50))

	if a.edit.asking {
		drawQuestion(screen, panel)
	} else {
		a.drawHeader(screen, panel)
	}

	x := float64(panel.square.Min.X)
	faint := fade(inkColor, 150)
	drawText(screen, "Quiet", x, float64(panel.area.Min.Y+38), faint, text.AlignStart)
	drawText(screen, "Loud", float64(panel.square.Max.X), float64(panel.area.Min.Y+38), faint, text.AlignEnd)

	for i, slot := range theme.slots() {
		swatch := panel.swatches[i]
		clr, _ := parseColor(*slot)
		fillCard(screen, swatch, 6, clr)
		strokeCard(screen, swatch, 6, fade(inkColor, 60))
		if i == a.edit.slot {
			strokeCard(screen, swatch.Inset(-3), 8, inkColor)
		}
		if label := i - len(theme.Heat); label >= 0 {
			drawText(screen, slotLabels[label], float64(swatch.Max.X+8), float64(swatch.Min.Y), faint, text.AlignStart)
		}
	}
	a.drawPicker(screen, panel)
}

func (a *App) drawHeader(screen *ebiten.Image, panel editorPanel) {
	mouse := image.Pt(ebiten.CursorPosition())
	for _, area := range []image.Rectangle{panel.back, panel.name, panel.trash} {
		if mouse.In(area) {
			fillCard(screen, area, 8, fade(inkColor, 30))
		}
	}
	drawIcon(screen, backArrowIcon, panel.back, inkColor)
	drawIcon(screen, trashIcon, panel.trash, inkColor)

	if a.edit.name.active {
		a.edit.name.draw(screen)
		return
	}
	pencil := image.Rect(panel.name.Max.X-26, panel.name.Min.Y, panel.name.Max.X, panel.name.Max.Y)
	drawIcon(screen, pencilIcon, pencil, fade(inkColor, 150))
	name := shorten(themes[a.theme].Name, float64(panel.name.Dx()-36), labelFont)
	drawText(screen, name, float64(panel.name.Min.X+8), float64(panel.name.Min.Y+3), inkColor, text.AlignStart)
}

func drawQuestion(screen *ebiten.Image, panel editorPanel) {
	drawText(screen, "Delete theme?", float64(panel.square.Min.X), float64(panel.confirm.Min.Y+3), inkColor, text.AlignStart)

	mouse := image.Pt(ebiten.CursorPosition())
	red := color.RGBA{215, 55, 60, 255}
	if mouse.In(panel.confirm) {
		red = color.RGBA{235, 80, 85, 255}
	}
	fillCard(screen, panel.confirm, 8, red)
	drawCentered(screen, "Delete", labelFont, panel.confirm, color.RGBA{255, 255, 255, 255})

	alpha := uint8(24)
	if mouse.In(panel.cancel) {
		alpha = 50
	}
	fillCard(screen, panel.cancel, 8, fade(inkColor, alpha))
	drawCentered(screen, "Cancel", labelFont, panel.cancel, inkColor)
}

func (a *App) drawPicker(screen *ebiten.Image, panel editorPanel) {
	edit := &a.edit
	if edit.square == nil || edit.squareHue != edit.pick.hue {
		if edit.square == nil {
			edit.square = ebiten.NewImage(squarePixels, squarePixels)
		}
		edit.square.WritePixels(squareColors(edit.pick.hue).Pix)
		edit.squareHue = edit.pick.hue
	}
	drawStretched(screen, edit.square, panel.square)
	strokeCard(screen, panel.square, 0, fade(inkColor, 60))
	drawStretched(screen, hueStrip, panel.hue)
	strokeCard(screen, panel.hue, 0, fade(inkColor, 60))

	pick := edit.pick
	x := float32(panel.square.Min.X) + float32(pick.saturation)*float32(panel.square.Dx())
	y := float32(panel.square.Max.Y) - float32(pick.value)*float32(panel.square.Dy())
	drawKnob(screen, x, y, pick.rgb())
	x = float32(panel.hue.Min.X) + float32(pick.hue)*float32(panel.hue.Dx())
	_, y = middle(panel.hue)
	drawKnob(screen, x, y, hsv{pick.hue, 1, 1}.rgb())
}

// round handle that shows what is picked
func drawKnob(screen *ebiten.Image, x, y float32, clr color.RGBA) {
	vector.FillCircle(screen, x, y, 9, color.RGBA{0, 0, 0, 255}, true)
	vector.FillCircle(screen, x, y, 8, color.RGBA{255, 255, 255, 255}, true)
	vector.FillCircle(screen, x, y, 6, clr, true)
}

func drawStretched(screen, picture *ebiten.Image, area image.Rectangle) {
	size := picture.Bounds().Size()
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	options.GeoM.Scale(float64(area.Dx())/float64(size.X), float64(area.Dy())/float64(size.Y))
	options.GeoM.Translate(float64(area.Min.X), float64(area.Min.Y))
	screen.DrawImage(picture, options)
}

// squarePixels is how detailed the color square is before it gets stretched
const squarePixels = 64

// squareColors goes from gray to colorful, and from black at the bottom to
// bright at the top
func squareColors(hue float64) *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, squarePixels, squarePixels))
	for y := range squarePixels {
		for x := range squarePixels {
			saturation := float64(x) / (squarePixels - 1)
			value := 1 - float64(y)/(squarePixels-1)
			picture.SetRGBA(x, y, hsv{hue, saturation, value}.rgb())
		}
	}
	return picture
}

// hueStrip is every hue in a row, for the slider
var hueStrip = func() *ebiten.Image {
	const width = 256
	picture := image.NewRGBA(image.Rect(0, 0, width, 1))
	for x := range width {
		picture.SetRGBA(x, 0, hsv{float64(x) / (width - 1), 1, 1}.rgb())
	}
	return ebiten.NewImageFromImage(picture)
}()

package app

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	viewRowHeight  = 34
	viewsWidth     = 190
	seekLineHeight = 20 // replaces the waveform while that's hidden
)

// view is one row in the checklist
type view struct {
	name   string
	hidden *bool
}

func (a *App) views() []view {
	return []view{
		{"Spectrum", &a.settings.HideSpectrum},
		{"Oscilloscope", &a.settings.HideScope},
		{"Waveform", &a.settings.HideWaveform},
	}
}

// splitAreas shares the space between the title and the controls among the views that are showing
func splitAreas(s settings, width, height int) (spectrumArea, scopeArea, waveArea image.Rectangle) {
	top := titleHeight
	bottom := max(height-controlsHeight, top)
	if s.HideWaveform {
		waveArea = image.Rect(0, max(bottom-seekLineHeight, top), width, bottom)
		bottom = waveArea.Min.Y
	}

	total := 0
	areas := []struct {
		area   *image.Rectangle
		hidden bool
		share  int
	}{
		{&spectrumArea, s.HideSpectrum, 2},
		{&scopeArea, s.HideScope, 1},
		{&waveArea, s.HideWaveform, 1},
	}
	for _, v := range areas {
		if !v.hidden {
			total += v.share
		}
	}
	used := 0
	for _, v := range areas {
		if v.hidden {
			continue
		}
		from := top + (bottom-top)*used/total
		used += v.share
		*v.area = image.Rect(0, from, width, top+(bottom-top)*used/total)
	}
	return spectrumArea, scopeArea, waveArea
}

// the thin line to drag while the waveform is hidden
func drawSeekLine(screen *ebiten.Image, area image.Rectangle, progress float64) {
	_, y := middle(area)
	left, right := float32(area.Min.X), float32(area.Max.X)
	x := left + float32(progress)*(right-left)
	vector.StrokeLine(screen, left, y, right, y, 3, unplayedColor, false)
	vector.StrokeLine(screen, left, y, x, y, 3, playedColor, false)
	vector.FillCircle(screen, min(max(x, left+6), right-6), y, 6, brightColor, true)
}

type viewsPanel struct {
	area image.Rectangle
	rows []image.Rectangle
}

// places the panel above a button, kept inside the window
func newViewsPanel(button image.Rectangle, count, windowWidth int) viewsPanel {
	left := button.Min.X + (button.Dx()-viewsWidth)/2
	left = max(min(left, windowWidth-viewsWidth-8), 8)
	bottom := button.Min.Y - 16
	top := bottom - count*viewRowHeight - 2*menuPadding

	panel := viewsPanel{area: image.Rect(left, top, left+viewsWidth, bottom)}
	for i := range count {
		y := top + menuPadding + i*viewRowHeight
		panel.rows = append(panel.rows, image.Rect(left+menuPadding, y, left+viewsWidth-menuPadding, y+viewRowHeight))
	}
	return panel
}

func (a *App) viewsPanel() viewsPanel {
	return newViewsPanel(a.buttonArea(viewsIcon), len(a.views()), a.width)
}

func (a *App) toggleViews() error {
	a.closeEditor()
	a.closeSound()
	a.menuOpen = false
	a.viewsOpen = !a.viewsOpen
	return nil
}

func (a *App) updateViews(clicked bool) (used bool) {
	if !a.viewsOpen {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.viewsOpen = false
		return clicked
	}

	mouse := image.Pt(ebiten.CursorPosition())
	panel := a.viewsPanel()
	for i, v := range a.views() {
		if !mouse.In(panel.rows[i]) {
			continue
		}
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
		if clicked {
			*v.hidden = !*v.hidden
			if err := a.settings.save(); err != nil {
				a.show("Could not save the views: " + err.Error())
			}
		}
	}
	if clicked && !mouse.In(panel.area) {
		a.viewsOpen = false
	}
	return clicked
}

func (a *App) drawViews(screen *ebiten.Image) {
	if !a.viewsOpen {
		return
	}
	mouse := image.Pt(ebiten.CursorPosition())
	panel := a.viewsPanel()
	drawPanel(screen, panel.area)
	for i, v := range a.views() {
		row := panel.rows[i]
		if mouse.In(row) {
			fillCard(screen, row, 8, fade(inkColor, 30))
		}

		box := image.Rect(row.Min.X+8, row.Min.Y+8, row.Min.X+26, row.Min.Y+26)
		if *v.hidden {
			strokeCard(screen, box, 5, fade(inkColor, 110))
		} else {
			fillCard(screen, box, 5, playedColor)
			drawIcon(screen, checkIcon, box, inkOn(playedColor))
		}
		drawText(screen, v.name, float64(box.Max.X+10), float64(row.Min.Y+8), inkColor, text.AlignStart)
	}
}

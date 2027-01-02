package app

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	delayStep   = 10
	sliderLimit = 500
)

type soundSettings struct {
	open     bool
	dragging bool
	box      textBox
}

type soundPanel struct {
	area, reset, box, minus, plus, track image.Rectangle
}

func (a *App) soundPanel() soundPanel {
	return newSoundPanel(a.buttonArea(soundIcon), a.width)
}

func newSoundPanel(button image.Rectangle, windowWidth int) soundPanel {
	left := button.Min.X + (button.Dx()-menuWidth)/2
	left = max(min(left, windowWidth-menuWidth-8), 8)
	right := left + menuWidth
	bottom := button.Min.Y - 16
	top := bottom - 84

	return soundPanel{
		area:  image.Rect(left, top, right, bottom),
		reset: image.Rect(right-132, top+10, right-104, top+38),
		box:   image.Rect(right-100, top+10, right-10, top+38),
		minus: image.Rect(left+8, top+46, left+36, top+74),
		plus:  image.Rect(right-36, top+46, right-8, top+74),
		track: image.Rect(left+48, top+58, right-48, top+62),
	}
}

func (p soundPanel) delayAt(x int) int {
	part := float64(x-p.track.Min.X) / float64(p.track.Dx())
	part = min(max(part, 0), 1)
	return int(math.Round((part*2-1)*sliderLimit/delayStep)) * delayStep
}

func (p soundPanel) knobX(delay int) int {
	delay = min(max(delay, -sliderLimit), sliderLimit)
	part := float64(delay+sliderLimit) / (2 * sliderLimit)
	return p.track.Min.X + int(math.Round(part*float64(p.track.Dx())))
}

func (a *App) toggleSound() error {
	if a.sound.open {
		a.closeSound()
		return nil
	}
	a.closeEditor()
	a.menuOpen = false
	a.viewsOpen = false
	a.sound.open = true
	return nil
}

func (a *App) closeSound() {
	if a.sound.box.active {
		a.finishDelay()
	}
	if a.sound.dragging {
		a.saveDelay()
	}
	a.sound.dragging = false
	a.sound.open = false
}

func (a *App) finishDelay() {
	delay, err := strconv.Atoi(a.sound.box.close())
	if err != nil {
		a.show("The delay has to be a number, like 200")
		return
	}
	a.setDelay(delay)
	a.saveDelay()
}

func (a *App) setDelay(delay int) {
	a.settings.SoundDelay = min(max(delay, -maxDelay), maxDelay)
}

func (a *App) saveDelay() {
	if err := a.settings.save(); err != nil {
		a.show("Could not save the delay: " + err.Error())
	}
}

func (a *App) updateSound(clicked bool) (used bool) {
	if !a.sound.open {
		return false
	}
	mouse := image.Pt(ebiten.CursorPosition())
	panel := a.soundPanel()
	canReset := a.settings.SoundDelay != 0

	if a.sound.dragging {
		a.setDelay(panel.delayAt(mouse.X))
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			a.sound.dragging = false
			a.saveDelay()
		}
		return clicked
	}

	if a.sound.box.active {
		result, err := a.sound.box.update()
		if err != nil {
			a.show("Typing does not work: " + err.Error())
		}
		switch {
		case result == typingCanceled || err != nil:
			a.sound.box.close()
			return clicked
		case result == typingDone:
			a.finishDelay()
			return clicked
		case clicked && !mouse.In(panel.box):
			a.finishDelay()
		}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.closeSound()
		return clicked
	}

	slider := panel.track.Inset(-10)
	for _, area := range []image.Rectangle{panel.box, panel.minus, panel.plus, slider} {
		if mouse.In(area) {
			ebiten.SetCursorShape(ebiten.CursorShapePointer)
		}
	}
	if canReset && mouse.In(panel.reset) {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	}
	if !clicked {
		return false
	}
	switch {
	case !mouse.In(panel.area):
		a.closeSound()
	case canReset && mouse.In(panel.reset):
		a.setDelay(0)
		a.saveDelay()
	case mouse.In(panel.box):
		if !a.sound.box.active {
			a.sound.box.allowed = "-0123456789"
			a.sound.box.open(strconv.Itoa(a.settings.SoundDelay), panel.box)
		}
	case mouse.In(panel.minus):
		a.setDelay(a.settings.SoundDelay - delayStep)
		a.saveDelay()
	case mouse.In(panel.plus):
		a.setDelay(a.settings.SoundDelay + delayStep)
		a.saveDelay()
	case mouse.In(slider):
		a.sound.dragging = true
	}
	return true
}

func (a *App) drawSound(screen *ebiten.Image) {
	if !a.sound.open {
		return
	}
	panel := a.soundPanel()
	mouse := image.Pt(ebiten.CursorPosition())
	drawPanel(screen, panel.area)

	left := float64(panel.area.Min.X + 14)
	drawText(screen, "Visual offset", left, float64(panel.box.Min.Y+3), inkColor, text.AlignStart)

	if a.sound.box.active {
		a.sound.box.draw(screen)
	} else {
		alpha := uint8(20)
		if mouse.In(panel.box) {
			alpha = 40
		}
		fillCard(screen, panel.box, 8, fade(inkColor, alpha))
		drawCentered(screen, fmt.Sprintf("%d ms", a.settings.SoundDelay), labelFont, panel.box, inkColor)
	}

	for _, area := range []image.Rectangle{panel.minus, panel.plus} {
		if mouse.In(area) {
			fillCard(screen, area, 8, fade(inkColor, 30))
		}
	}
	if a.settings.SoundDelay != 0 {
		if mouse.In(panel.reset) {
			fillCard(screen, panel.reset, 8, fade(inkColor, 30))
		}
		drawIcon(screen, resetIcon, panel.reset, fade(inkColor, 150))
	}
	drawIcon(screen, minusIcon, panel.minus, inkColor)
	drawIcon(screen, plusIcon, panel.plus, inkColor)

	// The small mark in the middle is 0.
	zero := panel.knobX(0)
	fillArea(screen, image.Rect(zero, panel.track.Min.Y-5, zero+1, panel.track.Max.Y+5), fade(inkColor, 90))
	fillRound(screen, panel.track, fade(inkColor, 50))
	_, y := middle(panel.track)
	vector.FillCircle(screen, float32(panel.knobX(a.settings.SoundDelay)), y, 7, playedColor, true)
}

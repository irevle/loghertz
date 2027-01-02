package app

import (
	"image"
	"log"
	"os"
	"runtime/debug"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/irevle/loghertz/internal/spectrum"
)

const (
	titleHeight    = 32
	controlsHeight = 64
)

type App struct {
	context *audio.Context

	song     *song
	player   *audio.Player
	analyzer *spectrum.Analyzer

	picking <-chan pickResult
	loading <-chan loadResult // nil when nothing is loading
	message string            // shown in the middle of the window

	settings settings
	lag      float64

	theme        int
	menuOpen     bool
	menuScroll   int
	menuDragging bool
	menuGrab     int
	edit         editor
	sound        soundSettings
	notice       string
	noticeTicks  int

	view     spectrumView
	scope    scope
	waveform *ebiten.Image

	changed   bool        // there is something new to draw
	drawnSize image.Point // the window size in the last picture

	width, height int
	glow          map[string]float64

	dragging bool
	dragAt   float64
}

// splits the space between the title and the controls: spectrum on top, then
// the oscilloscope, and the waveform strip below
func (a *App) areas() (spectrumArea, scopeArea, waveArea image.Rectangle) {
	top := titleHeight
	bottom := max(a.height-controlsHeight, top)
	scopeTop := top + (bottom-top)/2
	waveTop := top + (bottom-top)*3/4
	return image.Rect(0, top, a.width, scopeTop),
		image.Rect(0, scopeTop, a.width, waveTop),
		image.Rect(0, waveTop, a.width, bottom)
}

// bar at bottom
func (a *App) controls() pill {
	play := button{label: "Play", key: "Space", icon: playIcon, main: true, press: a.togglePlay}
	if a.player.IsPlaying() {
		play.label, play.icon = "Pause", pauseIcon
	}
	return newPill(
		image.Pt(a.width/2, a.height-controlsHeight/2),
		[]button{
			{label: "Restart", key: "R", icon: restartIcon, press: a.restart},
			{label: "Back 5 seconds", key: "Left", icon: backIcon, badge: "5", press: a.skipBack},
			play,
			{label: "Forward 5 seconds", key: "Right", icon: forwardIcon, badge: "5", press: a.skipForward},
		},
		[]button{
			{label: "Themes", key: "T for next", icon: themeIcon, press: a.toggleMenu},
			{label: "Visual offset", key: "D", icon: soundIcon, press: a.toggleSound},
			{label: "Open a song", key: "O", icon: openIcon, press: a.pick},
		},
	)
}

// buttons lists everything that can be clicked right now.
func (a *App) buttons() []button {
	if a.song != nil {
		return a.controls().buttons
	}
	if a.loading != nil {
		return nil
	}
	center, top := a.width/2, a.height/2-10
	return []button{{
		label: "Open a song",
		key:   "O",
		main:  true,
		area:  image.Rect(center-80, top, center+80, top+40),
		press: a.pick,
	}}
}

func (a *App) Update() error {
	a.changed = true
	a.noticeTicks = max(a.noticeTicks-1, 0)
	a.updatePicking()
	a.updateLoading()

	if err := a.updateKeys(); err != nil {
		return err
	}
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	used, err := a.updateButtons(clicked)
	if err != nil {
		return err
	}
	if a.song == nil {
		return nil
	}
	if a.updateMenu(clicked && !used) || a.updateSound(clicked && !used) {
		used = true
	}
	// A click that hit a button must not also move the song
	if err := a.updateDrag(clicked && !used); err != nil {
		return err
	}

	tick := 1 / float64(ebiten.TPS())
	a.lag = nextLag(a.lag, float64(a.settings.SoundDelay)/1000, tick, a.player.IsPlaying())
	spectrumArea, _, _ := a.areas()
	left, right := a.song.audio.Left, a.song.audio.Right
	center := int(a.progress() * float64(len(left)))
	bins := a.analyzer.Measure(left, right, center)
	columns := spectrum.Smooth(a.analyzer.Columns(bins, spectrumArea.Dx()))
	a.view.update(columns, tick)
	return nil
}

// updateKeys handles the keyboard shortcuts.
func (a *App) updateKeys() error {
	if a.edit.name.active || a.sound.box.active {
		return nil // the keys are for typing a name
	}
	shortcuts := map[ebiten.Key]func() error{
		ebiten.KeyO: a.pick,
		ebiten.KeyT: a.nextTheme,
	}
	if a.song != nil {
		shortcuts[ebiten.KeySpace] = a.togglePlay
		shortcuts[ebiten.KeyD] = a.toggleSound
		shortcuts[ebiten.KeyR] = a.restart
		shortcuts[ebiten.KeyArrowLeft] = a.skipBack
		shortcuts[ebiten.KeyArrowRight] = a.skipForward
	}
	for key, action := range shortcuts {
		if inpututil.IsKeyJustPressed(key) {
			if err := action(); err != nil {
				return err
			}
		}
	}
	return nil
}

// updateButtons light up the button under the mouse and presses it. It reports whether the
// click was used.
func (a *App) updateButtons(clicked bool) (used bool, err error) {
	mouse := image.Pt(ebiten.CursorPosition())
	step := 8 / float64(ebiten.TPS())

	var hovered *button
	for _, b := range a.buttons() {
		if mouse.In(b.area) {
			hovered = &b
			a.glow[b.key] = min(a.glow[b.key]+step, 1)
		} else {
			a.glow[b.key] = max(a.glow[b.key]-step, 0)
		}
	}
	if hovered == nil {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
		return false, nil
	}
	ebiten.SetCursorShape(ebiten.CursorShapePointer)
	if clicked {
		return true, hovered.press()
	}
	return false, nil
}

// show puts a short message on screen for a few seconds
func (a *App) show(notice string) {
	a.notice = notice
	a.noticeTicks = 4 * ebiten.TPS()
}

func (a *App) Draw(screen *ebiten.Image) {
	// fast screens ask for more frames than there are updates
	size := screen.Bounds().Size()
	if !a.changed && size == a.drawnSize {
		return
	}
	a.changed, a.drawnSize = false, size
	screen.Fill(backgroundColor)
	if a.song != nil {
		a.drawSong(screen)
	} else {
		a.drawStart(screen)
	}
	a.drawButtons(screen)

	center := float64(a.width) / 2
	drawText(screen, a.message, center, float64(a.height)/3, brightColor, text.AlignCenter)
	if a.noticeTicks > 0 {
		drawText(screen, a.notice, center, titleHeight+32, brightColor, text.AlignCenter)
	}
	a.drawMenu(screen)
	a.drawSound(screen)
}

func (a *App) drawButtons(screen *ebiten.Image) {
	mouse := image.Pt(ebiten.CursorPosition())
	for _, b := range a.buttons() {
		b.draw(screen, a.glow[b.key])
		if mouse.In(b.area) && b.icon != nil && a.glow[b.key] == 1 && a.panelArea().Empty() {
			b.drawHint(screen)
		}
	}
}

// drawStart is what you see before the first song
func (a *App) drawStart(screen *ebiten.Image) {
	half := a.height / 2
	if a.loading == nil {
		drawCentered(screen, "Loghertz", titleFont, image.Rect(0, half-110, a.width, half-30), brightColor)
		drawText(screen, "or drop one here (WAV, FLAC or MP3)", float64(a.width)/2, float64(half+46), labelColor, text.AlignCenter)
	}
}

func (a *App) drawSong(screen *ebiten.Image) {
	titleArea := image.Rect(0, 0, a.width, titleHeight)
	title := shorten(a.song.name, float64(a.width)-24, labelFont)
	drawCentered(screen, title, labelFont, titleArea, brightColor)

	spectrumArea, scopeArea, waveArea := a.areas()
	a.view.draw(screen, spectrumArea)
	if !image.Pt(ebiten.CursorPosition()).In(a.panelArea()) {
		a.view.drawHover(screen, spectrumArea)
	}

	center := int(a.progress() * float64(len(a.song.audio.Left)))
	a.scope.draw(screen, scopeArea, a.song.audio, center)

	if !waveArea.Empty() {
		if a.waveform == nil || a.waveform.Bounds().Size() != waveArea.Size() {
			peaks := findPeaks(a.song.audio.Left, a.song.audio.Right, waveArea.Dx())
			a.waveform = makeWaveform(waveArea.Size(), peaks)
		}
		drawWaveform(screen, waveArea, a.waveform, a.progress())
	}

	controls := a.controls()
	controls.draw(screen)

	total := a.song.audio.Seconds()
	clock := formatTime(a.progress()*total) + " / " + formatTime(total)
	if 14+text.AdvanceAt(clock, len(clock), labelFont) < float64(controls.area.Min.X) {
		drawText(screen, clock, 14, float64(a.height)-controlsHeight/2-8, labelColor, text.AlignStart)
	}
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	a.width, a.height = outsideWidth, outsideHeight
	return outsideWidth, outsideHeight
}

func Run() {
	var custom []Theme
	path, loadErr := configPath("themes.json")
	if loadErr == nil {
		custom, loadErr = loadThemes(path)
	}
	themes = append(themes, custom...)
	saved := loadSettings()
	theme := findTheme(saved.Theme)
	if err := useTheme(themes[theme]); err != nil {
		theme, loadErr = 0, err
		if err := useTheme(themes[0]); err != nil {
			log.Fatal(err)
		}
	}

	app := &App{
		theme:    theme,
		settings: saved,
		context:  audio.NewContext(playbackRate),
		glow:     map[string]float64{},
	}
	if loadErr != nil {
		app.show("Theme problem: " + loadErr.Error())
	}
	if len(os.Args) > 1 {
		app.open(os.Args[1])
	}

	debug.SetGCPercent(20)
	ebiten.SetWindowTitle("Loghertz")
	ebiten.SetScreenClearedEveryFrame(false) // draw skip frames and needs the last picture
	ebiten.SetWindowSize(960, 540)
	ebiten.SetWindowSizeLimits(480, 320, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}

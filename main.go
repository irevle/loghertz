package main

import (
	"image"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/irevle/loghertz/internal/spectrum"
)

const (
	titleHeight    = 32
	controlsHeight = 64
	skipSeconds    = 5
)

type App struct {
	context *audio.Context

	song     *song
	player   *audio.Player
	analyzer *spectrum.Analyzer

	picking <-chan pickResult
	loading <-chan loadResult // nil when nothing is loading
	message string            // shown in the middle of the window

	theme        int
	menuOpen     bool
	menuScroll   int
	menuDragging bool
	menuGrab     int
	edit         editor
	notice       string
	noticeTicks  int

	view  spectrumView
	peaks []peak

	width, height int
	glow          map[string]float64

	dragging bool
	dragAt   float64
}

// splits the space between the title and the controls: spectrum on top and
// waveform strip below
func (a *App) areas() (spectrumArea, waveArea image.Rectangle) {
	top := titleHeight
	bottom := max(a.height-controlsHeight, top)
	split := top + (bottom-top)*3/4
	return image.Rect(0, top, a.width, split), image.Rect(0, split, a.width, bottom)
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

// how far into the song the white line is, from 0 to 1
func (a *App) progress() float64 {
	if a.dragging {
		return a.dragAt
	}
	return min(a.player.Position().Seconds()/a.song.audio.Seconds(), 1)
}

func (a *App) open(path string) {
	name, loading := loadPath(path)
	a.loading = loading
	a.message = "Loading " + displayName(name) + "..."
}

func (a *App) Update() error {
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
	if a.updateMenu(clicked && !used) {
		used = true
	}
	// A click that hit a button must not also move the song
	if err := a.updateDrag(clicked && !used); err != nil {
		return err
	}

	spectrumArea, _ := a.areas()
	left, right := a.song.audio.Left, a.song.audio.Right
	center := int(a.progress() * float64(len(left)))
	bins := a.analyzer.Measure(left, right, center)
	columns := spectrum.Smooth(a.analyzer.Columns(bins, spectrumArea.Dx()))
	a.view.update(columns, 1/float64(ebiten.TPS()))
	return nil
}

// updateKeys handles the keyboard shortcuts.
func (a *App) updateKeys() error {
	if a.edit.name.active {
		return nil // the keys are for typing a name
	}
	shortcuts := map[ebiten.Key]func() error{
		ebiten.KeyO: a.pick,
		ebiten.KeyT: a.nextTheme,
	}
	if a.song != nil {
		shortcuts[ebiten.KeySpace] = a.togglePlay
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

func (a *App) togglePlay() error {
	if a.player.IsPlaying() {
		a.player.Pause()
		return nil
	}
	// at the end of the song there is nothing left to play, start over
	if a.atEnd() {
		return a.restart()
	}
	a.player.Play()
	return nil
}

func (a *App) restart() error {
	ended := a.atEnd()
	if err := a.player.Rewind(); err != nil {
		return err
	}
	if ended {
		a.player.Play()
	}
	return nil
}

func (a *App) atEnd() bool {
	return a.song.audio.Seconds()-a.player.Position().Seconds() < 0.05
}

func (a *App) skipBack() error    { return a.skip(-skipSeconds) }
func (a *App) skipForward() error { return a.skip(skipSeconds) }

func (a *App) skip(seconds float64) error {
	target := a.player.Position().Seconds() + seconds
	target = min(max(target, 0), a.song.audio.Seconds())
	return a.player.SetPosition(time.Duration(target * float64(time.Second)))
}

// pick shows the open dialog, unless it is already open
func (a *App) pick() error {
	if a.picking == nil {
		a.picking = pickFile()
	}
	return nil
}

func (a *App) nextTheme() error {
	for step := 1; step <= len(themes); step++ {
		if a.setTheme((a.theme + step) % len(themes)) {
			break
		}
	}
	a.centerMenu()
	return nil
}

func (a *App) setTheme(position int) bool {
	a.closeEditor()
	theme := themes[position]
	if err := useTheme(theme); err != nil {
		a.show("Broken theme: " + err.Error())
		return false
	}
	a.theme = position
	a.view.gradient = nil
	a.show("Theme : " + theme.Name)

	a.rememberTheme()
	return true
}

// rememberTheme saves which theme to start with next time
func (a *App) rememberTheme() {
	if err := (settings{Theme: themes[a.theme].Name}).save(); err != nil {
		a.show("Could not save the theme: " + err.Error())
	}
}

// updatePicking picks up the file chosen in the open dialog
func (a *App) updatePicking() {
	select {
	case result := <-a.picking:
		a.picking = nil
		if result.err != nil {
			a.show("Could not show the open dialog: " + result.err.Error())
		} else if result.path != "" {
			a.open(result.path)
		}
	default:
		// The dialog is still open, or was never opened.
	}
}

// updateLoading starts loading dropped files and picks up finished ones
func (a *App) updateLoading() {
	if files := ebiten.DroppedFiles(); files != nil {
		name, loading, err := loadDropped(files)
		if err != nil {
			a.show(err.Error())
		} else {
			a.loading = loading
			a.message = "Loading " + displayName(name) + "..."
		}
	}

	select {
	case result := <-a.loading:
		a.loading = nil
		a.message = ""
		err := result.err
		if err == nil {
			err = a.play(result.song)
		}
		if err != nil {
			a.show("Could not open it: " + err.Error())
		}
	default:
		// Still loading, or nothing to load
	}
}

// play switches to a newly loaded song
func (a *App) play(s *song) error {
	player, err := s.newPlayer(a.context)
	if err != nil {
		return err
	}
	if a.player != nil {
		a.player.PauseAndStopReading()
	}

	a.song = s
	a.player = player
	a.analyzer = spectrum.New(s.audio.SampleRate)
	a.view = spectrumView{}
	a.peaks = nil
	a.dragging = false
	ebiten.SetWindowTitle(s.name + " - Loghertz")
	player.Play()
	return nil
}

// show puts a short message on screen for a few seconds
func (a *App) show(notice string) {
	a.notice = notice
	a.noticeTicks = 4 * ebiten.TPS()
}

// updateDrag moves the white line while dragging and seeks once on release
func (a *App) updateDrag(clicked bool) error {
	_, waveArea := a.areas()
	mouse := image.Pt(ebiten.CursorPosition())

	if clicked && mouse.In(waveArea) {
		a.dragging = true
	}
	if !a.dragging {
		return nil
	}

	a.dragAt = min(max(float64(mouse.X)/float64(a.width), 0), 1)
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return nil
	}
	a.dragging = false
	return a.player.SetPosition(time.Duration(a.dragAt * a.song.audio.Seconds() * float64(time.Second)))
}

func (a *App) Draw(screen *ebiten.Image) {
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
}

func (a *App) drawButtons(screen *ebiten.Image) {
	mouse := image.Pt(ebiten.CursorPosition())
	for _, b := range a.buttons() {
		b.draw(screen, a.glow[b.key])
		if mouse.In(b.area) && b.icon != nil && a.glow[b.key] == 1 && !a.menuOpen {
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

	spectrumArea, waveArea := a.areas()
	a.view.draw(screen, spectrumArea)
	if !image.Pt(ebiten.CursorPosition()).In(a.panelArea()) {
		a.view.drawHover(screen, spectrumArea)
	}

	if len(a.peaks) != waveArea.Dx() {
		a.peaks = findPeaks(a.song.audio.Left, a.song.audio.Right, waveArea.Dx())
	}
	drawWaveform(screen, waveArea, a.peaks, a.progress())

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

func main() {
	var custom []Theme
	path, loadErr := configPath("themes.json")
	if loadErr == nil {
		custom, loadErr = loadThemes(path)
	}
	themes = append(themes, custom...)
	theme := findTheme(loadSettings().Theme)
	if err := useTheme(themes[theme]); err != nil {
		theme, loadErr = 0, err
		if err := useTheme(themes[0]); err != nil {
			log.Fatal(err)
		}
	}

	app := &App{
		theme:   theme,
		context: audio.NewContext(playbackRate),
		glow:    map[string]float64{},
	}
	if loadErr != nil {
		app.show("Theme problem: " + loadErr.Error())
	}
	if len(os.Args) > 1 {
		app.open(os.Args[1])
	}

	ebiten.SetWindowTitle("Loghertz")
	ebiten.SetWindowSize(960, 540)
	ebiten.SetWindowSizeLimits(480, 320, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}

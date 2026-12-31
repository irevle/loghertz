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
	controlsHeight = 48
)

type App struct {
	context *audio.Context

	song     *song
	player   *audio.Player
	analyzer *spectrum.Analyzer

	picking <-chan pickResult
	loading <-chan loadResult // nil when nothing is loading
	message string            // shown in the middle of the window

	theme       int
	notice      string
	noticeTicks int

	view  spectrumView
	peaks []peak

	width, height int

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

// buttons lists everything that can be clicked right now.
func (a *App) buttons() []button {
	center := a.width / 2
	if a.song == nil {
		if a.loading != nil {
			return nil
		}
		top := a.height/2 - 10
		return []button{{
			label: "Open a song",
			area:  image.Rect(center-80, top, center+80, top+40),
			press: a.pick,
		}}
	}

	top := a.height - controlsHeight + 8
	bottom := a.height - 8
	playing := button{hint: "Play (Space)", icon: playIcon}
	if a.player.IsPlaying() {
		playing = button{hint: "Pause (Space)", icon: pauseIcon}
	}
	playing.area = image.Rect(center+2, top, center+46, bottom)
	playing.press = a.togglePlay

	return []button{
		{hint: "Restart (R)", icon: restartIcon, area: image.Rect(center-46, top, center-2, bottom), press: a.restart},
		playing,
		{label: "Theme", hint: "Next theme (T)", area: image.Rect(a.width-156, top, a.width-84, bottom), press: a.nextTheme},
		{label: "Open", hint: "Open a song (O)", area: image.Rect(a.width-80, top, a.width-8, bottom), press: a.pick},
	}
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
	a.message = "Loading " + name + "..."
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
	shortcuts := map[ebiten.Key]func() error{
		ebiten.KeyO: a.pick,
		ebiten.KeyT: a.nextTheme,
	}
	if a.song != nil {
		shortcuts[ebiten.KeySpace] = a.togglePlay
		shortcuts[ebiten.KeyR] = a.restart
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

// updateButtons presses the button under the mouse. It reports whether the
// click was used.
func (a *App) updateButtons(clicked bool) (used bool, err error) {
	mouse := image.Pt(ebiten.CursorPosition())
	for _, b := range a.buttons() {
		if !mouse.In(b.area) {
			continue
		}
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
		if clicked {
			return true, b.press()
		}
		return false, nil
	}
	ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	return false, nil
}

func (a *App) togglePlay() error {
	if a.player.IsPlaying() {
		a.player.Pause()
		return nil
	}
	// at the end of the song there is nothing left to play, start over
	left := a.song.audio.Seconds() - a.player.Position().Seconds()
	if left < 0.05 {
		return a.restart()
	}
	a.player.Play()
	return nil
}

func (a *App) restart() error {
	if err := a.player.Rewind(); err != nil {
		return err
	}
	a.player.Play()
	return nil
}

// pick shows the open dialog, unless it is already open
func (a *App) pick() error {
	if a.picking == nil {
		a.picking = pickFile()
	}
	return nil
}

func (a *App) nextTheme() error {
	next := (a.theme + 1) % len(themes)
	if err := useTheme(themes[next]); err != nil {
		a.show("Broken theme: " + err.Error())
		return nil
	}
	a.theme = next
	a.view.gradient = nil // it still has the old colors
	a.show("Theme: " + themes[next].Name)

	if err := (settings{Theme: themes[next].Name}).save(); err != nil {
		a.show("Could not save the theme: " + err.Error())
	}
	return nil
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
			a.message = "Loading " + name + "..."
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
	for _, b := range a.buttons() {
		b.draw(screen)
	}

	center := float64(a.width) / 2
	drawText(screen, a.message, center, float64(a.height)/3, brightColor, text.AlignCenter)
	if a.noticeTicks > 0 {
		drawText(screen, a.notice, center, titleHeight+32, brightColor, text.AlignCenter)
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
	a.view.drawHover(screen, spectrumArea)

	if len(a.peaks) != waveArea.Dx() {
		a.peaks = findPeaks(a.song.audio.Left, a.song.audio.Right, waveArea.Dx())
	}
	drawWaveform(screen, waveArea, a.peaks, a.progress())

	total := a.song.audio.Seconds()
	clock := formatTime(a.progress()*total) + " / " + formatTime(total)
	drawText(screen, clock, 14, float64(a.height)-controlsHeight+15, brightColor, text.AlignStart)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	a.width, a.height = outsideWidth, outsideHeight
	return outsideWidth, outsideHeight
}

func main() {
	theme := findTheme(loadSettings().Theme)
	if err := useTheme(themes[theme]); err != nil {
		log.Fatal(err)
	}

	app := &App{
		theme:   theme,
		context: audio.NewContext(playbackRate),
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

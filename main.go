package main

import (
	"fmt"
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

// splits the window: spectrum on top and waveform strip below
func (a *App) areas() (spectrumArea, waveArea image.Rectangle) {
	split := a.height * 3 / 4
	return image.Rect(0, 0, a.width, split), image.Rect(0, split, a.width, a.height)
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
	a.updatePicking()
	a.updateLoading()
	a.updateTheme()
	if a.song == nil {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if a.player.IsPlaying() {
			a.player.Pause()
		} else {
			a.player.Play()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		if err := a.player.Rewind(); err != nil {
			return err
		}
		a.player.Play()
	}
	if err := a.updateDrag(); err != nil {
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

// updatePicking opens the file dialog and picks up the chosen file.
func (a *App) updatePicking() {
	wantsOpen := inpututil.IsKeyJustPressed(ebiten.KeyO)
	if a.song == nil && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		wantsOpen = true
	}
	if wantsOpen && a.picking == nil {
		a.picking = pickFile()
	}

	select {
	case result := <-a.picking:
		a.picking = nil
		if result.err != nil {
			a.message = "Could not show the open dialog: " + result.err.Error()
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
			a.message = err.Error()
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
			a.message = "Could not open it: " + err.Error()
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

// updateTheme switches to the next theme when T is pressed
func (a *App) updateTheme() {
	a.noticeTicks = max(a.noticeTicks-1, 0)
	if !inpututil.IsKeyJustPressed(ebiten.KeyT) {
		return
	}

	next := (a.theme + 1) % len(themes)
	if err := useTheme(themes[next]); err != nil {
		a.show("Broken theme: " + err.Error())
		return
	}
	a.theme = next
	a.view.gradient = nil // it still has the old colors
	a.show("Theme: " + themes[next].Name)

	if err := (settings{Theme: themes[next].Name}).save(); err != nil {
		a.show("Could not save the theme: " + err.Error())
	}
}

// show puts a short message on screen for about two seconds
func (a *App) show(notice string) {
	a.notice = notice
	a.noticeTicks = 2 * ebiten.TPS()
}

func (a *App) updateDrag() error {
	_, waveArea := a.areas()
	mouse := image.Pt(ebiten.CursorPosition())

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && mouse.In(waveArea) {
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
	}
	drawText(screen, a.message, float64(a.width)/2, float64(a.height)/3, brightColor, text.AlignCenter)

	if a.noticeTicks > 0 {
		drawText(screen, a.notice, float64(a.width)/2, 32, brightColor, text.AlignCenter)
	}
}

func (a *App) drawSong(screen *ebiten.Image) {
	spectrumArea, waveArea := a.areas()
	a.view.draw(screen, spectrumArea)
	a.view.drawHover(screen, spectrumArea)

	if len(a.peaks) != waveArea.Dx() {
		a.peaks = findPeaks(a.song.audio.Left, a.song.audio.Right, waveArea.Dx())
	}
	drawWaveform(screen, waveArea, a.peaks, a.progress())

	total := a.song.audio.Seconds()
	status := fmt.Sprintf("%.1fs / %.1fs   Space: play/pause   R: restart   O: open   T: theme   Drag: seek",
		a.progress()*total, total)
	drawText(screen, status, float64(waveArea.Min.X)+6, float64(waveArea.Min.Y)+4, labelColor, text.AlignStart)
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
		message: "Click to open a song, or drop one here (WAV, FLAC or MP3)",
	}
	if len(os.Args) > 1 {
		app.open(os.Args[1])
	}

	ebiten.SetWindowTitle("Loghertz")
	ebiten.SetWindowSize(960, 540)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}

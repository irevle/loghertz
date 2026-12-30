package main

import (
	"fmt"
	"image"
	"io"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/irevle/loghertz/internal/spectrum"
)

type App struct {
	player      *audio.Player
	duration    time.Duration
	left, right []float32

	analyzer *spectrum.Analyzer
	view     spectrumView
	peaks    []peak

	width, height int

	dragging bool
	dragAt   float64
}

// splits the window: spectrum on top and waveform strip below
func (a *App) areas() (spectrumArea, waveArea image.Rectangle) {
	split := a.height * 3 / 4
	return image.Rect(0, 0, a.width, split), image.Rect(0, split, a.width, a.height)
}

// how far into the song the song line is
func (a *App) progress() float64 {
	if a.dragging {
		return a.dragAt
	}
	return a.player.Position().Seconds() / a.duration.Seconds()
}

func (a *App) Update() error {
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
	center := int(a.progress() * float64(len(a.left)))
	bins := a.analyzer.Measure(a.left, a.right, center)
	columns := spectrum.Smooth(a.analyzer.Columns(bins, spectrumArea.Dx()))
	a.view.update(columns, 1/float64(ebiten.TPS()))
	return nil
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
	return a.player.SetPosition(time.Duration(a.dragAt * float64(a.duration)))
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(backgroundColor)
	spectrumArea, waveArea := a.areas()
	a.view.draw(screen, spectrumArea)
	a.view.drawHover(screen, spectrumArea)

	if len(a.peaks) != waveArea.Dx() {
		a.peaks = findPeaks(a.left, a.right, waveArea.Dx())
	}
	drawWaveform(screen, waveArea, a.peaks, a.progress())
	total := a.duration.Seconds()
	message := fmt.Sprintf("%.1fs / %.1fs   Space: play/pause   R: restart   Drag: seek",
		a.progress()*total, total)
	drawText(screen, message, float64(waveArea.Min.X)+6, float64(waveArea.Min.Y)+4, labelColor, text.AlignStart)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	a.width, a.height = outsideWidth, outsideHeight
	return outsideWidth, outsideHeight
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: loghertz <file.wav>")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	stream, err := wav.DecodeF32(file)
	if err != nil {
		log.Fatal(err)
	}

	data, err := io.ReadAll(stream)
	if err != nil {
		log.Fatal(err)
	}
	left, right := SplitStereo(data)
	if len(left) == 0 {
		log.Fatal("this file has no audio in it")
	}
	seconds := float64(len(left)) / float64(stream.SampleRate())
	player := audio.NewContext(stream.SampleRate()).NewPlayerF32FromBytes(data)
	player.Play()

	ebiten.SetWindowTitle("Loghertz")
	ebiten.SetWindowSize(960, 540)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	app := &App{
		player:   player,
		duration: time.Duration(seconds * float64(time.Second)),
		left:     left,
		right:    right,
		analyzer: spectrum.New(stream.SampleRate()),
	}
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"fmt"
	"image/color"
	"io"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type App struct {
	player   *audio.Player
	duration time.Duration
	samples  []float32
	peaks    []peak
}

func (a *App) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if a.player.IsPlaying() {
			a.player.Pause()
		} else {
			a.player.Play()
		}
	}
	// TODO: seek on release instead of every frame while dragging
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && len(a.peaks) > 0 {
		x, _ := ebiten.CursorPosition()
		progress := float64(x) / float64(len(a.peaks))
		progress = min(max(progress, 0), 1)
		target := time.Duration(progress * float64(a.duration))
		if err := a.player.SetPosition(target); err != nil {
			return err
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		if err := a.player.Rewind(); err != nil {
			return err
		}
		a.player.Play()
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{18, 18, 24, 255})
	width := screen.Bounds().Dx()
	if len(a.peaks) != width {
		a.peaks = findPeaks(a.samples, width)
	}
	progress := a.player.Position().Seconds() / a.duration.Seconds()
	drawWaveform(screen, a.peaks, progress)
	text := fmt.Sprintf("%.1fs / %.1fs\nSpace: play/pause\nR: rewind",
		a.player.Position().Seconds(), a.duration.Seconds())
	ebitenutil.DebugPrint(screen, text)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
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
	samples := ToMono(data)
	if len(samples) == 0 {
		log.Fatal("this file has no audio in it")
	}
	seconds := float64(len(samples)) / float64(stream.SampleRate())
	player := audio.NewContext(stream.SampleRate()).NewPlayerF32FromBytes(data)
	player.Play()

	ebiten.SetWindowTitle("Loghertz")
	ebiten.SetWindowSize(960, 540)

	app := &App{
		player:   player,
		duration: time.Duration(seconds * float64(time.Second)),
		samples:  samples,
	}
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}

package app

import (
	"image"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/irevle/loghertz/internal/spectrum"
)

const skipSeconds = 5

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
	a.waveform = nil
	a.dragging = false
	a.lag = 0
	ebiten.SetWindowTitle(s.name + " - Loghertz")
	player.Play()
	return nil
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
	if err := a.seek(0); err != nil {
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
	return a.seek(target)
}

func (a *App) seek(seconds float64) error {
	a.lag = 0
	return a.player.SetPosition(time.Duration(seconds * float64(time.Second)))
}

func nextLag(lag, delay, tick float64, playing bool) float64 {
	if !playing {
		delay = 0
	}
	if delay < 0 {
		return delay
	}
	lag = max(lag, 0)
	if lag < delay {
		return min(lag+tick, delay)
	}
	return max(lag-tick, delay)
}

// how far into the song the white line is, from 0 to 1
func (a *App) progress() float64 {
	if a.dragging {
		return a.dragAt
	}
	shown := a.player.Position().Seconds() - a.lag
	return min(max(shown/a.song.audio.Seconds(), 0), 1)
}

// updateDrag moves the white line while dragging and seeks once on release
func (a *App) updateDrag(clicked bool) error {
	_, _, waveArea := a.areas()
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
	return a.seek(a.dragAt * a.song.audio.Seconds())
}

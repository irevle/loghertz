package app

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/irevle/loghertz/internal/audiofile"
)

// sound makes one second of audio from a function of the time in seconds
func sound(wave func(seconds float64) float64) *audiofile.Audio {
	a := &audiofile.Audio{SampleRate: 48000}
	for i := range a.SampleRate {
		sample := float32(wave(float64(i) / float64(a.SampleRate)))
		a.Left = append(a.Left, sample)
		a.Right = append(a.Right, sample)
	}
	return a
}

// changed is the biggest difference between two waves
func changed(a, b []float32) float64 {
	biggest := 0.0
	for i := range a {
		biggest = max(biggest, math.Abs(float64(a[i]-b[i])))
	}
	return biggest
}

func TestScopeHoldsStill(t *testing.T) {
	// These waves are a whole number of samples long, so every match is exact.
	for _, hz := range []float64{50, 100, 480, 1000} {
		a := sound(func(seconds float64) float64 {
			t := 2 * math.Pi * hz * seconds
			return 0.3*math.Sin(t) + 0.3*math.Sin(2*t+1) + 0.2*math.Sin(5*t)
		})
		var s scope
		s.next(a, 10000)
		first := s.wave
		for center := 10800; center < 20000; center += 800 {
			if s.next(a, center); changed(s.wave, first) > 0.001 {
				t.Fatalf("%v Hz: the picture moved at sample %d", hz, center)
			}
		}
	}
}

func TestScopeWhilePaused(t *testing.T) {
	noise := sound(func(float64) float64 { return rand.Float64() - 0.5 })
	var s scope
	s.next(noise, 10000)
	s.next(noise, 10800)
	paused := s.wave
	for range 10 {
		if s.next(noise, 10800); changed(s.wave, paused) != 0 {
			t.Fatal("the picture should not change while paused")
		}
	}
}

func TestScopeAtTheEdges(t *testing.T) {
	short := &audiofile.Audio{Left: make([]float32, 100), Right: make([]float32, 100), SampleRate: 8000}
	var s scope
	for _, center := range []int{0, 99, 100, 0} {
		if s.next(short, center); changed(s.wave, make([]float32, len(s.wave))) != 0 {
			t.Errorf("silence should be flat at sample %d", center)
		}
	}
}

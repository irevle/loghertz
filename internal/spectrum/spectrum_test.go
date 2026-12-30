package spectrum

import (
	"math"
	"testing"
)

const sampleRate = 44100

// tone makes one second of a pure sine wave
func tone(hz, amplitude float64) []float32 {
	samples := make([]float32, sampleRate)
	for i := range samples {
		t := float64(i) / sampleRate
		samples[i] = float32(amplitude * math.Sin(2*math.Pi*hz*t))
	}
	return samples
}

// loudest returns the frequency and level of the tallest bin
func loudest(a *Analyzer, levels []float64) (hz, db float64) {
	best := 0
	for i := range levels {
		if levels[i] > levels[best] {
			best = i
		}
	}
	return a.Frequency(best), levels[best]
}

func checkTone(t *testing.T, left, right []float32) {
	t.Helper()
	a := New(sampleRate)
	hz, db := loudest(a, a.Measure(left, right, sampleRate/2))
	t.Logf("loudest: %.1f Hz at %.1f dB", hz, db)

	if math.Abs(hz-440) > 6 {
		t.Errorf("got %.1f Hz, want about 440", hz)
	}
	if math.Abs(db-(-6)) > 1.5 {
		t.Errorf("got %.1f dB, want about -6", db)
	}
}

func TestTone(t *testing.T) {
	a4 := tone(440, 0.5) // half of full volume is about -6 dB
	checkTone(t, a4, a4)
}

func TestOppositeChannelsDoNotCancel(t *testing.T) {
	checkTone(t, tone(440, 0.5), tone(440, -0.5))
}

func TestSilence(t *testing.T) {
	a := New(sampleRate)
	quiet := make([]float32, sampleRate)
	_, db := loudest(a, a.Measure(quiet, quiet, 0))
	if db > -100 {
		t.Errorf("got %.1f dB for silence", db)
	}
}

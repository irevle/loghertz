package spectrum

import (
	"math"
	"testing"
)

func TestColumnsPutToneInRightPlace(t *testing.T) {
	const width = 960
	a := New(sampleRate)

	for _, hz := range []float64{50, 440, 5000} {
		samples := tone(hz, 0.5)
		columns := a.Columns(a.Measure(samples, samples, sampleRate/2), width)

		best := 0
		for x := range columns {
			if columns[x] > columns[best] {
				best = x
			}
		}
		got := HzAt((float64(best) + 0.5) / width)
		t.Logf("%.0f Hz tone is tallest at %.1f Hz, %.1f dB", hz, got, columns[best])
		if math.Abs(got-hz) > 6+hz*0.01 {
			t.Errorf("got %.1f Hz, want about %.0f", got, hz)
		}
	}
}

func TestNoteName(t *testing.T) {
	want := map[float64]string{440: "A4", 261.63: "C4", 27.5: "A0", 20: "D#0", 466.16: "A#4"}
	for hz, name := range want {
		if got := NoteName(hz); got != name {
			t.Errorf("%.2f Hz: got %s, want %s", hz, got, name)
		}
	}
}

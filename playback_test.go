package main

import (
	"math"
	"testing"
)

func TestSoundDelay(t *testing.T) {
	const tick = 1.0 / 60
	position, lag := 10.0, 0.0
	run := func(seconds, delay float64, playing bool) (shown float64) {
		for range int(math.Round(seconds / tick)) {
			if playing {
				position += tick
			}
			lag = nextLag(lag, delay, tick, playing)
		}
		return position - lag
	}

	steps := []struct {
		name           string
		seconds, delay float64
		playing        bool
		want           float64
	}{
		{"waits for the sound", 0.2, 0.2, true, 10},
		{"then stays behind", 1, 0.2, true, 11},
		{"catches up after pausing", 0.1, 0.2, false, 11.1},
		{"and stops there", 1, 0.2, false, 11.2},
		{"goes ahead at once", 1, -0.3, true, 12.5},
		{"goes back when paused", 1, -0.3, false, 12.2},
		{"no delay", 1, 0, true, 13.2},
	}
	for _, s := range steps {
		if got := run(s.seconds, s.delay, s.playing); math.Abs(got-s.want) > 0.001 {
			t.Errorf("%s: the picture is at %.3f, want %.3f", s.name, got, s.want)
		}
	}
}

package main

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestFormatTime(t *testing.T) {
	want := map[float64]string{0: "0:00", 9.9: "0:09", 60: "1:00", 106.2: "1:46", 3725: "62:05"}
	for seconds, wanted := range want {
		if got := formatTime(seconds); got != wanted {
			t.Errorf("%.1f: got %s, want %s", seconds, got, wanted)
		}
	}
}

func TestShorten(t *testing.T) {
	if got := shorten("song.wav", 500, labelFont); got != "song.wav" {
		t.Errorf("a short name was changed to %q", got)
	}

	for _, name := range []string{
		"My Really Long Song Name Final Master Version 3.wav",
		"とても長い曲の名前がここにありますよ最終版.wav",
	} {
		got := shorten(name, 200, labelFont)
		if text.AdvanceAt(got, len(got), labelFont) > 200 {
			t.Errorf("%q is still too wide", got)
		}
		if !strings.Contains(got, "...") || !strings.HasSuffix(got, ".wav") {
			t.Errorf("got %q, want the middle cut and .wav kept", got)
		}
	}
}

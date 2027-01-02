package app

import (
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/irevle/loghertz/internal/audiofile"
)

func TestSongReader(t *testing.T) {
	want := []float32{0.1, -0.1, 0.2, -0.2, 0.3, -0.3} // left, right, left, right
	reader := &songReader{audio: &audiofile.Audio{
		Left:  []float32{0.1, 0.2, 0.3},
		Right: []float32{-0.1, -0.2, -0.3},
	}}

	for _, start := range []int{0, 3} {
		if _, err := reader.Seek(int64(start*4), io.SeekStart); err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		if err != nil || len(data) != (len(want)-start)*4 {
			t.Fatalf("from sample %d: got %d bytes, error %v", start, len(data), err)
		}
		for i, sample := range want[start:] {
			if got := math.Float32frombits(binary.LittleEndian.Uint32(data[i*4:])); got != sample {
				t.Errorf("from sample %d: sample %d is %v, want %v", start, i, got, sample)
			}
		}
	}

	if end, err := reader.Seek(0, io.SeekEnd); err != nil || end != 24 {
		t.Errorf("the end is at byte %d, want 24", end)
	}
	if _, err := reader.Seek(-1, io.SeekStart); err == nil {
		t.Error("seeking before the start should fail")
	}
}

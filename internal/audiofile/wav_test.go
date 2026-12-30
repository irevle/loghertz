package audiofile

import (
	"encoding/binary"
	"math"
	"testing"
)

// makeWAV builds a small WAV file by hand.
func makeWAV(kind, channels, bits int, samples []byte) []byte {
	le := binary.LittleEndian
	frameSize := channels * bits / 8

	file := []byte("RIFF\x00\x00\x00\x00WAVE")
	// An odd sized chunk that we should skip, plus its padding byte.
	file = append(file, "junk\x03\x00\x00\x00abc\x00"...)

	file = append(file, "fmt \x10\x00\x00\x00"...)
	file = le.AppendUint16(file, uint16(kind))
	file = le.AppendUint16(file, uint16(channels))
	file = le.AppendUint32(file, 48000)
	file = le.AppendUint32(file, uint32(48000*frameSize))
	file = le.AppendUint16(file, uint16(frameSize))
	file = le.AppendUint16(file, uint16(bits))

	file = append(file, "data"...)
	file = le.AppendUint32(file, uint32(len(samples)))
	return append(file, samples...)
}

func TestWAVFormats(t *testing.T) {
	// Every file holds one frame: 0.5 on the left and -0.5 on the right.
	float := binary.LittleEndian.AppendUint32(nil, math.Float32bits(0.5))
	float = binary.LittleEndian.AppendUint32(float, math.Float32bits(-0.5))

	tests := map[string][]byte{
		"8-bit":        makeWAV(wavInt, 2, 8, []byte{192, 64}),
		"16-bit":       makeWAV(wavInt, 2, 16, []byte{0, 0x40, 0, 0xC0}),
		"24-bit":       makeWAV(wavInt, 2, 24, []byte{0, 0, 0x40, 0, 0, 0xC0}),
		"32-bit":       makeWAV(wavInt, 2, 32, []byte{0, 0, 0, 0x40, 0, 0, 0, 0xC0}),
		"32-bit float": makeWAV(wavFloat, 2, 32, float),
	}
	for name, file := range tests {
		song, err := Decode(file)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(song.Left) != 1 || song.Left[0] != 0.5 || song.Right[0] != -0.5 {
			t.Errorf("%s: got left %v, right %v", name, song.Left, song.Right)
		}
		if song.SampleRate != 48000 {
			t.Errorf("%s: got sample rate %d", name, song.SampleRate)
		}
	}
}

func TestMonoPlaysOnBothSides(t *testing.T) {
	song, err := Decode(makeWAV(wavInt, 1, 16, []byte{0, 0x40}))
	if err != nil {
		t.Fatal(err)
	}
	if song.Left[0] != 0.5 || song.Right[0] != 0.5 {
		t.Errorf("got left %v, right %v", song.Left, song.Right)
	}
}

func TestBadFilesGiveErrors(t *testing.T) {
	good := makeWAV(wavInt, 2, 16, []byte{0, 0x40, 0, 0xC0})
	tests := map[string][]byte{
		"empty":     {},
		"text":      []byte("this is not a song"),
		"cut short": good[:30],
		"silent":    makeWAV(wavInt, 2, 16, nil),
		"bad FLAC":  []byte("fLaC but not really"),
		"bad MP3":   []byte("ID3 but not really"),
	}
	for name, file := range tests {
		if _, err := Decode(file); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

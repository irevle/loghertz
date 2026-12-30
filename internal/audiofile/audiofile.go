package audiofile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/mewkiz/flac"
)

type Audio struct {
	Left, Right []float32
	SampleRate  int
}

func (a *Audio) Seconds() float64 {
	return float64(len(a.Left)) / float64(a.SampleRate)
}

func Decode(data []byte) (song *Audio, err error) {
	defer func() {
		if r := recover(); r != nil {
			song, err = nil, fmt.Errorf("this file looks damaged: %v", r)
		}
	}()

	switch {
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE":
		song, err = decodeWAV(data)
	case bytes.HasPrefix(data, []byte("fLaC")):
		song, err = decodeFLAC(data)
	case isMP3(data):
		song, err = decodeMP3(data)
	default:
		return nil, errors.New("only WAV, FLAC, and MP3 files work for now")
	}

	if err != nil {
		return nil, err
	}
	if len(song.Left) == 0 || song.SampleRate <= 0 {
		return nil, errors.New("this file has no audio in it")
	}
	return song, nil
}

func isMP3(data []byte) bool {
	if bytes.HasPrefix(data, []byte("ID3")) {
		return true
	}
	return len(data) >= 2 && data[0] == 0xFF && data[1]&0xE0 == 0xE0 && data[1]&0x06 == 0x02
}

func decodeMP3(data []byte) (*Audio, error) {
	stream, err := mp3.DecodeF32(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("reading MP3: %w", err)
	}
	raw, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("reading MP3: %w", err)
	}

	// always stereo, 4 bytes per sample
	song := newAudio(len(raw)/8, stream.SampleRate())
	for i := range song.Left {
		song.Left[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*8:]))
		song.Right[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*8+4:]))
	}
	return song, nil
}

func decodeFLAC(data []byte) (*Audio, error) {
	stream, err := flac.New(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("reading FLAC: %w", err)
	}
	defer stream.Close()

	song := &Audio{SampleRate: int(stream.Info.SampleRate)}
	scale := 1 / float32(uint64(1)<<(stream.Info.BitsPerSample-1))
	for {
		frame, err := stream.ParseNext()
		if err == io.EOF {
			return song, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading FLAC: %w", err)
		}

		// mono channel, use it both sides
		left := frame.Subframes[0].Samples
		right := left
		if len(frame.Subframes) > 1 {
			right = frame.Subframes[1].Samples
		}
		for i := range left {
			song.Left = append(song.Left, float32(left[i])*scale)
			song.Right = append(song.Right, float32(right[i])*scale)
		}
	}
}

func newAudio(frames, sampleRate int) *Audio {
	return &Audio{
		Left:       make([]float32, frames),
		Right:      make([]float32, frames),
		SampleRate: sampleRate,
	}
}

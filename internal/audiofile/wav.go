package audiofile

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

const (
	wavInt        = 1
	wavFloat      = 3
	wavExtensible = 0xFFFE // stored further in
)

// walks thru chunks of WAV file, each chunk has 4 letter name, 4 byte size, and content
func decodeWAV(data []byte) (*Audio, error) {
	var format []byte
	rest := data[12:]
	for len(rest) >= 8 {
		name := string(rest[:4])
		size := int(binary.LittleEndian.Uint32(rest[4:]))
		rest = rest[8:]
		content := rest[:min(size, len(rest))]

		switch name {
		case "fmt ":
			format = content
		case "data":
			return decodeSamples(format, content)
		}

		// chunks padded to even size
		rest = rest[min(size+size%2, len(rest)):]
	}
	return nil, errors.New("this WAV has no audio in it")
}

func decodeSamples(format, content []byte) (*Audio, error) {
	if len(format) < 16 {
		return nil, errors.New("this WAV does not say what format it is in")
	}
	kind := int(binary.LittleEndian.Uint16(format[0:]))
	channels := int(binary.LittleEndian.Uint16(format[2:]))
	sampleRate := int(binary.LittleEndian.Uint32(format[4:]))
	bits := int(binary.LittleEndian.Uint16(format[14:]))
	if kind == wavExtensible && len(format) >= 26 {
		kind = int(binary.LittleEndian.Uint16(format[24:]))
	}

	read, err := sampleReader(kind, bits)
	if err != nil {
		return nil, err
	}
	if channels == 0 {
		return nil, errors.New("this WAV has no channels")
	}

	// mono channel, use it both sides
	sampleSize := bits / 8
	rightOffset := 0
	if channels > 1 {
		rightOffset = sampleSize
	}

	frameSize := channels * sampleSize
	song := newAudio(len(content)/frameSize, sampleRate)
	for i := range song.Left {
		frame := content[i*frameSize:]
		song.Left[i] = read(frame)
		song.Right[i] = read(frame[rightOffset:])
	}
	return song, nil
}

// reads one sample as number from -1 to 1
func sampleReader(kind, bits int) (func([]byte) float32, error) {
	switch {
	case kind == wavInt && bits == 8:
		return func(b []byte) float32 { return (float32(b[0]) - 128) / 128 }, nil
	case kind == wavInt && bits == 16:
		return func(b []byte) float32 {
			return float32(int16(binary.LittleEndian.Uint16(b))) / (1 << 15)
		}, nil
	case kind == wavInt && bits == 24:
		return func(b []byte) float32 {
			// put the 3 bytes at the top of an int32, so the sign comes out right.
			value := int32(uint32(b[0])<<8 | uint32(b[1])<<16 | uint32(b[2])<<24)
			return float32(value) / (1 << 31)
		}, nil
	case kind == wavInt && bits == 32:
		return func(b []byte) float32 {
			return float32(int32(binary.LittleEndian.Uint32(b))) / (1 << 31)
		}, nil
	case kind == wavFloat && bits == 32:
		return func(b []byte) float32 {
			return math.Float32frombits(binary.LittleEndian.Uint32(b))
		}, nil
	case kind == wavFloat && bits == 64:
		return func(b []byte) float32 {
			return float32(math.Float64frombits(binary.LittleEndian.Uint64(b)))
		}, nil
	}
	return nil, fmt.Errorf("this kind of WAV is not supported (type %d, %d-bit)", kind, bits)
}

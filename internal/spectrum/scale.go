package spectrum

import (
	"fmt"
	"math"
)

const (
	MinHz = 20.0
	MaxHz = 20000.0
)

// HzAt turns a position from 0 (left edge) to 1 (right edge) into Hz
func HzAt(position float64) float64 {
	return MinHz * math.Pow(MaxHz/MinHz, position)
}

// PositionOf is the reverse of HzAt
func PositionOf(hz float64) float64 {
	return math.Log(hz/MinHz) / math.Log(MaxHz/MinHz)
}

// Columns spreads the bins from Measure over n evenly spaced log columns
func (a *Analyzer) Columns(bins []float64, n int) []float64 {
	binWidth := a.Frequency(1)
	last := len(bins) - 1

	columns := make([]float64, n)
	for x := range columns {
		from := HzAt(float64(x)/float64(n)) / binWidth
		to := HzAt(float64(x+1)/float64(n)) / binWidth

		first := int(math.Ceil(from))
		end := int(math.Ceil(to))
		if first >= last {
			columns[x] = bins[last]
			continue
		}
		if first == end {
			// No bin lands in this column, so blend the two around it
			middle := (from + to) / 2
			blend := middle - float64(first-1)
			columns[x] = bins[first-1]*(1-blend) + bins[first]*blend
			continue
		}
		// one or more bins land here, so keep the loudest
		columns[x] = bins[first]
		for _, level := range bins[first:min(end, len(bins))] {
			columns[x] = max(columns[x], level)
		}
	}
	return columns
}

var noteNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

func NoteName(hz float64) string {
	// notes are numbered so A4 is 69 and each octave is 12
	note := int(math.Round(69 + 12*math.Log2(hz/440)))
	return fmt.Sprintf("%s%d", noteNames[note%12], note/12-1)
}

// averages each column with its neighbors, over 1/24 of an octave
func Smooth(columns []float64) []float64 {
	octaves := math.Log2(MaxHz / MinHz)
	reach := int(math.Round(float64(len(columns)) / octaves / 24))

	power := make([]float64, len(columns))
	for i, db := range columns {
		power[i] = math.Pow(10, db/10)
	}

	smoothed := make([]float64, len(columns))
	for x := range columns {
		from := max(x-reach, 0)
		to := min(x+reach+1, len(columns))

		// avg the power, not the dB, so loud parts keep their weight
		sum, total := 0.0, 0.0
		for i := from; i < to; i++ {
			distance := math.Abs(float64(i - x))
			weight := float64(reach+1) - distance
			sum += weight * power[i]
			total += weight
		}
		smoothed[x] = 10 * math.Log10(sum/total)
	}
	return smoothed
}

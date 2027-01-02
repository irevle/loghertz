package app

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/irevle/loghertz/internal/audiofile"
)

const (
	scopeSeconds = 1.0 / 20 // how much sound the oscilloscope shows
	lowestNote   = 40       // in Hz, the lowest note it can hold still
	smoothRate   = 16000    // lower is smoother, but hides more treble
)

// the oscilloscope remembers the last wave it showed so the next one can line up with it
type scope struct {
	wave []float32
	line mesh
}

// left and right together around one sample
// the samples next to it count too, but less the farther away they are
func smoothAt(a *audiofile.Audio, i, reach int) float32 {
	var sum, total float32
	for j := i - reach; j <= i+reach; j++ {
		weight := float32(reach + 1 - max(i-j, j-i))
		total += weight
		if j >= 0 && j < len(a.Left) {
			sum += weight * (a.Left[j] + a.Right[j]) / 2
		}
	}
	return sum / total
}

// next picks the wave to show around a sample
func (s *scope) next(a *audiofile.Audio, center int) {
	count := int(math.Round(scopeSeconds*float64(a.SampleRate))) + 1
	search := a.SampleRate / lowestNote // long enough to hold one whole wave
	reach := max(a.SampleRate/smoothRate, 1)

	nearby := make([]float32, count+search)
	for i := range nearby {
		nearby[i] = smoothAt(a, center-len(nearby)/2+i, reach)
	}
	start := search / 2
	if len(s.wave) == count {
		start = bestMatch(nearby, s.wave, reach)
	}
	s.wave = nearby[start : start+count]
}

// finds where in nearby the sound looks most like the last wave
func bestMatch(nearby, last []float32, step int) int {
	best, bestScore := 0, math.Inf(-1)
	try := func(start int) {
		var score, power float64
		for i := 0; i < len(last); i += step {
			sample := float64(nearby[start+i])
			score += sample * float64(last[i])
			power += sample * sample
		}
		if power > 0 {
			score /= math.Sqrt(power) // or the loudest spot would always win
		}
		if score > bestScore {
			best, bestScore = start, score
		}
	}

	// look roughly everywhere first, then closely around the best spot
	end := len(nearby) - len(last)
	for start := 0; start <= end; start += step {
		try(start)
	}
	from, to := max(best-step, 0), min(best+step, end)
	for start := from; start <= to; start++ {
		try(start)
	}
	return best
}

func (s *scope) draw(screen *ebiten.Image, area image.Rectangle, a *audiofile.Audio, center int) {
	if area.Empty() {
		return
	}
	half := float32(area.Dy()) / 2
	middle := float32(area.Min.Y) + half
	vector.StrokeLine(screen, float32(area.Min.X), middle, float32(area.Max.X), middle, 1, gridColor, false)

	s.next(a, center)
	step := float32(area.Dx()) / float32(len(s.wave)-1)
	height := half - 6
	y := func(i int) float32 {
		return middle - min(max(s.wave[i], -1), 1)*height
	}

	points := make([]point, len(s.wave))
	for i := range points {
		points[i] = point{float32(area.Min.X) + float32(i)*step, y(i)}
	}
	s.line.clear()
	s.line.curve(points, 2, fade(playedColor, 255))
	s.line.draw(screen, whitePicture)
}

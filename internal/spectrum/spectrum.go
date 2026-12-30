package spectrum

import (
	"math"

	"gonum.org/v1/gonum/dsp/fourier"
)

const (
	// Size is how many samples go into one measurement
	Size = 8192
	// silence keeps the log of zero from becoming -Inf. It works out to -120 dB
	silence = 1e-12
)

type Analyzer struct {
	sampleRate int
	fft        *fourier.FFT
	fade       []float64
	fadeSum    float64
	chunk      []float64
	coeffs     []complex128
	power      []float64
}

func New(sampleRate int) *Analyzer {
	a := &Analyzer{
		sampleRate: sampleRate,
		fft:        fourier.NewFFT(Size),
		fade:       make([]float64, Size),
		chunk:      make([]float64, Size),
		coeffs:     make([]complex128, Size/2+1),
		power:      make([]float64, Size/2+1),
	}
	for i := range a.fade {
		a.fade[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/Size)
		a.fadeSum += a.fade[i]
	}
	return a
}

// returns the freq in hz that a bin stands for
func (a *Analyzer) Frequency(bin int) float64 {
	return float64(bin) * float64(a.sampleRate) / Size
}

// returns the level in dB of every bin, using the audio around center
func (a *Analyzer) Measure(left, right []float32, center int) []float64 {
	clear(a.power)
	a.addPower(left, center)
	a.addPower(right, center)

	levels := make([]float64, len(a.power))
	for i, p := range a.power {
		levels[i] = 10 * math.Log10(p/2+silence)
	}
	return levels
}

// runs the FFT on one channel and adds the result to a.power
func (a *Analyzer) addPower(samples []float32, center int) {
	start := center - Size/2
	for i := range a.chunk {
		a.chunk[i] = 0
		if j := start + i; j >= 0 && j < len(samples) {
			a.chunk[i] = float64(samples[j]) * a.fade[i]
		}
	}

	a.fft.Coefficients(a.coeffs, a.chunk)
	for i, c := range a.coeffs {
		amplitude := 2 * math.Hypot(real(c), imag(c)) / a.fadeSum
		a.power[i] += amplitude * amplitude
	}
}

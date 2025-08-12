package reducer

import (
	"sync"

	"github.com/lowfc/go-audio-denoise/fft"
)

type Reducer struct {
	noiseSample        []float64               // Sample of noise
	chuckSize          int                     // Chunk size for making FFT
	hopLength          int                     // Hop lehgth for making FFT
	method             NoiseSubstractionMethod // Noise subtraction method
	avgNoise           []float64
	mu                 *sync.Mutex
	OverSubtractFactor float64 // Power of noise subtraction in spectral subtraction method
	LowFreqFacrtor     float64 // Frequency factors in adaptive subtraction method
	HighFreqFacrtor    float64
	ThresholdDb        float64 // Threshold decibels in noise gate subtraction method
}

func NewReducer(chuckSize, hopLength int, method NoiseSubstractionMethod) *Reducer {
	reducer := &Reducer{
		chuckSize: chuckSize,
		hopLength: hopLength,
		method:    method,
		mu:        &sync.Mutex{},
		// Default config
		OverSubtractFactor: 2.0,
		LowFreqFacrtor:     3.0,
		HighFreqFacrtor:    1.5,
		ThresholdDb:        -40.0,
	}
	return reducer
}

// NewNoiseSample method
// params:
//
//	noiseSample []float64 - Slice with PCM audio data
//
// Use this func to set noise sample, reduction on an audio fragment,
// that is, a section of audio containing only noise.
//
// If such a section is unknown in advance,
// the first X samples of the recording are usually used as noise sample,
// for example, 10000 bytes of audio.
func (r *Reducer) NewNoiseSample(noiseSample []float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.noiseSample = noiseSample
	noiceHarmonic := fft.STFT(r.noiseSample, r.chuckSize, r.hopLength)
	magnitude := abs(noiceHarmonic)
	r.avgNoise = avg(magnitude)
}

// Reduce method
// params:
//
//	audio []float64 - Slice with PCM audio data
//
// Use this func to perform noise reduction on an audio fragment.
func (r *Reducer) Reduce(audio []float64) ([]float64, error) {
	audioHarmonic := fft.STFT(audio, r.chuckSize, r.hopLength)
	magnitude := abs(audioHarmonic)

	var cleanMagnitude [][]float64
	var errSub error
	r.mu.Lock()
	switch r.method {
	case AdaptiveMethod:
		cleanMagnitude, errSub = adaptiveSubtraction(magnitude, r.avgNoise, r.LowFreqFacrtor, r.HighFreqFacrtor)
	case NoiseGateMethod:
		cleanMagnitude, errSub = noiseGateSubtraction(magnitude, r.avgNoise, r.ThresholdDb)
	default:
		cleanMagnitude, errSub = spectralSubtraction(magnitude, r.avgNoise, r.OverSubtractFactor)
	}
	r.mu.Unlock()
	if errSub != nil {
		return nil, errSub
	}

	angle, errCalcAngle := calcAngle(audioHarmonic)
	if errCalcAngle != nil {
		return nil, errCalcAngle
	}
	phase := exp(floatToComplex(angle, false))

	cleanStft, errMultiply := multiply(cleanMagnitude, phase)
	if errMultiply != nil {
		return nil, errMultiply
	}
	return fft.ISTFT(cleanStft, r.chuckSize, r.hopLength), nil
}

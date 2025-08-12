package fft

import (
	"math"
	"math/cmplx"

	"github.com/mjibson/go-dsp/fft"
)

// Short Time Fourier Transform (STFT)
func STFT(data []float64, nFFT, hopLength int) [][]complex128 {
	padding := nFFT / 2
	paddedData := make([]float64, padding+len(data)+padding)
	copy(paddedData[padding:], data)

	// Hann windowing
	window := make([]float64, nFFT)
	for i := 0; i < nFFT; i++ {
		window[i] = 0.5 * (1 - math.Cos(2*math.Pi*float64(i)/float64(nFFT-1)))
	}

	// Card counting
	nFrames := (len(paddedData)-nFFT)/hopLength + 1
	framesFFT := make([][]complex128, nFrames)

	for i := 0; i < nFrames; i++ {
		start := i * hopLength
		frame := make([]complex128, nFFT)
		for j := 0; j < nFFT; j++ {
			frame[j] = complex(paddedData[start+j]*window[j], 0)
		}
		fftResult := fft.FFT(frame)
		framesFFT[i] = fftResult[:nFFT/2+1] // Use nFFT/2+1 bins
	}

	// Transposition
	nBins := nFFT/2 + 1
	stftMatrix := make([][]complex128, nBins)
	for bin := 0; bin < nBins; bin++ {
		stftMatrix[bin] = make([]complex128, nFrames)
		for frame := 0; frame < nFrames; frame++ {
			stftMatrix[bin][frame] = framesFFT[frame][bin]
		}
	}
	return stftMatrix
}

// Inverse Short Time Fourier Transform (STFT)
func ISTFT(stft [][]complex128, nFFT, hopLength int) []float64 {
	nBins := len(stft)
	nFrames := len(stft[0])

	// Hann windowing
	window := make([]float64, nFFT)
	for i := 0; i < nFFT; i++ {
		window[i] = 0.5 * (1 - math.Cos(2*math.Pi*float64(i)/float64(nFFT-1)))
	}

	//  Length of the output signal calculating
	sigLen := (nFrames-1)*hopLength + nFFT
	y := make([]float64, sigLen)
	windowSum := make([]float64, sigLen)

	// Restoring
	for i := 0; i < nFrames; i++ {
		start := i * hopLength
		fullFrame := make([]complex128, nFFT)

		// First bin (DC component)
		fullFrame[0] = stft[0][i]

		// Mid bins (symmetrical part)
		for j := 1; j < nBins-1; j++ {
			fullFrame[j] = stft[j][i]
			fullFrame[nFFT-j] = cmplx.Conj(stft[j][i])
		}

		// Last bin (Nyquist frequency)
		if nBins-1 < nFFT {
			fullFrame[nBins-1] = stft[nBins-1][i]
		}

		// Inverse FFT
		timeFrame := fft.IFFT(fullFrame)

		// Multiply by the window function
		for j := 0; j < nFFT; j++ {
			idx := start + j
			if idx < sigLen {
				val := real(timeFrame[j]) * window[j]
				y[idx] += val
				windowSum[idx] += window[j] * window[j]
			}
		}
	}

	// Normalization
	for i := range y {
		if windowSum[i] > 1e-10 { // divide by zero
			y[i] /= windowSum[i]
		}
	}
	padding := nFFT / 2
	originalLen := len(y) - 2*padding
	return y[padding : padding+originalLen]
}

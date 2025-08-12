package reducer

import (
	"fmt"
	"math"
	"math/cmplx"
)

func abs(signal [][]complex128) [][]float64 {
	result := make([][]float64, len(signal))
	for i := range signal {
		result[i] = make([]float64, len(signal[i]))
		for j := range signal[i] {
			result[i][j] = cmplx.Abs(signal[i][j])
		}
	}
	return result
}

func avg(x [][]float64) []float64 {
	result := make([]float64, len(x))
	for i := range x {
		sum := 0.0
		for j := range x[i] {
			sum += x[i][j]
		}
		result[i] = sum / float64(len(x[i]))
	}
	return result
}

func arctan2(x1, x2 [][]float64) ([][]float64, error) {
	if len(x1) != len(x2) {
		return nil, fmt.Errorf("the power of the slices (x1, x2) does not match on arctang2()")
	}

	rows := len(x1)
	cols := len(x1[0])
	result := make([][]float64, rows)

	for i := 0; i < rows; i++ {
		if len(x1[i]) != len(x2[i]) {
			return nil, fmt.Errorf("the power of the slices (x1[i], x2[i]) does not match on arctang2()")
		}
		result[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			y := x1[i][j]
			x := x2[i][j]
			result[i][j] = math.Atan2(y, x)
		}
	}

	return result, nil
}

func calcAngle(z [][]complex128) ([][]float64, error) {
	zImag := make([][]float64, len(z))
	zReal := make([][]float64, len(z))
	for i := range z {
		zImag[i] = make([]float64, len(z[i]))
		zReal[i] = make([]float64, len(z[i]))
		for j := range z[i] {
			zImag[i][j] = imag(z[i][j])
			zReal[i][j] = real(z[i][j])
		}
	}
	result, err := arctan2(zImag, zReal)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func floatToComplex(f [][]float64, forward bool) [][]complex128 {
	result := make([][]complex128, len(f))
	for i := range f {
		result[i] = make([]complex128, len(f[i]))
		for j := range f[i] {
			if forward {
				result[i][j] = complex(f[i][j], 0)
			} else {
				result[i][j] = complex(0, f[i][j])
			}
		}
	}
	return result
}

func exp(x [][]complex128) [][]complex128 {
	result := make([][]complex128, len(x))
	for i := range x {
		result[i] = make([]complex128, len(x[i]))
		for j := range x[i] {
			result[i][j] = cmplx.Exp(x[i][j])
		}
	}
	return result
}

func multiply(x1 [][]float64, x2 [][]complex128) ([][]complex128, error) {
	if len(x1) != len(x2) {
		return nil, fmt.Errorf("the power of the slices (x1, x2) does not match on multiply()")
	}

	result := make([][]complex128, len(x1))

	for i := range x1 {
		if len(x1[i]) != len(x2[i]) {
			return nil, fmt.Errorf("the power of the slices (x1[i], x2[i]) does not match")
		}

		result[i] = make([]complex128, len(x1[i]))
		for j := range x1[i] {
			result[i][j] = complex(x1[i][j], 0) * x2[i][j]
		}
	}

	return result, nil
}

func linspace(start, end float64, n int) []float64 {
	if n <= 0 {
		return nil
	}
	if n == 1 {
		return []float64{start}
	}

	step := (end - start) / float64(n-1)
	result := make([]float64, n)
	for i := 0; i < n; i++ {
		result[i] = start + float64(i)*step
	}
	result[n-1] = end
	return result
}

// Noise substuctions here

func spectralSubtraction(x1 [][]float64, x2 []float64, oversubtractionFactor float64) ([][]float64, error) {
	if len(x1) != len(x2) {
		return nil, fmt.Errorf("the power of the slices (x1, x2) does not match on noiseSubtract()")
	}
	reshapedNoise := make([]float64, len(x2))
	for i, v := range x2 {
		reshapedNoise[i] = v * oversubtractionFactor
	}
	result := make([][]float64, len(x1))
	for i := range x1 {
		result[i] = make([]float64, len(x1[i]))
		for j := range x1[i] {
			result[i][j] = x1[i][j] - reshapedNoise[i]
			if result[i][j] < 0 {
				result[i][j] = 0
			}
		}
	}
	return result, nil
}

func noiseGateSubtraction(x1 [][]float64, x2 []float64, thresholdDb float64) ([][]float64, error) {
	subtracted, err := spectralSubtraction(x1, x2, 2.0)
	if err != nil {
		return nil, err
	}

	maxPower := 0.0
	for i := range subtracted {
		for _, v := range subtracted[i] {
			power := v * v
			if power > maxPower {
				maxPower = power
			}
		}
	}
	if maxPower == 0 {
		maxPower = 1e-10
	}

	processedSpectrum := make([][]float64, len(subtracted))
	for i := range subtracted {
		processedSpectrum[i] = make([]float64, len(subtracted[i]))
		for j, v := range subtracted[i] {
			power := v * v
			powerDb := 10.0 * math.Log10(power/maxPower+1e-10)

			if powerDb > thresholdDb {
				processedSpectrum[i][j] = v
			} else {
				processedSpectrum[i][j] = 0
			}
		}
	}
	return processedSpectrum, nil
}

func adaptiveSubtraction(x1 [][]float64, x2 []float64, lowFreqFactor, highFreqFactor float64) ([][]float64, error) {
	if len(x1) != len(x2) {
		return nil, fmt.Errorf("the power of the slices (x1, x2) does not match on noiseSubtract()")
	}
	nBins := len(x1)
	freqFactors := linspace(lowFreqFactor, highFreqFactor, nBins)
	reshapedNoise := make([]float64, len(x2))
	for i, v := range x2 {
		reshapedNoise[i] = v * freqFactors[i]
	}
	result := make([][]float64, nBins)
	for i := range x1 {
		result[i] = make([]float64, len(x1[i]))
		for j := range x1[i] {
			result[i][j] = x1[i][j] - reshapedNoise[i]
			if result[i][j] < 0 {
				result[i][j] = 0
			}
		}
	}
	return result, nil
}

func NormalizeIntoFloat(signal []int) []float64 {
	result := make([]float64, len(signal))
	for i, v := range signal {
		result[i] = float64(v) / math.MaxInt16
	}
	return result
}

func DenormalizeIntoInt(signal []float64) []int {
	result := make([]int, len(signal))
	for i, v := range signal {
		result[i] = int(v * math.MaxInt16)
	}
	return result
}

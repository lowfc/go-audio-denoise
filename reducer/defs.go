package reducer

type NoiseSubstractionMethod int

const (
	SpectralSubtractMethod NoiseSubstractionMethod = 0
	AdaptiveMethod         NoiseSubstractionMethod = 1
	NoiseGateMethod        NoiseSubstractionMethod = 2
)

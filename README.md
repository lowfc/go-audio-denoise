# go-audio-denoise

A Go library for noise reduction in audio recordings.

## Features

Remove background noise from audio files using spectral subtraction algorithm.

This library provides three noise reduction algorithms:
- Spectral Subtract Method
- Adaptive Method
- Noise Gate Method

Try all on your data and choose the most suitable one.

## Demo

Here is voice recording with a lot of harmonic noise:

<img src="https://github.com/lowfc/go-audio-denoise/assets/Noised.png">

<br>

Let's apply all the algorithms and see the result.

<br>

Spectral Subtract:
<img src="https://github.com/lowfc/go-audio-denoise/assets/SpectralSubtract.png">

Noise Gate:
<img src="https://github.com/lowfc/go-audio-denoise/assets/NoiseGate.png">

Adaptive:
<img src="https://github.com/lowfc/go-audio-denoise/assets/Adaptive.png">

## Installation

```bash
go get https://github.com/lowfc/go-audio-denoise
```

## Usage

```go
import "github.com/yourusername/go-audio-denoise"

// Example usage coming soon
```

## License

MIT License.
# go-audio-denoise

A Go library for noise reduction in audio recordings. It works with 16bit PCM input. Mono and stereo.

## Features

Remove background noise from audio files using spectral subtraction algorithm.

This library provides three noise reduction algorithms:
- Spectral Subtract Method
- Adaptive Method
- Noise Gate Method

Try all on your data and choose the most suitable one.

## Demo

Here is voice recording with a lot of harmonic noise:

<img src="assets/Noised.png">

<br>

Let's apply all the algorithms and see the result.

<br>

Spectral Subtract:
<img src="assets/SpectralSubtract.png">

Noise Gate:
<img src="assets/NoiseGate.png">

Adaptive:
<img src="assets/Adaptive.png">

## Installation

```bash
go get github.com/lowfc/go-audio-denoise
```

## Usage

```go
import "github.com/lowfc/go-audio-denoise"

// Example usage coming soon
```

## License

MIT License.
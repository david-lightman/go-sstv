package modem

import (
	"bytes"
	"encoding/binary"
	"image"
	"io"
)

const (
	SampleRate = 48000.0
	SyncFreq   = 1200.0
	PorchFreq  = 1500.0
	BlackFreq  = 1500.0
	WhiteFreq  = 2300.0
)

type Martin1 struct {
	osc *Oscillator
}

func NewMartin1() *Martin1 {
	return &Martin1{
		osc: NewOscillator(SampleRate),
	}
}

func (m *Martin1) Name() string {
	return "Martin 1"
}

func (m *Martin1) Encode(img image.Image) (io.Reader, error) {
	buffer := new(bytes.Buffer)

	// NEW: Keep track of fractional samples so we never drift!
	var sampleRemainder float64

	// Helper to write a specific frequency for a given duration
	writeTone := func(freq float64, durationMs float64) {
		exactSamples := (durationMs / 1000.0) * SampleRate
		totalSamplesFloat := exactSamples + sampleRemainder

		samplesToWrite := int(totalSamplesFloat)
		sampleRemainder = totalSamplesFloat - float64(samplesToWrite)

		for i := 0; i < samplesToWrite; i++ {
			sample := m.osc.NextSample(freq)
			binary.Write(buffer, binary.LittleEndian, sample)
		}
	}

	// 1. Generate VIS Header for Martin 1 (Code 44)
	writeTone(1900.0, 300.0) // Leader tone
	writeTone(1200.0, 10.0)  // Break
	writeTone(1900.0, 300.0) // Leader tone
	writeTone(1200.0, 30.0)  // START bit

	// Data bits (LSB first) for 44 (0010110 in 7-bit binary)
	bits := []int{0, 0, 1, 1, 0, 1, 0}
	for _, b := range bits {
		if b == 1 {
			writeTone(1100.0, 30.0) // '1' bit
		} else {
			writeTone(1300.0, 30.0) // '0' bit
		}
	}
	writeTone(1100.0, 30.0) // Even Parity bit
	writeTone(1200.0, 30.0) // STOP bit

	// 2. Scan Image Data
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	pixelDuration := 146.432 / float64(width)

	for y := 0; y < height; y++ {
		// Sync & Porch
		writeTone(1200.0, 4.862)
		writeTone(1500.0, 0.572)

		// Green Scan
		for x := 0; x < width; x++ {
			_, g, _, _ := img.At(x, y).RGBA()
			g8 := float64(g >> 8)
			freq := BlackFreq + (g8/255.0)*(WhiteFreq-BlackFreq)
			writeTone(freq, pixelDuration)
		}

		// Separator
		writeTone(1500.0, 0.572)

		// Blue Scan
		for x := 0; x < width; x++ {
			_, _, b, _ := img.At(x, y).RGBA()
			b8 := float64(b >> 8)
			freq := BlackFreq + (b8/255.0)*(WhiteFreq-BlackFreq)
			writeTone(freq, pixelDuration)
		}

		// Separator
		writeTone(1500.0, 0.572)

		// Red Scan
		for x := 0; x < width; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			r8 := float64(r >> 8)
			freq := BlackFreq + (r8/255.0)*(WhiteFreq-BlackFreq)
			writeTone(freq, pixelDuration)
		}

		// End of line separator
		writeTone(1500.0, 0.572)
	}

	return buffer, nil
}

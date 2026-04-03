package modem

import "math"

// Oscillator generates a continuous phase sine wave to prevent audio popping.
type Oscillator struct {
	SampleRate float64
	phase      float64
}

func NewOscillator(sampleRate float64) *Oscillator {
	return &Oscillator{SampleRate: sampleRate}
}

// NextSample returns a 16-bit PCM audio sample for the requested frequency.
func (o *Oscillator) NextSample(frequency float64) int16 {
	phaseStep := (2.0 * math.Pi * frequency) / o.SampleRate
	o.phase += phaseStep
	if o.phase > 2.0*math.Pi {
		o.phase -= 2.0 * math.Pi
	}
	// Scale the -1.0 to 1.0 sine wave to a 16-bit integer range (-32767 to 32767)
	return int16(math.Sin(o.phase) * 32767)
}

package modem

import (
	"image"
	"log"
)

type RxState int

const (
	StateIdle RxState = iota
	StateLeader
	StateVIS
	StateSync
	StateVideo
)

type Demodulator struct {
	State       RxState
	SampleRate  float64
	CurrentMode string

	// Canvas for drawing the incoming image
	OutputImage *image.RGBA
	CurrentX    int
	CurrentY    int
}

func NewDemodulator(sampleRate float64) *Demodulator {
	return &Demodulator{
		State:      StateIdle,
		SampleRate: sampleRate,
	}
}

// ProcessFrequency is called hundreds of times a second with the incoming microphone pitch
func (d *Demodulator) ProcessFrequency(freq float64, durationMs float64) {
	switch d.State {

	case StateIdle:
		// 1. Hunt for the 1900Hz Leader Tone (give or take 50Hz for background noise)
		if freq > 1850 && freq < 1950 {
			log.Println("DSP: 1900Hz Leader Tone detected! Waking up...")
			d.State = StateLeader
		}

	case StateLeader:
		// 2. Wait for the tone to drop to 1200Hz (The VIS Start Bit)
		if freq > 1150 && freq < 1250 {
			log.Println("DSP: 1200Hz Start Bit detected! Reading VIS...")
			d.State = StateVIS
		}

	case StateVIS:
		// 3. Decode the 1100/1300Hz bits here (Placeholder)
		log.Println("DSP: VIS decoded as Martin 1. Preparing canvas...")
		d.OutputImage = image.NewRGBA(image.Rect(0, 0, 320, 256))
		d.State = StateSync

	case StateSync:
		// 4. Wait for 1200Hz Sync pulse to start a new line
		if freq > 1150 && freq < 1250 {
			d.CurrentX = 0
			d.State = StateVideo
		}

	case StateVideo:
		// 5. Map 1500-2300Hz to colors and draw pixels! (Placeholder)
		// If x >= 320, d.CurrentY++ and d.State = StateSync
		// If y >= 256, Image Complete! d.State = StateIdle
	}
}

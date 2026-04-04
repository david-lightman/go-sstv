package modem

import (
	"image"
	"image/color"
	"image/draw"
	"log"
	"sync"
)

const (
	leaderWindowSamples       = 480
	leaderSlideSamples        = 240
	syncWindowSamples         = 48
	syncSlideSamples          = 10
	imageHeight               = 256
	signalPresenceThreshold   = 256
	syncLossTimeoutSeconds    = 1.0
	silenceLossTimeoutSeconds = 1.2
)

type RxState int

const (
	StateIdle RxState = iota
	StateSyncHunted
	StateVideo
)

type Demodulator struct {
	State       RxState
	SampleRate  float64
	OutputImage *image.RGBA
	ImageMu     *sync.RWMutex
	CurrentY    int

	buffer          []int16
	inSync          bool
	leaderCount     int
	activeDecode    bool
	syncLossSamples int
	silentSamples   int

	// Callbacks to update the Fyne UI
	OnStart    func()
	OnLineDone func()
	OnComplete func()
	OnAbort    func(string)
}

func NewDemodulator(sampleRate float64) *Demodulator {
	return &Demodulator{
		State:      StateIdle,
		SampleRate: sampleRate,
	}
}

func (d *Demodulator) lockImage() {
	if d.ImageMu != nil {
		d.ImageMu.Lock()
	}
}

func (d *Demodulator) unlockImage() {
	if d.ImageMu != nil {
		d.ImageMu.Unlock()
	}
}

func (d *Demodulator) syncLossTimeoutSamples() int {
	return int(d.SampleRate * syncLossTimeoutSeconds)
}

func (d *Demodulator) silenceTimeoutSamples() int {
	return int(d.SampleRate * silenceLossTimeoutSeconds)
}

func (d *Demodulator) clearOutputImage() {
	if d.OutputImage == nil {
		return
	}
	d.lockImage()
	draw.Draw(d.OutputImage, d.OutputImage.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	d.unlockImage()
}

func (d *Demodulator) beginReceive() {
	log.Println("DSP: 1900Hz Leader Detected! Handshake complete. Waiting for Line 0 Sync...")
	d.State = StateSyncHunted
	d.CurrentY = 0
	d.activeDecode = true
	d.inSync = false
	d.syncLossSamples = 0
	d.silentSamples = 0
	d.leaderCount = 0
	d.clearOutputImage()
	if d.OnStart != nil {
		d.OnStart()
	}
}

func (d *Demodulator) resetReceiveState() {
	d.State = StateIdle
	d.CurrentY = 0
	d.buffer = nil
	d.inSync = false
	d.leaderCount = 0
	d.activeDecode = false
	d.syncLossSamples = 0
	d.silentSamples = 0
}

func (d *Demodulator) finishReceive() {
	if d.OnComplete != nil {
		d.OnComplete()
	}
	d.resetReceiveState()
}

func (d *Demodulator) abortReceive(reason string) {
	if d.activeDecode && d.OnAbort != nil {
		d.OnAbort(reason)
	}
	d.resetReceiveState()
}

func (d *Demodulator) Reset() {
	d.resetReceiveState()
}

func (d *Demodulator) trackSignalPresence(chunk []int16) {
	if !d.activeDecode {
		return
	}

	peak := 0
	for _, sample := range chunk {
		value := int(sample)
		if value < 0 {
			value = -value
		}
		if value > peak {
			peak = value
		}
	}

	if peak < signalPresenceThreshold {
		d.silentSamples += len(chunk)
	} else {
		d.silentSamples = 0
	}
}

// measureFreq uses fractional zero-crossings for extreme sub-sample accuracy
func measureFreq(samples []int16, sampleRate float64) float64 {
	var crossings []float64
	for i := 1; i < len(samples); i++ {
		v1 := float64(samples[i-1])
		v2 := float64(samples[i])
		if (v1 <= 0 && v2 > 0) || (v1 > 0 && v2 <= 0) {
			// Find the exact fractional point the wave crossed zero
			fraction := v1 / (v1 - v2)
			crossings = append(crossings, float64(i-1)+fraction)
		}
	}
	if len(crossings) < 2 {
		return 0
	}
	// Average the distance between crossings to find the period length
	avgPeriod := (crossings[len(crossings)-1] - crossings[0]) / float64(len(crossings)-1)
	return (sampleRate / avgPeriod) / 2.0 // Divide by 2 because crossings are half-waves
}

// ProcessSamples streams raw audio into the state machine
func (d *Demodulator) ProcessSamples(chunk []int16) {
	if len(chunk) == 0 {
		return
	}

	d.trackSignalPresence(chunk)
	if d.activeDecode && d.silentSamples >= d.silenceTimeoutSamples() {
		log.Println("DSP: Receive aborted due to signal loss.")
		d.abortReceive("signal lost")
		return
	}

	d.buffer = append(d.buffer, chunk...)

	for {
		switch d.State {
		case StateIdle:
			if len(d.buffer) < leaderWindowSamples {
				return
			}
			freq := measureFreq(d.buffer[:leaderWindowSamples], d.SampleRate)
			if freq > 1800 && freq < 2000 {
				d.leaderCount++
				if d.leaderCount > 10 {
					d.beginReceive()
				}
			} else {
				d.leaderCount = 0
			}
			d.buffer = d.buffer[leaderSlideSamples:]

		case StateSyncHunted:
			if len(d.buffer) < syncWindowSamples {
				return
			}

			if d.activeDecode && d.syncLossSamples >= d.syncLossTimeoutSamples() {
				log.Println("DSP: Receive aborted due to sync timeout.")
				d.abortReceive("sync lost")
				return
			}

			freq := measureFreq(d.buffer[:syncWindowSamples], d.SampleRate)
			if freq > 1100 && freq < 1300 {
				d.inSync = true
				d.syncLossSamples = 0
			} else if d.inSync && freq > 1400 {
				d.inSync = false
				d.State = StateVideo
				d.syncLossSamples = 0
			} else if d.activeDecode {
				d.syncLossSamples += syncSlideSamples
			}
			d.buffer = d.buffer[syncSlideSamples:]

		case StateVideo:
			lineSamples := int((441.584 / 1000.0) * d.SampleRate)

			if len(d.buffer) < lineSamples+64 {
				return
			}

			d.decodeLine(d.buffer[:lineSamples+64])

			if d.OnLineDone != nil {
				d.OnLineDone()
			}

			d.buffer = d.buffer[lineSamples:] // Discard the consumed line
			d.CurrentY++

			if d.CurrentY >= imageHeight {
				log.Println("DSP: Image Complete!")
				d.finishReceive()
				return
			} else {
				d.State = StateSyncHunted
				d.syncLossSamples = 0
			}
		}
	}
}

// decodeLine slices the audio buffer into Green, Blue, and Red pixels
func (d *Demodulator) decodeLine(lineData []int16) {
	msToSamples := func(ms float64) float64 { return (ms / 1000.0) * d.SampleRate }

	porchSamples := msToSamples(0.572)
	colorSamples := msToSamples(146.432)
	sepSamples := msToSamples(0.572)
	pixelSamples := colorSamples / 320.0

	// Helper to map 1500-2300Hz to 0-255 color values
	mapColor := func(f float64) uint8 {
		if f < 1500 {
			return 0
		}
		if f > 2300 {
			return 255
		}
		return uint8(((f - 1500) / 800.0) * 255.0)
	}

	// Read a sliding 64-sample window centered exactly on the pixel to get a clean frequency
	getFreq := func(center float64) float64 {
		start := int(center) - 32
		end := int(center) + 32
		if start < 0 {
			start = 0
		}
		if end > len(lineData) {
			end = len(lineData)
		}
		return measureFreq(lineData[start:end], d.SampleRate)
	}

	if d.OutputImage != nil {
		d.lockImage()
		defer d.unlockImage()
	}

	for x := 0; x < 320; x++ {
		// Martin 1 Order: Green -> Blue -> Red
		gCenter := porchSamples + float64(x)*pixelSamples + (pixelSamples / 2)
		gFreq := getFreq(gCenter)

		bCenter := porchSamples + colorSamples + sepSamples + float64(x)*pixelSamples + (pixelSamples / 2)
		bFreq := getFreq(bCenter)

		rCenter := porchSamples + (colorSamples * 2) + (sepSamples * 2) + float64(x)*pixelSamples + (pixelSamples / 2)
		rFreq := getFreq(rCenter)

		if d.OutputImage != nil {
			d.OutputImage.Set(x, d.CurrentY, color.RGBA{
				R: mapColor(rFreq),
				G: mapColor(gFreq),
				B: mapColor(bFreq),
				A: 255,
			})
		}
	}
}

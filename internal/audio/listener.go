package audio

import (
	"fmt"

	"github.com/gen2brain/malgo"
)

type Listener struct {
	ctx         *malgo.AllocatedContext
	device      *malgo.Device
	SampleChunk chan []int16
}

// GetInputDevices returns a list of available microphone/capture device names.
func GetInputDevices() ([]string, error) {
	// Pass 'nil' for the log function to silence the verbose malgo logs
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}
	defer ctx.Free()

	devices, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, d := range devices {
		names = append(names, d.Name())
	}
	return names, nil
}

// NewListener creates a new microphone capture device attached to the specified name.
func NewListener(deviceName string) (*Listener, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to init audio context: %w", err)
	}

	sampleChan := make(chan []int16, 100)

	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
	deviceConfig.Capture.Format = malgo.FormatS16
	deviceConfig.Capture.Channels = 1
	deviceConfig.SampleRate = 48000
	deviceConfig.Alsa.NoMMap = 1

	// If a specific device was requested (and not "Default"), find its hardware ID
	if deviceName != "" && deviceName != "Default" {
		devices, err := ctx.Devices(malgo.Capture)
		if err == nil {
			// FIX: Use the index (i) to prevent Go Garbage Collector pointer issues
			for i := range devices {
				if devices[i].Name() == deviceName {
					deviceConfig.Capture.DeviceID = devices[i].ID.Pointer()
					break
				}
			}
		}
	}

	onRecvFrames := func(pOutputSample, pInputSamples []byte, framecount uint32) {
		sampleCount := int(framecount)
		chunk := make([]int16, sampleCount)

		for i := 0; i < sampleCount; i++ {
			chunk[i] = int16(pInputSamples[i*2]) | (int16(pInputSamples[i*2+1]) << 8)
		}

		select {
		case sampleChan <- chunk:
		default:
		}
	}

	deviceCallbacks := malgo.DeviceCallbacks{
		Data: onRecvFrames,
	}

	device, err := malgo.InitDevice(ctx.Context, deviceConfig, deviceCallbacks)
	if err != nil {
		ctx.Free()
		return nil, fmt.Errorf("failed to init audio device: %w", err)
	}

	return &Listener{
		ctx:         ctx,
		device:      device,
		SampleChunk: sampleChan,
	}, nil
}

func (l *Listener) Start() error {
	return l.device.Start()
}

func (l *Listener) Stop() error {
	if l.device == nil {
		return nil
	}
	return l.device.Stop()
}

func (l *Listener) Close() {
	if l.device != nil {
		l.device.Uninit()
	}
	if l.ctx != nil {
		l.ctx.Free()
	}
	close(l.SampleChunk)
}

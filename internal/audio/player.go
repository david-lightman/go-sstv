package audio

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

var (
	sharedCtx *oto.Context
	initErr   error
	once      sync.Once
)

type Player struct {
	context *oto.Context
}

// NewPlayer returns an audio player, safely reusing the global Oto context.
func NewPlayer() (*Player, error) {
	once.Do(func() {
		// 48kHz, 1 channel (mono), 2 bytes per sample (16-bit)
		op := &oto.NewContextOptions{
			SampleRate:   48000,
			ChannelCount: 1,
			Format:       oto.FormatSignedInt16LE,
		}
		var ready chan struct{}
		sharedCtx, ready, initErr = oto.NewContext(op)
		if initErr == nil {
			<-ready // Wait for the audio hardware to be ready
		}
	})

	if initErr != nil {
		return nil, initErr
	}

	return &Player{context: sharedCtx}, nil
}

// Play blocks until the audio finishes, or until the abort channel is triggered.
func (p *Player) Play(pcmData io.Reader, abortChan chan bool) error {
	b, err := io.ReadAll(pcmData)
	if err != nil {
		return err
	}

	player := p.context.NewPlayer(bytes.NewReader(b))
	player.Play()

	// Wait for playback to finish or for an abort signal
	for player.IsPlaying() {
		select {
		case <-abortChan:
			player.Pause() // Oto's way of stopping playback mid-stream
			player.Close()
			return fmt.Errorf("playback aborted by user")
		default:
			time.Sleep(50 * time.Millisecond)
		}
	}

	player.Close()
	return nil
}

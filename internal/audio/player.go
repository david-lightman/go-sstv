package audio

import (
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
	player := p.context.NewPlayer(pcmData)
	player.Play()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-abortChan:
			player.Pause()
			return fmt.Errorf("playback aborted by user")
		case <-ticker.C:
			if err := player.Err(); err != nil {
				return err
			}
			if !player.IsPlaying() && player.BufferedSize() == 0 {
				return nil
			}
		}
	}
}

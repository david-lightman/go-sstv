package modem

import (
	"image"
	"io"
)

// Modulator defines the contract for all SSTV modes.
type Modulator interface {
	// Encode takes an image and returns an io.Reader stream of 16-bit PCM audio bytes.
	Encode(img image.Image) (io.Reader, error)
	Name() string
}

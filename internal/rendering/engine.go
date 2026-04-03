package rendering

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io/ioutil"

	"github.com/golang/freetype"
	"golang.org/x/image/font"
)

// RenderOptions holds styling details for the text.
type RenderOptions struct {
	FontPath string
	FontSize float64
	DPI      float64
	Color    color.Color
}

// Engine handles the task of drawing text onto images.
type Engine struct{}

// NewEngine creates a new rendering engine.
func NewEngine() *Engine {
	return &Engine{}
}

// RenderTextOnImage creates a new image with the given text drawn on it.
func (e *Engine) RenderTextOnImage(baseImg image.Image, text string, options RenderOptions) (image.Image, error) {
	fontBytes, err := ioutil.ReadFile(options.FontPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font file: %w", err)
	}
	f, err := freetype.ParseFont(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse font: %w", err)
	}

	bounds := baseImg.Bounds()
	newImg := image.NewRGBA(bounds)
	draw.Draw(newImg, bounds, baseImg, image.Point{}, draw.Src)

	c := freetype.NewContext()
	c.SetDPI(options.DPI)
	c.SetFont(f)
	c.SetFontSize(options.FontSize)
	c.SetClip(newImg.Bounds())
	c.SetDst(newImg)
	c.SetSrc(image.NewUniform(options.Color))
	c.SetHinting(font.HintingFull)

	pt := freetype.Pt(10, 10+int(c.PointToFixed(options.FontSize)>>6))
	_, err = c.DrawString(text, pt)
	if err != nil {
		return nil, fmt.Errorf("failed to draw text: %w", err)
	}

	return newImg, nil
}

package rendering

import (
	"fmt"
	"image"
	"image/color"
	"io/ioutil"
	"strings"

	"github.com/golang/freetype"
	"golang.org/x/image/draw" // NEW: High-quality scaling
	"golang.org/x/image/font"
)

type RenderOptions struct {
	FontPath          string
	FontSize          float64
	DPI               float64
	Color             color.Color
	DrawBackgroundBox bool // NEW: User setting for text visibility
}

type Engine struct{}

func NewEngine() *Engine { return &Engine{} }

// FormatImage resizes and letterboxes an image to exact target dimensions.
func (e *Engine) FormatImage(src image.Image, targetW, targetH int) image.Image {
	bounds := src.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	ratioSrc := float64(srcW) / float64(srcH)
	ratioDst := float64(targetW) / float64(targetH)

	var drawW, drawH int
	if ratioSrc > ratioDst {
		drawW = targetW
		drawH = int(float64(targetW) / ratioSrc)
	} else {
		drawH = targetH
		drawW = int(float64(targetH) * ratioSrc)
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)

	offsetX := (targetW - drawW) / 2
	offsetY := (targetH - drawH) / 2
	dstRect := image.Rect(offsetX, offsetY, offsetX+drawW, offsetY+drawH)

	// High-quality BiLinear scaling
	draw.BiLinear.Scale(dst, dstRect, src, bounds, draw.Over, nil)
	return dst
}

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

	lineHeight := c.PointToFixed(options.FontSize * 1.2)
	pt := freetype.Pt(10, 10+int(c.PointToFixed(options.FontSize)>>6))

	for _, line := range strings.Split(text, "\n") {
		if options.DrawBackgroundBox {
			// Draw a semi-transparent dark box behind the text
			boxRect := image.Rect(5, int(pt.Y>>6)-int(options.FontSize), bounds.Max.X-5, int(pt.Y>>6)+5)
			draw.Draw(newImg, boxRect, &image.Uniform{color.RGBA{0, 0, 0, 150}}, image.Point{}, draw.Over)
		}
		_, err = c.DrawString(line, pt)
		if err != nil {
			return nil, fmt.Errorf("failed to draw text line: %w", err)
		}
		pt.Y += lineHeight
	}

	return newImg, nil
}

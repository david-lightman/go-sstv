package rendering

import (
	"fmt"
	"image"
	"image/color"
	"io/ioutil"
	"strings"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
)

type RenderOptions struct {
	FontPath          string
	FontSize          float64
	DPI               float64
	Color             color.Color
	DrawBackgroundBox bool
	Position          string // NEW: 9-point anchor position
}

type Engine struct{}

func NewEngine() *Engine { return &Engine{} }

func (e *Engine) FormatImage(src image.Image, targetW, targetH int) image.Image {
	bounds := src.Bounds()
	ratioSrc := float64(bounds.Dx()) / float64(bounds.Dy())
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

	draw.BiLinear.Scale(dst, dstRect, src, bounds, draw.Over, nil)
	return dst
}

func (e *Engine) RenderTextOnImage(baseImg image.Image, text string, options RenderOptions) (image.Image, error) {
	fontBytes, err := ioutil.ReadFile(options.FontPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font file: %w", err)
	}

	f, err := truetype.Parse(fontBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse font: %w", err)
	}

	bounds := baseImg.Bounds()
	newImg := image.NewRGBA(bounds)
	draw.Draw(newImg, bounds, baseImg, image.Point{}, draw.Src)

	face := truetype.NewFace(f, &truetype.Options{Size: options.FontSize, DPI: options.DPI, Hinting: font.HintingFull})
	defer face.Close()

	lines := strings.Split(text, "\n")
	metrics := face.Metrics()
	lineHeight := metrics.Height.Ceil()
	totalHeight := len(lines) * lineHeight

	// Measure maximum width of the text block for the tight box
	maxWidth := 0
	for _, line := range lines {
		w := font.MeasureString(face, line).Ceil()
		if w > maxWidth {
			maxWidth = w
		}
	}

	padX, padY := 15, 10

	// --- POSITION MATH ---
	// 1. Determine Y Coordinate
	startY := (bounds.Dy() - totalHeight) / 2 // Default: Middle
	if strings.Contains(options.Position, "Top") {
		startY = padY
	} else if strings.Contains(options.Position, "Bottom") {
		startY = bounds.Dy() - totalHeight - padY
	}

	// 2. Determine X Coordinate (Center of the text block)
	blockCenterX := bounds.Dx() / 2 // Default: Center
	if strings.Contains(options.Position, "Left") {
		blockCenterX = padX + (maxWidth / 2)
	} else if strings.Contains(options.Position, "Right") {
		blockCenterX = bounds.Dx() - padX - (maxWidth / 2)
	}

	// Draw tight background box if requested
	if options.DrawBackgroundBox && len(strings.TrimSpace(text)) > 0 {
		boxX1 := blockCenterX - (maxWidth / 2) - padX
		boxX2 := blockCenterX + (maxWidth / 2) + padX
		boxRect := image.Rect(boxX1, startY-padY, boxX2, startY+totalHeight+padY)
		draw.Draw(newImg, boxRect, &image.Uniform{color.RGBA{0, 0, 0, 150}}, image.Point{}, draw.Over)
	}

	c := freetype.NewContext()
	c.SetDPI(options.DPI)
	c.SetFont(f)
	c.SetFontSize(options.FontSize)
	c.SetClip(newImg.Bounds())
	c.SetDst(newImg)
	c.SetSrc(image.NewUniform(options.Color))
	c.SetHinting(font.HintingFull)

	// Draw text perfectly centered within its allocated block
	currentY := startY + metrics.Ascent.Ceil()
	for _, line := range lines {
		w := font.MeasureString(face, line).Ceil()
		startX := blockCenterX - (w / 2)
		_, err = c.DrawString(line, freetype.Pt(startX, currentY))
		if err != nil {
			return nil, err
		}
		currentY += lineHeight
	}

	return newImg, nil
}

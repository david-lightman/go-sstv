package main

import (
	"image"
	"image/color"
	"image/draw"
	"log"

	imageservice "github.com/david-lightman/go-sstv/internal/image"
	messageservice "github.com/david-lightman/go-sstv/internal/message"
	"github.com/david-lightman/go-sstv/internal/rendering"
	"github.com/david-lightman/go-sstv/internal/ui"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

func main() {
	log.Println("Application starting...")

	imgSvc := imageservice.NewService()
	msgSvc := messageservice.NewService()
	rptSvc := messageservice.NewReportService() // Init report service
	renderer := rendering.NewEngine()

	baseImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(baseImg, baseImg.Bounds(), &image.Uniform{color.RGBA{20, 40, 60, 255}}, image.Point{}, draw.Src)
	imgSvc.Add("background_dark", baseImg)

	// Inject all services
	controller := workflow.NewController(imgSvc, msgSvc, rptSvc, renderer)

	appUI := ui.NewAppUI(controller)
	appUI.Start()
}

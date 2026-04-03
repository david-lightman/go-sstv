package main

import (
	"image"
	"image/color"
	"image/draw"
	"log"

	"github.com/david-lightman/go-sstv/internal/config"
	imageservice "github.com/david-lightman/go-sstv/internal/image"
	messageservice "github.com/david-lightman/go-sstv/internal/message"
	"github.com/david-lightman/go-sstv/internal/rendering"
	"github.com/david-lightman/go-sstv/internal/ui"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

func main() {
	log.Println("Application starting...")

	// 1. Load User Config (will create defaults if config.json is missing)
	userConf, _ := config.Load("config.json")
	log.Printf("Loaded Config for Callsign: %s", userConf.Callsign)

	imgSvc := imageservice.NewService()
	msgSvc := messageservice.NewService()
	renderer := rendering.NewEngine()

	// 2. Pre-populate test data
	baseImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(baseImg, baseImg.Bounds(), &image.Uniform{color.RGBA{20, 40, 60, 255}}, image.Point{}, draw.Src)
	imgSvc.Add("background_dark", baseImg)

	msgSvc.AddTemplate("cq_call", "$RSTATION de $STATION\n$RPT from $LOCATION")

	// 3. Initialize Controller & Setup Variables
	controller := workflow.NewController(imgSvc, msgSvc, renderer)

	// Load our permanent config into the controller's registry
	controller.SetVariable("STATION", userConf.Callsign)
	controller.SetVariable("LOCATION", userConf.Location)
	controller.SetVariable("GRID", userConf.Grid)
	controller.SetVariable("RPT", "P5") // Set initial default for dropdown

	// 4. Start UI
	appUI := ui.NewAppUI(controller)
	appUI.Start()
}

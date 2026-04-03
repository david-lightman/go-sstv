package ui

import (
	"image"
	"image/color"
	"image/draw"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

type AppUI struct {
	controller *workflow.Controller
	app        fyne.App
	mainWindow fyne.Window

	txDisplay      *canvas.Image
	stationIDEntry *widget.Entry

	// NEW: References for the queue UI
	queueData []string
	queueList *widget.List
}

func NewAppUI(controller *workflow.Controller) *AppUI {
	a := app.NewWithID("com.example.gosstv")
	w := a.NewWindow("Go-SSTV Image Formatter")

	blankImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(blankImg, blankImg.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	txImg := canvas.NewImageFromImage(blankImg)
	txImg.FillMode = canvas.ImageFillContain

	ui := &AppUI{
		controller:     controller,
		app:            a,
		mainWindow:     w,
		txDisplay:      txImg,
		stationIDEntry: widget.NewEntry(),
		queueData:      []string{},
	}

	// Initialize the list widget
	ui.queueList = widget.NewList(
		func() int { return len(ui.queueData) },
		func() fyne.CanvasObject { return widget.NewLabel("Template") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(ui.queueData[id])
		},
	)

	return ui
}

// buildTxDisplay, buildRxDisplay are unchanged...

func (a *AppUI) buildTxDisplay() fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(color.Black), a.txDisplay)
}

func (a *AppUI) buildRxDisplay() fyne.CanvasObject {
	text := canvas.NewText("RX Display", color.White)
	text.Alignment = fyne.TextAlignCenter
	return container.NewStack(canvas.NewRectangle(color.Black), text)
}

func (a *AppUI) buildControlPanel() fyne.CanvasObject {
	a.stationIDEntry.SetPlaceHolder("Enter Callsign...")

	generateButton := widget.NewButton("Generate & Queue", func() {
		callsign := a.stationIDEntry.Text
		if callsign == "" {
			return
		}

		data := map[string]string{"CALLSIGN": callsign}
		finalImg, err := a.controller.GenerateImageFromTemplate("background_dark", "cq_call", data)
		if err != nil {
			log.Printf("Error: %v", err)
			return
		}

		// Update TX Display
		a.txDisplay.Image = finalImg
		a.txDisplay.Refresh()

		// Update the Queue Logic
		msg := "Sent to " + callsign
		a.queueData = append([]string{msg}, a.queueData...) // Add to top of list
		a.queueList.Refresh()

		log.Println("Image generated and added to queue history.")
	})

	return container.NewVBox(
		widget.NewLabelWithStyle("CONTROLS", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		a.stationIDEntry,
		generateButton,
	)
}

func (a *AppUI) Start() {
	log.Println("Starting UI...")

	topLayout := container.NewGridWithColumns(3,
		a.buildTxDisplay(),
		a.buildRxDisplay(),
		a.buildControlPanel(),
	)

	// Wrap the list in a scroll container and add a header
	bottomLayout := container.NewBorder(
		widget.NewLabelWithStyle("MESSAGE HISTORY", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nil, nil, nil,
		a.queueList,
	)

	mainSplit := container.NewVSplit(topLayout, bottomLayout)
	mainSplit.Offset = 0.6 // Give the bottom panel more room

	a.mainWindow.SetContent(mainSplit)
	a.mainWindow.Resize(fyne.NewSize(900, 700))
	a.mainWindow.ShowAndRun()
}

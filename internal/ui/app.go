package ui

import (
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/david-lightman/go-sstv/internal/rendering"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

// --- CUSTOM CLICKABLE GALLERY THUMBNAIL WIDGET ---
type clickableGalleryItem struct {
	widget.BaseWidget
	img           *canvas.Image
	onTapped      func()
	onRightTapped func(*fyne.PointEvent)
}

func newClickableGalleryItem(img *canvas.Image, tap func(), rightTap func(*fyne.PointEvent)) *clickableGalleryItem {
	c := &clickableGalleryItem{img: img, onTapped: tap, onRightTapped: rightTap}
	c.ExtendBaseWidget(c)
	return c
}
func (c *clickableGalleryItem) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.img)
}
func (c *clickableGalleryItem) Tapped(_ *fyne.PointEvent) {
	if c.onTapped != nil {
		c.onTapped()
	}
}
func (c *clickableGalleryItem) TappedSecondary(pe *fyne.PointEvent) {
	if c.onRightTapped != nil {
		c.onRightTapped(pe)
	}
}

// --- MAIN APP UI ---
type AppUI struct {
	controller *workflow.Controller
	app        fyne.App
	mainWindow fyne.Window

	txDisplay          *canvas.Image
	remoteStationEntry *widget.Entry
	signalReportSelect *widget.Select
	modeSelect         *widget.Select

	galleryWrap  *fyne.Container
	galleryPaths map[string]string // Maps ID to Hard Drive Path
	currentBgID  string

	queueData []string
	queueList *widget.List

	// Text Settings State
	textColor color.Color
	textBgBox bool
}

func NewAppUI(controller *workflow.Controller) *AppUI {
	a := app.NewWithID("com.example.gosstv")
	w := a.NewWindow("Go-SSTV Image Formatter")

	blankImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(blankImg, blankImg.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	txImg := canvas.NewImageFromImage(blankImg)
	txImg.FillMode = canvas.ImageFillContain

	ui := &AppUI{
		controller:         controller,
		app:                a,
		mainWindow:         w,
		txDisplay:          txImg,
		remoteStationEntry: widget.NewEntry(),
		galleryWrap:        container.NewGridWrap(fyne.NewSize(120, 100)),
		galleryPaths:       make(map[string]string),
		queueData:          []string{},
		currentBgID:        "background_dark",
		textColor:          color.White,
		textBgBox:          true, // Default ON for readability
	}

	ui.queueList = widget.NewList(
		func() int { return len(ui.queueData) },
		func() fyne.CanvasObject { return widget.NewLabel("Template") },
		func(id widget.ListItemID, item fyne.CanvasObject) { item.(*widget.Label).SetText(ui.queueData[id]) },
	)
	return ui
}

func (a *AppUI) buildTxDisplay() fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(color.Black), a.txDisplay)
}
func (a *AppUI) buildRxDisplay() fyne.CanvasObject {
	text := canvas.NewText("RX Display", color.White)
	text.Alignment = fyne.TextAlignCenter
	return container.NewStack(canvas.NewRectangle(color.Black), text)
}

func (a *AppUI) addGalleryItem(id string, filepath string) {
	img, err := a.controller.GetImage(id)
	if err != nil {
		return
	}

	a.galleryPaths[id] = filepath

	thumb := canvas.NewImageFromImage(img)
	thumb.FillMode = canvas.ImageFillContain

	// Wrap in our custom widget to catch left & right clicks
	itemWidget := newClickableGalleryItem(thumb,
		func() {
			// Left Click: Send to TX
			a.currentBgID = id
			a.txDisplay.Image = img
			a.txDisplay.Refresh()
		},
		func(pe *fyne.PointEvent) {
			// Right Click: Context Menu
			menu := fyne.NewMenu("",
				fyne.NewMenuItem("Send to TX Display", func() {
					a.currentBgID = id
					a.txDisplay.Image = img
					a.txDisplay.Refresh()
				}),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("Delete Image", func() {
					chk := widget.NewCheck("Also delete file from hard disk", nil)
					dialog.ShowCustomConfirm("Delete Image", "Delete", "Cancel", container.NewVBox(widget.NewLabel("Remove this image from gallery?"), chk), func(del bool) {
						if del {
							// For Phase 1.5, we just hide it from the gallery wrap to simulate deletion
							// (A full implementation would remove the object from a.galleryWrap.Objects)
							log.Printf("Deleted %s. Hard Disk: %v", id, chk.Checked)
							if chk.Checked && filepath != "" {
								os.Remove(filepath)
							}
						}
					}, a.mainWindow)
				}),
			)
			widget.ShowPopUpMenuAtPosition(menu, a.mainWindow.Canvas(), pe.AbsolutePosition)
		})

	a.galleryWrap.Add(itemWidget)
}

func (a *AppUI) buildGallery() fyne.CanvasObject {
	a.addGalleryItem("background_dark", "") // Default

	loadBtn := widget.NewButton(" + Load Image... ", func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			path := reader.URI().Path()
			id := reader.URI().Name()
			reader.Close()
			if err := a.controller.LoadAndAddImage(path, id); err != nil {
				dialog.ShowError(err, a.mainWindow)
				return
			}
			a.addGalleryItem(id, path)
			a.galleryWrap.Refresh()
		}, a.mainWindow)
		fd.Show()
	})

	header := container.NewHBox(widget.NewLabelWithStyle("IMAGE GALLERY", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), loadBtn)
	return container.NewBorder(header, nil, nil, nil, container.NewVScroll(a.galleryWrap))
}

func (a *AppUI) showSettingsDialog() {
	colorSelect := widget.NewSelect([]string{"White", "Yellow", "Green", "Cyan"}, func(val string) {
		switch val {
		case "Yellow":
			a.textColor = color.RGBA{255, 255, 0, 255}
		case "Green":
			a.textColor = color.RGBA{0, 255, 0, 255}
		case "Cyan":
			a.textColor = color.RGBA{0, 255, 255, 255}
		default:
			a.textColor = color.White
		}
	})
	colorSelect.SetSelected("White")

	bgCheck := widget.NewCheck("Draw Dark Box Behind Text", func(checked bool) { a.textBgBox = checked })
	bgCheck.SetChecked(a.textBgBox)

	content := container.NewVBox(widget.NewLabel("Text Color:"), colorSelect, bgCheck)
	dialog.ShowCustom("Text Formatting Settings", "Close", content, a.mainWindow)
}

func (a *AppUI) buildControlPanel() fyne.CanvasObject {
	a.remoteStationEntry.SetPlaceHolder("Remote Station ($RSTATION)")
	a.remoteStationEntry.OnChanged = func(val string) { a.controller.SetVariable("RSTATION", val) }

	a.signalReportSelect = widget.NewSelect([]string{"P1", "P2", "P3", "P4", "P5"}, func(val string) { a.controller.SetVariable("RPT", val) })
	a.signalReportSelect.SetSelected("P5")

	a.modeSelect = widget.NewSelect([]string{"Martin 1 (320x256)", "Scottie 1 (320x256)", "Robot 36 (320x240)"}, nil)
	a.modeSelect.SetSelected("Martin 1 (320x256)")

	settingsBtn := widget.NewButtonWithIcon("", theme.SettingsIcon(), a.showSettingsDialog)

	generateButton := widget.NewButton("Generate & Queue", func() {
		w, h := 320, 256
		if a.modeSelect.Selected == "Robot 36 (320x240)" {
			h = 240
		}

		opts := rendering.RenderOptions{
			FontPath:          "LiberationSans-Regular.ttf",
			FontSize:          24,
			DPI:               72,
			Color:             a.textColor,
			DrawBackgroundBox: a.textBgBox,
		}

		finalImg, err := a.controller.GenerateImageFromTemplate(a.currentBgID, "cq_call", w, h, opts)
		if err != nil {
			log.Printf("Error: %v", err)
			return
		}

		a.txDisplay.Image = finalImg
		a.txDisplay.Refresh()

		target := a.remoteStationEntry.Text
		if target == "" {
			target = "Unknown"
		}
		a.queueData = append([]string{"Sent to " + target}, a.queueData...)
		a.queueList.Refresh()
	})

	stationControls := container.NewVBox(
		widget.NewLabelWithStyle("SSTV MODE", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}), a.modeSelect,
		widget.NewLabelWithStyle("STATION INFO", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		a.remoteStationEntry, widget.NewLabel("Signal Report:"), a.signalReportSelect,
	)

	return container.NewBorder(
		stationControls,
		container.NewHBox(settingsBtn, generateButton),
		nil, nil, widget.NewLabel(""),
	)
}

func (a *AppUI) Start() {
	log.Println("Starting UI...")
	topLayout := container.NewGridWithColumns(3, a.buildTxDisplay(), a.buildRxDisplay(), a.buildControlPanel())
	bottomLayout := container.NewVSplit(a.buildGallery(), container.NewBorder(widget.NewLabelWithStyle("MESSAGE HISTORY", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, a.queueList))
	mainSplit := container.NewVSplit(topLayout, bottomLayout)
	mainSplit.Offset = 0.5
	a.mainWindow.SetContent(mainSplit)
	a.mainWindow.Resize(fyne.NewSize(1000, 750))
	a.mainWindow.ShowAndRun()
}

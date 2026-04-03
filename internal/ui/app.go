package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/david-lightman/go-sstv/internal/config"
	"github.com/david-lightman/go-sstv/internal/rendering"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

// --- HELPERS FOR COLOR CONVERSION ---
func colorToHex(c color.Color) string {
	r, g, b, a := c.RGBA()
	return fmt.Sprintf("#%02X%02X%02X%02X", uint8(r>>8), uint8(g>>8), uint8(b>>8), uint8(a>>8))
}

func hexToColor(h string) color.Color {
	h = strings.TrimPrefix(h, "#")
	if len(h) == 6 {
		h += "FF"
	}
	if len(h) != 8 {
		return color.White
	}
	val, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return color.White
	}
	return color.RGBA{R: uint8(val >> 24), G: uint8((val >> 16) & 0xFF), B: uint8((val >> 8) & 0xFF), A: uint8(val & 0xFF)}
}

// --- CUSTOM WIDGETS ---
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

type clickableDisplay struct {
	widget.BaseWidget
	content       fyne.CanvasObject
	onRightTapped func(*fyne.PointEvent)
}

func newClickableDisplay(content fyne.CanvasObject, rightTap func(*fyne.PointEvent)) *clickableDisplay {
	c := &clickableDisplay{content: content, onRightTapped: rightTap}
	c.ExtendBaseWidget(c)
	return c
}
func (c *clickableDisplay) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(c.content)
}
func (c *clickableDisplay) TappedSecondary(pe *fyne.PointEvent) {
	if c.onRightTapped != nil {
		c.onRightTapped(pe)
	}
}

// --- MAIN APP UI ---
type AppUI struct {
	controller *workflow.Controller
	app        fyne.App
	mainWindow fyne.Window

	txBgImage        *canvas.Image
	txFloatContainer *fyne.Container
	txFloatBgRect    *canvas.Rectangle
	txPreviewStack   *fyne.Container
	txFinalImage     image.Image

	isTransmitting bool
	abortTx        chan bool
	currentBgID    string
	galleryPaths   map[string]string

	remoteStationEntry *widget.Entry
	signalReportEntry  *widget.SelectEntry
	modeSelect         *widget.Select
	templateSelect     *widget.Select
	messageEditor      *widget.Entry
	transmitBtn        *widget.Button
	galleryWrap        *fyne.Container
	queueList          *widget.List
	logPanel           *widget.Card

	textColor     color.Color
	textColorName string
	textBgBox     bool
	textSize      float64
	textPosition  string
	appTheme      string
	showTxNotif   bool
	showSystemLog bool
}

func NewAppUI(controller *workflow.Controller) *AppUI {
	a := app.NewWithID("com.example.gosstv")
	w := a.NewWindow("Go-SSTV Workspace")

	mainMenu := fyne.NewMainMenu(fyne.NewMenu("File", fyne.NewMenuItem("Quit", func() { a.Quit() })))
	w.SetMainMenu(mainMenu)

	blankImg := image.NewRGBA(image.Rect(0, 0, 320, 256))
	draw.Draw(blankImg, blankImg.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	bgImage := canvas.NewImageFromImage(blankImg)
	bgImage.FillMode = canvas.ImageFillContain

	ui := &AppUI{
		controller:         controller,
		app:                a,
		mainWindow:         w,
		txBgImage:          bgImage,
		txFloatContainer:   container.NewVBox(),
		txFloatBgRect:      canvas.NewRectangle(color.RGBA{0, 0, 0, 150}),
		remoteStationEntry: widget.NewEntry(),
		messageEditor:      widget.NewMultiLineEntry(),
		galleryWrap:        container.NewHBox(),
		galleryPaths:       make(map[string]string),
		currentBgID:        "background_dark",
		textColor:          color.White,
		textBgBox:          true,
		textSize:           24.0,
		textPosition:       "Center",
		appTheme:           "OS",
		showTxNotif:        true,
		showSystemLog:      true,
		abortTx:            make(chan bool),
	}

	ui.txPreviewStack = container.NewStack(ui.txFloatBgRect, container.NewPadded(ui.txFloatContainer))

	ui.queueList = widget.NewList(
		func() int { return len(ui.controller.GetQueue()) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(ui.controller.GetQueue()[id])
		},
	)
	return ui
}

func (a *AppUI) applyTheme(themeName string) {
	a.appTheme = themeName
	switch themeName {
	case "Dark":
		a.app.Settings().SetTheme(theme.DarkTheme())
	case "Light":
		a.app.Settings().SetTheme(theme.LightTheme())
	default:
		a.app.Settings().SetTheme(theme.DefaultTheme())
	}
}

func (a *AppUI) updatePreview() {
	if a.isTransmitting {
		return
	}

	parsedText := a.controller.ParseTemplate(a.messageEditor.Text)
	a.txFloatContainer.RemoveAll()

	for _, line := range strings.Split(parsedText, "\n") {
		t := canvas.NewText(line, a.textColor)
		t.Alignment = fyne.TextAlignCenter
		t.TextSize = float32(a.textSize)
		a.txFloatContainer.Add(container.NewCenter(t))
	}

	if a.textBgBox && len(strings.TrimSpace(parsedText)) > 0 {
		a.txFloatBgRect.Show()
	} else {
		a.txFloatBgRect.Hide()
	}

	a.txPreviewStack.Refresh()
}

func (a *AppUI) loadBackground(id string) {
	if a.isTransmitting {
		return
	}

	w, h := 320, 256
	if a.modeSelect != nil && a.modeSelect.Selected == "Robot 36 (320x240)" {
		h = 240
	}

	bg, err := a.controller.GetFormattedBackground(id, w, h)
	if err == nil {
		a.txBgImage.Image = bg
		a.txBgImage.Refresh()
		a.currentBgID = id
	}
}

// --- DISPLAY COMPONENTS ---
func (a *AppUI) buildTxDisplay() fyne.CanvasObject {
	stack := container.NewStack(
		canvas.NewRectangle(color.Black),
		a.txBgImage,
		container.NewCenter(a.txPreviewStack),
	)

	clickable := newClickableDisplay(stack, func(pe *fyne.PointEvent) {
		menu := fyne.NewMenu("",
			fyne.NewMenuItem("Clear Background", func() { a.loadBackground("background_dark") }),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Save Final Image As...", func() {
				if a.txFinalImage == nil {
					dialog.ShowInformation("No Image", "Preview unavailable.", a.mainWindow)
					return
				}
				defaultName := fmt.Sprintf("tx_%s.png", time.Now().Format("20060102_150405"))
				fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, e error) {
					if e != nil || w == nil {
						return
					}
					defer w.Close()
					png.Encode(w, a.txFinalImage)
				}, a.mainWindow)
				fd.SetFileName(defaultName)
				fd.Show()
			}),
		)
		widget.ShowPopUpMenuAtPosition(menu, a.mainWindow.Canvas(), pe.AbsolutePosition)
	})
	return widget.NewCard("TX Display", "Active Image (Right-click to save)", clickable)
}

func (a *AppUI) buildRxDisplay() fyne.CanvasObject {
	text := canvas.NewText("Awaiting Handshake...", color.Gray{Y: 150})
	text.Alignment = fyne.TextAlignCenter
	stack := container.NewStack(canvas.NewRectangle(color.Black), text)
	return widget.NewCard("RX Display", "Auto-Receiver (Phase 2)", stack)
}

func (a *AppUI) addGalleryItem(id string, filepath string) {
	img, err := a.controller.GetImage(id)
	if err != nil {
		return
	}

	a.galleryPaths[id] = filepath
	thumb := canvas.NewImageFromImage(img)
	thumb.FillMode = canvas.ImageFillContain
	bgRect := canvas.NewRectangle(color.RGBA{30, 30, 30, 255})

	var sizedCard *fyne.Container

	itemWidget := newClickableGalleryItem(thumb,
		func() { a.loadBackground(id) },
		func(pe *fyne.PointEvent) {
			if id == "background_dark" {
				return
			}
			menu := fyne.NewMenu("",
				fyne.NewMenuItem("Load to TX Display", func() { a.loadBackground(id) }),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("Remove from Gallery", func() {
					chk := widget.NewCheck("Also delete file from hard disk", nil)
					dialog.ShowCustomConfirm("Remove Image", "Remove", "Cancel", container.NewVBox(widget.NewLabel("Remove this image from the gallery?"), chk), func(del bool) {
						if del {
							a.galleryWrap.Remove(sizedCard)
							a.galleryWrap.Refresh()

							delete(a.galleryPaths, id)
							a.controller.RemoveImage(id)

							conf, _ := config.Load()
							delete(conf.GalleryImages, id)
							conf.Save()

							if chk.Checked && filepath != "" {
								os.Remove(filepath)
								log.Printf("Deleted file from disk: %s", filepath)
							}

							if a.currentBgID == id {
								a.loadBackground("background_dark")
							}
						}
					}, a.mainWindow)
				}),
			)
			widget.ShowPopUpMenuAtPosition(menu, a.mainWindow.Canvas(), pe.AbsolutePosition)
		})

	card := container.NewStack(bgRect, itemWidget)
	sizedCard = container.NewGridWrap(fyne.NewSize(120, 96), card)
	a.galleryWrap.Add(sizedCard)
}

func (a *AppUI) saveImageToConfig(id, path string) {
	conf, _ := config.Load()
	conf.GalleryImages[id] = path
	conf.Save()
}

func (a *AppUI) createBlankImage(c color.Color, name string) {
	bounds := image.Rect(0, 0, 320, 256)
	img := image.NewRGBA(bounds)
	draw.Draw(img, bounds, &image.Uniform{c}, image.Point{}, draw.Src)

	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".gosstv")
	os.MkdirAll(configDir, 0755)
	path := filepath.Join(configDir, fmt.Sprintf("blank_%d.png", time.Now().Unix()))

	f, err := os.Create(path)
	if err != nil {
		dialog.ShowError(err, a.mainWindow)
		return
	}
	png.Encode(f, img)
	f.Close()

	id := fmt.Sprintf("%s_%d", strings.ReplaceAll(name, " ", ""), time.Now().Unix()%1000)
	if err := a.controller.LoadAndAddImage(path, id); err == nil {
		a.addGalleryItem(id, path)
		a.saveImageToConfig(id, path)
		a.galleryWrap.Refresh()
	}
}

func (a *AppUI) showAddBlankImageDialog() {
	colors := map[string]color.Color{
		"Dark Blue": color.RGBA{20, 40, 60, 255}, "Black": color.Black, "White": color.White,
		"Red": color.RGBA{150, 0, 0, 255}, "Green": color.RGBA{0, 150, 0, 255},
		"Blue": color.RGBA{0, 0, 150, 255}, "Yellow": color.RGBA{200, 200, 0, 255}, "Gray": color.RGBA{100, 100, 100, 255},
	}
	colorSelect := widget.NewSelect([]string{"Dark Blue", "Black", "White", "Red", "Green", "Blue", "Yellow", "Gray"}, nil)
	colorSelect.SetSelected("Dark Blue")

	dialog.ShowCustomConfirm("Add Blank Image", "Add to Gallery", "Cancel", container.NewVBox(widget.NewLabel("Select Background Color:"), colorSelect), func(create bool) {
		if create {
			c := colors[colorSelect.Selected]
			if c == nil {
				c = color.Black
			}
			a.createBlankImage(c, colorSelect.Selected)
		}
	}, a.mainWindow)
}

func (a *AppUI) showLoadImageDialog() {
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
		a.saveImageToConfig(id, path)
		a.galleryWrap.Refresh()
	}, a.mainWindow)
	fd.Show()
}

func (a *AppUI) buildGallery() fyne.CanvasObject {
	scrollArea := container.NewHScroll(a.galleryWrap)

	clickableArea := newClickableDisplay(scrollArea, func(pe *fyne.PointEvent) {
		menu := fyne.NewMenu("",
			fyne.NewMenuItem("Add Image File...", a.showLoadImageDialog),
			fyne.NewMenuItem("Add Blank Image...", a.showAddBlankImageDialog),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Clear TX Background", func() { a.loadBackground("background_dark") }),
		)
		widget.ShowPopUpMenuAtPosition(menu, a.mainWindow.Canvas(), pe.AbsolutePosition)
	})

	return widget.NewCard("Image Gallery", "Drag & Drop files, or Right-Click to load", clickableArea)
}

// --- HOTKEYS ---
func (a *AppUI) setupShortcuts() {
	ctrlEnter := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlEnter, func(shortcut fyne.Shortcut) { a.toggleTransmitState() })

	ctrlP := &desktop.CustomShortcut{KeyName: fyne.KeyP, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlP, func(shortcut fyne.Shortcut) {
		positions := []string{"Top Left", "Top Center", "Top Right", "Middle Left", "Center", "Middle Right", "Bottom Left", "Bottom Center", "Bottom Right"}
		currIdx := -1
		for i, p := range positions {
			if p == a.textPosition {
				currIdx = i
				break
			}
		}
		nextIdx := (currIdx + 1) % len(positions)
		a.textPosition = positions[nextIdx]

		conf, _ := config.Load()
		conf.TextPosition = a.textPosition
		conf.Save()
		a.updatePreview()
	})

	ctrlB := &desktop.CustomShortcut{KeyName: fyne.KeyB, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlB, func(shortcut fyne.Shortcut) {
		a.textBgBox = !a.textBgBox
		a.updatePreview()
	})

	changeSize := func(delta float64) {
		a.textSize += delta
		if a.textSize < 8 {
			a.textSize = 8
		}
		if a.textSize > 144 {
			a.textSize = 144
		}
		conf, _ := config.Load()
		conf.TextSize = a.textSize
		conf.Save()
		a.updatePreview()
	}

	ctrlPlus := &desktop.CustomShortcut{KeyName: fyne.KeyEqual, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlPlus, func(s fyne.Shortcut) { changeSize(2) })

	ctrlPlusNumpad := &desktop.CustomShortcut{KeyName: fyne.KeyPlus, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlPlusNumpad, func(s fyne.Shortcut) { changeSize(2) })

	ctrlMinus := &desktop.CustomShortcut{KeyName: fyne.KeyMinus, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlMinus, func(s fyne.Shortcut) { changeSize(-2) })

	ctrlR := &desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlR, func(shortcut fyne.Shortcut) { a.mainWindow.Canvas().Focus(a.remoteStationEntry) })

	// CHANGED: Cmd/Ctrl+E to avoid macOS Minimize collision
	ctrlE := &desktop.CustomShortcut{KeyName: fyne.KeyE, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlE, func(shortcut fyne.Shortcut) { a.mainWindow.Canvas().Focus(a.messageEditor) })
}

func (a *AppUI) showSettingsDialog() {
	conf, _ := config.Load()

	callsignEntry := widget.NewEntry()
	callsignEntry.SetText(conf.Callsign)
	locEntry := widget.NewEntry()
	locEntry.SetText(conf.Location)
	gridEntry := widget.NewEntry()
	gridEntry.SetText(conf.Grid)
	nameEntry := widget.NewEntry()
	nameEntry.SetText(conf.Name)
	msgEntry := widget.NewEntry()
	msgEntry.SetText(conf.Message)
	pwrEntry := widget.NewEntry()
	pwrEntry.SetText(conf.Power)
	rigEntry := widget.NewEntry()
	rigEntry.SetText(conf.Rig)
	antEntry := widget.NewEntry()
	antEntry.SetText(conf.Antenna)
	wxEntry := widget.NewEntry()
	wxEntry.SetText(conf.Weather)
	siteEntry := widget.NewEntry()
	siteEntry.SetText(conf.Website)
	emailEntry := widget.NewEntry()
	emailEntry.SetText(conf.Email)

	themeSelect := widget.NewSelect([]string{"OS", "Dark", "Light"}, nil)
	themeSelect.SetSelected(a.appTheme)
	sizeEntry := widget.NewEntry()
	sizeEntry.SetText(fmt.Sprintf("%.0f", a.textSize))

	colorRect := canvas.NewRectangle(a.textColor)
	colorRect.SetMinSize(fyne.NewSize(30, 30))
	pickedColor := a.textColor

	colorBtn := widget.NewButton("Choose Color...", func() {
		dialog.ShowColorPicker("Select Font Color", "Choose a color for your message text", func(c color.Color) {
			if c != nil {
				pickedColor = c
				colorRect.FillColor = c
				colorRect.Refresh()
			}
		}, a.mainWindow)
	})
	colorBox := container.NewHBox(colorRect, colorBtn)

	posSelect := widget.NewSelect([]string{
		"Top Left", "Top Center", "Top Right",
		"Middle Left", "Center", "Middle Right",
		"Bottom Left", "Bottom Center", "Bottom Right",
	}, nil)
	posSelect.SetSelected(a.textPosition)

	bgCheck := widget.NewCheck("Draw Dark Box Behind Text", nil)
	bgCheck.SetChecked(a.textBgBox)
	notifCheck := widget.NewCheck("Show System Notifications", nil)
	notifCheck.SetChecked(a.showTxNotif)
	logCheck := widget.NewCheck("Show System Log Panel", nil)
	logCheck.SetChecked(a.showSystemLog)

	resetBtn := widget.NewButton("Reset App Styling Defaults", func() {
		themeSelect.SetSelected("OS")
		posSelect.SetSelected("Center")
		sizeEntry.SetText("24")
		pickedColor = color.White
		colorRect.FillColor = pickedColor
		colorRect.Refresh()
	})

	form := widget.NewForm(
		widget.NewFormItem("App Theme", themeSelect),
		widget.NewFormItem("Show System Log", logCheck),
		widget.NewFormItem("Show TX Notifications", notifCheck),
		widget.NewFormItem("Text Position", posSelect),
		widget.NewFormItem("Font Size", sizeEntry),
		widget.NewFormItem("Font Color", colorBox),
		widget.NewFormItem("Background Box", bgCheck),
		widget.NewFormItem("---", widget.NewLabel("STATION VARIABLES")),
		widget.NewFormItem("Callsign ($STATION)", callsignEntry),
		widget.NewFormItem("Name ($NAME)", nameEntry),
		widget.NewFormItem("Location ($LOCATION)", locEntry),
		widget.NewFormItem("Grid ($GRID)", gridEntry),
		widget.NewFormItem("Custom Message ($MSG)", msgEntry),
		widget.NewFormItem("Power ($PWR)", pwrEntry),
		widget.NewFormItem("Rig ($RIG)", rigEntry),
		widget.NewFormItem("Antenna ($ANTENNA / $STICK)", antEntry),
		widget.NewFormItem("Weather ($WX)", wxEntry),
		widget.NewFormItem("Website ($SITE)", siteEntry),
		widget.NewFormItem("Email ($EMAIL)", emailEntry),
	)

	scrollForm := container.NewVScroll(form)
	scrollForm.SetMinSize(fyne.NewSize(450, 400))

	content := container.NewVBox(scrollForm, resetBtn)

	dialog.ShowCustomConfirm("Application Settings", "Save", "Cancel", content, func(save bool) {
		if save {
			conf.Callsign = callsignEntry.Text
			conf.Location = locEntry.Text
			conf.Grid = gridEntry.Text
			conf.Name = nameEntry.Text
			conf.Message = msgEntry.Text
			conf.Power = pwrEntry.Text
			conf.Rig = rigEntry.Text
			conf.Antenna = antEntry.Text
			conf.Weather = wxEntry.Text
			conf.Website = siteEntry.Text
			conf.Email = emailEntry.Text

			conf.Theme = themeSelect.Selected
			conf.ShowTxNotif = notifCheck.Checked
			conf.TextPosition = posSelect.Selected
			conf.ShowSystemLog = logCheck.Checked

			var s float64
			fmt.Sscanf(sizeEntry.Text, "%f", &s)
			if s >= 8 && s <= 144 {
				a.textSize = s
				conf.TextSize = s
			}

			a.textColor = pickedColor
			conf.TextColor = colorToHex(pickedColor)

			conf.Save()

			a.applyTheme(conf.Theme)
			a.showTxNotif = conf.ShowTxNotif
			a.showSystemLog = conf.ShowSystemLog

			a.controller.SetVariable("STATION", conf.Callsign)
			a.controller.SetVariable("LOCATION", conf.Location)
			a.controller.SetVariable("GRID", conf.Grid)
			a.controller.SetVariable("NAME", conf.Name)
			a.controller.SetVariable("MSG", conf.Message)
			a.controller.SetVariable("PWR", conf.Power)
			a.controller.SetVariable("RIG", conf.Rig)
			a.controller.SetVariable("ANTENNA", conf.Antenna)
			a.controller.SetVariable("STICK", conf.Antenna)
			a.controller.SetVariable("WX", conf.Weather)
			a.controller.SetVariable("SITE", conf.Website)
			a.controller.SetVariable("EMAIL", conf.Email)

			a.textBgBox = bgCheck.Checked
			a.textPosition = posSelect.Selected

			if a.showSystemLog {
				a.logPanel.Show()
			} else {
				a.logPanel.Hide()
			}
			a.updatePreview()
		}
	}, a.mainWindow)
}

func (a *AppUI) toggleTransmitState() {
	if a.isTransmitting {
		log.Println("TX Abort Requested!")
		a.abortTx <- true
		return
	}

	a.isTransmitting = true
	a.transmitBtn.SetText("ABORT TRANSMISSION")
	a.transmitBtn.Importance = widget.DangerImportance
	a.remoteStationEntry.Disable()
	a.messageEditor.Disable()

	w, h := 320, 256
	if a.modeSelect.Selected == "Robot 36 (320x240)" {
		h = 240
	}

	opts := rendering.RenderOptions{
		FontPath: "LiberationSans-Regular.ttf", FontSize: a.textSize, DPI: 72,
		Color: a.textColor, DrawBackgroundBox: a.textBgBox, Position: a.textPosition,
	}

	finalImg, err := a.controller.GenerateFinalImage(a.currentBgID, a.messageEditor.Text, w, h, opts)
	if err != nil {
		log.Printf("TX Error: %v", err)
		a.resetUIState()
		return
	}

	a.txFinalImage = finalImg
	a.txFloatContainer.Hide()
	a.txFloatBgRect.Hide()
	a.txBgImage.Image = finalImg
	a.txBgImage.Refresh()

	target := a.remoteStationEntry.Text
	if target == "" {
		target = "Unknown"
	}

	// NEW: Automatically save any custom Report Text to config.json when transmitting
	rptText := a.signalReportEntry.Text
	if rptText != "" {
		conf, _ := config.Load()
		found := false
		for _, o := range conf.ReportOptions {
			if o == rptText {
				found = true
				break
			}
		}
		if !found {
			conf.ReportOptions = append(conf.ReportOptions, rptText)
			conf.Save()
			a.signalReportEntry.SetOptions(conf.ReportOptions)
		}
	}

	go func() {
		select {
		case <-time.After(10 * time.Second):
			a.controller.AddToQueue("Sent to " + target)
			if a.showTxNotif {
				a.app.SendNotification(fyne.NewNotification("Transmission Complete", "Sent message to "+target))
			}
		case <-a.abortTx:
			a.controller.AddToQueue("ABORTED to " + target)
			if a.showTxNotif {
				a.app.SendNotification(fyne.NewNotification("Transmission Aborted", "Stopped sending to "+target))
			}
		}
		a.app.Lifecycle().SetOnEnteredForeground(func() {})
		a.resetUIState()
		a.txPreviewStack.Show()
		a.loadBackground(a.currentBgID)
		a.queueList.Refresh()
	}()
}

func (a *AppUI) resetUIState() {
	a.isTransmitting = false
	a.transmitBtn.SetText("TRANSMIT")
	a.transmitBtn.Importance = widget.HighImportance
	a.remoteStationEntry.Enable()
	a.messageEditor.Enable()
	a.updatePreview()
}

func (a *AppUI) buildControlPanel() fyne.CanvasObject {
	a.modeSelect = widget.NewSelect([]string{"Martin 1 (320x256)", "Scottie 1 (320x256)", "Robot 36 (320x240)"}, func(val string) { a.loadBackground(a.currentBgID) })
	a.modeSelect.SetSelected("Martin 1 (320x256)")

	a.transmitBtn = widget.NewButton("TRANSMIT", a.toggleTransmitState)
	a.transmitBtn.Importance = widget.HighImportance
	settingsBtn := widget.NewButtonWithIcon("", theme.SettingsIcon(), a.showSettingsDialog)

	actionCard := widget.NewCard("Transmitter", "Mode & Output", container.NewVBox(
		container.NewBorder(nil, nil, nil, settingsBtn, a.modeSelect),
		a.transmitBtn,
	))

	a.remoteStationEntry.SetPlaceHolder("Remote Station ($RSTATION)")
	a.remoteStationEntry.OnChanged = func(val string) { a.controller.SetVariable("RSTATION", val); a.updatePreview() }

	// LOAD CUSTOM REPORT OPTIONS
	conf, _ := config.Load()
	a.signalReportEntry = widget.NewSelectEntry(conf.ReportOptions)
	a.signalReportEntry.SetPlaceHolder("Report Text ($RPT)") // Left blank to show placeholder
	a.signalReportEntry.OnChanged = func(val string) { a.controller.SetVariable("RPT", val); a.updatePreview() }

	qsoCard := widget.NewCard("QSO Data", "Current Contact", container.NewVBox(a.remoteStationEntry, a.signalReportEntry))

	a.messageEditor.SetPlaceHolder("Type message here...")
	a.messageEditor.OnChanged = func(val string) { a.updatePreview() }

	a.templateSelect = widget.NewSelect(a.controller.GetTemplateNames(), func(val string) {
		a.messageEditor.SetText(a.controller.GetTemplate(val))
	})
	if len(a.templateSelect.Options) > 0 {
		a.templateSelect.SetSelected(a.templateSelect.Options[0])
	}

	saveTmplBtn := widget.NewButton("Save", func() {
		entry := widget.NewEntry()
		dialog.ShowCustomConfirm("Save Template", "Save", "Cancel", container.NewVBox(widget.NewLabel("Name:"), entry), func(save bool) {
			if save && entry.Text != "" {
				a.controller.SaveTemplate(entry.Text, a.messageEditor.Text)
				a.templateSelect.Options = a.controller.GetTemplateNames()
				a.templateSelect.SetSelected(entry.Text)
			}
		}, a.mainWindow)
	})

	deleteTmplBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
		selected := a.templateSelect.Selected
		if selected == "" {
			return
		}
		dialog.ShowConfirm("Delete Template", fmt.Sprintf("Are you sure you want to delete '%s'?", selected), func(del bool) {
			if del {
				a.controller.DeleteTemplate(selected)
				a.templateSelect.Options = a.controller.GetTemplateNames()
				if len(a.templateSelect.Options) > 0 {
					a.templateSelect.SetSelected(a.templateSelect.Options[0])
				} else {
					a.templateSelect.ClearSelected()
					a.messageEditor.SetText("")
				}
			}
		}, a.mainWindow)
	})

	msgCard := widget.NewCard("Message", "Template Editor", container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewHBox(saveTmplBtn, deleteTmplBtn), a.templateSelect),
		a.messageEditor,
	))

	return container.NewVScroll(container.NewVBox(actionCard, qsoCard, msgCard))
}

func (a *AppUI) Start() {
	log.Println("Starting UI...")

	a.setupShortcuts()

	conf, _ := config.Load()
	a.applyTheme(conf.Theme)
	a.showTxNotif = conf.ShowTxNotif
	a.showSystemLog = conf.ShowSystemLog
	a.textPosition = conf.TextPosition
	a.textSize = conf.TextSize
	a.textColor = hexToColor(conf.TextColor)

	a.controller.SetVariable("STATION", conf.Callsign)
	a.controller.SetVariable("LOCATION", conf.Location)
	a.controller.SetVariable("GRID", conf.Grid)
	a.controller.SetVariable("NAME", conf.Name)
	a.controller.SetVariable("MSG", conf.Message)
	a.controller.SetVariable("PWR", conf.Power)
	a.controller.SetVariable("RIG", conf.Rig)
	a.controller.SetVariable("ANTENNA", conf.Antenna)
	a.controller.SetVariable("STICK", conf.Antenna)
	a.controller.SetVariable("WX", conf.Weather)
	a.controller.SetVariable("SITE", conf.Website)
	a.controller.SetVariable("EMAIL", conf.Email)

	for id, path := range conf.GalleryImages {
		if err := a.controller.LoadAndAddImage(path, id); err == nil {
			a.addGalleryItem(id, path)
		} else {
			delete(conf.GalleryImages, id)
			conf.Save()
		}
	}

	a.loadBackground(a.currentBgID)

	a.mainWindow.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		for _, uri := range uris {
			path := uri.Path()
			id := uri.Name()
			if err := a.controller.LoadAndAddImage(path, id); err == nil {
				a.addGalleryItem(id, path)
				a.saveImageToConfig(id, path)
			}
		}
		a.galleryWrap.Refresh()
	})

	a.logPanel = widget.NewCard("System Log", "Session History", container.NewVScroll(a.queueList))
	if !a.showSystemLog {
		a.logPanel.Hide()
	}

	displays := container.NewHSplit(a.buildTxDisplay(), a.buildRxDisplay())
	displays.SetOffset(0.5)

	bottomArea := container.NewHSplit(a.buildGallery(), a.logPanel)
	bottomArea.SetOffset(0.75)

	leftSide := container.NewVSplit(displays, bottomArea)
	leftSide.SetOffset(0.7)

	controls := container.NewGridWrap(fyne.NewSize(300, 600), a.buildControlPanel())

	mainSplit := container.NewHSplit(leftSide, controls)
	mainSplit.SetOffset(1.0)

	a.mainWindow.SetContent(mainSplit)
	a.mainWindow.Resize(fyne.NewSize(1200, 800))
	a.mainWindow.ShowAndRun()
}

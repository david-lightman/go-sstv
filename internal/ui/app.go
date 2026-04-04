package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/david-lightman/go-sstv/internal/audio"
	"github.com/david-lightman/go-sstv/internal/config"
	"github.com/david-lightman/go-sstv/internal/modem"
	"github.com/david-lightman/go-sstv/internal/rendering"
	"github.com/david-lightman/go-sstv/internal/workflow"
)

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

type AppUI struct {
	controller *workflow.Controller
	app        fyne.App
	mainWindow fyne.Window

	txBgImage     *canvas.Image
	txFinalImage  image.Image
	rxBgImage     *canvas.Image
	rxRawImage    *image.RGBA
	rxFinalImage  *image.RGBA
	rxOverlayText *canvas.Text

	isTransmitting bool
	abortTx        chan bool
	autoReceive    bool
	muteRxAudio    bool
	listener       *audio.Listener

	currentBgID  string
	galleryPaths map[string]string

	remoteStationEntry *widget.Entry
	signalReportEntry  *widget.SelectEntry
	modeSelect         *widget.Select
	templateSelect     *widget.Select
	messageEditor      *widget.Entry
	transmitBtn        *widget.Button
	bottomTabs         *container.AppTabs
	galleryWrap        *fyne.Container
	rxHistoryWrap      *fyne.Container
	rxHistoryHost      *fyne.Container
	bottomAreaHost     *fyne.Container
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

	cwIdEnabled bool
	cwIdFreq    float64
	cwIdWPM     int
	rxDevice    string
	rxPhase     int
	rxSkew      float64

	rxImageMu       sync.RWMutex
	receiverSession atomic.Uint64
}

func newBlankRGBA(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	return img
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	copyImg := image.NewRGBA(src.Bounds())
	draw.Draw(copyImg, copyImg.Bounds(), src, src.Bounds().Min, draw.Src)
	return copyImg
}

func NewAppUI(controller *workflow.Controller) *AppUI {
	a := app.NewWithID("com.example.gosstv")
	w := a.NewWindow("Go-SSTV Workspace")

	mainMenu := fyne.NewMainMenu(fyne.NewMenu("File", fyne.NewMenuItem("Quit", func() { a.Quit() })))
	w.SetMainMenu(mainMenu)

	blankImg := newBlankRGBA(320, 256)
	bgImage := canvas.NewImageFromImage(blankImg)
	bgImage.FillMode = canvas.ImageFillContain

	// Setup RX Canvas
	rxDisplayImg := newBlankRGBA(320, 256)
	rxBgImage := canvas.NewImageFromImage(rxDisplayImg)
	rxBgImage.FillMode = canvas.ImageFillContain

	ui := &AppUI{
		controller:         controller,
		app:                a,
		mainWindow:         w,
		txBgImage:          bgImage,
		rxBgImage:          rxBgImage,
		rxRawImage:         newBlankRGBA(320, 256),
		rxFinalImage:       rxDisplayImg,
		remoteStationEntry: widget.NewEntry(),
		messageEditor:      widget.NewMultiLineEntry(),
		galleryWrap:        container.NewHBox(),
		rxHistoryWrap:      container.NewHBox(),
		rxHistoryHost:      container.NewMax(),
		galleryPaths:       make(map[string]string),
		currentBgID:        "background_dark",
		textColor:          color.White,
		textBgBox:          true,
		textSize:           24.0,
		textPosition:       "Center",
		appTheme:           "OS",
		showTxNotif:        true,
		showSystemLog:      true,
		autoReceive:        true,
		muteRxAudio:        false,
		abortTx:            make(chan bool, 1),
	}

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

func (a *AppUI) runOnUI(fn func()) {
	fyne.Do(fn)
}

func (a *AppUI) runOnUIAndWait(fn func()) {
	fyne.DoAndWait(fn)
}

func wrapX(x, width int) int {
	if width <= 0 {
		return 0
	}
	x %= width
	if x < 0 {
		x += width
	}
	return x
}

func (a *AppUI) applyRxAdjustments() {
	a.rxImageMu.Lock()
	defer a.rxImageMu.Unlock()

	if a.rxRawImage == nil || a.rxFinalImage == nil {
		return
	}

	bounds := a.rxRawImage.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	for y := 0; y < height; y++ {
		rowShift := a.rxPhase
		if height > 1 {
			rowShift += int(math.Round(a.rxSkew * float64(y) / float64(height-1)))
		}

		for x := 0; x < width; x++ {
			srcX := wrapX(x-rowShift, width)
			a.rxFinalImage.SetRGBA(x, y, a.rxRawImage.RGBAAt(srcX, y))
		}
	}
}

func (a *AppUI) refreshRxPreview() {
	a.applyRxAdjustments()
	a.rxBgImage.Refresh()
}

func (a *AppUI) showRxOverlay(text string) {
	a.rxOverlayText.Text = text
	a.rxOverlayText.Color = color.Gray{Y: 150}
	a.rxOverlayText.Refresh()
}

func (a *AppUI) hideRxOverlay() {
	a.rxOverlayText.Color = color.Transparent
	a.rxOverlayText.Refresh()
}

func (a *AppUI) clearRxImages() {
	a.rxImageMu.Lock()
	defer a.rxImageMu.Unlock()

	if a.rxRawImage != nil {
		draw.Draw(a.rxRawImage, a.rxRawImage.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	}
	if a.rxFinalImage != nil {
		draw.Draw(a.rxFinalImage, a.rxFinalImage.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	}
}

func (a *AppUI) snapshotRxDisplayImage() *image.RGBA {
	a.rxImageMu.RLock()
	defer a.rxImageMu.RUnlock()
	return cloneRGBA(a.rxFinalImage)
}

func (a *AppUI) loadRxSnapshot(img *image.RGBA) {
	if img == nil {
		return
	}

	a.rxImageMu.Lock()
	defer a.rxImageMu.Unlock()

	draw.Draw(a.rxRawImage, a.rxRawImage.Bounds(), img, img.Bounds().Min, draw.Src)
	draw.Draw(a.rxFinalImage, a.rxFinalImage.Bounds(), img, img.Bounds().Min, draw.Src)
	if a.rxOverlayText != nil {
		a.hideRxOverlay()
	}
	a.rxBgImage.Refresh()
}

func (a *AppUI) saveImageAs(img image.Image, prefix string) {
	defaultName := fmt.Sprintf("%s_%s.png", prefix, time.Now().Format("20060102_150405"))
	fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, e error) {
		if e != nil || w == nil {
			return
		}
		defer w.Close()
		png.Encode(w, img)
	}, a.mainWindow)
	fd.SetFileName(defaultName)
	fd.Show()
}

func (a *AppUI) buildRxHistoryPanel() fyne.CanvasObject {
	if len(a.rxHistoryWrap.Objects) == 0 {
		return widget.NewCard("RX Gallery", "Completed receives for this session", container.NewCenter(widget.NewLabel("No completed receives yet.")))
	}

	scrollArea := container.NewHScroll(a.rxHistoryWrap)
	return widget.NewCard("RX Gallery", "Completed receives for this session", scrollArea)
}

func (a *AppUI) refreshRxHistoryPanel() {
	if a.rxHistoryHost == nil {
		return
	}
	a.rxHistoryHost.Objects = []fyne.CanvasObject{a.buildRxHistoryPanel()}
	a.rxHistoryHost.Refresh()
}

func (a *AppUI) addRxHistoryItem(img *image.RGBA) {
	if img == nil {
		return
	}

	snapshot := cloneRGBA(img)
	thumb := canvas.NewImageFromImage(snapshot)
	thumb.FillMode = canvas.ImageFillContain
	bgRect := canvas.NewRectangle(color.RGBA{30, 30, 30, 255})

	var sizedCard *fyne.Container
	itemWidget := newClickableGalleryItem(thumb,
		func() { a.loadRxSnapshot(snapshot) },
		func(pe *fyne.PointEvent) {
			menu := fyne.NewMenu("",
				fyne.NewMenuItem("Load in RX Display", func() { a.loadRxSnapshot(snapshot) }),
				fyne.NewMenuItem("Save Image As...", func() { a.saveImageAs(snapshot, "rx") }),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("Remove from History", func() {
					a.rxHistoryWrap.Remove(sizedCard)
					a.rxHistoryWrap.Refresh()
					a.refreshRxHistoryPanel()
				}),
			)
			widget.ShowPopUpMenuAtPosition(menu, a.mainWindow.Canvas(), pe.AbsolutePosition)
		})

	card := container.NewStack(bgRect, itemWidget)
	sizedCard = container.NewGridWrap(fyne.NewSize(120, 96), card)
	a.rxHistoryWrap.Objects = append([]fyne.CanvasObject{sizedCard}, a.rxHistoryWrap.Objects...)
	a.rxHistoryWrap.Refresh()
	a.refreshRxHistoryPanel()
}

func (a *AppUI) saveRxAdjustmentConfig() {
	conf, err := config.Load()
	if err != nil {
		log.Printf("Config load warning while saving RX adjustment: %v", err)
	}
	conf.RXPhase = a.rxPhase
	conf.RXSkew = a.rxSkew
	if err := conf.Save(); err != nil {
		log.Printf("Failed to save RX adjustment config: %v", err)
	}
}

func buildToolSection(title, subtitle string, content fyne.CanvasObject) fyne.CanvasObject {
	titleText := canvas.NewText(title, color.White)
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleText.TextSize = 16

	subtitleText := canvas.NewText(subtitle, color.Gray{Y: 165})
	subtitleText.TextSize = 11

	return container.NewVBox(
		titleText,
		subtitleText,
		content,
		widget.NewSeparator(),
	)
}

func (a *AppUI) buildRxToolsCard() fyne.CanvasObject {
	phaseValue := widget.NewLabel("")
	skewValue := widget.NewLabel("")

	updateLabels := func() {
		phaseValue.SetText(fmt.Sprintf("%d px", a.rxPhase))
		skewValue.SetText(fmt.Sprintf("%.0f px", a.rxSkew))
	}

	phaseSlider := widget.NewSlider(-160, 160)
	phaseSlider.Step = 1
	phaseSlider.SetValue(float64(a.rxPhase))
	phaseSlider.OnChanged = func(v float64) {
		a.rxPhase = int(math.Round(v))
		updateLabels()
		a.refreshRxPreview()
	}
	phaseSlider.OnChangeEnded = func(v float64) {
		a.rxPhase = int(math.Round(v))
		a.saveRxAdjustmentConfig()
	}

	skewSlider := widget.NewSlider(-160, 160)
	skewSlider.Step = 1
	skewSlider.SetValue(a.rxSkew)
	skewSlider.OnChanged = func(v float64) {
		a.rxSkew = math.Round(v)
		updateLabels()
		a.refreshRxPreview()
	}
	skewSlider.OnChangeEnded = func(v float64) {
		a.rxSkew = math.Round(v)
		a.saveRxAdjustmentConfig()
	}

	resetBtn := widget.NewButton("Reset RX Correction", func() {
		phaseSlider.SetValue(0)
		skewSlider.SetValue(0)
		a.rxPhase = 0
		a.rxSkew = 0
		updateLabels()
		a.refreshRxPreview()
		a.saveRxAdjustmentConfig()
	})

	updateLabels()

	content := container.NewVBox(
		widget.NewLabel("Phase"),
		container.NewBorder(nil, nil, nil, phaseValue, phaseSlider),
		widget.NewLabel("Skew"),
		container.NewBorder(nil, nil, nil, skewValue, skewSlider),
		resetBtn,
	)

	return buildToolSection("Receiver", "Live correction", content)
}

func (a *AppUI) initReceiver() {
	sessionID := a.receiverSession.Add(1)

	if a.listener != nil {
		a.listener.Stop()
		a.listener.Close()
	}

	l, err := audio.NewListener(a.rxDevice)
	if err != nil {
		log.Printf("RX Error: Could not initialize microphone: %v", err)
		a.controller.AddToQueue("RX Error: No microphone found")
		if a.queueList != nil {
			a.runOnUI(func() {
				a.queueList.Refresh()
			})
		}
		return
	}
	a.listener = l
	listener := l

	err = listener.Start()
	if err != nil {
		log.Printf("RX Error: Could not start microphone: %v", err)
		listener.Close()
		a.listener = nil
		return
	}

	log.Printf("RX Auto-Receive initialized. Listening to: %s\n", a.rxDevice)

	demod := modem.NewDemodulator(48000.0)
	// IMPORTANT: Pass our permanent UI buffer to the demodulator.
	// This prevents Fyne from destroying/recreating OpenGL textures!
	demod.OutputImage = a.rxRawImage
	demod.ImageMu = &a.rxImageMu

	demod.OnStart = func() {
		if a.receiverSession.Load() != sessionID {
			return
		}
		a.runOnUI(func() {
			a.clearRxImages()
			a.hideRxOverlay()
			a.rxBgImage.Refresh()
		})
	}

	demod.OnLineDone = func() {
		if a.receiverSession.Load() != sessionID {
			return
		}
		a.runOnUI(func() {
			a.refreshRxPreview()
		})
	}

	demod.OnComplete = func() {
		if a.receiverSession.Load() != sessionID {
			return
		}
		a.runOnUI(func() {
			a.refreshRxPreview()
			a.addRxHistoryItem(a.snapshotRxDisplayImage())
		})
	}

	demod.OnAbort = func(reason string) {
		if a.receiverSession.Load() != sessionID {
			return
		}
		a.runOnUI(func() {
			a.clearRxImages()
			a.rxBgImage.Refresh()
			a.showRxOverlay("Awaiting Handshake...")
		})
	}

	go func() {
		for chunk := range listener.SampleChunk {
			if a.receiverSession.Load() != sessionID {
				return
			}
			if !a.autoReceive || a.isTransmitting {
				demod.Reset()
				continue
			}

			// Feed the raw audio directly into the DSP engine!
			demod.ProcessSamples(chunk)
		}
	}()
}

// WYSIWYG Magic: Render the exact final image in real-time
func (a *AppUI) updatePreview() {
	if a.isTransmitting {
		return
	}

	w, h := 320, 256
	if a.modeSelect != nil && a.modeSelect.Selected == "Robot 36 (320x240)" {
		h = 240
	}

	opts := rendering.RenderOptions{
		FontPath:          "LiberationSans-Regular.ttf",
		FontSize:          a.textSize,
		DPI:               72,
		Color:             a.textColor,
		DrawBackgroundBox: a.textBgBox,
		Position:          a.textPosition,
	}

	finalImg, err := a.controller.GenerateFinalImage(a.currentBgID, a.messageEditor.Text, w, h, opts)
	if err == nil {
		a.txFinalImage = finalImg
		a.txBgImage.Image = finalImg
		a.txBgImage.Refresh()
	}
}

func (a *AppUI) loadBackground(id string) {
	if a.isTransmitting {
		return
	}
	a.currentBgID = id
	a.updatePreview()
}

func (a *AppUI) buildTxDisplay() fyne.CanvasObject {
	stack := container.NewStack(canvas.NewRectangle(color.Black), a.txBgImage)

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
	a.rxOverlayText = canvas.NewText("Awaiting Handshake...", color.Gray{Y: 150})
	a.rxOverlayText.Alignment = fyne.TextAlignCenter

	stack := container.NewStack(canvas.NewRectangle(color.Black), a.rxBgImage, a.rxOverlayText)

	clickable := newClickableDisplay(stack, func(pe *fyne.PointEvent) {
		receiveLabel := "Disable Auto-Receive"
		if !a.autoReceive {
			receiveLabel = "Enable Auto-Receive"
		}

		muteLabel := "Mute RX Audio"
		if a.muteRxAudio {
			muteLabel = "Unmute RX Audio"
		}

		menu := fyne.NewMenu("",
			fyne.NewMenuItem("Clear RX Display", func() {
				a.clearRxImages()
				a.rxBgImage.Refresh()
				a.rxOverlayText.Color = color.Gray{Y: 150} // Bring text back
				a.rxOverlayText.Refresh()
			}),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Save Received Image As...", func() {
				a.saveImageAs(a.rxFinalImage, "rx")
			}),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(receiveLabel, func() {
				a.autoReceive = !a.autoReceive
			}),
			fyne.NewMenuItem(muteLabel, func() {
				a.muteRxAudio = !a.muteRxAudio
			}),
		)
		widget.ShowPopUpMenuAtPosition(menu, a.mainWindow.Canvas(), pe.AbsolutePosition)
	})

	return widget.NewCard("RX Display", "Auto-Receiver (Phase 2)", clickable)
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

func (a *AppUI) importImageToGallery(srcPath string) error {
	home, _ := os.UserHomeDir()
	galleryDir := filepath.Join(home, ".gosstv", "gallery")
	os.MkdirAll(galleryDir, 0755)

	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(srcPath))
	destPath := filepath.Join(galleryDir, filename)

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		return err
	}

	id := filename
	if err := a.controller.LoadAndAddImage(destPath, id); err != nil {
		os.Remove(destPath)
		return err
	}

	a.addGalleryItem(id, destPath)
	a.saveImageToConfig(id, destPath)
	a.galleryWrap.Refresh()
	return nil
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
		reader.Close()
		if err := a.importImageToGallery(path); err != nil {
			dialog.ShowError(err, a.mainWindow)
		}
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
	return widget.NewCard("TX Gallery", "Drag & Drop files, or Right-Click to load", clickableArea)
}

func (a *AppUI) buildBottomAreaContent() fyne.CanvasObject {
	items := []*container.TabItem{
		container.NewTabItem("TX Gallery", a.buildGallery()),
		container.NewTabItem("RX Gallery", a.rxHistoryHost),
	}
	if a.showSystemLog {
		items = append(items, container.NewTabItem("System Log", a.logPanel))
	}

	tabs := container.NewAppTabs(items...)
	tabs.SetTabLocation(container.TabLocationTop)
	a.bottomTabs = tabs
	return tabs
}

func (a *AppUI) refreshBottomArea() {
	if a.bottomAreaHost == nil {
		return
	}
	a.refreshRxHistoryPanel()
	a.bottomAreaHost.Objects = []fyne.CanvasObject{a.buildBottomAreaContent()}
	a.bottomAreaHost.Refresh()
}

// --- HOTKEYS ---
func (a *AppUI) setupShortcuts() {
	ctrlEnter := &desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlEnter, func(shortcut fyne.Shortcut) {
		a.mainWindow.Canvas().Focus(nil)
		a.toggleTransmitState()
	})

	ctrlP := &desktop.CustomShortcut{KeyName: fyne.KeyP, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlP, func(shortcut fyne.Shortcut) {
		a.mainWindow.Canvas().Focus(nil)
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
		a.mainWindow.Canvas().Focus(nil)
		a.textBgBox = !a.textBgBox
		a.updatePreview()
	})

	// NEW: Cmd/Ctrl + Backspace -> Clear Background
	ctrlBackspace := &desktop.CustomShortcut{KeyName: fyne.KeyBackspace, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlBackspace, func(shortcut fyne.Shortcut) {
		a.mainWindow.Canvas().Focus(nil)
		a.loadBackground("background_dark")
	})

	// NEW: Cmd/Ctrl + D -> Clear Background (Alternative for "Default")
	ctrlD := &desktop.CustomShortcut{KeyName: fyne.KeyD, Modifier: fyne.KeyModifierShortcutDefault}
	a.mainWindow.Canvas().AddShortcut(ctrlD, func(shortcut fyne.Shortcut) {
		a.mainWindow.Canvas().Focus(nil)
		a.loadBackground("background_dark")
	})

	changeSize := func(delta float64) {
		a.mainWindow.Canvas().Focus(nil)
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

	cwCheck := widget.NewCheck("Append CW ID after TX", nil)
	cwCheck.SetChecked(a.cwIdEnabled)

	cwFreqEntry := widget.NewEntry()
	cwFreqEntry.SetText(fmt.Sprintf("%.0f", a.cwIdFreq))

	cwWPMEntry := widget.NewEntry()
	cwWPMEntry.SetText(fmt.Sprintf("%d", a.cwIdWPM))

	devices, _ := audio.GetInputDevices()
	deviceOpts := append([]string{"Default"}, devices...)
	rxDeviceSelect := widget.NewSelect(deviceOpts, nil)
	rxDeviceSelect.SetSelected(a.rxDevice)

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

		widget.NewFormItem("---", widget.NewLabel("RECEIVER SETTINGS")),
		widget.NewFormItem("Audio Input Device", rxDeviceSelect),

		widget.NewFormItem("---", widget.NewLabel("MORSE CODE (CW) ID")),
		widget.NewFormItem("Enable CW ID", cwCheck),
		widget.NewFormItem("Frequency (Hz)", cwFreqEntry),
		widget.NewFormItem("Speed (WPM)", cwWPMEntry),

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

			conf.CWIdEnabled = cwCheck.Checked
			a.cwIdEnabled = cwCheck.Checked

			if freq, err := strconv.ParseFloat(cwFreqEntry.Text, 64); err == nil && freq >= 300 && freq <= 3000 {
				conf.CWIdFreq = freq
				a.cwIdFreq = freq
			}
			if wpm, err := strconv.Atoi(cwWPMEntry.Text); err == nil && wpm >= 5 && wpm <= 60 {
				conf.CWIdWPM = wpm
				a.cwIdWPM = wpm
			}

			if a.rxDevice != rxDeviceSelect.Selected {
				conf.RXDevice = rxDeviceSelect.Selected
				a.rxDevice = rxDeviceSelect.Selected
				a.initReceiver()
			}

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

			a.refreshBottomArea()
			a.updatePreview()
		}
	}, a.mainWindow)
}

func (a *AppUI) toggleTransmitState() {
	if a.isTransmitting {
		log.Println("TX Abort Requested!")
		// Send non-blocking abort signal
		select {
		case a.abortTx <- true:
		default:
		}
		return
	}

	if a.txFinalImage == nil {
		log.Println("No image to transmit!")
		return
	}

	select {
	case <-a.abortTx:
	default:
	}

	a.isTransmitting = true
	a.transmitBtn.SetText("ABORT TRANSMISSION")
	a.transmitBtn.Importance = widget.DangerImportance
	a.transmitBtn.Refresh() // Explicit refresh here too

	a.remoteStationEntry.Disable()
	a.messageEditor.Disable()

	target := a.remoteStationEntry.Text
	if target == "" {
		target = "Unknown"
	}

	rptText := a.signalReportEntry.Text
	if rptText != "" {
		a.controller.SaveReportOption(rptText)
		a.signalReportEntry.SetOptions(a.controller.GetReportOptions())
	}

	// Run DSP and Audio in background
	go func() {
		defer func() {
			a.runOnUIAndWait(func() {
				a.resetUIState()
				a.queueList.Refresh()
			})
		}()

		log.Println("Encoding Martin 1 audio...")
		m1 := modem.NewMartin1()

		// Encode image to PCM stream
		pcmStream, err := m1.Encode(a.txFinalImage)
		if err != nil {
			log.Printf("Failed to encode image: %v", err)
			return
		}

		var finalStream io.Reader = pcmStream

		// Append CW ID seamlessly to the audio stream if enabled
		if a.cwIdEnabled {
			callsign := a.controller.ParseTemplate("$STATION")
			if callsign != "" && callsign != "NOCALL" {
				cwText := "DE " + callsign
				log.Printf("Generating CW ID '%s' at %dWPM (%.0fHz)", cwText, a.cwIdWPM, a.cwIdFreq)
				cwStream := modem.GenerateCW(cwText, a.cwIdWPM, a.cwIdFreq)
				finalStream = io.MultiReader(pcmStream, cwStream)
			}
		}

		log.Println("Initializing audio player...")
		player, err := audio.NewPlayer()
		if err != nil {
			log.Printf("Failed to init audio: %v", err)
			return
		}

		log.Println("Starting transmission playback...")
		// This will block until finished or a.abortTx is triggered
		err = player.Play(finalStream, a.abortTx)

		if err != nil && err.Error() == "playback aborted by user" {
			a.controller.AddToQueue("ABORTED to " + target)
			if a.showTxNotif {
				a.app.SendNotification(fyne.NewNotification("Transmission Aborted", "Stopped sending to "+target))
			}
		} else if err != nil {
			log.Printf("Audio playback error: %v", err)
		} else {
			a.controller.AddToQueue("Sent to " + target)
			if a.showTxNotif {
				a.app.SendNotification(fyne.NewNotification("Transmission Complete", "Sent message to "+target))
			}
		}
	}()
}

func (a *AppUI) resetUIState() {
	a.isTransmitting = false

	a.transmitBtn.SetText("TRANSMIT")
	a.transmitBtn.Importance = widget.HighImportance
	a.transmitBtn.Refresh()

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

	actionCard := buildToolSection("Transmitter", "Mode & Output", container.NewVBox(
		container.NewBorder(nil, nil, nil, settingsBtn, a.modeSelect),
		a.transmitBtn,
	))

	rxToolsCard := a.buildRxToolsCard()

	a.remoteStationEntry.SetPlaceHolder("Remote Station ($RSTATION)")
	a.remoteStationEntry.OnChanged = func(val string) { a.controller.SetVariable("RSTATION", val); a.updatePreview() }

	a.signalReportEntry = widget.NewSelectEntry(a.controller.GetReportOptions())
	a.signalReportEntry.SetPlaceHolder("Report Text ($RPT)")
	a.signalReportEntry.OnChanged = func(val string) { a.controller.SetVariable("RPT", val); a.updatePreview() }

	qsoCard := buildToolSection("QSO Data", "Current Contact", container.NewVBox(a.remoteStationEntry, a.signalReportEntry))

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

	msgCard := buildToolSection("Message", "Template Editor", container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewHBox(saveTmplBtn, deleteTmplBtn), a.templateSelect),
		a.messageEditor,
	))

	controls := container.NewVBox(actionCard, qsoCard, msgCard, rxToolsCard)
	return container.NewVScroll(container.NewPadded(controls))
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

	a.cwIdEnabled = conf.CWIdEnabled
	a.cwIdFreq = conf.CWIdFreq
	a.cwIdWPM = conf.CWIdWPM
	a.rxDevice = conf.RXDevice
	a.rxPhase = conf.RXPhase
	a.rxSkew = conf.RXSkew
	if a.rxDevice == "" {
		a.rxDevice = "Default"
	}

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
			if err := a.importImageToGallery(path); err != nil {
				log.Printf("Error importing image: %v", err)
			}
		}
	})

	a.logPanel = widget.NewCard("System Log", "Session History", container.NewVScroll(a.queueList))
	a.refreshRxHistoryPanel()

	displays := container.NewHSplit(a.buildTxDisplay(), a.buildRxDisplay())
	displays.SetOffset(0.5)

	a.bottomAreaHost = container.NewMax(a.buildBottomAreaContent())

	leftSide := container.NewVSplit(displays, a.bottomAreaHost)
	leftSide.SetOffset(0.7)

	controls := container.NewMax(a.buildControlPanel())
	mainSplit := container.NewHSplit(leftSide, controls)
	mainSplit.SetOffset(0.75)

	a.mainWindow.SetContent(mainSplit)
	a.mainWindow.Resize(fyne.NewSize(1200, 800))

	a.initReceiver()

	a.mainWindow.ShowAndRun()
}

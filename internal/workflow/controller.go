package workflow

import (
	"image"
	"strings"

	imageservice "github.com/david-lightman/go-sstv/internal/image"
	"github.com/david-lightman/go-sstv/internal/message"
	"github.com/david-lightman/go-sstv/internal/rendering"
)

type Controller struct {
	imageSvc   *imageservice.Service
	messageSvc *message.Service
	renderer   *rendering.Engine
	variables  map[string]string
}

func NewController(img *imageservice.Service, msg *message.Service, rend *rendering.Engine) *Controller {
	return &Controller{
		imageSvc:   img,
		messageSvc: msg,
		renderer:   rend,
		variables:  make(map[string]string),
	}
}

func (c *Controller) SetVariable(key, value string) {
	c.variables[key] = value
}

func (c *Controller) ParseTemplate(template string) string {
	result := template
	for key, val := range c.variables {
		placeholder := "$" + key
		if val != "" {
			result = strings.ReplaceAll(result, placeholder, val)
		}
	}
	return result
}

// GetFormattedBackground retrieves an image and letterboxes it for the UI preview.
func (c *Controller) GetFormattedBackground(imageID string, targetW, targetH int) (image.Image, error) {
	baseImg, err := c.imageSvc.Get(imageID)
	if err != nil {
		return nil, err
	}
	return c.renderer.FormatImage(baseImg, targetW, targetH), nil
}

// GenerateFinalImage takes the active background, raw text, and burns them together.
// This is called when TRANSMIT is pressed.
func (c *Controller) GenerateFinalImage(imageID string, rawText string, targetW, targetH int, textOpts rendering.RenderOptions) (image.Image, error) {
	bg, err := c.GetFormattedBackground(imageID, targetW, targetH)
	if err != nil {
		return nil, err
	}

	finalText := c.ParseTemplate(rawText)
	return c.renderer.RenderTextOnImage(bg, finalText, textOpts)
}

func (c *Controller) GetImage(id string) (image.Image, error) {
	return c.imageSvc.Get(id)
}

func (c *Controller) LoadAndAddImage(path string, id string) error {
	img, err := c.imageSvc.LoadFromFile(path)
	if err != nil {
		return err
	}
	return c.imageSvc.Add(id, img)
}

// Pass-through methods for the Message Service
func (c *Controller) GetTemplateNames() []string {
	return c.messageSvc.GetAllTemplateNames()
}
func (c *Controller) GetTemplate(name string) string {
	t, _ := c.messageSvc.GetTemplate(name)
	return t
}
func (c *Controller) SaveTemplate(name, text string) error {
	return c.messageSvc.AddTemplate(name, text)
}
func (c *Controller) AddToQueue(msg string) {
	c.messageSvc.AddToQueue(msg)
}
func (c *Controller) GetQueue() []string {
	return c.messageSvc.GetQueue()
}

func (c *Controller) DeleteTemplate(name string) error {
	return c.messageSvc.DeleteTemplate(name)
}

// RemoveImage removes an image from the image service memory.
func (c *Controller) RemoveImage(id string) {
	c.imageSvc.Remove(id)
}

package workflow

import (
	"fmt"
	"image"
	"strings"

	imageservice "github.com/david-lightman/go-sstv/internal/image"
	"github.com/david-lightman/go-sstv/internal/message"
	"github.com/david-lightman/go-sstv/internal/rendering"
)

// Controller manages state and coordinates services.
type Controller struct {
	imageSvc   *imageservice.Service
	messageSvc *message.Service
	renderer   *rendering.Engine

	// NEW: The registry for all $VARIABLES
	variables map[string]string
}

// NewController creates and initializes a new Controller.
func NewController(
	imageSvc *imageservice.Service,
	messageSvc *message.Service,
	renderer *rendering.Engine,
) *Controller {
	return &Controller{
		imageSvc:   imageSvc,
		messageSvc: messageSvc,
		renderer:   renderer,
		variables:  make(map[string]string),
	}
}

// SetVariable updates a specific variable in the registry.
func (c *Controller) SetVariable(key, value string) {
	c.variables[key] = value
}

// ParseTemplate takes a message and replaces all known variables.
func (c *Controller) ParseTemplate(template string) string {
	result := template
	for key, val := range c.variables {
		placeholder := "$" + key
		// Crucial Rule: If the value is empty, we leave the placeholder text.
		if val != "" {
			result = strings.ReplaceAll(result, placeholder, val)
		}
	}
	return result
}

// GenerateImageFromTemplate formats and overlays text based on the selected mode dimensions.
func (c *Controller) GenerateImageFromTemplate(imageID, templateID string, targetW, targetH int, textOpts rendering.RenderOptions) (image.Image, error) {
	baseImg, err := c.imageSvc.Get(imageID)
	if err != nil {
		return nil, fmt.Errorf("workflow failed: %w", err)
	}

	// 1. Format and letterbox the image FIRST
	formattedImg := c.renderer.FormatImage(baseImg, targetW, targetH)

	// 2. Parse template
	rawTemplate, err := c.messageSvc.GetTemplate(templateID)
	if err != nil {
		return nil, fmt.Errorf("workflow failed: %w", err)
	}
	finalText := c.ParseTemplate(rawTemplate)

	// 3. Render the text onto the properly sized image
	finalImage, err := c.renderer.RenderTextOnImage(formattedImg, finalText, textOpts)
	if err != nil {
		return nil, fmt.Errorf("workflow failed during rendering: %w", err)
	}

	return finalImage, nil
}

// GetImage retrieves a loaded image by its ID.
func (c *Controller) GetImage(id string) (image.Image, error) {
	return c.imageSvc.Get(id)
}

// LoadAndAddImage uses the image service to load a file from disk and store it.
func (c *Controller) LoadAndAddImage(path string, id string) error {
	img, err := c.imageSvc.LoadFromFile(path)
	if err != nil {
		return err
	}
	return c.imageSvc.Add(id, img)
}

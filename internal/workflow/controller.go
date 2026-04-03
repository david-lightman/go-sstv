package workflow

import (
	"fmt"
	"image"
	"image/color"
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
}

// NewController creates and initializes a new Controller.
// It requires the other services to be passed in (dependency injection).
func NewController(
	imageSvc *imageservice.Service,
	messageSvc *message.Service,
	renderer *rendering.Engine,
) *Controller {
	return &Controller{
		imageSvc:   imageSvc,
		messageSvc: messageSvc,
		renderer:   renderer,
	}
}

// GenerateImageFromTemplate is our first complete workflow.
// It uses the services to create a final rendered image.
func (c *Controller) GenerateImageFromTemplate(imageID, templateID string, data map[string]string) (image.Image, error) {
	// 1. Get the base image from the image service.
	baseImg, err := c.imageSvc.Get(imageID)
	if err != nil {
		return nil, fmt.Errorf("workflow failed: %w", err)
	}

	// 2. Get the message template from the message service.
	template, err := c.messageSvc.GetTemplate(templateID)
	if err != nil {
		return nil, fmt.Errorf("workflow failed: %w", err)
	}

	// 3. Populate the template with data.
	// This is a simple replacement for now.
	finalText := template
	for key, value := range data {
		finalText = strings.ReplaceAll(finalText, "{"+key+"}", value)
	}

	// 4. Use the rendering engine to draw the final text onto the image.
	// For this example, we'll hardcode the render options.
	renderOpts := rendering.RenderOptions{
		FontPath: "LiberationSans-Regular.ttf",
		FontSize: 24,
		DPI:      72,
		Color:    color.White,
	}
	finalImage, err := c.renderer.RenderTextOnImage(baseImg, finalText, renderOpts)
	if err != nil {
		return nil, fmt.Errorf("workflow failed during rendering: %w", err)
	}

	return finalImage, nil
}

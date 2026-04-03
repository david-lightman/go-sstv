package image

import (
	"fmt"
	"image"
	"log"
	"os"

	_ "image/jpeg" // Imported to handle JPEG decoding
	_ "image/png"  // Imported to handle PNG decoding
)

// Service manages a collection of images in memory.
type Service struct {
	images map[string]image.Image
}

// NewService creates and initializes a new ImageService.
func NewService() *Service {
	return &Service{
		images: make(map[string]image.Image),
	}
}

// Add stores an image with a given ID.
func (s *Service) Add(id string, img image.Image) error {
	if _, exists := s.images[id]; exists {
		return fmt.Errorf("image with id '%s' already exists", id)
	}
	s.images[id] = img
	log.Printf("Image service: Added image with id '%s'", id)
	return nil
}

// Get retrieves an image by its ID.
func (s *Service) Get(id string) (image.Image, error) {
	img, exists := s.images[id]
	if !exists {
		return nil, fmt.Errorf("image with id '%s' not found", id)
	}
	log.Printf("Image service: Retrieved image with id '%s'", id)
	return img, nil
}

// LoadFromFile opens an image file and returns it.
func (s *Service) LoadFromFile(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}
	log.Printf("Image service: Loaded image from path '%s'", path)
	return img, nil
}

// Remove deletes an image from memory.
func (s *Service) Remove(id string) {
	delete(s.images, id)
	log.Printf("Image service: Removed image with id '%s'", id)
}

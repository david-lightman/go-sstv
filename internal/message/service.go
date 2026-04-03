package message

import (
	"fmt"
	"log"
)

// Service manages message templates and the message queue.
type Service struct {
	templates map[string]string
	queue     []string
}

// NewService creates and initializes a new MessageService.
func NewService() *Service {
	return &Service{
		templates: make(map[string]string),
		queue:     make([]string, 0),
	}
}

// AddTemplate stores a message template with a given ID.
func (s *Service) AddTemplate(id, text string) error {
	if _, exists := s.templates[id]; exists {
		return fmt.Errorf("template with id '%s' already exists", id)
	}
	s.templates[id] = text
	log.Printf("Message service: Added template with id '%s'", id)
	return nil
}

// GetTemplate retrieves a message template by its ID.
func (s *Service) GetTemplate(id string) (string, error) {
	tmpl, exists := s.templates[id]
	if !exists {
		return "", fmt.Errorf("template with id '%s' not found", id)
	}
	log.Printf("Message service: Retrieved template with id '%s'", id)
	return tmpl, nil
}

// AddToQueue adds a message string to the end of the history.
func (s *Service) AddToQueue(msg string) {
	s.queue = append(s.queue, msg)
	log.Printf("Message service: Added '%s' to queue (Size: %d)", msg, len(s.queue))
}

// GetQueue returns all messages currently in the queue.
func (s *Service) GetQueue() []string {
	return s.queue
}

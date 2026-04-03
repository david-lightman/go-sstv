package message

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

type Service struct {
	templates    map[string]string
	templateFile string
	queue        []string
}

func NewService() *Service {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Println("Warning: Could not find home directory, using local templates.json")
		homeDir = "."
	}

	configDir := filepath.Join(homeDir, ".gosstv")
	os.MkdirAll(configDir, 0755)

	s := &Service{
		templates:    make(map[string]string),
		templateFile: filepath.Join(configDir, "templates.json"),
		queue:        make([]string, 0),
	}

	s.loadTemplates()
	return s
}

func (s *Service) loadTemplates() {
	data, err := os.ReadFile(s.templateFile)
	if err != nil {
		s.templates["CQ Call"] = "CQSSTV CQSSTV\nde $STATION"
		s.saveTemplates()
		return
	}

	if err := json.Unmarshal(data, &s.templates); err != nil {
		log.Printf("Error parsing templates file: %v", err)
	}
}

func (s *Service) saveTemplates() error {
	data, err := json.MarshalIndent(s.templates, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.templateFile, data, 0644)
}

func (s *Service) AddTemplate(name, text string) error {
	s.templates[name] = text
	log.Printf("Message service: Saved template '%s'", name)
	return s.saveTemplates()
}

func (s *Service) DeleteTemplate(name string) error {
	delete(s.templates, name)
	log.Printf("Message service: Deleted template '%s'", name)
	return s.saveTemplates()
}

func (s *Service) GetTemplate(name string) (string, error) {
	tmpl, exists := s.templates[name]
	if !exists {
		return "", fmt.Errorf("template '%s' not found", name)
	}
	return tmpl, nil
}

func (s *Service) GetAllTemplateNames() []string {
	names := make([]string, 0, len(s.templates))
	for name := range s.templates {
		names = append(names, name)
	}
	return names
}

func (s *Service) AddToQueue(msg string) {
	s.queue = append(s.queue, msg)
}

func (s *Service) GetQueue() []string {
	return s.queue
}

package message

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type ReportService struct {
	options      []string
	templateFile string
}

func NewReportService() *ReportService {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}

	configDir := filepath.Join(homeDir, ".gosstv")
	os.MkdirAll(configDir, 0755)

	s := &ReportService{
		options:      make([]string, 0),
		templateFile: filepath.Join(configDir, "reports.json"),
	}

	s.loadTemplates()
	return s
}

func (s *ReportService) loadTemplates() {
	data, err := os.ReadFile(s.templateFile)
	if err != nil {
		// Seed defaults on first run and save to disk!
		s.options = []string{"P1", "P2", "P3", "P4", "P5", "599", "Loud & Clear"}
		s.saveTemplates()
		return
	}

	if err := json.Unmarshal(data, &s.options); err != nil {
		log.Printf("Error parsing reports.json: %v", err)
	}
}

func (s *ReportService) saveTemplates() error {
	data, err := json.MarshalIndent(s.options, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.templateFile, data, 0644)
}

func (s *ReportService) GetOptions() []string {
	return s.options
}

func (s *ReportService) AddOption(report string) {
	if report == "" {
		return
	}
	for _, opt := range s.options {
		if opt == report {
			return
		} // Already exists
	}
	s.options = append(s.options, report)
	log.Printf("Saved new custom report: '%s'", report)
	s.saveTemplates()
}

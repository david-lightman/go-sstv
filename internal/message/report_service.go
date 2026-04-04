package message

import (
	_ "embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

//go:embed default_reports.json
var defaultReportsJSON []byte

type ReportService struct {
	builtInOptions []string
	customOptions  []string
	templateFile   string
}

func NewReportService() *ReportService {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}

	configDir := filepath.Join(homeDir, ".gosstv")
	os.MkdirAll(configDir, 0755)

	s := &ReportService{
		builtInOptions: loadBuiltInReports(),
		customOptions:  make([]string, 0),
		templateFile:   filepath.Join(configDir, "reports.json"),
	}

	s.loadUserReports()
	return s
}

func loadBuiltInReports() []string {
	var reports []string
	if err := json.Unmarshal(defaultReportsJSON, &reports); err != nil {
		log.Printf("Error parsing embedded default reports: %v", err)
		return []string{"599", "595", "589", "579", "559", "449", "339", "221", "P5", "P4"}
	}
	return reports
}

func (s *ReportService) loadUserReports() {
	data, err := os.ReadFile(s.templateFile)
	if err != nil {
		return
	}

	if err := json.Unmarshal(data, &s.customOptions); err != nil {
		log.Printf("Error parsing reports.json: %v", err)
		s.customOptions = nil
	}
}

func (s *ReportService) saveUserReports() error {
	data, err := json.MarshalIndent(s.customOptions, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.templateFile, data, 0644)
}

func mergeUniqueLists(primary, secondary []string) []string {
	seen := make(map[string]struct{})
	merged := make([]string, 0, len(primary)+len(secondary))

	appendUnique := func(items []string) {
		for _, item := range items {
			if item == "" {
				continue
			}
			if _, exists := seen[item]; exists {
				continue
			}
			seen[item] = struct{}{}
			merged = append(merged, item)
		}
	}

	appendUnique(primary)
	appendUnique(secondary)
	return merged
}

func classifyReport(report string) (category int, rank int, normalized string) {
	normalized = strings.ToUpper(strings.TrimSpace(report))
	if value, err := strconv.Atoi(normalized); err == nil {
		return 0, value, normalized
	}

	if strings.HasPrefix(normalized, "P") {
		if value, err := strconv.Atoi(strings.TrimPrefix(normalized, "P")); err == nil {
			return 1, value, normalized
		}
	}

	return 2, 0, normalized
}

func sortReportOptions(options []string) {
	sort.SliceStable(options, func(i, j int) bool {
		leftCategory, leftRank, leftNormalized := classifyReport(options[i])
		rightCategory, rightRank, rightNormalized := classifyReport(options[j])

		if leftCategory != rightCategory {
			return leftCategory < rightCategory
		}

		if leftRank != rightRank {
			return leftRank > rightRank
		}

		return leftNormalized < rightNormalized
	})
}

func (s *ReportService) GetOptions() []string {
	options := mergeUniqueLists(s.customOptions, s.builtInOptions)
	sortReportOptions(options)
	return options
}

func (s *ReportService) AddOption(report string) {
	if report == "" {
		return
	}
	for _, opt := range s.GetOptions() {
		if opt == report {
			return
		} // Already exists
	}
	s.customOptions = append(s.customOptions, report)
	log.Printf("Saved new custom report: '%s'", report)
	if err := s.saveUserReports(); err != nil {
		log.Printf("Error saving reports.json: %v", err)
	}
}

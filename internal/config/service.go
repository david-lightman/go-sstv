package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type UserConfig struct {
	Callsign string `json:"callsign"`
	Location string `json:"location"`
	Grid     string `json:"grid"`
	Name     string `json:"name"`
	Message  string `json:"message"`
	Power    string `json:"power"`
	Rig      string `json:"rig"`
	Antenna  string `json:"antenna"`
	Weather  string `json:"weather"`
	Website  string `json:"website"`
	Email    string `json:"email"`

	Theme         string            `json:"theme"`
	ShowTxNotif   bool              `json:"show_tx_notif"`
	TextPosition  string            `json:"text_position"`
	TextSize      float64           `json:"text_size"`
	TextColor     string            `json:"text_color"`
	ShowSystemLog bool              `json:"show_system_log"`
	GalleryImages map[string]string `json:"gallery_images"`
	ReportOptions []string          `json:"report_options"` // NEW: Custom reports
}

func getPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "config.json"
	}
	dir := filepath.Join(home, ".gosstv")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "config.json")
}

func Load() (*UserConfig, error) {
	data, err := os.ReadFile(getPath())
	conf := UserConfig{
		Callsign: "NOCALL", Location: "Unknown", Grid: "Unknown",
		Theme: "OS", ShowTxNotif: true, TextPosition: "Center", ShowSystemLog: true,
		TextSize: 24.0, TextColor: "#FFFFFFFF",
		GalleryImages: make(map[string]string),
	}
	if err == nil {
		json.Unmarshal(data, &conf)
	}

	// Populate defaults if empty
	if conf.Theme == "" {
		conf.Theme = "OS"
	}
	if conf.TextPosition == "" {
		conf.TextPosition = "Center"
	}
	if conf.TextSize == 0 {
		conf.TextSize = 24.0
	}
	if conf.TextColor == "" {
		conf.TextColor = "#FFFFFFFF"
	}
	if conf.GalleryImages == nil {
		conf.GalleryImages = make(map[string]string)
	}

	// Default Signal Reports if empty
	if len(conf.ReportOptions) == 0 {
		conf.ReportOptions = []string{"P1", "P2", "P3", "P4", "P5", "599", "Loud & Clear"}
	}

	return &conf, err
}

func (c *UserConfig) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getPath(), data, 0644)
}

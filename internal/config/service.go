package config

import (
	"encoding/json"
	"os"
)

// UserConfig holds the permanent operator details.
type UserConfig struct {
	Callsign string `json:"callsign"` // $STATION
	Location string `json:"location"` // $LOCATION
	Grid     string `json:"grid"`     // $GRID
}

// Load reads the config from a file. If the file doesn't exist, it returns defaults.
func Load(path string) (*UserConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// Return a default config if the file doesn't exist yet
		return &UserConfig{Callsign: "NOCALL", Location: "Unknown", Grid: "Unknown"}, nil
	}

	var conf UserConfig
	err = json.Unmarshal(data, &conf)
	return &conf, err
}

// Save writes the current config to a file.
func (c *UserConfig) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

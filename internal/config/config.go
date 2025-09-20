package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config represents the CLI configuration
type Config struct {
	Server  string `json:"server"`
	UserID  string `json:"user_id"`
	Region  string `json:"region"`
	Verbose bool   `json:"verbose"`
}

// Default returns the default configuration
func Default() *Config {
	return &Config{
		Server:  "wss://api.syntra.dev",
		UserID:  "",
		Region:  "us",
		Verbose: false,
	}
}

// GetConfigPath returns the path to the configuration file
func GetConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	
	return filepath.Join(homeDir, ".syntra", "config.json"), nil
}

// Load loads the configuration from disk
func Load() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// Set defaults for missing fields
	if config.Server == "" {
		config.Server = "wss://api.syntra.dev"
	}
	if config.Region == "" {
		config.Region = "us"
	}

	return &config, nil
}

// Save saves the configuration to disk
func Save(config *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}
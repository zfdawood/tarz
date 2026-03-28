// Package config manages persistent user configuration for tarz.
package config

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".tarz.json"

// Config holds user-configurable defaults.
type Config struct {
	// Compression
	DefaultCompressionLevel int      `json:"compression_level"` // 1-9, -1=default
	DefaultExcludes         []string `json:"default_excludes"`  // glob patterns

	// Extract
	DefaultExtractDir string `json:"default_extract_dir"` // e.g. "."
	AlwaysOverwrite   bool   `json:"always_overwrite"`

	// Output
	Verbose      bool `json:"verbose"`
	ShowProgress bool `json:"show_progress"`
	UseColor     bool `json:"use_color"`

	// Split
	DefaultChunkSize string `json:"default_chunk_size"` // e.g. "100MB"
}

// Defaults returns a Config populated with sensible defaults.
func Defaults() Config {
	return Config{
		DefaultCompressionLevel: gzip.DefaultCompression,
		DefaultExcludes:         []string{".DS_Store", "Thumbs.db", ".git"},
		DefaultExtractDir:       ".",
		AlwaysOverwrite:         false,
		Verbose:                 false,
		ShowProgress:            true,
		UseColor:                true,
		DefaultChunkSize:        "100MB",
	}
}

// configPath returns the path to the user config file.
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil
}

// Load reads the config file, returning defaults if it doesn't exist.
func Load() (Config, error) {
	cfg := Defaults()

	path, err := configPath()
	if err != nil {
		return cfg, nil // silently use defaults
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("reading config: %w", err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Defaults(), fmt.Errorf("parsing config: %w", err)
	}

	return cfg, nil
}

// Save writes the config to the user config file.
func Save(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// Reset writes default values to the config file.
func Reset() error {
	return Save(Defaults())
}

// Path returns the resolved config file path.
func Path() string {
	p, _ := configPath()
	return p
}

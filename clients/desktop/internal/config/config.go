package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config encapsulates runtime configuration for the desktop client.
type Config struct {
	DataDir  string
	LogLevel string
}

// Load resolves configuration using environment variables with sensible defaults.
func Load() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("resolve home dir: %w", err)
	}

	dataDir := filepath.Join(homeDir, ".retroterm")
	if env := os.Getenv("RETROTERM_DATA_DIR"); env != "" {
		dataDir = env
	}

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return Config{}, fmt.Errorf("create data dir: %w", err)
	}

	level := os.Getenv("RETROTERM_LOG_LEVEL")
	if level == "" {
		level = "info"
	}

	return Config{DataDir: dataDir, LogLevel: level}, nil
}

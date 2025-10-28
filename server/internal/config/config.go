package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config captures runtime configuration for the RetroTerm server.
type Config struct {
	DatabasePath string
	HTTPPort     int
	LogLevel     string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		DatabasePath: getEnv("RETROTERM_DB_PATH", "retroterm.db"),
		LogLevel:     getEnv("RETROTERM_LOG_LEVEL", "info"),
		HTTPPort:     8080,
	}

	if portStr := os.Getenv("RETROTERM_HTTP_PORT"); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return Config{}, fmt.Errorf("invalid RETROTERM_HTTP_PORT: %w", err)
		}
		cfg.HTTPPort = port
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}

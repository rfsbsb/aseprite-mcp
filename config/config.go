// Package config provides configuration loading for the Aseprite MCP server.
// Configuration is loaded from environment variables with sensible defaults.
package config

import "os"

// Config holds the application configuration.
type Config struct {
	// AsepritePath is the path to the Aseprite binary.
	// Defaults to "aseprite" (assumes it's in PATH).
	AsepritePath string
}

// Load reads configuration from environment variables and returns a Config.
func Load() *Config {
	path := os.Getenv("ASEPRITE_PATH")
	if path == "" {
		path = "aseprite"
	}
	return &Config{
		AsepritePath: path,
	}
}

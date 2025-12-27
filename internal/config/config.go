package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port          int
	MaxUploadSize int64 // in bytes
}

func Load() *Config {
	cfg := &Config{
		Port:          8080,
		MaxUploadSize: 10 * 1024 * 1024, // 10 MB default
	}

	// Load from environment variables
	if port := os.Getenv("PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}

	if maxSize := os.Getenv("MAX_UPLOAD_SIZE"); maxSize != "" {
		if size, err := strconv.ParseInt(maxSize, 10, 64); err == nil {
			cfg.MaxUploadSize = size * 1024 * 1024 // Convert MB to bytes
		}
	}

	return cfg
}
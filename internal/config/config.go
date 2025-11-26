package config

import (
	"os"
)

type Config struct {
	ServerAddress   string
	LokiURL         string
	RetentionDays   int
	MaxLogSize      int64
	EnableDebug     bool
}

func Load() *Config {
	return &Config{
		ServerAddress:   getEnv("SERVER_ADDRESS", ":8100"),
		LokiURL:         getEnv("LOKI_URL", "http://loki:3100"),
		RetentionDays:   30,
		MaxLogSize:      10 * 1024 * 1024, // 10MB
		EnableDebug:     getEnv("DEBUG", "false") == "true",
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}


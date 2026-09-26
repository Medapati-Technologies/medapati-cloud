package main

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds the service configuration
type Config struct {
	Port     string
	DBURL    string
	NATSURL  string
	Env      string
	LogLevel string
}

// loadConfig loads configuration from .env and environment variables
func loadConfig() Config {
	// Load .env file from the current service directory
	_ = godotenv.Load(".env")

	return Config{
		Port:     getEnv("PORT", "8086"),
		DBURL:    getEnv("DB_URL", ""),
		NATSURL:  getEnv("NATS_URL", ""),
		Env:      getEnv("ENV", "development"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
}

// getEnv returns the environment variable value or a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

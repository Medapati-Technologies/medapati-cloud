package main // ← MUST be "main", not "config" or anything else

import (
	"os"
)

type Config struct {
	Port string
}

func LoadConfig() *Config { // ← MUST be capital "L" in LoadConfig
	return &Config{
		Port: getEnv("PORT", "8005"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

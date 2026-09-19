package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port        string
	DatabaseURL string
	NATSURL     string
	ServiceName string
}

func Load() *AppConfig {
	// Load .env from the root directory (for local development)
	_ = godotenv.Load(".env")

	return &AppConfig{
		Port: getEnv("PORT", "8003"),
		// 🌟 Check DATABASE_URL first, then fall back to DB_URL (from docker-compose)
		DatabaseURL: getEnv("DATABASE_URL", getEnv("DB_URL", "")),
		NATSURL:     getEnv("NATS_URL", "nats://localhost:4222"),
		ServiceName: getEnv("SERVICE_NAME", "detection-service"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func (c *AppConfig) Log() {
	log.Printf("Configuration loaded: Port=%s, NATS=%s, Service=%s",
		c.Port, c.NATSURL, c.ServiceName)
}

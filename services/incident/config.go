package main

import "os"

type Config struct {
	Port     string
	NATS_URL string
	DB_URL   string // ✅ ADD THIS LINE
}

func LoadConfig() *Config {
	return &Config{
		Port:     getEnv("PORT", "8005"),
		NATS_URL: getEnv("NATS_URL", "nats://localhost:4222"),
		DB_URL:   getEnv("DB_URL", "postgres://medapati123DB:medapati_cloud@postgres:5432/medapati_cloud?sslmode=disable"), // ✅ ADD THIS LINE
	}
}

// Helper function to read .env (KEEP THIS, DO NOT DELETE)
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

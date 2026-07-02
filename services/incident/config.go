package main

import (
	"log"
	"os"
)

// Config stores all configuration required by the Incident Service.
type Config struct {
	ServiceName string
	Port        string
	DatabaseURL string
	NATSURL     string
}

// loadConfig loads configuration from environment variables.
func loadConfig() Config {
	cfg := Config{
		ServiceName: "incident-service",
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv(
			"DB_URL",
			"postgres://medapati123DB:medapati_cloud@postgres:5432/medapati_cloud?sslmode=disable",
		),
		NATSURL: getEnv(
			"NATS_URL",
			"nats://nats:4222",
		),
	}

	log.Println("====================================")
	log.Println("Incident Service Configuration")
	log.Println("====================================")
	log.Println("Service      :", cfg.ServiceName)
	log.Println("Port         :", cfg.Port)
	log.Println("Database URL :", cfg.DatabaseURL)
	log.Println("NATS URL     :", cfg.NATSURL)
	log.Println("====================================")

	return cfg
}

// getEnv returns the environment variable if it exists,
// otherwise it returns the fallback value.
func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

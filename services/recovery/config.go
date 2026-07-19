package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port     string
	DBURL    string
	NATSURL  string
	Env      string
	LogLevel string
}

func LoadConfig() Config {
	_ = godotenv.Load("services/recovery/.env", ".env")
	cfg := Config{
		Port:     getEnv("PORT", "8088"),
		DBURL:    getEnv("DB_URL", ""),
		NATSURL:  getEnv("NATS_URL", "nats://localhost:4222"),
		Env:      getEnv("ENV", "development"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DBURL == "" {
		log.Fatal("DB_URL is required but not set")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
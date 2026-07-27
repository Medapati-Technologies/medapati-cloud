package main

import (
	"log"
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

// loadConfig loads this service's own .env (PORT only) first, then the
// shared root .env created from Core Team's .env.example (DB_URL,
// NATS_URL). godotenv.Load never overwrites a variable that is already
// set, so PORT stays service-specific while DB_URL/NATS_URL come from
// the one shared source. Both calls are ignored on error: in Docker,
// neither file exists in the container and the real values arrive as
// actual environment variables set by docker-compose.yml instead.
func loadConfig() Config {
	_ = godotenv.Load("services/impact/.env") // this service's own PORT, run-from-repo-root path
	_ = godotenv.Load(".env")                 // shared root .env (DB_URL, NATS_URL) -- copy of .env.example

	cfg := Config{
		Port:     getEnv("PORT", "8086"),
		DBURL:    getEnv("DB_URL", ""),
		NATSURL:  getEnv("NATS_URL", ""),
		Env:      getEnv("ENV", "development"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DBURL == "" {
		log.Fatal("DB_URL is required but not set (checked services/impact/.env, root .env, and real environment variables)")
	}
	if cfg.NATSURL == "" {
		log.Fatal("NATS_URL is required but not set (checked services/impact/.env, root .env, and real environment variables)")
	}

	return cfg
}

// getEnv returns the environment variable value or a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

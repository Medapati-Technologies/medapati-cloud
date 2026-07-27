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

// LoadConfig loads this service's own .env (PORT only) first, then the
// shared root .env created from Core Team's .env.example (DB_URL,
// NATS_URL). godotenv.Load never overwrites a variable that is already
// set, so loading order is what makes PORT stay service-specific while
// DB_URL/NATS_URL come from the one shared source. Both calls are
// intentionally ignored on error: in Docker, neither file exists in the
// container and the real values arrive as actual environment variables
// set by docker-compose.yml instead.
func LoadConfig() Config {
	_ = godotenv.Load("services/recovery/.env") // this service's own PORT, run-from-repo-root path
	_ = godotenv.Load(".env")                   // shared root .env (DB_URL, NATS_URL) -- copy of .env.example

	cfg := Config{
		Port:     getEnv("PORT", "8088"),
		DBURL:    getEnv("DB_URL", ""),
		NATSURL:  getEnv("NATS_URL", ""),
		Env:      getEnv("ENV", "development"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DBURL == "" {
		log.Fatal("DB_URL is required but not set (checked services/recovery/.env, root .env, and real environment variables)")
	}
	if cfg.NATSURL == "" {
		log.Fatal("NATS_URL is required but not set (checked services/recovery/.env, root .env, and real environment variables)")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config uses a single DB_URL, matching every other Medapati Cloud
// service (platform, incident-service, impact-service, recovery-service,
// workflow-service) -- not split DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/
// DB_NAME. The previous split-field version had defaults (medapati/
// secret) that did not match the platform's real Postgres credentials
// (medapati123DB/medapati_cloud from the root docker-compose.yml), which
// this also fixes.
type Config struct {
	Port     string
	DBURL    string
	NATSURL  string
	Env      string
	LogLevel string
}

// Load reads this service's own .env (PORT only) first, then the shared
// root .env created from Core Team's .env.example (DB_URL, NATS_URL).
// godotenv.Load never overwrites a variable that is already set, so
// PORT stays service-specific while DB_URL/NATS_URL come from the one
// shared source. Paths are relative to this module's own directory
// (services/validation), since it's a separate Go module and must be
// run from within its own tree. Both calls are ignored on error: in
// Docker, neither file exists in the container and the real values
// arrive as actual environment variables set by docker-compose.yml
// instead.
func Load() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")

	return &Config{
		Port: getEnv("PORT", "8089"),
		// No local fallback default for DB_URL/NATS_URL -- a missing
		// value should be visible at startup, not silently papered
		// over with a guessed connection string.
		DBURL:    getEnv("DB_URL", ""),
		NATSURL:  getEnv("NATS_URL", ""),
		Env:      getEnv("ENV", "development"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

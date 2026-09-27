package main

import (
	"github.com/joho/godotenv"

	sharedconfig "github.com/medapati-cloud/medapati-cloud/pkg/config"
)

// Config uses a single DB_URL, matching every other Medapati Cloud service.
type Config struct {
	Port               string
	DBURL              string
	NATSURL            string
	IncidentServiceURL string
}

// LoadConfig reads .env then ../../.env; an already-set env var always wins.
func LoadConfig() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../../.env")

	return &Config{
		Port: sharedconfig.GetEnv("PORT", "8009"),
		// No fallback: a missing value must fail loudly at startup.
		DBURL:              sharedconfig.GetEnv("DB_URL", ""),
		NATSURL:            sharedconfig.GetEnv("NATS_URL", ""),
		IncidentServiceURL: sharedconfig.GetEnv("INCIDENT_SERVICE_URL", ""),
	}
}

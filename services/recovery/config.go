package main

import (
	"log/slog"
	"os"
	"time"
)

// defaultStepDelay simulates the time each recovery step takes, so the
// frontend polling GET /api/recovery/status can see each step progress.
// Remove or set to 0 once the executor performs real infrastructure
// actions that take real time.
const defaultStepDelay = 2 * time.Second

type Config struct {
	Port               string
	DBURL              string
	NATSURL            string
	IncidentServiceURL string

	// StepDelay is how long each recovery step takes to execute.
	StepDelay time.Duration
}

func LoadConfig() Config {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8008"
	}

	return Config{
		Port:               port,
		DBURL:              os.Getenv("DB_URL"),
		NATSURL:            os.Getenv("NATS_URL"),
		IncidentServiceURL: os.Getenv("INCIDENT_SERVICE_URL"),
		StepDelay:          loadStepDelay(),
	}
}

// loadStepDelay returns defaultStepDelay unless RECOVERY_STEP_DELAY is
// set in the environment (optional; not needed in .env).
func loadStepDelay() time.Duration {
	raw := os.Getenv("RECOVERY_STEP_DELAY")

	if raw == "" {
		return defaultStepDelay
	}

	delay, err := time.ParseDuration(raw)

	if err != nil || delay < 0 {
		slog.Warn(
			"invalid RECOVERY_STEP_DELAY, using default",
			"value", raw,
		)
		return defaultStepDelay
	}

	return delay
}

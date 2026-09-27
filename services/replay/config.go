package main

import "os"

type Config struct {
	Port        string
	DBURL       string
	NATSURL     string
	Subject     string
	ServiceName string
}

func loadConfig() Config {
	return Config{
		Port:        getEnv("PORT", "8081"),
		DBURL:       firstNonEmpty("DB_URL", "DATABASE_URL", ""),
		NATSURL:     getEnv("NATS_URL", ""),
		Subject:     getEnv("REPLAY_SUBJECT", "events.replay"),
		ServiceName: getEnv("SERVICE_NAME", "replay-service"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func firstNonEmpty(keys ...string) string {
	for _, key := range keys {
		if val := os.Getenv(key); val != "" {
			return val
		}
	}
	return ""
}

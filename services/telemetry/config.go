package main

import (
	"github.com/medapati-cloud/medapati-cloud/pkg/config"
)

type Config struct {
	Port       string
	DBURL      string
	NATSURL    string
	SchemaName string
}

func loadConfig() Config {
	return Config{
		Port:       config.GetEnv("PORT", "8002"),
		DBURL:      config.GetEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/medapati?sslmode=disable"),
		NATSURL:    config.GetEnv("NATS_URL", "nats://localhost:4222"),
		SchemaName: config.GetEnv("DB_SCHEMA", "telemetry_service"),
	}
}

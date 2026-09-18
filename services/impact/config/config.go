package config

import "github.com/medapati-cloud/medapati-cloud/pkg/config"

// Config holds Impact service configuration.
type Config struct {
	Port    string
	DBURL   string
	NATSURL string
}

// LoadConfig reads the Impact service configuration.
func LoadConfig() *Config {
	return &Config{
		Port:    config.GetEnv("PORT", ""),
		DBURL:   config.GetEnv("DB_URL", ""),
		NATSURL: config.GetEnv("NATS_URL", ""),
	}
}

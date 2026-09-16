package main

import (
	"strings"

	sharedconfig "github.com/medapati-cloud/medapati-cloud/pkg/config"
)

// Config contains the Simulation Service configuration.
// Environment-variable loading is delegated to the shared pkg/config package.
type Config struct {
	Port           string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPass         string
	DBName         string
	NATSURL        string
	Env            string
	LogLevel       string
	StorageBackend string
}

// LoadConfig loads service configuration using the shared config package.
func LoadConfig() *Config {
	return &Config{
		Port:           sharedconfig.GetEnv("PORT", "8001"),
		DBHost:         sharedconfig.GetEnv("DB_HOST", "postgres"),
		DBPort:         sharedconfig.GetEnv("DB_PORT", "5432"),
		DBUser:         sharedconfig.GetEnv("DB_USER", "medapati"),
		DBPass:         sharedconfig.GetEnv("DB_PASSWORD", "secret"),
		DBName:         sharedconfig.GetEnv("DB_NAME", "medapati_cloud"),
		NATSURL:        sharedconfig.GetEnv("NATS_URL", "nats://nats:4222"),
		Env:            sharedconfig.GetEnv("ENV", "development"),
		LogLevel:       sharedconfig.GetEnv("LOG_LEVEL", "info"),
		StorageBackend: strings.ToLower(sharedconfig.GetEnv("STORAGE_BACKEND", "postgres")),
	}
}

// GetDBHost/GetDBPort/GetDBUser/GetDBPass/GetDBName expose database settings
// to internal packages without duplicating environment-loading logic.
func (c *Config) GetDBHost() string { return c.DBHost }
func (c *Config) GetDBPort() string { return c.DBPort }
func (c *Config) GetDBUser() string { return c.DBUser }
func (c *Config) GetDBPass() string { return c.DBPass }
func (c *Config) GetDBName() string { return c.DBName }

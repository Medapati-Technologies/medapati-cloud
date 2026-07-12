// Package config provides centralized configuration helpers
// for all Medapati Cloud services.
package config

import "os"

// GetEnv returns the value of an environment variable.
// If it is not set, the fallback value is returned.
func GetEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

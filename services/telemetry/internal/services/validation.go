package services

import (
	"errors"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
)

func ValidateTelemetry(t models.Telemetry) error {
	var errorsList []string

	if strings.TrimSpace(t.ServiceName) == "" {
		errorsList = append(errorsList, "Service name is required")
	}

	if t.CPUUsage < 0 || t.CPUUsage > 100 {
		errorsList = append(errorsList, "CPU usage must be between 0 and 100")
	}

	if t.MemoryUsage < 0 || t.MemoryUsage > 100 {
		errorsList = append(errorsList, "Memory usage must be between 0 and 100")
	}

	if t.ResponseTime < 0 {
		errorsList = append(errorsList, "Response time cannot be negative")
	}

	if t.Timestamp.IsZero() {
		errorsList = append(errorsList, "Timestamp is required")
	}

	if len(errorsList) > 0 {
		return errors.New(strings.Join(errorsList, "; "))
	}

	return nil
}

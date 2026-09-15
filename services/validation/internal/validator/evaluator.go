package validator

import "github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"

func EvaluateValidation(
	checks []models.CheckResult,
	telemetry Telemetry,
) models.ValidationStatus {

	healthOK := ServiceHealthValidation(checks)
	telemetryOK := ValidateTelemetry(telemetry)

	if healthOK && telemetryOK {
		return models.StatusPassed
	}

	return models.StatusFailed
}

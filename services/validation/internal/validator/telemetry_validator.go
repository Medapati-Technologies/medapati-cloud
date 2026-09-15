package validator

// Telemetry represents sample telemetry collected after recovery.
type Telemetry struct {
	MetricsOK bool
	LogsOK    bool
	AlertsOK  bool
}

// ValidateTelemetry returns true only if all telemetry checks pass.
func ValidateTelemetry(t Telemetry) bool {
	return t.MetricsOK &&
		t.LogsOK &&
		t.AlertsOK
}

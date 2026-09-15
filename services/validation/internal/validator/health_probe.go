package validator

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

const healthProbeTimeout = 3 * time.Second

func healthURLsFromEnv() map[string]string {
	out := map[string]string{}
	raw := os.Getenv("VALIDATION_HEALTH_URLS")
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		name, url, ok := strings.Cut(pair, "=")
		name, url = strings.TrimSpace(name), strings.TrimSpace(url)
		if !ok || name == "" || url == "" {
			continue
		}
		out[name] = url
	}
	return out
}

func probeHealth(client *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), healthProbeTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("bad health URL: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("service unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health endpoint returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func (m *Manager) runChecks(payload models.RecoveryPayload) []models.CheckResult {

	checks := []models.CheckResult{
		{
			Name:    "recovery-acknowledged",
			Passed:  payload.RecoveryID != "",
			Message: "recovery event received with a recovery ID",
		},
	}

	if payload.ServiceName == "" {
		return append(checks, models.CheckResult{
			Name:    "health-endpoint",
			Passed:  false,
			Message: "cannot verify: recovery event carried no serviceName, so there is nothing to probe",
		})
	}

	url, known := m.healthURLs[payload.ServiceName]
	if !known {
		return append(checks, models.CheckResult{
			Name:   "health-endpoint",
			Passed: false,
			Message: fmt.Sprintf(
				"cannot verify: no health URL configured for %q (set VALIDATION_HEALTH_URLS)",
				payload.ServiceName),
		})
	}

	if err := m.probe(url); err != nil {
		return append(checks, models.CheckResult{
			Name:    "health-endpoint",
			Passed:  false,
			Message: fmt.Sprintf("%s did not come back healthy: %v", payload.ServiceName, err),
		})
	}

	return append(checks, models.CheckResult{
		Name:    "health-endpoint",
		Passed:  true,
		Message: fmt.Sprintf("%s responded 200 at %s", payload.ServiceName, url),
	})
}

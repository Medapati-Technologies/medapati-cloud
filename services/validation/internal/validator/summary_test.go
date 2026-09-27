package validator

import (
	"strings"
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

func TestSummarize_PassedNamesServiceAndCount(t *testing.T) {
	got := summarize("payments", models.StatusPassed, []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: true},
		{Name: "health-endpoint", Passed: true},
	})

	want := "payments passed validation - 2 of 2 checks passed"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestSummarize_FailedNamesTheFailingCheck(t *testing.T) {
	got := summarize("payments", models.StatusFailed, []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: true},
		{Name: "health-endpoint", Passed: false, Message: "returned 500"},
	})

	want := "payments failed validation - 1 of 2 checks passed; health-endpoint: returned 500"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestSummarize_ListsEveryFailure(t *testing.T) {
	got := summarize("payments", models.StatusFailed, []models.CheckResult{
		{Name: "recovery-acknowledged", Passed: false, Message: "no recovery ID"},
		{Name: "health-endpoint", Passed: false, Message: "returned 500"},
	})

	if !strings.Contains(got, "recovery-acknowledged: no recovery ID") ||
		!strings.Contains(got, "health-endpoint: returned 500") {
		t.Errorf("both failures should appear, got %q", got)
	}
	if !strings.Contains(got, "0 of 2 checks passed") {
		t.Errorf("count is wrong: %q", got)
	}
}

func TestSummarize_MissingServiceNameStillReads(t *testing.T) {
	got := summarize("", models.StatusFailed, []models.CheckResult{
		{Name: "health-endpoint", Passed: false, Message: "no serviceName"},
	})

	if !strings.HasPrefix(got, "unknown service failed validation") {
		t.Errorf("expected a readable fallback, got %q", got)
	}
}

func TestSummarize_FailureWithNoMessageStillExplains(t *testing.T) {
	got := summarize("payments", models.StatusFailed, []models.CheckResult{
		{Name: "health-endpoint", Passed: false},
	})

	if !strings.Contains(got, "health-endpoint: no reason given") {
		t.Errorf("a reasonless failure should still say so, got %q", got)
	}
}

package catalog

import "testing"

func TestGetAllScenarios_ReturnsNonEmptyCatalog(t *testing.T) {
	scenarios := GetAllScenarios()
	if len(scenarios) == 0 {
		t.Fatal("expected catalog to contain at least one scenario")
	}
}

func TestGetScenarioByID_KnownScenario(t *testing.T) {
	scenario, exists := GetScenarioByID("high-cpu")
	if !exists {
		t.Fatal("expected 'high-cpu' scenario to exist in the catalog")
	}
	if scenario.ID != "high-cpu" {
		t.Errorf("expected ID 'high-cpu', got %q", scenario.ID)
	}
	if scenario.Category == "" {
		t.Error("expected scenario to have a category")
	}
	if len(scenario.AllowedParams) == 0 {
		t.Error("expected scenario to declare allowed params")
	}
}

func TestGetScenarioByID_UnknownScenario(t *testing.T) {
	_, exists := GetScenarioByID("does-not-exist")
	if exists {
		t.Fatal("expected unknown scenario ID to not exist")
	}
}

func TestGetAllScenarios_EveryEntryHasRequiredFields(t *testing.T) {
	for _, s := range GetAllScenarios() {
		if s.ID == "" {
			t.Error("found scenario with empty ID")
		}
		if s.Severity == "" {
			t.Errorf("scenario %q missing severity", s.ID)
		}
		validSeverities := map[string]bool{"low": true, "medium": true, "high": true, "critical": true}
		if !validSeverities[s.Severity] {
			t.Errorf("scenario %q has non-platform-standard severity %q", s.ID, s.Severity)
		}
	}
}

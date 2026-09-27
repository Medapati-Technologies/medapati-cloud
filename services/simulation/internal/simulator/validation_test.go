package simulator

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/catalog"
)

func testScenario() catalog.Scenario {
	s, _ := catalog.GetScenarioByID("high-cpu")
	return s
}

func TestValidateParams_NilParamsReturnsDefaults(t *testing.T) {
	scenario := testScenario()

	merged, err := ValidateParams(scenario, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if merged["targetPercent"] != scenario.DefaultParams["targetPercent"] {
		t.Errorf("expected default targetPercent to carry through, got %v", merged["targetPercent"])
	}
}

func TestValidateParams_OverridesMergeOnTopOfDefaults(t *testing.T) {
	scenario := testScenario()

	merged, err := ValidateParams(scenario, map[string]interface{}{"targetPercent": 50})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if merged["targetPercent"] != 50 {
		t.Errorf("expected override to win, got %v", merged["targetPercent"])
	}
	if _, ok := merged["durationMs"]; !ok {
		t.Error("expected untouched default (durationMs) to still be present")
	}
}

func TestValidateParams_RejectsDisallowedKey(t *testing.T) {
	scenario := testScenario()

	_, err := ValidateParams(scenario, map[string]interface{}{"notAllowed": true})
	if err == nil {
		t.Fatal("expected an error for a disallowed param key")
	}
}

func TestValidateAllowedKeys_NilParamsIsValid(t *testing.T) {
	scenario := testScenario()

	if err := ValidateAllowedKeys(scenario, nil); err != nil {
		t.Fatalf("expected nil params to be valid, got %v", err)
	}
}

func TestValidateAllowedKeys_RejectsUnknownKey(t *testing.T) {
	scenario := testScenario()

	err := ValidateAllowedKeys(scenario, map[string]interface{}{"bogus": 1})
	if err == nil {
		t.Fatal("expected error for unknown param key")
	}
}

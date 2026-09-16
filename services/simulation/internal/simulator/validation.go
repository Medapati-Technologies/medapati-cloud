package simulator

import (
	"fmt"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/catalog"
)

// ValidateParams ensures every key in params is allowed for the scenario,
// and merges them on top of the scenario's defaults.
func ValidateParams(scenario catalog.Scenario, params map[string]interface{}) (map[string]interface{}, error) {

	merged := make(map[string]interface{})
	for k, v := range scenario.DefaultParams {
		merged[k] = v
	}

	if params == nil {
		return merged, nil
	}

	if err := ValidateAllowedKeys(scenario, params); err != nil {
		return nil, err
	}

	for key, value := range params {
		merged[key] = value
	}

	return merged, nil
}

// ValidateAllowedKeys checks that every key in params is present in the
// scenario's AllowedParams list, without merging/defaulting anything. This
// is reused by Simulation Profile Management to validate a profile's
// paramOverrides against the catalog entry it references, independent of
// whether/when the profile is actually executed.
func ValidateAllowedKeys(scenario catalog.Scenario, params map[string]interface{}) error {
	allowed := make(map[string]bool)
	for _, key := range scenario.AllowedParams {
		allowed[key] = true
	}

	for key := range params {
		if !allowed[key] {
			return fmt.Errorf("%w: %q is not an allowed param for scenario %q", ErrInvalidParam, key, scenario.ID)
		}
	}

	return nil
}

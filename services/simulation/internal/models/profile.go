package models

import "time"

// SimulationProfile is a reusable simulation configuration that pairs a
// failure catalog entry (CatalogID) with a set of parameter overrides and
// repetition settings. Profiles are the input to Failure Scenario
// Generation: a profile + the catalog entry it references are combined into
// a ready-to-execute ScenarioPlan.
type SimulationProfile struct {
	ProfileID      string                 `json:"profileId"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	CatalogID      string                 `json:"catalogId"`
	ParamOverrides map[string]interface{} `json:"paramOverrides"`
	RepeatCount    int                    `json:"repeatCount,omitempty"`
	RepeatInterval int                    `json:"repeatIntervalMs,omitempty"`
	Tags           []string               `json:"tags,omitempty"`

	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

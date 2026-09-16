package scenario

import (
	"errors"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/catalog"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/simulator"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
)

var (
	ErrProfileNotFound      = errors.New("profile not found")
	ErrCatalogEntryNotFound = errors.New("catalog entry not found")
	ErrPlanNotFound         = errors.New("scenario plan not found")
	ErrPlanAlreadyExecuted  = errors.New("scenario plan already executed")
)

// Generator implements Failure Scenario Generation: it combines a
// Simulation Profile with the Failure Catalog entry it references,
// producing a single ScenarioPlan with fully-resolved parameters that the
// Failure Execution Engine (simulator.Manager) can run directly.
type Generator struct {
	profiles storage.ProfileStore
	plans    storage.PlanStore
}

func NewGenerator(profiles storage.ProfileStore, plans storage.PlanStore) *Generator {
	return &Generator{profiles: profiles, plans: plans}
}

// Generate builds a ScenarioPlan from a stored profile and its catalog
// entry. The profile's paramOverrides are merged on top of the catalog
// entry's defaults, exactly like ad-hoc execution does, so a generated
// plan behaves identically to specifying the same overrides by hand.
func (g *Generator) Generate(profileID string, generatedBy string) (*models.ScenarioPlan, error) {
	profile, exists := g.profiles.GetProfile(profileID)
	if !exists {
		return nil, ErrProfileNotFound
	}

	entry, exists := catalog.GetScenarioByID(profile.CatalogID)
	if !exists {
		return nil, ErrCatalogEntryNotFound
	}

	finalParams, err := simulator.ValidateParams(entry, profile.ParamOverrides)
	if err != nil {
		return nil, err
	}

	plan := &models.ScenarioPlan{
		PlanID:         models.NewPlanID(),
		ProfileID:      profile.ProfileID,
		CatalogID:      entry.ID,
		Name:           profile.Name,
		Category:       entry.Category,
		Subcategory:    entry.Subcategory,
		Severity:       entry.Severity,
		FinalParams:    finalParams,
		RepeatCount:    profile.RepeatCount,
		RepeatInterval: profile.RepeatInterval,
		Status:         models.PlanStatusReady,
		GeneratedBy:    generatedBy,
		GeneratedAt:    time.Now().UTC(),
	}

	if err := g.plans.SavePlan(plan); err != nil {
		return nil, err
	}
	return plan, nil
}

func (g *Generator) Get(id string) (*models.ScenarioPlan, bool) {
	return g.plans.GetPlan(id)
}

func (g *Generator) List() []*models.ScenarioPlan {
	return g.plans.ListPlans()
}

// MarkExecuted flips a plan's status to EXECUTED. Plans remain
// re-executable at the HTTP layer (a plan is just a resolved parameter
// set), but the status lets API consumers see at a glance whether a given
// plan has ever been run.
func (g *Generator) MarkExecuted(id string) error {
	plan, exists := g.plans.GetPlan(id)
	if !exists {
		return ErrPlanNotFound
	}
	plan.Status = models.PlanStatusExecuted
	return g.plans.SavePlan(plan)
}

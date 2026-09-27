package scenario

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/profiles"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
)

func newTestGenerator() (*Generator, *profiles.Manager) {
	store := storage.NewMemoryStore()
	return NewGenerator(store, store), profiles.NewManager(store)
}

func TestGenerate_HappyPath(t *testing.T) {
	gen, profileMgr := newTestGenerator()

	profile, err := profileMgr.Create(profiles.CreateInput{
		Name:           "CPU Profile",
		CatalogID:      "high-cpu",
		ParamOverrides: map[string]interface{}{"targetPercent": 80},
		RepeatCount:    2,
		RepeatInterval: 1000,
	})
	if err != nil {
		t.Fatalf("unexpected error creating profile: %v", err)
	}

	plan, err := gen.Generate(profile.ProfileID, "alpha-team")
	if err != nil {
		t.Fatalf("unexpected error generating scenario: %v", err)
	}

	if plan.PlanID == "" {
		t.Error("expected a generated PlanID")
	}
	if plan.CatalogID != "high-cpu" {
		t.Errorf("expected CatalogID 'high-cpu', got %q", plan.CatalogID)
	}
	if plan.FinalParams["targetPercent"] != 80 {
		t.Errorf("expected override to carry through to FinalParams, got %v", plan.FinalParams["targetPercent"])
	}
	if _, ok := plan.FinalParams["durationMs"]; !ok {
		t.Error("expected catalog default (durationMs) to be present in FinalParams")
	}
	if plan.Status != models.PlanStatusReady {
		t.Errorf("expected status READY, got %s", plan.Status)
	}
	if plan.RepeatCount != 2 || plan.RepeatInterval != 1000 {
		t.Errorf("expected repeat settings to carry through from profile, got %d/%d", plan.RepeatCount, plan.RepeatInterval)
	}
}

func TestGenerate_UnknownProfile(t *testing.T) {
	gen, _ := newTestGenerator()

	_, err := gen.Generate("prof-does-not-exist", "alpha-team")
	if err != ErrProfileNotFound {
		t.Fatalf("expected ErrProfileNotFound, got %v", err)
	}
}

func TestGetListAndMarkExecuted(t *testing.T) {
	gen, profileMgr := newTestGenerator()

	profile, _ := profileMgr.Create(profiles.CreateInput{Name: "P", CatalogID: "high-cpu"})
	plan, err := gen.Generate(profile.ProfileID, "alpha-team")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, exists := gen.Get(plan.PlanID); !exists {
		t.Fatal("expected to find the generated plan")
	}
	if len(gen.List()) != 1 {
		t.Fatalf("expected 1 plan in the list, got %d", len(gen.List()))
	}

	if err := gen.MarkExecuted(plan.PlanID); err != nil {
		t.Fatalf("unexpected error marking executed: %v", err)
	}

	updated, _ := gen.Get(plan.PlanID)
	if updated.Status != models.PlanStatusExecuted {
		t.Errorf("expected status EXECUTED, got %s", updated.Status)
	}
}

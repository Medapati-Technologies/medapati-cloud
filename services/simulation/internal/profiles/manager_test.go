package profiles

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
)

func newTestManager() *Manager {
	return NewManager(storage.NewMemoryStore())
}

func TestCreate_HappyPath(t *testing.T) {
	m := newTestManager()

	p, err := m.Create(CreateInput{
		Name:      "Nightly CPU Spike",
		CatalogID: "high-cpu",
		ParamOverrides: map[string]interface{}{
			"targetPercent": 75,
		},
		CreatedBy: "alpha-team",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if p.ProfileID == "" {
		t.Error("expected a generated ProfileID")
	}
	if p.Name != "Nightly CPU Spike" {
		t.Errorf("unexpected name: %s", p.Name)
	}
}

func TestCreate_RequiresName(t *testing.T) {
	m := newTestManager()

	_, err := m.Create(CreateInput{CatalogID: "high-cpu"})
	if err != ErrNameRequired {
		t.Fatalf("expected ErrNameRequired, got %v", err)
	}
}

func TestCreate_RejectsUnknownCatalogEntry(t *testing.T) {
	m := newTestManager()

	_, err := m.Create(CreateInput{Name: "Test", CatalogID: "does-not-exist"})
	if err != ErrCatalogEntryNotFound {
		t.Fatalf("expected ErrCatalogEntryNotFound, got %v", err)
	}
}

func TestCreate_RejectsDisallowedParam(t *testing.T) {
	m := newTestManager()

	_, err := m.Create(CreateInput{
		Name:           "Test",
		CatalogID:      "high-cpu",
		ParamOverrides: map[string]interface{}{"notARealParam": 1},
	})
	if err == nil {
		t.Fatal("expected an error for a disallowed param override")
	}
}

func TestGetListUpdateDelete(t *testing.T) {
	m := newTestManager()

	p, err := m.Create(CreateInput{Name: "Original", CatalogID: "high-cpu"})
	if err != nil {
		t.Fatalf("unexpected error creating profile: %v", err)
	}

	if _, exists := m.Get(p.ProfileID); !exists {
		t.Fatal("expected to find the created profile")
	}

	if len(m.List()) != 1 {
		t.Fatalf("expected 1 profile in the list, got %d", len(m.List()))
	}

	updated, err := m.Update(p.ProfileID, UpdateInput{Name: "Renamed", CatalogID: "high-cpu"})
	if err != nil {
		t.Fatalf("unexpected error updating profile: %v", err)
	}
	if updated.Name != "Renamed" {
		t.Errorf("expected name to be updated, got %q", updated.Name)
	}

	if !m.Delete(p.ProfileID) {
		t.Fatal("expected delete to succeed")
	}
	if _, exists := m.Get(p.ProfileID); exists {
		t.Error("expected profile to be gone after delete")
	}
}

func TestUpdate_UnknownProfile(t *testing.T) {
	m := newTestManager()

	_, err := m.Update("prof-does-not-exist", UpdateInput{Name: "x", CatalogID: "high-cpu"})
	if err != ErrProfileNotFound {
		t.Fatalf("expected ErrProfileNotFound, got %v", err)
	}
}

package profiles

import (
	"errors"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/catalog"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/simulator"
	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/storage"
)

var (
	ErrCatalogEntryNotFound = errors.New("catalog entry not found")
	ErrProfileNotFound      = errors.New("profile not found")
	ErrNameRequired         = errors.New("name is required")
)

// Manager implements Simulation Profile Management: creating and
// maintaining reusable simulation configurations that Failure Scenario
// Generation later combines with a Failure Catalog entry.
type Manager struct {
	store storage.ProfileStore
}

func NewManager(store storage.ProfileStore) *Manager {
	return &Manager{store: store}
}

// CreateInput carries the user-supplied fields for a new profile.
type CreateInput struct {
	Name           string
	Description    string
	CatalogID      string
	ParamOverrides map[string]interface{}
	RepeatCount    int
	RepeatInterval int
	Tags           []string
	CreatedBy      string
}

func (m *Manager) Create(in CreateInput) (*models.SimulationProfile, error) {
	if in.Name == "" {
		return nil, ErrNameRequired
	}

	scenario, exists := catalog.GetScenarioByID(in.CatalogID)
	if !exists {
		return nil, ErrCatalogEntryNotFound
	}

	if err := simulator.ValidateAllowedKeys(scenario, in.ParamOverrides); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	profile := &models.SimulationProfile{
		ProfileID:      models.NewProfileID(),
		Name:           in.Name,
		Description:    in.Description,
		CatalogID:      in.CatalogID,
		ParamOverrides: in.ParamOverrides,
		RepeatCount:    in.RepeatCount,
		RepeatInterval: in.RepeatInterval,
		Tags:           in.Tags,
		CreatedBy:      in.CreatedBy,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := m.store.CreateProfile(profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func (m *Manager) Get(id string) (*models.SimulationProfile, bool) {
	return m.store.GetProfile(id)
}

func (m *Manager) List() []*models.SimulationProfile {
	return m.store.ListProfiles()
}

// UpdateInput carries fields that may be changed on an existing profile.
// Zero values mean "leave unchanged" for Name/CatalogID (both required to
// stay non-empty); ParamOverrides/Tags are always fully replaced when set.
type UpdateInput struct {
	Name           string
	Description    string
	CatalogID      string
	ParamOverrides map[string]interface{}
	RepeatCount    int
	RepeatInterval int
	Tags           []string
}

func (m *Manager) Update(id string, in UpdateInput) (*models.SimulationProfile, error) {
	existing, exists := m.store.GetProfile(id)
	if !exists {
		return nil, ErrProfileNotFound
	}

	catalogID := existing.CatalogID
	if in.CatalogID != "" {
		catalogID = in.CatalogID
	}

	scenario, exists := catalog.GetScenarioByID(catalogID)
	if !exists {
		return nil, ErrCatalogEntryNotFound
	}

	overridesToValidate := existing.ParamOverrides
	if in.ParamOverrides != nil {
		overridesToValidate = in.ParamOverrides
	}

	if err := simulator.ValidateAllowedKeys(scenario, overridesToValidate); err != nil {
		return nil, err
	}

	if in.Name != "" {
		existing.Name = in.Name
	}
	existing.Description = in.Description
	existing.CatalogID = catalogID
	if in.ParamOverrides != nil {
		existing.ParamOverrides = in.ParamOverrides
	}
	existing.RepeatCount = in.RepeatCount
	existing.RepeatInterval = in.RepeatInterval
	if in.Tags != nil {
		existing.Tags = in.Tags
	}
	existing.UpdatedAt = time.Now().UTC()

	if err := m.store.UpdateProfile(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (m *Manager) Delete(id string) bool {
	return m.store.DeleteProfile(id)
}

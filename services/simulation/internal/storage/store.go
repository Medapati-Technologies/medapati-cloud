package storage

import (
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
)

// SimulationStore abstracts simulation persistence so the simulator.Manager
// can be backed by either the in-memory store (unit tests, no DB) or the
// Postgres-backed store (production), without changing any call sites.
type SimulationStore interface {
	Save(sim *models.Simulation) error
	Get(id string) (*models.Simulation, bool)
	GetAll() []*models.Simulation
	UpdateState(id string, state models.SimulationState, completedAt *time.Time) error
}

// ProfileStore abstracts Simulation Profile persistence.
type ProfileStore interface {
	CreateProfile(p *models.SimulationProfile) error
	GetProfile(id string) (*models.SimulationProfile, bool)
	ListProfiles() []*models.SimulationProfile
	UpdateProfile(p *models.SimulationProfile) error
	DeleteProfile(id string) bool
}

// PlanStore abstracts generated Scenario Plan persistence.
type PlanStore interface {
	SavePlan(p *models.ScenarioPlan) error
	GetPlan(id string) (*models.ScenarioPlan, bool)
	ListPlans() []*models.ScenarioPlan
}

// Store is the full persistence surface used by the service. Both
// MemoryStore and PostgresStore implement it.
type Store interface {
	SimulationStore
	ProfileStore
	PlanStore
}

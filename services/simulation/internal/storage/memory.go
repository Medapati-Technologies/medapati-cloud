package storage

import (
	"errors"
	"sync"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/simulation/internal/models"
)

// MemoryStore is a thread-safe, in-process implementation of the Store
// interface. It backs unit tests and can also run the service without a
// database (e.g. local development), but production deployments should use
// PostgresStore so simulation/profile/plan data survives restarts.
type MemoryStore struct {
	mu          sync.RWMutex
	simulations map[string]*models.Simulation
	profiles    map[string]*models.SimulationProfile
	plans       map[string]*models.ScenarioPlan
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		simulations: make(map[string]*models.Simulation),
		profiles:    make(map[string]*models.SimulationProfile),
		plans:       make(map[string]*models.ScenarioPlan),
	}
}

var ErrNotFound = errors.New("not found")

// --- Simulations -----------------------------------------------------------

func (s *MemoryStore) Save(sim *models.Simulation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.simulations[sim.SimulationID] = sim
	return nil
}

func (s *MemoryStore) Get(id string) (*models.Simulation, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sim, exists := s.simulations[id]
	return sim, exists
}

func (s *MemoryStore) GetAll() []*models.Simulation {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Simulation, 0, len(s.simulations))
	for _, sim := range s.simulations {
		result = append(result, sim)
	}
	return result
}

// UpdateState safely mutates state/completedAt under the write lock,
// fixing the previous race condition where goroutines mutated Simulation
// fields directly without holding the store's mutex.
func (s *MemoryStore) UpdateState(id string, state models.SimulationState, completedAt *time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sim, exists := s.simulations[id]
	if !exists {
		return ErrNotFound
	}

	sim.State = state
	if completedAt != nil {
		sim.CompletedAt = completedAt
	}
	return nil
}

// --- Simulation Profiles -----------------------------------------------------

func (s *MemoryStore) CreateProfile(p *models.SimulationProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.profiles[p.ProfileID] = p
	return nil
}

func (s *MemoryStore) GetProfile(id string) (*models.SimulationProfile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, exists := s.profiles[id]
	return p, exists
}

func (s *MemoryStore) ListProfiles() []*models.SimulationProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.SimulationProfile, 0, len(s.profiles))
	for _, p := range s.profiles {
		result = append(result, p)
	}
	return result
}

func (s *MemoryStore) UpdateProfile(p *models.SimulationProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.profiles[p.ProfileID]; !exists {
		return ErrNotFound
	}
	s.profiles[p.ProfileID] = p
	return nil
}

func (s *MemoryStore) DeleteProfile(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.profiles[id]; !exists {
		return false
	}
	delete(s.profiles, id)
	return true
}

// --- Scenario Plans ----------------------------------------------------------

func (s *MemoryStore) SavePlan(p *models.ScenarioPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.plans[p.PlanID] = p
	return nil
}

func (s *MemoryStore) GetPlan(id string) (*models.ScenarioPlan, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, exists := s.plans[id]
	return p, exists
}

func (s *MemoryStore) ListPlans() []*models.ScenarioPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.ScenarioPlan, 0, len(s.plans))
	for _, p := range s.plans {
		result = append(result, p)
	}
	return result
}

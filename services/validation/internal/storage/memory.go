package storage

import (
	"sync"

	"github.com/medapati-cloud/medapati-cloud/services/validation/internal/models"
)

// Storage defines the common interface for both Memory and Postgres stores.
type Storage interface {
	Save(v *models.Validation) error
	Get(traceID string) (*models.Validation, bool)
	GetAll() []*models.Validation
	GetByRecoveryID(recoveryID string) (*models.Validation, bool)
}

type MemoryStore struct {
	mu          sync.RWMutex
	validations map[string]*models.Validation
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		validations: make(map[string]*models.Validation),
	}
}

func (s *MemoryStore) Save(v *models.Validation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.validations[v.TraceID] = v
	return nil
}

func (s *MemoryStore) Get(traceID string) (*models.Validation, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, exists := s.validations[traceID]
	return v, exists
}

func (s *MemoryStore) GetAll() []*models.Validation {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Validation, 0)
	for _, v := range s.validations {
		result = append(result, v)
	}
	return result
}

func (s *MemoryStore) GetByRecoveryID(recoveryID string) (*models.Validation, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, v := range s.validations {
		if v.RecoveryID == recoveryID {
			return v, true
		}
	}
	return nil, false
}

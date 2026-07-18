package service

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/database"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

type DetectionInput struct {
	DetectionID string
	TraceID     string
	Service     string
	Category    string
	Message     string
	OccurredAt  time.Time
}

type CorrelationRule struct {
	Name          string
	Service       string
	Category      string
	TimeWindowMin int
	Enabled       bool
}

type CorrelationService struct {
	mu      sync.Mutex
	db      *sql.DB
	rules   []CorrelationRule
	active  map[string]*models.Correlation
	all     map[string]models.Correlation
	counter int
}

func NewCorrelationService(db *sql.DB) *CorrelationService {
	s := &CorrelationService{
		db: db,
		rules: []CorrelationRule{
			{Name: "same-service-category", Service: "*", Category: "*", TimeWindowMin: 10, Enabled: true},
		},
		active: make(map[string]*models.Correlation),
		all:    make(map[string]models.Correlation),
	}

	if existing, err := database.GetAll(db); err != nil {
		log.Printf("warning: failed to load existing correlations: %v", err)
	} else {
		for _, c := range existing {
			s.all[c.CorrelationID] = c
		}
	}

	return s
}

func (s *CorrelationService) GroupDetection(d DetectionInput) (models.Correlation, bool) {
	rule := s.matchRule(d)
	key := d.Service + "|" + d.Category
	now := time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.active[key]; ok {
		window := time.Duration(rule.TimeWindowMin) * time.Minute

		if now.Sub(existing.UpdatedAt) <= window {

			exists := false

			for _, id := range existing.DetectionIDs {
				if id == d.DetectionID {
					exists = true
					break
				}
			}

			if !exists {
				existing.DetectionIDs = append(existing.DetectionIDs, d.DetectionID)
			}

			existing.UpdatedAt = now
			s.all[existing.CorrelationID] = *existing

			if err := database.Save(s.db, *existing); err != nil {
				log.Printf("error: failed to save correlation: %v", err)
			}

			return *existing, false
		}
	}
	s.counter++
	corr := &models.Correlation{
		CorrelationID: fmt.Sprintf("corr-%03d", s.counter),
		TraceID:       d.TraceID,
		DetectionIDs:  []string{d.DetectionID},
		RuleName:      rule.Name,
		Reason:        fmt.Sprintf("detections on %s/%s grouped within %dm window", d.Service, d.Category, rule.TimeWindowMin),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.active[key] = corr
	s.all[corr.CorrelationID] = *corr

	if err := database.Save(s.db, *corr); err != nil {
		log.Printf("error: failed to save correlation: %v", err)
	}

	return *corr, true
}

func (s *CorrelationService) List() []models.Correlation {
	out, err := database.GetAll(s.db)
	if err != nil {
		log.Printf("warning: failed to read from database, falling back to memory: %v", err)
		s.mu.Lock()
		defer s.mu.Unlock()
		fallback := make([]models.Correlation, 0, len(s.all))
		for _, c := range s.all {
			fallback = append(fallback, c)
		}
		return fallback
	}
	return out
}

func (s *CorrelationService) matchRule(d DetectionInput) CorrelationRule {
	for _, r := range s.rules {
		if !r.Enabled {
			continue
		}
		serviceOK := r.Service == "*" || r.Service == d.Service
		categoryOK := r.Category == "*" || r.Category == d.Category
		if serviceOK && categoryOK {
			return r
		}
	}
	return CorrelationRule{Name: "default", TimeWindowMin: 10, Enabled: true}
}

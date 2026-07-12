package service

import (
	"fmt"
	"sync"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

type DetectionInput struct {
	DetectionID string
	TraceID     string 
	Service     string
	Category    string
	Severity    string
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
	rules   []CorrelationRule
	active  map[string]*models.Correlation
	all     map[string]models.Correlation
	counter int
}

func NewCorrelationService() *CorrelationService {
	return &CorrelationService{
		rules: []CorrelationRule{
			{Name: "same-service-category", Service: "*", Category: "*", TimeWindowMin: 10, Enabled: true},
		},
		active: make(map[string]*models.Correlation),
		all:    make(map[string]models.Correlation),
	}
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
			existing.DetectionIDs = append(existing.DetectionIDs, d.DetectionID)
			existing.UpdatedAt = now
			s.all[existing.CorrelationID] = *existing
			return *existing, false
		}
	}

	s.counter++
	corr := &models.Correlation{
		CorrelationID: fmt.Sprintf("corr-%03d", s.counter),
		TraceID:       d.TraceID,
		DetectionIDs:  []string{d.DetectionID},
		RuleName:      rule.Name,
		Service:       d.Service,
		Category:      d.Category,
		Severity:      d.Severity,
		Reason:        fmt.Sprintf("detections on %s/%s grouped within %dm window", d.Service, d.Category, rule.TimeWindowMin),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.active[key] = corr
	s.all[corr.CorrelationID] = *corr
	return *corr, true
}

func (s *CorrelationService) List() []models.Correlation {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.Correlation, 0, len(s.all))
	for _, c := range s.all {
		out = append(out, c)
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
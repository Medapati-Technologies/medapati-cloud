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
	OccurredAt  time.Time
}

type CorrelationRule struct {
	Name          string
	RuleType      string
	Service       string
	Category      string
	TimeWindowMin int
	Priority      int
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
			{
				Name:          "same-trace-id",
				RuleType:      "trace-id",
				TimeWindowMin: 10,
				Priority:      1,
				Enabled:       true,
			},
			{
				Name:          "same-service-category",
				RuleType:      "service-category",
				Service:       "*",
				Category:      "*",
				TimeWindowMin: 10,
				Priority:      2,
				Enabled:       true,
			},
			{
				Name:          "same-service",
				RuleType:      "service",
				Service:       "*",
				TimeWindowMin: 10,
				Priority:      3,
				Enabled:       true,
			},
			{
				Name:          "same-category",
				RuleType:      "category",
				Category:      "*",
				TimeWindowMin: 10,
				Priority:      4,
				Enabled:       true,
			},
		},
		active: make(map[string]*models.Correlation),
		all:    make(map[string]models.Correlation),
	}

	if existing, err := database.GetAll(db); err != nil {
		log.Printf("warning: failed to load existing correlations: %v", err)
	} else {
		for _, c := range existing {

			s.all[c.CorrelationID] = c

			var key string

			switch c.RuleName {

			case "same-trace-id":
				key = "trace|" + c.TraceID

			case "same-service":
				key = "service|" + c.Service

			case "same-category":
				key = "category|" + c.Category

			default:
				key = "service-category|" + c.Service + "|" + c.Category
			}

			copyCorr := c
			s.active[key] = &copyCorr
			s.counter++
		}
	}

	return s
}

func (s *CorrelationService) GroupDetection(d DetectionInput) (models.Correlation, bool) {

	now := time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()

	existing, rule := s.findMatchingCorrelation(d, now)

	log.Printf(
		"Correlation Rule Matched: %s | Service=%s | Category=%s",
		rule.Name,
		d.Service,
		d.Category,
	)

	if existing != nil {

		found := false

		for _, id := range existing.DetectionIDs {
			if id == d.DetectionID {
				found = true
				break
			}
		}

		if !found {
			existing.DetectionIDs = append(existing.DetectionIDs, d.DetectionID)
		}

		existing.UpdatedAt = now
		existing.RuleName = rule.Name

		s.all[existing.CorrelationID] = *existing

		if err := database.Save(s.db, *existing); err != nil {
			log.Printf("error: failed to save correlation: %v", err)
		}

		return *existing, false
	}

	key := s.buildGroupingKey(d, rule)

	s.counter++

	corr := &models.Correlation{
		CorrelationID: fmt.Sprintf("corr-%03d", s.counter),
		TraceID:       d.TraceID,
		Service:       d.Service,
		Category:      d.Category,
		DetectionIDs:  []string{d.DetectionID},
		RuleName:      rule.Name,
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

func (s *CorrelationService) matchRule() CorrelationRule {
	return CorrelationRule{
		Name:          "same-service-category",
		RuleType:      "service-category",
		Service:       "*",
		Category:      "*",
		TimeWindowMin: 10,
		Priority:      2,
		Enabled:       true,
	}
}
func (s *CorrelationService) findMatchingCorrelation(
	d DetectionInput,
	now time.Time,
) (*models.Correlation, CorrelationRule) {

	for priority := 1; priority <= len(s.rules); priority++ {

		for _, rule := range s.rules {

			if !rule.Enabled || rule.Priority != priority {
				continue
			}

			window := time.Duration(rule.TimeWindowMin) * time.Minute

			for _, corr := range s.active {

				if now.Sub(corr.UpdatedAt) > window {
					continue
				}

				if s.matchesRule(corr, d, rule) {
					return corr, rule
				}
			}
		}
	}

	return nil, s.matchRule()
}

func (s *CorrelationService) buildGroupingKey(
	d DetectionInput,
	rule CorrelationRule,
) string {

	switch rule.Name {

	case "same-trace-id":
		return "trace|" + d.TraceID

	case "same-service":
		return "service|" + d.Service

	case "same-category":
		return "category|" + d.Category

	default:
		return "service-category|" + d.Service + "|" + d.Category
	}
}
func (s *CorrelationService) matchesRule(
	c *models.Correlation,
	d DetectionInput,
	rule CorrelationRule,
) bool {

	switch rule.RuleType {

	case "trace-id":
		return d.TraceID != "" &&
			c.TraceID == d.TraceID

	case "service-category":
		return c.Service == d.Service &&
			c.Category == d.Category

	case "service":
		return c.Service == d.Service

	case "category":
		return c.Category == d.Category

	default:
		return false
	}
}

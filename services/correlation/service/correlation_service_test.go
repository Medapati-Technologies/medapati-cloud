package service

import (
	"testing"
	"time"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func TestMatchesRule_SameTraceID(t *testing.T) {
	s := &CorrelationService{}

	corr := &models.Correlation{
		TraceID: "trace-001",
	}

	detection := DetectionInput{
		TraceID: "trace-001",
	}

	rule := CorrelationRule{
		Name:     "same-trace-id",
		RuleType: "trace-id",
	}

	if !s.matchesRule(corr, detection, rule) {
		t.Fatal("expected same-trace-id rule to match")
	}
}

func TestMatchesRule_DifferentTraceID(t *testing.T) {
	s := &CorrelationService{}

	corr := &models.Correlation{
		TraceID: "trace-001",
	}

	detection := DetectionInput{
		TraceID: "trace-002",
	}

	rule := CorrelationRule{
		Name:     "same-trace-id",
		RuleType: "trace-id",
	}

	if s.matchesRule(corr, detection, rule) {
		t.Fatal("expected different trace IDs not to match")
	}
}

func TestMatchesRule_SameServiceCategory(t *testing.T) {
	s := &CorrelationService{}

	corr := &models.Correlation{
		Service:  "payment-service",
		Category: "cpu",
	}

	detection := DetectionInput{
		Service:  "payment-service",
		Category: "cpu",
	}

	rule := CorrelationRule{
		Name:     "same-service-category",
		RuleType: "service-category",
	}

	if !s.matchesRule(corr, detection, rule) {
		t.Fatal("expected service-category rule to match")
	}
}

func TestMatchesRule_DifferentService(t *testing.T) {
	s := &CorrelationService{}

	corr := &models.Correlation{
		Service:  "payment-service",
		Category: "cpu",
	}

	detection := DetectionInput{
		Service:  "auth-service",
		Category: "cpu",
	}

	rule := CorrelationRule{
		Name:     "same-service-category",
		RuleType: "service-category",
	}

	if s.matchesRule(corr, detection, rule) {
		t.Fatal("expected different services not to match")
	}
}

func TestMatchesRule_SameService(t *testing.T) {
	s := &CorrelationService{}

	corr := &models.Correlation{
		Service: "payment-service",
	}

	detection := DetectionInput{
		Service: "payment-service",
	}

	rule := CorrelationRule{
		Name:     "same-service",
		RuleType: "service",
	}

	if !s.matchesRule(corr, detection, rule) {
		t.Fatal("expected same-service rule to match")
	}
}

func TestMatchesRule_SameCategory(t *testing.T) {
	s := &CorrelationService{}

	corr := &models.Correlation{
		Category: "cpu",
	}

	detection := DetectionInput{
		Category: "cpu",
	}

	rule := CorrelationRule{
		Name:     "same-category",
		RuleType: "category",
	}

	if !s.matchesRule(corr, detection, rule) {
		t.Fatal("expected same-category rule to match")
	}
}

func TestBuildGroupingKey(t *testing.T) {
	s := &CorrelationService{}

	tests := []struct {
		name      string
		detection DetectionInput
		rule      CorrelationRule
		expected  string
	}{
		{
			name: "same-trace-id",
			detection: DetectionInput{
				TraceID: "trace-001",
			},
			rule: CorrelationRule{
				Name: "same-trace-id",
			},
			expected: "trace|trace-001",
		},
		{
			name: "same-service",
			detection: DetectionInput{
				Service: "payment-service",
			},
			rule: CorrelationRule{
				Name: "same-service",
			},
			expected: "service|payment-service",
		},
		{
			name: "same-category",
			detection: DetectionInput{
				Category: "cpu",
			},
			rule: CorrelationRule{
				Name: "same-category",
			},
			expected: "category|cpu",
		},
		{
			name: "same-service-category",
			detection: DetectionInput{
				Service:  "payment-service",
				Category: "cpu",
			},
			rule: CorrelationRule{
				Name: "same-service-category",
			},
			expected: "service-category|payment-service|cpu",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := s.buildGroupingKey(tt.detection, tt.rule)

			if got != tt.expected {
				t.Fatalf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestFindMatchingCorrelation_WithinTimeWindow(t *testing.T) {
	now := time.Now().UTC()

	s := &CorrelationService{
		rules: []CorrelationRule{
			{
				Name:          "same-service-category",
				RuleType:      "service-category",
				TimeWindowMin: 10,
				Priority:      1,
				Enabled:       true,
			},
		},
		active: map[string]*models.Correlation{
			"test": {
				CorrelationID: "corr-001",
				Service:       "payment-service",
				Category:      "cpu",
				UpdatedAt:     now.Add(-5 * time.Minute),
			},
		},
	}

	detection := DetectionInput{
		Service:  "payment-service",
		Category: "cpu",
	}

	corr, rule := s.findMatchingCorrelation(detection, now)

	if corr == nil {
		t.Fatal("expected correlation to be found")
	}

	if corr.CorrelationID != "corr-001" {
		t.Fatalf("expected corr-001, got %s", corr.CorrelationID)
	}

	if rule.Name != "same-service-category" {
		t.Fatalf("expected same-service-category, got %s", rule.Name)
	}
}

func TestFindMatchingCorrelation_OutsideTimeWindow(t *testing.T) {
	now := time.Now().UTC()

	s := &CorrelationService{
		rules: []CorrelationRule{
			{
				Name:          "same-service-category",
				RuleType:      "service-category",
				TimeWindowMin: 10,
				Priority:      1,
				Enabled:       true,
			},
		},
		active: map[string]*models.Correlation{
			"test": {
				CorrelationID: "corr-001",
				Service:       "payment-service",
				Category:      "cpu",
				UpdatedAt:     now.Add(-15 * time.Minute),
			},
		},
	}

	detection := DetectionInput{
		Service:  "payment-service",
		Category: "cpu",
	}

	corr, _ := s.findMatchingCorrelation(detection, now)

	if corr != nil {
		t.Fatal("expected no correlation outside the time window")
	}
}

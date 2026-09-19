package engine

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestValidStateTransition tests that OPEN -> INVESTIGATING works
func TestValidStateTransition(t *testing.T) {
	// Create an in-memory SQLite database for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Auto-migrate tables
	db.AutoMigrate(&models.Incident{}, &models.EvidenceItem{})

	eng := NewIncidentEngine(db)

	// Create a test incident
	event := models.CorrelationEvent{
		TraceID:       "test-trace",
		CorrelationID: "test-corr",
		Source:        "test-service",
	}
	incident := eng.CreateIncident(event)

	// Try valid transition: OPEN -> INVESTIGATING
	err = eng.TransitionState(incident.IncidentID, models.StateInvestigating)
	if err != nil {
		t.Errorf("Expected valid transition to succeed, but got error: %v", err)
	}
}

// TestInvalidStateTransition tests that OPEN -> RESOLVED is blocked
func TestInvalidStateTransition(t *testing.T) {
	// Create an in-memory SQLite database for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Auto-migrate tables
	db.AutoMigrate(&models.Incident{}, &models.EvidenceItem{})

	eng := NewIncidentEngine(db)

	// Create a test incident
	event := models.CorrelationEvent{
		TraceID:       "test-trace",
		CorrelationID: "test-corr",
		Source:        "test-service",
	}
	incident := eng.CreateIncident(event)

	// Try invalid transition: OPEN -> RESOLVED (should fail)
	err = eng.TransitionState(incident.IncidentID, models.StateResolved)
	if err == nil {
		t.Errorf("Expected error for invalid transition, but got none")
	}
}

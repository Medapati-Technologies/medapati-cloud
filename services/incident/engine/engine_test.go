package engine

import (
	"testing"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestValidStateTransition tests that OPEN -> INVESTIGATING works
func TestValidStateTransition(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// ✅ FIXED: Removed &models.EvidenceItem{}
	db.AutoMigrate(&models.Incident{})

	eng := NewIncidentEngine(db)

	event := models.CorrelationEvent{
		TraceID:       "test-trace",
		CorrelationID: "test-corr",
		Source:        "test-service",
	}
	incident := eng.CreateIncident(event)

	err = eng.TransitionState(incident.IncidentID, models.StateInvestigating)
	if err != nil {
		t.Errorf("Expected valid transition to succeed, but got error: %v", err)
	}
}

// TestInvalidStateTransition tests that OPEN -> RESOLVED is blocked
func TestInvalidStateTransition(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// ✅ FIXED: Removed &models.EvidenceItem{}
	db.AutoMigrate(&models.Incident{})

	eng := NewIncidentEngine(db)

	event := models.CorrelationEvent{
		TraceID:       "test-trace",
		CorrelationID: "test-corr",
		Source:        "test-service",
	}
	incident := eng.CreateIncident(event)

	err = eng.TransitionState(incident.IncidentID, models.StateResolved)
	if err == nil {
		t.Errorf("Expected error for invalid transition, but got none")
	}
}

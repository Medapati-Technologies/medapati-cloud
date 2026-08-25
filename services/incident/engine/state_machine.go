package engine

import (
	"fmt"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

// ValidTransitions defines the allowed state changes for an incident
var ValidTransitions = map[models.IncidentState][]models.IncidentState{
	models.StateOpen:          {models.StateInvestigating},
	models.StateInvestigating: {models.StateRecovering, models.StateResolved}, // Can resolve if it was a false alarm
	models.StateRecovering:    {models.StateResolved},
	models.StateResolved:      {}, // Resolved is a terminal state
}

// TransitionState checks if a state change is valid and updates the incident
func (ie *IncidentEngine) TransitionState(incidentID string, newState models.IncidentState) error {
	ie.mu.Lock()
	defer ie.mu.Unlock()

	incident, exists := ie.incidents[incidentID]
	if !exists {
		return fmt.Errorf("incident %s not found", incidentID)
	}

	// Check if the transition is allowed
	allowedStates := ValidTransitions[incident.State]
	isValid := false
	for _, allowed := range allowedStates {
		if newState == allowed {
			isValid = true
			break
		}
	}

	if !isValid {
		return fmt.Errorf("invalid state transition: cannot change from %s to %s", incident.State, newState)
	}

	// Update the state and timestamp
	oldState := incident.State
	incident.State = newState

	// (Optional but recommended: Add a timeline entry here in the future)
	fmt.Printf("✅ Incident %s state changed: %s -> %s\n", incidentID, oldState, newState)

	ie.incidents[incidentID] = incident
	return nil
}

package engine

import (
	"fmt"

	"github.com/medapati-cloud/medapati-cloud/services/incident/models"
)

var ValidTransitions = map[models.IncidentState][]models.IncidentState{
	models.StateOpen:          {models.StateInvestigating},
	models.StateInvestigating: {models.StateRecovering, models.StateResolved},
	models.StateRecovering:    {models.StateResolved},
	models.StateResolved:      {},
}

func (ie *IncidentEngine) TransitionState(incidentID string, newState models.IncidentState) error {
	var incident models.Incident
	if err := ie.db.First(&incident, "incident_id = ?", incidentID).Error; err != nil {
		return fmt.Errorf("incident %s not found", incidentID)
	}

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

	oldState := incident.State
	result := ie.db.Model(&incident).Update("state", newState)
	if result.Error != nil {
		return fmt.Errorf("failed to update state: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no rows updated for incident %s", incidentID)
	}

	fmt.Printf("✅ Incident %s state changed in DB: %s -> %s\n", incidentID, oldState, newState)
	return nil
}

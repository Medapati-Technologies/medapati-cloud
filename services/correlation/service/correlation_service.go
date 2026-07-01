package service

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/pkg/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/database"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func Process(db *sql.DB, evt events.Event) ([]models.Correlation, error) {
	payload, ok := evt.Payload.(map[string]interface{})
	category := ""
	if ok {
		if c, ok := payload["category"].(string); ok {
			category = c
		}
	}

	correlation := models.Correlation{
		CorrelationID: evt.CorrelationID,
		Category:      category,
	}

	if err := database.Save(db, correlation); err != nil {
		return nil, err
	}

	return database.GetAll(db)
}

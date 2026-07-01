package service

import (
	"github.com/medapati-cloud/medapati-cloud/services/correlation/database"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func Process(event events.CorrelationEvent) []models.Correlation {

	correlation := models.Correlation{
		CorrelationID: event.CorrelationID,
		Category:      event.Category,
	}

	database.Save(correlation)

	return database.GetAll()
}
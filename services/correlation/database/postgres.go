package database

import "github.com/medapati-cloud/medapati-cloud/services/correlation/models"

var Correlations []models.Correlation

func Save(c models.Correlation) {
	Correlations = append(Correlations, c)
}

func GetAll() []models.Correlation {
	return Correlations
}
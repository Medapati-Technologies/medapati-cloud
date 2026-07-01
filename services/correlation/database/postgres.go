package database

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)
func Save(db *sql.DB, c models.Correlation) error {
	_, err := db.Exec(
		`INSERT INTO correlations (correlation_id, category) VALUES ($1, $2)`,
		c.CorrelationID, c.Category,
	)
	return err
}

func GetAll(db *sql.DB) ([]models.Correlation, error) {
	rows, err := db.Query(`SELECT correlation_id, category FROM correlations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var correlations []models.Correlation
	for rows.Next() {
		var c models.Correlation
		if err := rows.Scan(&c.CorrelationID, &c.Category); err != nil {
			return nil, err
		}
		correlations = append(correlations, c)
	}
	return correlations, nil
}
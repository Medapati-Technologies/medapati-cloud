package database

import (
	"database/sql"

	"github.com/lib/pq"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/models"
)

func Save(db *sql.DB, c models.Correlation) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO correlations (correlation_id, trace_id, rule_name, service, category, reason, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (correlation_id) DO UPDATE SET updated_at = EXCLUDED.updated_at`,
		c.CorrelationID, c.TraceID, c.RuleName, c.Service, c.Category, c.Reason, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return err
	}

	for _, detID := range c.DetectionIDs {
		_, err = tx.Exec(
			`INSERT INTO correlation_detections (correlation_id, detection_id)
			 VALUES ($1, $2)
			 ON CONFLICT (correlation_id, detection_id) DO NOTHING`,
			c.CorrelationID, detID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func GetAll(db *sql.DB) ([]models.Correlation, error) {
	rows, err := db.Query(
		`SELECT c.correlation_id, c.trace_id, c.rule_name, c.service, c.category, c.reason,
		        c.created_at, c.updated_at,
		        COALESCE(array_agg(cd.detection_id) FILTER (WHERE cd.detection_id IS NOT NULL), '{}')
		 FROM correlations c
		 LEFT JOIN correlation_detections cd ON cd.correlation_id = c.correlation_id
		 GROUP BY c.correlation_id
		 ORDER BY c.created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Correlation
	for rows.Next() {
		var c models.Correlation
		var detIDs []string
		if err := rows.Scan(
			&c.CorrelationID, &c.TraceID, &c.RuleName, &c.Service, &c.Category, &c.Reason,
			&c.CreatedAt, &c.UpdatedAt, pq.Array(&detIDs),
		); err != nil {
			return nil, err
		}
		c.DetectionIDs = detIDs
		out = append(out, c)
	}
	return out, rows.Err()
}
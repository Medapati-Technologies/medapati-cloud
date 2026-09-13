package repository

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
)

type TelemetryRepository struct {
	db *sql.DB
}

func NewTelemetryRepository(db *sql.DB) *TelemetryRepository {
	return &TelemetryRepository{db: db}
}

// InsertTelemetry inserts a valid telemetry record into the database.
func (r *TelemetryRepository) InsertTelemetry(event *models.TelemetryEvent) error {
	query := `
	INSERT INTO telemetry_service.telemetry (
		"TraceID", "EventID", "EventType", "Source", "CorrelationID", "Timestamp",
		"FailureType", "Service", "CPUUsage", "MemoryUsage", "ResponseTime", "ErrorCount", "ServiceStatus"
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	_, err := r.db.Exec(
		query,
		event.TraceID,
		event.EventID,
		event.EventType,
		event.Source,
		event.CorrelationID,
		event.Timestamp,
		event.Payload.FailureType,
		event.Payload.Service,
		event.Payload.CPUUsage,
		event.Payload.MemoryUsage,
		event.Payload.ResponseTime,
		event.Payload.ErrorCount,
		event.Payload.ServiceStatus,
	)
	return err
}

// InsertInvalidTelemetry inserts records that failed validation.
func (r *TelemetryRepository) InsertInvalidTelemetry(event models.TelemetryEvent, validationErr string) error {
	query := `
	INSERT INTO telemetry_service.invalid_telemetry (
		"TraceID", "EventID", "EventType", "Source", "CorrelationID", "Timestamp",
		"FailureType", "Service", "CPUUsage", "MemoryUsage", "ResponseTime", "ErrorCount", "ServiceStatus", "ValidationError"
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	_, err := r.db.Exec(
		query,
		event.TraceID,
		event.EventID,
		event.EventType,
		event.Source,
		event.CorrelationID,
		event.Timestamp,
		event.Payload.FailureType,
		event.Payload.Service,
		event.Payload.CPUUsage,
		event.Payload.MemoryUsage,
		event.Payload.ResponseTime,
		event.Payload.ErrorCount,
		event.Payload.ServiceStatus,
		validationErr,
	)
	return err
}

// InsertLog inserts a log record.
func (r *TelemetryRepository) InsertLog(log models.Log) error {
	query := `
	INSERT INTO telemetry_service.logs (service_name, log_level, message, failure_type, event_time, "TraceID")
	VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(query, log.ServiceName, log.LogLevel, log.Message, log.FailureType, log.EventTime, log.TraceID)
	return err
}





// GetAllLogs retrieves all log records.
func (r *TelemetryRepository) GetAllLogs() ([]models.Log, error) {
	query := `
		SELECT id, service_name, log_level, message,
		       failure_type, event_time, "TraceID"
		FROM telemetry_service.logs
		ORDER BY event_time DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.Log

	for rows.Next() {
		var log models.Log

		err := rows.Scan(
			&log.ID,
			&log.ServiceName,
			&log.LogLevel,
			&log.Message,
			&log.FailureType,
			&log.EventTime,
			&log.TraceID,
		)
		if err != nil {
			return nil, err
		}

		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}
// GetAllInvalidTelemetry retrieves all invalid telemetry records.
func (r *TelemetryRepository) GetAllInvalidTelemetry() ([]models.TelemetryEvent, error) {
	query := `
		SELECT
			"TraceID",
			"EventID",
			"EventType",
			"Source",
			"CorrelationID",
			"Timestamp",
			"FailureType",
			"Service",
			"CPUUsage",
			"MemoryUsage",
			"ResponseTime",
			"ErrorCount",
			"ServiceStatus"
		FROM telemetry_service.invalid_telemetry
		ORDER BY "Timestamp" DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.TelemetryEvent

	for rows.Next() {
		var event models.TelemetryEvent

		err := rows.Scan(
			&event.TraceID,
			&event.EventID,
			&event.EventType,
			&event.Source,
			&event.CorrelationID,
			&event.Timestamp,
			&event.Payload.FailureType,
			&event.Payload.Service,
			&event.Payload.CPUUsage,
			&event.Payload.MemoryUsage,
			&event.Payload.ResponseTime,
			&event.Payload.ErrorCount,
			&event.Payload.ServiceStatus,
		)

		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}



// GetAllTelemetry retrieves all telemetry records.
func (r *TelemetryRepository) GetAllTelemetry() ([]models.TelemetryEvent, error) {
	query := `SELECT "TraceID", "EventID", "EventType", "Source", "CorrelationID", "Timestamp",
	                 "FailureType", "Service", "CPUUsage", "MemoryUsage", "ResponseTime", "ErrorCount", "ServiceStatus"
	          FROM telemetry_service.telemetry`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.TelemetryEvent
	for rows.Next() {
		var e models.TelemetryEvent
		err := rows.Scan(
			&e.TraceID, &e.EventID, &e.EventType, &e.Source, &e.CorrelationID, &e.Timestamp,
			&e.Payload.FailureType, &e.Payload.Service, &e.Payload.CPUUsage,
			&e.Payload.MemoryUsage, &e.Payload.ResponseTime, &e.Payload.ErrorCount,
			&e.Payload.ServiceStatus,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// GetTelemetryByID retrieves a single telemetry record by EventID.
func (r *TelemetryRepository) GetTelemetryByID(id string) (*models.TelemetryEvent, error) {
	query := `SELECT "TraceID", "EventID", "EventType", "Source", "CorrelationID", "Timestamp",
	                 "FailureType", "Service", "CPUUsage", "MemoryUsage", "ResponseTime", "ErrorCount", "ServiceStatus"
	          FROM telemetry_service.telemetry WHERE "EventID" = $1`

	var e models.TelemetryEvent
	err := r.db.QueryRow(query, id).Scan(
		&e.TraceID, &e.EventID, &e.EventType, &e.Source, &e.CorrelationID, &e.Timestamp,
		&e.Payload.FailureType, &e.Payload.Service, &e.Payload.CPUUsage,
		&e.Payload.MemoryUsage, &e.Payload.ResponseTime, &e.Payload.ErrorCount,
		&e.Payload.ServiceStatus,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// GetTelemetryByTime retrieves telemetry records within a time range.
func (r *TelemetryRepository) GetTelemetryByTime(start, end string) ([]models.TelemetryEvent, error) {
	query := `SELECT "TraceID", "EventID", "EventType", "Source", "CorrelationID", "Timestamp",
	                 "FailureType", "Service", "CPUUsage", "MemoryUsage", "ResponseTime", "ErrorCount", "ServiceStatus"
	          FROM telemetry_service.telemetry WHERE "Timestamp" BETWEEN $1 AND $2`

	rows, err := r.db.Query(query, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.TelemetryEvent
	for rows.Next() {
		var e models.TelemetryEvent
		err := rows.Scan(
			&e.TraceID, &e.EventID, &e.EventType, &e.Source, &e.CorrelationID, &e.Timestamp,
			&e.Payload.FailureType, &e.Payload.Service, &e.Payload.CPUUsage,
			&e.Payload.MemoryUsage, &e.Payload.ResponseTime, &e.Payload.ErrorCount,
			&e.Payload.ServiceStatus,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

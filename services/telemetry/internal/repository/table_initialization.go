package repository

import "database/sql"

// CreateTelemetryTables creates the telemetry-service schema and all
// telemetry tables if they do not already exist.
func CreateTelemetryTables(db *sql.DB) error {
	queries := []string{
		// Create the service schema first.
		`
		CREATE SCHEMA IF NOT EXISTS telemetry_service
		`,

		// Create the main telemetry table.
		`
		CREATE TABLE IF NOT EXISTS telemetry_service.telemetry (
			"TraceID" VARCHAR(255) NOT NULL,
			"EventID" VARCHAR(255) PRIMARY KEY,
			"EventType" VARCHAR(100) NOT NULL,
			"Source" VARCHAR(100) NOT NULL,
			"CorrelationID" VARCHAR(255),
			"Timestamp" TIMESTAMP NOT NULL,
			"FailureType" VARCHAR(100),
			"Service" VARCHAR(100),
			"CPUUsage" DOUBLE PRECISION,
			"MemoryUsage" DOUBLE PRECISION,
			"ResponseTime" DOUBLE PRECISION,
			"ErrorCount" INTEGER,
			"ServiceStatus" VARCHAR(20)
		)
		`,

		// Create the invalid telemetry table.
		`
		CREATE TABLE IF NOT EXISTS telemetry_service.invalid_telemetry (
			"TraceID" VARCHAR(255) NOT NULL,
			"EventID" VARCHAR(255) PRIMARY KEY,
			"EventType" VARCHAR(100) NOT NULL,
			"Source" VARCHAR(100) NOT NULL,
			"CorrelationID" VARCHAR(255),
			"Timestamp" TIMESTAMP NOT NULL,
			"FailureType" VARCHAR(100),
			"Service" VARCHAR(100),
			"CPUUsage" DOUBLE PRECISION,
			"MemoryUsage" DOUBLE PRECISION,
			"ResponseTime" DOUBLE PRECISION,
			"ErrorCount" INTEGER,
			"ServiceStatus" VARCHAR(20),
			"ValidationError" TEXT NOT NULL
		)
		`,

		// Create the logs table.
		`
		CREATE TABLE IF NOT EXISTS telemetry_service.logs (
			id SERIAL PRIMARY KEY,
			service_name VARCHAR(100) NOT NULL,
			log_level VARCHAR(50) NOT NULL,
			message TEXT NOT NULL,
			failure_type VARCHAR(100),
			event_time TIMESTAMP NOT NULL,
			"TraceID" VARCHAR(255)
		)
		`,

		// Create the source telemetry table.
		`
		CREATE TABLE IF NOT EXISTS telemetry_service.source_telemetry (
			id INTEGER PRIMARY KEY,
			service VARCHAR(100) NOT NULL,
			cpu_usage DOUBLE PRECISION NOT NULL,
			memory_usage DOUBLE PRECISION NOT NULL,
			response_time DOUBLE PRECISION NOT NULL,
			error_count INTEGER NOT NULL,
			service_status VARCHAR(20) NOT NULL,
			failure_type VARCHAR(100) NOT NULL
		)
		`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

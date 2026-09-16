package repository

import (
	"database/sql"

	"github.com/medapati-cloud/medapati-cloud/services/telemetry/internal/models"
)

type SourceTelemetryRepository struct {
	db *sql.DB
}

func NewSourceTelemetryRepository(db *sql.DB) *SourceTelemetryRepository {
	return &SourceTelemetryRepository{
		db: db,
	}
}
func (r *SourceTelemetryRepository) CreateTable() error {
	query := `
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
	`

	_, err := r.db.Exec(query)

	return err
}
func (r *SourceTelemetryRepository) Insert(record models.SourceTelemetry) error {
	query := `
		INSERT INTO telemetry_service.source_telemetry (
			id,
			service,
			cpu_usage,
			memory_usage,
			response_time,
			error_count,
			service_status,
			failure_type
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(
		query,
		record.ID,
		record.Service,
		record.CPUUsage,
		record.MemoryUsage,
		record.ResponseTime,
		record.ErrorCount,
		record.ServiceStatus,
		record.FailureType,
	)

	return err
}

func (r *SourceTelemetryRepository) GetByService(service string) ([]models.SourceTelemetry, error) {

	query := `
		SELECT
			id,
			service,
			cpu_usage,
			memory_usage,
			response_time,
			error_count,
			service_status,
			failure_type
		FROM telemetry_service.source_telemetry
		WHERE service = $1
		ORDER BY id
	`

	rows, err := r.db.Query(query, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.SourceTelemetry

	for rows.Next() {

		var record models.SourceTelemetry

		err := rows.Scan(
			&record.ID,
			&record.Service,
			&record.CPUUsage,
			&record.MemoryUsage,
			&record.ResponseTime,
			&record.ErrorCount,
			&record.ServiceStatus,
			&record.FailureType,
		)

		if err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

func (r *SourceTelemetryRepository) InsertSourceTelemetry() error {

	records := []models.SourceTelemetry{

		// ==================== SERVICE 1 ====================
		{1, "high cpu", 150, 45, 120, 0, "up", "normal"},
		{2, "high cpu", 50, 55, 140, 1, "up", "normal"},
		{3, "high cpu", 60, 60, 160, 2, "up", "normal"},
		{4, "high cpu", 70, 65, 180, 3, "up", "normal"},
		{5, "high cpu", 75, 75, 190, 4, "up", "normal"},
		{6, "high cpu", 82, 83, 210, 6, "up", "high_cpu"},
		{7, "high cpu", 84, 85, 215, 7, "up", "high_memory"},
		{8, "high cpu", 86, 84, 220, 7, "up", "high_latency"},
		{9, "high cpu", 83, 87, 225, 8, "up", "error_spike"},
		{10, "high cpu", 85, 86, 230, 9, "down", "service_failure"},

		// ==================== SERVICE 2 ====================
		{11, "disk full", 150, 46, 125, 0, "up", "normal"},
		{12, "disk full", 52, 54, 145, 1, "up", "normal"},
		{13, "disk full", 62, 62, 165, 2, "up", "normal"},
		{14, "disk full", 68, 70, 175, 3, "up", "normal"},
		{15, "disk full", 76, 74, 195, 4, "up", "normal"},
		{16, "disk full", 81, 82, 205, 6, "up", "high_cpu"},
		{17, "disk full", 83, 84, 215, 6, "up", "high_memory"},
		{18, "disk full", 85, 83, 220, 7, "up", "high_latency"},
		{19, "disk full", 87, 86, 225, 8, "up", "error_spike"},
		{20, "disk full", 84, 88, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 3 ====================
		{21, "network packet loss", 150, 48, 130, 0, "up", "normal"},
		{22, "network packet loss", 55, 52, 150, 1, "up", "normal"},
		{23, "network packet loss", 63, 61, 165, 2, "up", "normal"},
		{24, "network packet loss", 72, 68, 180, 3, "up", "normal"},
		{25, "network packet loss", 77, 76, 195, 4, "up", "normal"},
		{26, "network packet loss", 82, 81, 210, 6, "up", "high_cpu"},
		{27, "network packet loss", 84, 83, 215, 7, "up", "high_memory"},
		{28, "network packet loss", 86, 85, 220, 7, "up", "high_latency"},
		{29, "network packet loss", 83, 87, 225, 8, "up", "error_spike"},
		{30, "network packet loss", 88, 86, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 4 ====================
		{31, "node shutdown", 150, 44, 115, 0, "up", "normal"},
		{32, "node shutdown", 53, 56, 145, 1, "up", "normal"},
		{33, "node shutdown", 64, 63, 160, 2, "up", "normal"},
		{34, "node shutdown", 71, 69, 180, 3, "up", "normal"},
		{35, "node shutdown", 78, 77, 195, 4, "up", "normal"},
		{36, "node shutdown", 81, 82, 205, 6, "up", "high_cpu"},
		{37, "node shutdown", 83, 84, 210, 6, "up", "high_memory"},
		{38, "node shutdown", 85, 83, 220, 7, "up", "high_latency"},
		{39, "node shutdown", 87, 86, 225, 8, "up", "error_spike"},
		{40, "node shutdown", 84, 88, 230, 9, "down", "service_failure"},

		// ==================== SERVICE 5 ====================
		{41, "high memory", 150, 47, 120, 0, "up", "normal"},
		{42, "high memory", 51, 55, 140, 1, "up", "normal"},
		{43, "high memory", 61, 62, 165, 2, "up", "normal"},
		{44, "high memory", 69, 71, 180, 3, "up", "normal"},
		{45, "high memory", 76, 74, 190, 4, "up", "normal"},
		{46, "high memory", 82, 81, 210, 6, "up", "high_cpu"},
		{47, "high memory", 84, 85, 215, 7, "up", "high_memory"},
		{48, "high memory", 86, 84, 220, 7, "up", "high_latency"},
		{49, "high memory", 83, 87, 225, 8, "up", "error_spike"},
		{50, "high memory", 87, 86, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 6 ====================
		{51, "service6", 150, 46, 125, 0, "up", "normal"},
		{52, "service6", 54, 53, 150, 1, "up", "normal"},
		{53, "service6", 65, 64, 165, 2, "up", "normal"},
		{54, "service6", 73, 70, 180, 3, "up", "normal"},
		{55, "service6", 79, 76, 195, 4, "up", "normal"},
		{56, "service6", 81, 83, 205, 6, "up", "high_cpu"},
		{57, "service6", 84, 82, 215, 7, "up", "high_memory"},
		{58, "service6", 85, 86, 220, 7, "up", "high_latency"},
		{59, "service6", 87, 84, 225, 8, "up", "error_spike"},
		{60, "service6", 88, 87, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 7 ====================
		{61, "thread pool exhaustion", 150, 43, 120, 0, "up", "normal"},
		{62, "thread pool exhaustion", 50, 57, 145, 1, "up", "normal"},
		{63, "thread pool exhaustion", 60, 64, 160, 2, "up", "normal"},
		{64, "thread pool exhaustion", 70, 68, 175, 3, "up", "normal"},
		{65, "thread pool exhaustion", 75, 77, 195, 4, "up", "normal"},
		{66, "thread pool exhaustion", 82, 84, 210, 6, "up", "high_cpu"},
		{67, "thread pool exhaustion", 83, 85, 215, 6, "up", "high_memory"},
		{68, "thread pool exhaustion", 86, 83, 220, 7, "up", "high_latency"},
		{69, "thread pool exhaustion", 85, 87, 225, 8, "up", "error_spike"},
		{70, "thread pool exhaustion", 87, 86, 230, 9, "down", "service_failure"},

		// ==================== SERVICE 8 ====================
		{71, "exception storm", 150, 45, 130, 0, "up", "normal"},
		{72, "exception storm", 55, 58, 150, 1, "up", "normal"},
		{73, "exception storm", 63, 60, 165, 2, "up", "normal"},
		{74, "exception storm", 72, 71, 180, 3, "up", "normal"},
		{75, "exception storm", 78, 76, 195, 4, "up", "normal"},
		{76, "exception storm", 81, 82, 205, 6, "up", "high_cpu"},
		{77, "exception storm", 84, 83, 215, 7, "up", "high_memory"},
		{78, "exception storm", 86, 85, 220, 7, "up", "high_latency"},
		{79, "exception storm", 83, 87, 225, 8, "up", "error_spike"},
		{80, "exception storm", 88, 86, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 9 ====================
		{81, "config reload failure", 150, 49, 120, 0, "up", "normal"},
		{82, "config reload failure", 52, 55, 145, 1, "up", "normal"},
		{83, "config reload failure", 62, 63, 160, 2, "up", "normal"},
		{84, "config reload failure", 69, 70, 180, 3, "up", "normal"},
		{85, "config reload failure", 77, 75, 195, 4, "up", "normal"},
		{86, "config reload failure", 82, 81, 210, 6, "up", "high_cpu"},
		{87, "config reload failure", 83, 84, 215, 7, "up", "high_memory"},
		{88, "config reload failure", 85, 86, 220, 7, "up", "high_latency"},
		{89, "config reload failure", 87, 85, 225, 8, "up", "error_spike"},
		{90, "config reload failure", 84, 88, 230, 9, "down", "service_failure"},

		// ==================== SERVICE 10 ====================
		{91, "service down", 150, 47, 125, 0, "up", "normal"},
		{92, "service down", 54, 56, 145, 1, "up", "normal"},
		{93, "service down", 64, 61, 165, 2, "up", "normal"},
		{94, "service down", 73, 69, 180, 3, "up", "normal"},
		{95, "service down", 79, 77, 195, 4, "up", "normal"},
		{96, "service down", 81, 83, 205, 6, "up", "high_cpu"},
		{97, "service down", 84, 82, 215, 7, "up", "high_memory"},
		{98, "service down", 86, 85, 220, 7, "up", "high_latency"},
		{99, "service down", 83, 87, 225, 8, "up", "error_spike"},
		{100, "service down", 87, 86, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 11 ====================
		{101, "db gonnection pool exhausted", 150, 46, 120, 0, "up", "normal"},
		{102, "db gonnection pool exhausted", 51, 54, 140, 1, "up", "normal"},
		{103, "db gonnection pool exhausted", 61, 62, 160, 2, "up", "normal"},
		{104, "db gonnection pool exhausted", 70, 69, 180, 3, "up", "normal"},
		{105, "db gonnection pool exhausted", 76, 75, 195, 4, "up", "normal"},
		{106, "db gonnection pool exhausted", 82, 81, 210, 6, "up", "high_cpu"},
		{107, "db gonnection pool exhausted", 83, 84, 215, 7, "up", "high_memory"},
		{108, "db gonnection pool exhausted", 85, 86, 220, 7, "up", "high_latency"},
		{109, "db gonnection pool exhausted", 87, 85, 225, 8, "up", "error_spike"},
		{110, "db gonnection pool exhausted", 88, 87, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 12 ====================
		{111, "dns resolution failure", 150, 48, 125, 0, "up", "normal"},
		{112, "dns resolution failure", 53, 56, 150, 1, "up", "normal"},
		{113, "dns resolution failure", 63, 62, 165, 2, "up", "normal"},
		{114, "dns resolution failure", 71, 70, 180, 3, "up", "normal"},
		{115, "dns resolution failure", 78, 77, 195, 4, "up", "normal"},
		{116, "dns resolution failure", 81, 82, 205, 6, "up", "high_cpu"},
		{117, "dns resolution failure", 84, 83, 215, 7, "up", "high_memory"},
		{118, "dns resolution failure", 86, 85, 220, 7, "up", "high_latency"},
		{119, "dns resolution failure", 83, 87, 225, 8, "up", "error_spike"},
		{120, "dns resolution failure", 87, 86, 230, 9, "down", "service_failure"},

		// ==================== SERVICE 13 ====================
		{121, "message queue full", 150, 44, 120, 0, "up", "normal"},
		{122, "message queue full", 50, 53, 145, 1, "up", "normal"},
		{123, "message queue full", 60, 61, 160, 2, "up", "normal"},
		{124, "message queue full", 69, 68, 180, 3, "up", "normal"},
		{125, "message queue full", 75, 76, 195, 4, "up", "normal"},
		{126, "message queue full", 82, 83, 210, 6, "up", "high_cpu"},
		{127, "message queue full", 84, 85, 215, 7, "up", "high_memory"},
		{128, "message queue full", 85, 86, 220, 7, "up", "high_latency"},
		{129, "message queue full", 87, 84, 225, 8, "up", "error_spike"},
		{130, "message queue full", 88, 87, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 14 ====================
		{131, "high latency", 150, 47, 130, 0, "up", "normal"},
		{132, "high latency", 55, 54, 150, 1, "up", "normal"},
		{133, "high latency", 65, 62, 165, 2, "up", "normal"},
		{134, "high latency", 72, 70, 180, 3, "up", "normal"},
		{135, "high latency", 79, 77, 195, 4, "up", "normal"},
		{136, "high latency", 81, 82, 205, 6, "up", "high_cpu"},
		{137, "high latency", 83, 84, 215, 7, "up", "high_memory"},
		{138, "high latency", 86, 85, 220, 7, "up", "high_latency"},
		{139, "high latency", 87, 86, 225, 8, "up", "error_spike"},
		{140, "high latency", 84, 88, 235, 9, "down", "service_failure"},

		// ==================== SERVICE 15 ====================
		{141, "rate limit breach", 150, 45, 125, 0, "up", "normal"},
		{142, "rate limit breach", 52, 55, 145, 1, "up", "normal"},
		{143, "rate limit breach", 62, 60, 165, 2, "up", "normal"},
		{144, "rate limit breach", 70, 69, 180, 3, "up", "normal"},
		{145, "rate limit breach", 77, 75, 195, 4, "up", "normal"},
		{146, "rate limit breach", 82, 81, 210, 6, "up", "high_cpu"},
		{147, "rate limit breach", 84, 83, 215, 7, "up", "high_memory"},
		{148, "rate limit breach", 85, 86, 220, 7, "up", "high_latency"},
		{149, "rate limit breach", 87, 85, 225, 8, "up", "error_spike"},
		{150, "rate limit breach", 88, 87, 230, 9, "down", "service_failure"},

		// ==================== SERVICE 16 ====================
		{151, "slow database query", 150, 48, 120, 0, "up", "normal"},
		{152, "slow database query", 54, 55, 145, 1, "up", "normal"},
		{153, "slow database query", 64, 63, 165, 2, "up", "normal"},
		{154, "slow database query", 73, 70, 180, 3, "up", "normal"},
		{155, "slow database query", 78, 77, 195, 4, "up", "normal"},
		{156, "slow database query", 81, 82, 205, 6, "up", "high_cpu"},
		{157, "slow database query", 83, 84, 215, 7, "up", "high_memory"},
		{158, "slow database query", 85, 86, 220, 7, "up", "high_latency"},
		{159, "slow database query", 87, 85, 225, 8, "up", "error_spike"},
		{160, "slow database query", 88, 87, 235, 9, "down", "service_failure"},
	}

	for _, record := range records {
		_, err := r.db.Exec(`
			INSERT INTO telemetry_service.source_telemetry
			(id, service, cpu_usage, memory_usage, response_time,
			 error_count, service_status, failure_type)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET
    service = EXCLUDED.service,
    cpu_usage = EXCLUDED.cpu_usage,
    memory_usage = EXCLUDED.memory_usage,
    response_time = EXCLUDED.response_time,
    error_count = EXCLUDED.error_count,
    service_status = EXCLUDED.service_status,
    failure_type = EXCLUDED.failure_type
		`,
			record.ID,
			record.Service,
			record.CPUUsage,
			record.MemoryUsage,
			record.ResponseTime,
			record.ErrorCount,
			record.ServiceStatus,
			record.FailureType,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

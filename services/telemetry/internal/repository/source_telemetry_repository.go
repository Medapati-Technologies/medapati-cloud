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

func (r *SourceTelemetryRepository) GetByFailureType(failureType string) ([]models.SourceTelemetry, error) {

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
		WHERE failure_type = $1
		ORDER BY id
	`

	rows, err := r.db.Query(query, failureType)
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
		{1, "payment_service", 150, 45, 120, 2, "up", "High CPU"},
		{2, "payment_service", 50, 55, 140, 2, "up", "High CPU"},
		{3, "payment_service", 85, 60, 205, 6, "up", "High CPU"},
		{4, "payment_service", 95, 65, 260, 7, "up", "High CPU"},

		{5, "order_service", 75, 75, 190, 4, "up", "High CPU"},
		{6, "order_service", 89, 70, 256, 6, "up", "High CPU"},
		{7, "order_service", 98, 76, 215, 7, "up", "High CPU"},

		{8, "authentication_service", 64, 75, 190, 3, "up", "High CPU"},
		{9, "authentication_service", 83, 78, 225, 8, "up", "High CPU"},
		{10, "authentication_service", 96, 73, 230, 9, "down", "High CPU"},

		// ==================== SERVICE 2 ====================
		{11, "database_connection", 150, 46, 125, 0, "up", "Disk Full"},
		{12, "database_connection", 52, 54, 145, 1, "up", "Disk Full"},
		{13, "database_connection", 62, 86, 205, 2, "up", "Disk Full"},
		{14, "database_connection", 68, 90, 250, 3, "up", "Disk Full"},

		{15, "order_service", 76, 74, 195, 4, "up", "Disk Full"},
		{16, "order_service", 60, 89, 205, 3, "up", "Disk Full"},
		{17, "order_service", 75, 96, 215, 2, "up", "Disk Full"},

		{18, "payment_service", 76, 72, 159, 3, "up", "Disk Full"},
		{19, "payment_service", 73, 86, 225, 4, "up", "Disk Full"},
		{20, "payment_service", 76, 88, 235, 3, "down", "Disk Full"},

		// ==================== SERVICE 3 ====================
		{21, "notification_service", 150, 48, 130, 0, "up", "Network Packet Loss"},
		{22, "notification_service", 55, 52, 192, 1, "up", "Network Packet Loss"},
		{23, "notification_service", 63, 61, 206, 5, "up", "Network Packet Loss"},
		{24, "notification_service", 72, 68, 250, 9, "up", "Network Packet Loss"},

		{25, "payment_service", 77, 76, 195, 4, "up", "Network Packet Loss"},
		{26, "payment_service", 70, 60, 210, 6, "up", "Network Packet Loss"},
		{27, "payment_service", 75, 65, 215, 9, "up", "Network Packet Loss"},

		{28, "order_service", 60, 62, 168, 4, "up", "Network Packet Loss"},
		{29, "order_service", 65, 75, 225, 8, "up", "Network Packet Loss"},
		{30, "order_service", 76, 78, 235, 9, "down", "Network Packet Loss"},

		// ==================== SERVICE 4 ====================
		{31, "order_service", 150, 44, 115, 0, "up", "Node Shutdown"},
		{32, "order_service", 53, 56, 145, 2, "up", "Node Shutdown"},
		{33, "order_service", 64, 63, 250, 3, "up", "Node Shutdown"},
		{34, "order_service", 71, 69, 260, 4, "up", "Node Shutdown"},

		{35, "payment_service", 78, 77, 160, 4, "up", "Node Shutdown"},
		{36, "payment_service", 75, 62, 205, 3, "up", "Node Shutdown"},
		{37, "payment_service", 76, 63, 210, 4, "up", "Node Shutdown"},

		{38, "notification_service", 76, 63, 190, 1, "up", "Node Shutdown"},
		{39, "notification_service", 72, 68, 225, 2, "up", "Node Shutdown"},
		{40, "notification_service", 76, 76, 230, 3, "down", "Node Shutdown"},
		// ==================== SERVICE 5 ====================
		{41, "authentication_service", 150, 47, 120, 0, "up", "High Memory"},
		{42, "authentication_service", 76, 79, 162, 1, "up", "High Memory"},
		{43, "authentication_service", 80, 81, 200, 2, "up", "High Memory"},
		{44, "authentication_service", 85, 90, 205, 3, "up", "High Memory"},

		{45, "payment_service", 76, 74, 190, 4, "up", "High Memory"},
		{46, "payment_service", 82, 81, 210, 3, "up", "High Memory"},
		{47, "payment_service", 84, 85, 215, 2, "up", "High Memory"},

		{48, "database_connection", 73, 73, 186, 2, "up", "High Memory"},
		{49, "database_connection", 83, 87, 225, 4, "up", "High Memory"},
		{50, "database_connection", 87, 86, 235, 1, "down", "High Memory"},
		// ==================== SERVICE 6 ====================
		{51, "payment_service", 150, 46, 125, 0, "up", "Thread Pool Exhaustion"},
		{52, "payment_service", 75, 53, 150, 1, "up", "Thread Pool Exhaustion"},
		{53, "payment_service", 86, 86, 200, 7, "up", "Thread Pool Exhaustion"},
		{54, "payment_service", 89, 83, 250, 6, "up", "Thread Pool Exhaustion"},

		{55, "order_service", 79, 76, 160, 4, "up", "Thread Pool Exhaustion"},
		{56, "order_service", 81, 83, 205, 6, "up", "Thread Pool Exhaustion"},
		{57, "order_service", 84, 82, 215, 7, "up", "Thread Pool Exhaustion"},

		{58, "notification_service", 75, 76, 160, 3, "up", "Thread Pool Exhaustion"},
		{59, "notification_service", 87, 84, 225, 8, "up", "Thread Pool Exhaustion"},
		{60, "notification_service", 88, 87, 235, 9, "down", "Thread Pool Exhaustion"},

		// ==================== SERVICE 7 ====================
		{61, "notification_service", 150, 43, 120, 0, "up", "Exception Storm"},
		{62, "notification_service", 50, 57, 145, 1, "up", "Exception Storm"},
		{63, "notification_service", 83, 64, 200, 5, "up", "Exception Storm"},
		{64, "notification_service", 86, 68, 250, 9, "up", "Exception Storm"},

		{65, "order_service", 75, 77, 195, 3, "up", "Exception Storm"},
		{66, "order_service", 82, 76, 210, 5, "up", "Exception Storm"},
		{67, "order_service", 83, 73, 215, 9, "up", "Exception Storm"},

		{68, "authentication_service", 76, 76, 160, 3, "up", "Exception Storm"},
		{69, "authentication_service", 85, 78, 225, 6, "up", "Exception Storm"},
		{70, "authentication_service", 87, 76, 230, 6, "down", "Exception Storm"},

		// ==================== SERVICE 8 ====================
		{71, "authentication_service", 150, 45, 130, 0, "up", "Config Reload Failure"},
		{72, "authentication_service", 55, 58, 150, 1, "up", "Config Reload Failure"},
		{73, "authentication_service", 63, 60, 165, 7, "up", "Config Reload Failure"},
		{74, "authentication_service", 72, 71, 180, 6, "up", "Config Reload Failure"},

		{75, "payment_service", 78, 76, 195, 4, "up", "Config Reload Failure"},
		{76, "payment_service", 65, 65, 105, 6, "up", "Config Reload Failure"},
		{77, "payment_service", 69, 73, 180, 7, "up", "Config Reload Failure"},

		{78, "notification_service", 75, 65, 190, 4, "up", "Config Reload Failure"},
		{79, "notification_service", 76, 77, 198, 7, "up", "Config Reload Failure"},
		{80, "notification_service", 76, 76, 198, 9, "down", "Config Reload Failure"},

		// ==================== SERVICE 9 ====================
		{81, "order_service", 150, 49, 120, 0, "up", "Service Down"},
		{82, "order_service", 52, 55, 145, 1, "up", "Service Down"},
		{83, "order_service", 62, 63, 160, 9, "up", "Service Down"},
		{84, "order_service", 69, 70, 180, 8, "up", "Service Down"},

		{85, "payment_service", 77, 75, 195, 4, "up", "Service Down"},
		{86, "payment_service", 72, 71, 190, 6, "up", "Service Down"},
		{87, "payment_service", 73, 74, 165, 7, "up", "Service Down"},

		{88, "notification_service", 75, 76, 180, 7, "up", "Service Down"},
		{89, "notification_service", 77, 75, 195, 8, "up", "Service Down"},
		{90, "notification_service", 74, 78, 180, 9, "down", "Service Down"},

		// ==================== SERVICE 10 ====================
		{91, "database_connection", 150, 47, 125, 0, "up", "DB Connection Pool Exhausted"},
		{92, "database_connection", 54, 56, 145, 1, "up", "DB Connection Pool Exhausted"},
		{93, "database_connection", 64, 61, 200, 5, "up", "DB Connection Pool Exhausted"},
		{94, "database_connection", 73, 69, 205, 7, "up", "DB Connection Pool Exhausted"},

		{95, "payment_service", 79, 77, 195, 4, "up", "DB Connection Pool Exhausted"},
		{96, "payment_service", 71, 73, 205, 6, "up", "DB Connection Pool Exhausted"},
		{97, "payment_service", 74, 72, 215, 7, "up", "DB Connection Pool Exhausted"},

		{98, "order_service", 76, 75, 190, 5, "up", "DB Connection Pool Exhausted"},
		{99, "order_service", 73, 77, 225, 8, "up", "DB Connection Pool Exhausted"},
		{100, "order_service", 77, 76, 235, 9, "down", "DB Connection Pool Exhausted"},
		// ==================== SERVICE 11 ====================
		{101, "notification_service", 150, 46, 120, 0, "up", "DNS Resolution Failure"},
		{102, "notification_service", 51, 54, 140, 1, "up", "DNS Resolution Failure"},
		{103, "notification_service", 61, 62, 250, 5, "up", "DNS Resolution Failure"},
		{104, "notification_service", 70, 69, 280, 7, "up", "DNS Resolution Failure"},

		{105, "payment_service", 76, 75, 195, 4, "up", "DNS Resolution Failure"},
		{106, "payment_service", 72, 71, 210, 6, "up", "DNS Resolution Failure"},
		{107, "payment_service", 73, 74, 215, 7, "up", "DNS Resolution Failure"},

		{108, "authentication_service", 75, 76, 120, 3, "up", "DNS Resolution Failure"},
		{109, "authentication_service", 77, 75, 225, 8, "up", "DNS Resolution Failure"},
		{110, "authentication_service", 78, 77, 235, 9, "down", "DNS Resolution Failure"},

		// ==================== SERVICE 12 ====================
		{111, "notification_service", 150, 48, 125, 0, "up", "Message Queue Full"},
		{112, "notification_service", 53, 56, 150, 1, "up", "Message Queue Full"},
		{113, "notification_service", 63, 82, 265, 5, "up", "Message Queue Full"},
		{114, "notification_service", 71, 80, 280, 7, "up", "Message Queue Full"},

		{115, "order_service", 78, 77, 195, 4, "up", "Message Queue Full"},
		{116, "order_service", 71, 82, 205, 6, "up", "Message Queue Full"},
		{117, "order_service", 74, 83, 215, 7, "up", "Message Queue Full"},

		{118, "payment_service", 76, 75, 160, 4, "up", "Message Queue Full"},
		{119, "payment_service", 73, 87, 225, 8, "up", "Message Queue Full"},
		{120, "payment_service", 77, 86, 230, 9, "down", "Message Queue Full"},
		// ==================== SERVICE 13 ====================
		{121, "payment_service", 150, 44, 120, 0, "up", "High Latency"},
		{122, "payment_service", 50, 53, 145, 1, "up", "High Latency"},
		{123, "payment_service", 60, 61, 220, 6, "up", "High Latency"},
		{124, "payment_service", 69, 68, 240, 6, "up", "High Latency"},

		{125, "order_service", 75, 76, 195, 4, "up", "High Latency"},
		{126, "order_service", 72, 73, 210, 6, "up", "High Latency"},
		{127, "order_service", 74, 75, 215, 7, "up", "High Latency"},

		{128, "database_connection", 75, 76, 150, 4, "up", "High Latency"},
		{129, "database_connection", 77, 74, 225, 8, "up", "High Latency"},
		{130, "database_connection", 78, 77, 235, 9, "down", "High Latency"},

		// ==================== SERVICE 14 ====================
		{131, "payment_service", 150, 47, 130, 0, "up", "Rate Limit Breach"},
		{132, "payment_service", 55, 54, 150, 1, "up", "Rate Limit Breach"},
		{133, "payment_service", 65, 62, 250, 6, "up", "Rate Limit Breach"},
		{134, "payment_service", 72, 70, 240, 7, "up", "Rate Limit Breach"},

		{135, "authentication_service", 79, 77, 195, 3, "up", "Rate Limit Breach"},
		{136, "authentication_service", 71, 72, 205, 6, "up", "Rate Limit Breach"},
		{137, "authentication_service", 73, 74, 215, 7, "up", "Rate Limit Breach"},

		{138, "notification_service", 76, 75, 220, 4, "up", "Rate Limit Breach"},
		{139, "notification_service", 77, 76, 225, 8, "up", "Rate Limit Breach"},
		{140, "notification_service", 74, 78, 235, 9, "down", "Rate Limit Breach"},
		// ==================== SERVICE 15 ====================
		{141, "database_connection", 150, 45, 125, 0, "up", "Slow Database Query"},
		{142, "database_connection", 52, 55, 145, 1, "up", "Slow Database Query"},
		{143, "database_connection", 82, 60, 265, 8, "up", "Slow Database Query"},
		{144, "database_connection", 90, 69, 280, 9, "up", "Slow Database Query"},

		{145, "payment_service", 77, 75, 195, 3, "up", "Slow Database Query"},
		{146, "payment_service", 82, 71, 210, 6, "up", "Slow Database Query"},
		{147, "payment_service", 84, 73, 215, 7, "up", "Slow Database Query"},

		{148, "order_service", 75, 76, 150, 4, "up", "Slow Database Query"},
		{149, "order_service", 87, 75, 225, 8, "up", "Slow Database Query"},
		{150, "order_service", 88, 77, 230, 9, "down", "Slow Database Query"},

		// ==================== SERVICE 16 ====================
		{151, "payment_service", 150, 48, 120, 0, "up", "normal"},
		{152, "notifiction_service", 54, 55, 145, 1, "up", "normal"},
		{153, "database_connection", 64, 63, 165, 2, "up", "normal"},
		{154, "configuration_service", 73, 70, 180, 3, "up", "normal"},
		{155, "order_service", 78, 77, 195, 4, "up", "normal"},
		{156, "authentication_service", 81, 82, 205, 6, "up", "normal"},
		{157, "payment_service", 83, 84, 215, 7, "up", "normal"},
		{158, "notifiction_service", 85, 86, 220, 7, "up", "normal"},
		{159, "database_connection", 87, 85, 225, 8, "up", "normal"},
		{160, "order_service", 88, 87, 235, 9, "down", "normal"},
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

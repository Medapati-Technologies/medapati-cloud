package database

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // Import postgres driver
	_ "github.com/golang-migrate/migrate/v4/source/file"       // Import file source
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DetectionRecord is our database-specific model.
// It embeds the shared Event fields and adds Category and Service.
type DetectionRecord struct {
	DetectionID   string `gorm:"primaryKey;type:varchar(100)"` //  Primary Key
	EventID       string `gorm:"uniqueIndex;type:varchar(100)"`
	EventType     string `gorm:"type:varchar(50)"`
	Timestamp     time.Time
	Source        string `gorm:"type:varchar(100)"`
	TraceID       string `gorm:"type:varchar(100);index"`
	CorrelationID string `gorm:"type:varchar(100)"`
	Payload       string `gorm:"type:text"` // Stored as JSON string

	Category string `gorm:"type:varchar(100);index"` // e.g., "High CPU Usage"
	Service  string `gorm:"type:varchar(100);index"` // e.g., "alpha-go"
}

// InitDB connects to PostgreSQL and auto-migrates the schema
func InitDB(databaseURL string) *gorm.DB {
	// 1. Connect with GORM
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// 2. Run Migrations using golang-migrate
	// "file://migrations" looks for the migrations folder in the current working directory
	m, err := migrate.New("file://migration", databaseURL)
	if err != nil {
		log.Fatalf("❌ Failed to initialize migration source: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("❌ Failed to run database migrations: %v", err)
	}

	log.Println("✅ Database connected and migrations applied successfully")
	return db
}

// SaveEvent converts a shared Event into a DetectionRecord and saves it to the DB
func SaveEvent(db *gorm.DB, event models.Event, service string, category string) error {
	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	record := DetectionRecord{
		DetectionID:   event.DetectionID,
		EventID:       event.EventID,
		EventType:     event.EventType,
		Timestamp:     event.Timestamp,
		Source:        event.Source,
		TraceID:       event.TraceID,
		CorrelationID: event.CorrelationID,
		Payload:       string(payloadBytes), // Now saves the rich JSON map
		Category:      category,
		Service:       service,
	}

	return db.Create(&record).Error
}

// GetLatestEvents fetches the most recent 50 events from the database
func GetLatestEvents(db *gorm.DB) ([]DetectionRecord, error) {
	var records []DetectionRecord
	err := db.Order("timestamp DESC").Limit(50).Find(&records).Error
	return records, err
}

// GetCategoryFromPayload maps the rule's string output to a clean Category name
func GetCategoryFromPayload(payload interface{}) string {
	if str, ok := payload.(string); ok {
		if strings.HasPrefix(str, "CPU usage") {
			return "High CPU usage"
		}
		if strings.HasPrefix(str, "Memory usage") {
			return "High Memory Usage"
		}
		if strings.HasPrefix(str, "Error rate") {
			return "High Error count"
		}
		if strings.HasPrefix(str, "Response Time") {
			return "High Response Time"
		}
	}
	return "Unknown Detection"
}

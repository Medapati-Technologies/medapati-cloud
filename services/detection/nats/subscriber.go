package nats

import (
	"encoding/json"
	"log"
	"strconv"
	"strings"

	"github.com/medapati-cloud/medapati-cloud/services/detection/config"
	"github.com/medapati-cloud/medapati-cloud/services/detection/database"
	"github.com/medapati-cloud/medapati-cloud/services/detection/engine"
	"github.com/medapati-cloud/medapati-cloud/services/detection/models"
	gonats "github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type BravoTelemetry struct {
	CPUUsage     float64 `json:"cpuUsage"`
	MemoryUsage  float64 `json:"memoryUsage"`
	ErrorRate    float64 `json:"errorRate"`
	ResponseTime float64 `json:"responseTime"`
	Service      string  `json:"service"`
}

type Subscriber struct {
	nc         *gonats.Conn
	cfg        *config.AppConfig
	subSubject string
	pubSubject string
	publisher  *Publisher
	db         *gorm.DB
}

func NewSubscriber(nc *gonats.Conn, cfg *config.AppConfig, subSubject, pubSubject string, publisher *Publisher, db *gorm.DB) *Subscriber {
	return &Subscriber{
		nc:         nc,
		cfg:        cfg,
		subSubject: subSubject,
		pubSubject: pubSubject,
		publisher:  publisher,
		db:         db,
	}
}

func (s *Subscriber) Subscribe() error {
	_, err := s.nc.Subscribe(s.subSubject, func(msg *gonats.Msg) {
		s.handleMessage(msg)
	})
	if err != nil {
		return err
	}
	log.Printf("✅ Subscribed to NATS subject: %s", s.subSubject)
	return nil
}

func getEventDetails(payloadStr string) (category string, metricKey string, metricValue float64) {
	if strings.HasPrefix(payloadStr, "CPU usage") {
		val, _ := strconv.ParseFloat(strings.TrimPrefix(payloadStr, "CPU usage: "), 64)
		return "High CPU usage", "cpuUsage", val
	}
	if strings.HasPrefix(payloadStr, "Memory usage") {
		val, _ := strconv.ParseFloat(strings.TrimPrefix(payloadStr, "Memory usage: "), 64)
		return "High Memory Usage", "memoryUsage", val
	}
	if strings.HasPrefix(payloadStr, "Error rate") {
		val, _ := strconv.ParseFloat(strings.TrimPrefix(payloadStr, "Error rate: "), 64)
		return "High Error count", "errorRate", val
	}
	if strings.HasPrefix(payloadStr, "Response Time") {
		val, _ := strconv.ParseFloat(strings.TrimPrefix(payloadStr, "Response Time: "), 64)
		return "High Response Time", "responseTime", val
	}
	return "Unknown Detection", "unknown", 0
}

func (s *Subscriber) handleMessage(msg *gonats.Msg) {
	var incomingEvent models.Event
	if err := json.Unmarshal(msg.Data, &incomingEvent); err != nil {
		log.Printf("❌ Failed to unmarshal event from NATS: %v", err)
		return
	}

	incomingTraceID := incomingEvent.TraceID
	payloadBytes, _ := json.Marshal(incomingEvent.Payload)

	var bravo BravoTelemetry
	if err := json.Unmarshal(payloadBytes, &bravo); err != nil {
		log.Printf("❌ Failed to unmarshal telemetry from payload: %v", err)
		return
	}

	telemetry := models.Telemetry{
		CPUusage:     bravo.CPUUsage,
		MemoryUsage:  bravo.MemoryUsage,
		ErrorRate:    bravo.ErrorRate,
		ResponseTime: bravo.ResponseTime,
	}

	events := engine.Evaluate(telemetry)
	if len(events) == 0 {
		log.Printf("✅ No detection events for service: %s", bravo.Service)
		return
	}

	for i := range events {
		// 1. Copy TraceID
		events[i].TraceID = incomingTraceID

		// 2. Extract details from the original string payload
		originalPayloadStr, _ := events[i].Payload.(string)
		category, metricKey, metricValue := getEventDetails(originalPayloadStr)

		// 3. Build the enriched payload (for BOTH Database and NATS)
		enrichedPayload := map[string]interface{}{
			"service":  bravo.Service,
			"category": category,
		}
		enrichedPayload[metricKey] = metricValue // Adds ONLY the breached metric

		// 4. Assign the enriched payload to the event
		events[i].Payload = enrichedPayload

		// 5. Save to Postgres (Now it saves the rich JSON map!)
		if err := database.SaveEvent(s.db, events[i], bravo.Service, category); err != nil {
			log.Printf("❌ Failed to save event to DB: %v", err)
		}
	}

	// 6. Publish to detection.created
	if err := s.publisher.Publish(events); err != nil {
		log.Printf("❌ Failed to publish events: %v", err)
	} else {
		log.Printf("📤 Published %d detection event(s) to %s", len(events), s.pubSubject)
	}
}

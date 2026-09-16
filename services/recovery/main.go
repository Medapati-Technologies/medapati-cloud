package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
	sharedevents "github.com/medapati-cloud/medapati-cloud/pkg/events"
	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/repository"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
	"github.com/nats-io/nats.go"
)

func main() {
	config := LoadConfig()

	db, err := sql.Open("postgres", config.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()
	log.Printf("connected to NATS at %s", config.NATSURL)

	recoveryService := services.NewRecoveryService(
		repository.NewRecoveryRepository(db),
		recoveryevents.NewPublisher(nc),
	)

	if _, err := recoveryevents.SubscribeToWorkflowEvents(nc, func(event sharedevents.Event) {
		if err := recoveryService.HandleWorkflowStarted(event); err != nil {
			log.Printf("failed to handle %s event: %v", event.EventType, err)
		}
	}); err != nil {
		log.Fatal(err)
	}
	log.Printf("subscribed to %s", "events.workflow")

	mux := SetupRoutes(recoveryService)

	addr := ":" + config.Port

	log.Printf("Recovery Service running on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

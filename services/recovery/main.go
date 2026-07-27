package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"

	recoveryevents "github.com/medapati-cloud/medapati-cloud/services/recovery/events"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/repository"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/services"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/utils"
	"github.com/medapati-cloud/medapati-cloud/services/recovery/handlers"
)

func main() {
	cfg := LoadConfig()
	utils.InitLogger()

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal("Failed to open database connection: ", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	utils.InfoLogger.Println("Connected to database successfully")

	nc, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatal("Failed to connect to NATS: ", err)
	}
	defer nc.Close()
	utils.InfoLogger.Println("Connected to NATS successfully")

	repo := repository.NewRecoveryRepository(db)
	recoveryService := services.NewRecoveryService(repo, nc)
	handlers.RecoveryService = recoveryService
	recoveryevents.SubscribeToWorkflowEvents(nc, recoveryService.HandleWorkflowStarted)

	utils.InfoLogger.Println("Starting Recovery Service on port " + cfg.Port)
	mux := SetupRoutes()
	err = http.ListenAndServe(":"+cfg.Port, mux)
	if err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
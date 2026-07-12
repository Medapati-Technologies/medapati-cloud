package main

import (
	"log"
	"net/http"
	"os"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)
func main() {
	log.Println("Starting Correlation Service...")

	port := getEnv("PORT", "8084")

	svc := service.NewCorrelationService()
	ev := events.NewStore()
	h := handlers.NewHandler(svc, ev)

	mux := http.NewServeMux()
	h.Register(mux)

	log.Printf("Correlation Service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
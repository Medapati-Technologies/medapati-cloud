package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	_ "github.com/lib/pq"

	"github.com/medapati-cloud/medapati-cloud/services/correlation/events"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/handlers"
	"github.com/medapati-cloud/medapati-cloud/services/correlation/service"
)

func main() {
	log.Println("Starting Correlation Service...")
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	port := getEnv("PORT", "8004")
	dbURL := getEnv("DATABASE_URL", "postgres://medapati123DB:medapati_cloud@localhost:5432/medapati_cloud?sslmode=disable")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to PostgreSQL")

	svc := service.NewCorrelationService(db)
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

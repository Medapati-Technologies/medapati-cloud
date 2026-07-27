package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"

	"medapati-cloud/internal/config"
)

func Connect(cfg *config.Config) (*sql.DB, error) {

	// DB_URL is now a single connection string, matching every other
	// Medapati Cloud service, sourced from the shared root .env (Core
	// Team's .env.example) rather than assembled from split fields.
	connStr := cfg.DBURL

	var (
		db  *sql.DB
		err error
	)

	// Retry connection up to 10 times
	for i := 1; i <= 10; i++ {

		log.Printf("Connecting to PostgreSQL (Attempt %d/10)...", i)

		db, err = sql.Open("postgres", connStr)
		if err != nil {
			log.Printf("Failed to open database: %v", err)
		} else {
			err = db.Ping()
			if err == nil {
				log.Println("✅ Connected to PostgreSQL")
				return db, nil
			}

			log.Printf("PostgreSQL not ready: %v", err)
			db.Close()
		}

		time.Sleep(3 * time.Second)
	}

	return nil, fmt.Errorf("could not connect to PostgreSQL after 10 attempts: %w", err)
}

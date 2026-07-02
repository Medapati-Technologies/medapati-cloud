package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// ConnectDB establishes a connection to PostgreSQL.
func ConnectDB(cfg Config) (*sql.DB, error) {

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	// Configure connection pool
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify database connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")

	return db, nil
}

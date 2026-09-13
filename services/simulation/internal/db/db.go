package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

type DBConfig interface {
	GetDBHost() string
	GetDBPort() string
	GetDBUser() string
	GetDBPass() string
	GetDBName() string
}

func Connect(cfg DBConfig) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.GetDBHost(),
		cfg.GetDBPort(),
		cfg.GetDBUser(),
		cfg.GetDBPass(),
		cfg.GetDBName(),
	)

	var (
		db  *sql.DB
		err error
	)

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

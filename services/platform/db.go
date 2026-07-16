package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"log/slog"
)

func connectDB(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	slog.Info("connected to PostgreSQL")
	return db, nil
}

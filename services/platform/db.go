package main

import (
    "database/sql"
    "log/slog"
    _ "github.com/lib/pq"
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
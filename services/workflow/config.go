package main

import "os"

type Config struct {
    Port    string
    DBURL   string
    NATSURL string
}

func LoadConfig() Config {
    return Config{
        Port:    getEnv("PORT", "8080"),
        DBURL:   getEnv("DB_URL", ""),
        NATSURL: getEnv("NATS_URL", ""),
    }
}

func getEnv(key, fallback string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return fallback
}

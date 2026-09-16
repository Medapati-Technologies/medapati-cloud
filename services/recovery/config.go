package main

import "os"

type Config struct {
	Port    string
	DBURL   string
	NATSURL string
}

func LoadConfig() Config {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8008"
	}

	return Config{
		Port:    port,
		DBURL:   os.Getenv("DB_URL"),
		NATSURL: os.Getenv("NATS_URL"),
	}
}

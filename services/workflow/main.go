package main

import (
	"log"
	"net/http"
)

func main() {
	registerRoutes()

	log.Println("Workflow Service started on :8007")

	err := http.ListenAndServe(":8007", nil)
	if err != nil {
		log.Fatal(err)
	}
}

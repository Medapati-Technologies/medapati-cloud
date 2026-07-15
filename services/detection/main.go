package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/medapati-cloud/medapati-cloud/services/detection/api"
)

func main() {
	router := api.NewRouter()

	port := ":8080"
	fmt.Printf("Detection service running on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, router))
}

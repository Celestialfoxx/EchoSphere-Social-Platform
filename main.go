package main

import (
	"around/backend"
	"around/constants"
	"around/handler"
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("started-service")
	backend.InitElasticsearchBackend()
	backend.InitGCSBackend()
	// Phase 1: make the listen port configurable for local and cloud deployment.
	port := constants.GetEnv("PORT", "8080")
	log.Fatal(http.ListenAndServe(":"+port, handler.InitRouter()))
}

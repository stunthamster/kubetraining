package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
	Time    string `json:"time"`
}

type DataResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Hostname  string    `json:"hostname"`
	Counter   int       `json:"counter"`
}

var requestCounter int

func healthHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Health check from %s", r.RemoteAddr)

	response := HealthResponse{
		Status:  "healthy",
		Service: "backend-api",
		Version: "1.0.0",
		Time:    time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	requestCounter++
	hostname, _ := os.Hostname()

	log.Printf("Data request #%d from %s", requestCounter, r.RemoteAddr)

	response := DataResponse{
		Message:   fmt.Sprintf("Hello from backend! This is request #%d", requestCounter),
		Timestamp: time.Now(),
		Hostname:  hostname,
		Counter:   requestCounter,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/data", dataHandler)

	log.Printf("Backend server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
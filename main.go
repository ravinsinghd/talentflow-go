package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gorilla/mux"
)

var es *elasticsearch.Client

func initES() {
	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("Error creating the client: %v", err)
	}

	// Check connection
	res, err := client.Info()
	if err != nil {
		log.Fatalf("Error getting response: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Fatalf("Error: %s", res.String())
	}

	es = client
	log.Println("Connected to Elasticsearch")
}

func main() {
	initES()

	r := mux.NewRouter()

	// Base Endpoints
	r.HandleFunc("/api/health", healthHandler).Methods("GET")

	// Candidate Endpoints
	r.HandleFunc("/api/candidates", createCandidateHandler).Methods("POST")
	r.HandleFunc("/api/candidates", listCandidatesHandler).Methods("GET")
	r.HandleFunc("/api/candidates/{id}", getCandidateHandler).Methods("GET")
	r.HandleFunc("/api/candidates/{id}", updateCandidateHandler).Methods("PUT")
	r.HandleFunc("/api/candidates/{id}", deleteCandidateHandler).Methods("DELETE")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "up", "database": "elasticsearch"})
}

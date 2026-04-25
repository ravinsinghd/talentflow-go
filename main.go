package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// Item represents a simple resource
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var items []Item

func main() {
	// Initialize dummy data
	items = append(items, Item{ID: "1", Name: "First Item"})
	items = append(items, Item{ID: "2", Name: "Second Item"})

	r := mux.NewRouter()

	// Endpoints
	r.HandleFunc("/api/health", healthHandler).Methods("GET")
	r.HandleFunc("/api/items", getItemsHandler).Methods("GET")

	port := ":8081"
	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(port, r))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "up"})
}

func getItemsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

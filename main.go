package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"talentflow-go/handlers"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

var es *elasticsearch.Client

func initES() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	esURL := os.Getenv("ELASTICSEARCH_URL")
	if esURL == "" {
		esURL = "https://localhost:9200"
	}

	username := os.Getenv("ELASTICSEARCH_USERNAME")
	password := os.Getenv("ELASTICSEARCH_PASSWORD")

	cfg := elasticsearch.Config{
		Addresses: []string{esURL},
		Username:  username,
		Password:  password,
	}

	// Handle HTTPS and CA Cert
	caCertPath := os.Getenv("ELASTICSEARCH_CA_CERT_PATH")
	if caCertPath != "" {
		caCert, err := os.ReadFile(caCertPath)
		if err != nil {
			log.Fatalf("Error reading CA cert from %s: %v", caCertPath, err)
		}
		caCertPool := x509.NewCertPool()
		caCertPool.AppendCertsFromPEM(caCert)
		cfg.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs: caCertPool,
			},
		}
	} else if len(esURL) > 5 && esURL[:5] == "https" {
		cfg.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		}
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("Error creating the client: %v", err)
	}

	// Check connection
	res, err := client.Info()
	if err != nil {
		log.Fatalf("Error getting response from %s: %v", esURL, err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Fatalf("Error: %s", res.String())
	}

	es = client
	log.Printf("Connected to Elasticsearch at %s", esURL)
}

func main() {
	initES()

	h := handlers.NewHandler(es)
	r := mux.NewRouter()

	// Base Endpoints
	r.HandleFunc("/api/health", healthHandler).Methods("GET")

	// Candidate Endpoints
	r.HandleFunc("/api/candidates", h.CreateCandidateHandler).Methods("POST")
	r.HandleFunc("/api/candidates", h.ListCandidatesHandler).Methods("GET")
	r.HandleFunc("/api/candidates/{id}", h.GetCandidateHandler).Methods("GET")
	r.HandleFunc("/api/candidates/{id}", h.UpdateCandidateHandler).Methods("PUT")
	r.HandleFunc("/api/candidates/{id}", h.DeleteCandidateHandler).Methods("DELETE")

	// Resume Endpoints
	r.HandleFunc("/api/resumes/upload", h.UploadResumeHandler).Methods("POST")
	r.HandleFunc("/api/resumes/process", h.ProcessResumeHandler).Methods("POST")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":   "up",
		"database": "elasticsearch",
		"url":      os.Getenv("ELASTICSEARCH_URL"),
	})
}

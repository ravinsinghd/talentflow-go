package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/gorilla/mux"
)

// Candidate represents a person applying for a job
type Candidate struct {
	ID          string    `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"`
	Email       string    `json:"email,omitempty"`
	Skills      []string  `json:"skills,omitempty"`
	Experience  int       `json:"experience,omitempty"`
	ResumeText  string    `json:"resume_text,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

// CreateCandidateHandler handles POST requests to /api/candidates
func (h *Handler) CreateCandidateHandler(w http.ResponseWriter, r *http.Request) {
	var candidate Candidate
	if err := json.NewDecoder(r.Body).Decode(&candidate); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	candidate.CreatedAt = time.Now()
	
	// Convert candidate to JSON
	data, err := json.Marshal(candidate)
	if err != nil {
		http.Error(w, "Error marshaling data", http.StatusInternalServerError)
		return
	}

	// Index request
	req := esapi.IndexRequest{
		Index: "candidates",
		Body:  bytes.NewReader(data),
		Refresh: "true",
	}

	res, err := req.Do(context.Background(), h.es)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error indexing document: %v", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		http.Error(w, fmt.Sprintf("Error response from ES: %s", res.String()), http.StatusInternalServerError)
		return
	}

	var resData map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&resData); err != nil {
		http.Error(w, "Error decoding ES response", http.StatusInternalServerError)
		return
	}

	candidate.ID = resData["_id"].(string)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(candidate)
}

// GetCandidateHandler handles GET requests to /api/candidates/{id}
func (h *Handler) GetCandidateHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	req := esapi.GetRequest{
		Index:      "candidates",
		DocumentID: id,
	}

	res, err := req.Do(context.Background(), h.es)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting document: %v", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		if res.StatusCode == http.StatusNotFound {
			http.Error(w, "Candidate not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Error response from ES: %s", res.String()), http.StatusInternalServerError)
		}
		return
	}

	var resData map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&resData); err != nil {
		http.Error(w, "Error decoding ES response", http.StatusInternalServerError)
		return
	}

	source := resData["_source"]
	candidateJSON, _ := json.Marshal(source)
	var candidate Candidate
	json.Unmarshal(candidateJSON, &candidate)
	candidate.ID = id

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(candidate)
}

// UpdateCandidateHandler handles PUT requests to /api/candidates/{id}
func (h *Handler) UpdateCandidateHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var candidate Candidate
	if err := json.NewDecoder(r.Body).Decode(&candidate); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(map[string]interface{}{"doc": candidate})
	if err != nil {
		http.Error(w, "Error marshaling data", http.StatusInternalServerError)
		return
	}

	req := esapi.UpdateRequest{
		Index:      "candidates",
		DocumentID: id,
		Body:       bytes.NewReader(data),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), h.es)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error updating document: %v", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		http.Error(w, fmt.Sprintf("Error response from ES: %s", res.String()), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteCandidateHandler handles DELETE requests to /api/candidates/{id}
func (h *Handler) DeleteCandidateHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	req := esapi.DeleteRequest{
		Index:      "candidates",
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), h.es)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error deleting document: %v", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		if res.StatusCode == http.StatusNotFound {
			http.Error(w, "Candidate not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Error response from ES: %s", res.String()), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListCandidatesHandler handles GET requests to /api/candidates
func (h *Handler) ListCandidatesHandler(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
	}
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		http.Error(w, "Error encoding query", http.StatusInternalServerError)
		return
	}

	res, err := h.es.Search(
		h.es.Search.WithContext(context.Background()),
		h.es.Search.WithIndex("candidates"),
		h.es.Search.WithBody(&buf),
		h.es.Search.WithTrackTotalHits(true),
		h.es.Search.WithPretty(),
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error searching documents: %v", err), http.StatusInternalServerError)
		return
	}
	defer res.Body.Close()

	if res.IsError() {
		http.Error(w, fmt.Sprintf("Error response from ES: %s", res.String()), http.StatusInternalServerError)
		return
	}

	var resData map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&resData); err != nil {
		http.Error(w, "Error decoding ES response", http.StatusInternalServerError)
		return
	}

	candidates := []Candidate{}
	if hits, ok := resData["hits"].(map[string]interface{})["hits"].([]interface{}); ok {
		for _, hit := range hits {
			item := hit.(map[string]interface{})
			source := item["_source"]
			candidateJSON, _ := json.Marshal(source)
			var candidate Candidate
			json.Unmarshal(candidateJSON, &candidate)
			candidate.ID = item["_id"].(string)
			candidates = append(candidates, candidate)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(candidates)
}

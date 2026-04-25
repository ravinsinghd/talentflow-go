package handlers

import (
	"github.com/elastic/go-elasticsearch/v8"
)

// Handler holds dependencies for the API handlers
type Handler struct {
	es *elasticsearch.Client
}

// NewHandler creates a new Handler with the given Elasticsearch client
func NewHandler(es *elasticsearch.Client) *Handler {
	return &Handler{
		es: es,
	}
}

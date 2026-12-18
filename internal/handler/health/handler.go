// Package health implements service health check handlers.
package health

import (
	"encoding/json"
	"net/http"
)

// Handler serves lightweight service health endpoints.
type Handler struct{}

// NewHandler creates a health check handler.
func NewHandler() *Handler {
	return &Handler{}
}

// Ping confirms that the HTTP server is responding.
func (h *Handler) Ping(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "pong"}); err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
	}
}

// Package router configures the HTTP routes exposed by the service.
package router

import (
	"net/http"

	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
)

// New creates the service HTTP router.
func New(healthHandler *health.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", healthHandler.Ping)
	return mux
}

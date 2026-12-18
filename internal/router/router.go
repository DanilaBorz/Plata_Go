// Package router configures HTTP routes and middleware.
package router

import (
	"net/http"

	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
	"github.com/DanilaBorz/Plata_Go/pkg/observability"
	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(healthHandler *health.Handler, log logger.Logger) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer, observability.GetLogMiddleware(log))
	router.Get("/ping", healthHandler.Ping)
	router.Head("/healthcheck", healthHandler.HealthCheck)
	return router
}

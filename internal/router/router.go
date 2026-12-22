// Package router configures HTTP routes and middleware.
package router

import (
	"net/http"

	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
	quotehandler "github.com/DanilaBorz/Plata_Go/internal/handler/quote"
	"github.com/DanilaBorz/Plata_Go/pkg/observability"
	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(quoteHandler *quotehandler.Handler, healthHandler *health.Handler, log logger.Logger) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer, observability.GetLogMiddleware(log))
	limiter := newClientRateLimiter(rateLimitMaxClients)
	router.Route("/v1", func(router chi.Router) {
		router.Use(limiter.middleware)
		router.Post("/quote-updates", quoteHandler.RequestUpdate)
		router.Get("/quote-updates/{update_id}", quoteHandler.GetUpdate)
		router.Get("/quotes/latest", quoteHandler.GetLatest)
	})
	router.Get("/ping", healthHandler.Ping)
	router.Head("/healthcheck", healthHandler.HealthCheck)
	return router
}

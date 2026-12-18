// Package health contains the service health check handler.
package health

import (
	"net/http"

	utils "github.com/DanilaBorz/Plata_Go/internal/handler"
	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

type Handler struct{ log logger.Logger }

func NewHandler(log logger.Logger) *Handler { return &Handler{log: log} }

func (h *Handler) Ping(w http.ResponseWriter, _ *http.Request) {
	if err := utils.WriteJSON(w, http.StatusOK, map[string]string{"message": "pong"}); err != nil {
		h.log.Error("failed to write response", "error", err)
	}
}

func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

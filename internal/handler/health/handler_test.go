package health_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

func TestHandlerPing(t *testing.T) {
	t.Parallel()

	handler := health.NewHandler(logger.NewNoop())
	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	response := httptest.NewRecorder()

	handler.Ping(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["message"] != "pong" {
		t.Fatalf("message = %q, want pong", body["message"])
	}
}

func TestHandlerHealthCheck(t *testing.T) {
	t.Parallel()

	handler := health.NewHandler(logger.NewNoop())
	response := httptest.NewRecorder()
	handler.HealthCheck(response, httptest.NewRequest(http.MethodHead, "/healthcheck", nil))
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

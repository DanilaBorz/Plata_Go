package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DanilaBorz/Plata_Go/internal/handler"
)

func TestWriteJSONEndsWithNewline(t *testing.T) {
	tests := []struct {
		name       string
		value      any
		wantStatus int
		wantBody   string
		wantError  bool
	}{
		{name: "success", value: map[string]string{"message": "pong"}, wantStatus: http.StatusOK, wantBody: "{\"message\":\"pong\"}\n"},
		{name: "marshal error", value: make(chan int), wantStatus: http.StatusInternalServerError, wantBody: "{\"error\":\"internal server error\"}\n", wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			err := handler.WriteJSON(response, http.StatusOK, test.value)
			if (err != nil) != test.wantError {
				t.Fatalf("error = %v, want error: %t", err, test.wantError)
			}
			if response.Code != test.wantStatus || response.Body.String() != test.wantBody {
				t.Fatalf("got status %d and body %q; want status %d and body %q", response.Code, response.Body.String(), test.wantStatus, test.wantBody)
			}
		})
	}
}

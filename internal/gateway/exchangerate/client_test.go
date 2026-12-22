package exchangerate_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DanilaBorz/Plata_Go/internal/domain"
	"github.com/DanilaBorz/Plata_Go/internal/gateway/exchangerate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientFetch(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "/v6/latest/EUR", request.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"success","base_code":"EUR","rates":{"USD":1.1,"MXN":21.75}}`))
	}))
	t.Cleanup(server.Close)

	client := exchangerate.NewClient(server.URL+"/v6", time.Second)

	quote, err := client.Fetch(context.Background(), domain.CurrencyPair{Base: domain.EUR, Quote: domain.MXN})
	require.NoError(t, err)
	assert.Equal(t, 21.75, quote.Price)
}

func TestClientFetchErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		body       string
	}{
		{
			name:       "provider returns non OK status",
			statusCode: http.StatusTooManyRequests,
			body:       `{"error":"rate limit"}`,
		},
		{
			name:       "provider returns malformed JSON",
			statusCode: http.StatusOK,
			body:       `{bad json`,
		},
		{
			name:       "provider returns unexpected base",
			statusCode: http.StatusOK,
			body:       `{"result":"success","base_code":"USD","rates":{"MXN":21.75}}`,
		},
		{
			name:       "provider returns invalid rate",
			statusCode: http.StatusOK,
			body:       `{"result":"success","base_code":"EUR","rates":{"MXN":0}}`,
		},
		{
			name:       "provider returns an error in a successful HTTP response",
			statusCode: http.StatusOK,
			body:       `{"result":"error","error-type":"unsupported-code"}`,
		},
		{
			name:       "provider omits requested currency",
			statusCode: http.StatusOK,
			body:       `{"result":"success","base_code":"EUR","rates":{"USD":1.1}}`,
		},
		{
			name:       "provider omits result status",
			statusCode: http.StatusOK,
			body:       `{"base_code":"EUR","rates":{"MXN":21.75}}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.statusCode)
				_, _ = w.Write([]byte(test.body))
			}))
			t.Cleanup(server.Close)

			client := exchangerate.NewClient(server.URL, time.Second)

			_, err := client.Fetch(context.Background(), domain.CurrencyPair{Base: domain.EUR, Quote: domain.MXN})
			require.Error(t, err)
		})
	}
}

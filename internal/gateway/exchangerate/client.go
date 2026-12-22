// Package exchangerate implements the ExchangeRate-API gateway.
package exchangerate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/DanilaBorz/Plata_Go/internal/domain"
	"github.com/shopspring/decimal"
)

const maximumResponseSize = 1 << 20

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 20
	transport.MaxIdleConnsPerHost = 10
	transport.IdleConnTimeout = 90 * time.Second

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
	}
}

func (c *Client) Fetch(ctx context.Context, pair domain.CurrencyPair) (domain.Quote, error) {
	requestURL, err := url.JoinPath(c.baseURL, "latest", string(pair.Base))
	if err != nil {
		return domain.Quote{}, fmt.Errorf("build quote provider URL: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return domain.Quote{}, fmt.Errorf("build quote provider request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "plata-go-currency-quotes/1.0")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return domain.Quote{}, fmt.Errorf("request quote provider: %w", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maximumResponseSize))
		return domain.Quote{}, fmt.Errorf("quote provider returned HTTP %d", response.StatusCode)
	}

	var payload struct {
		Result    string                 `json:"result"`
		ErrorType string                 `json:"error-type"`
		BaseCode  string                 `json:"base_code"`
		Rates     map[string]json.Number `json:"rates"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, maximumResponseSize))
	if err := decoder.Decode(&payload); err != nil {
		return domain.Quote{}, fmt.Errorf("decode quote provider response: %w", err)
	}

	if payload.Result != "success" {
		return domain.Quote{}, fmt.Errorf("exchange API returned result %q: %s", payload.Result, payload.ErrorType)
	}
	if payload.BaseCode != string(pair.Base) {
		return domain.Quote{}, fmt.Errorf("exchange API returned unexpected base currency %q", payload.BaseCode)
	}
	rawRate, ok := payload.Rates[string(pair.Quote)]
	if !ok {
		return domain.Quote{}, fmt.Errorf("exchange API returned missing or invalid rate for %s", pair.Quote)
	}
	rate, err := decimal.NewFromString(rawRate.String())
	if err != nil || rate.Sign() <= 0 {
		return domain.Quote{}, fmt.Errorf("exchange API returned invalid rate for %s", pair.Quote)
	}
	// Match PostgreSQL NUMERIC(24,12), which rounds to twelve decimal places.
	rate = rate.Round(12)
	if rate.Sign() <= 0 || rate.GreaterThanOrEqual(decimal.New(1, 12)) {
		return domain.Quote{}, fmt.Errorf("exchange API returned rate outside supported precision for %s", pair.Quote)
	}

	return domain.Quote{Price: rate}, nil
}

package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DanilaBorz/Plata_Go/internal/domain"
	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
	quotehandler "github.com/DanilaBorz/Plata_Go/internal/handler/quote"
	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

func TestRateLimiterRefillsTokensAndSeparatesClients(t *testing.T) {
	limiter := newClientRateLimiter(10)
	ip := netip.MustParseAddr("192.0.2.1")
	otherIP := netip.MustParseAddr("192.0.2.2")
	now := time.Unix(1_000, 0)

	for i := 0; i < rateLimitBurst; i++ {
		if wait, full := limiter.allow(ip, now); wait != 0 || full {
			t.Fatalf("request %d rejected: wait %v, full %t", i+1, wait, full)
		}
	}
	if wait, full := limiter.allow(ip, now); wait != time.Second || full {
		t.Fatalf("exhausted bucket: wait = %v, full = %t", wait, full)
	}
	if wait, full := limiter.allow(otherIP, now); wait != 0 || full {
		t.Fatalf("other client rejected: wait = %v, full = %t", wait, full)
	}
	if wait, full := limiter.allow(ip, now.Add(time.Second)); wait != 0 || full {
		t.Fatalf("refilled token rejected: wait = %v, full = %t", wait, full)
	}
}

func TestRateLimiterBoundsAndCleansClientTable(t *testing.T) {
	limiter := newClientRateLimiter(1)
	first := netip.MustParseAddr("192.0.2.1")
	second := netip.MustParseAddr("192.0.2.2")
	now := time.Unix(1_000, 0)

	if _, full := limiter.allow(first, now); full {
		t.Fatal("first client rejected")
	}
	if _, full := limiter.allow(second, now); !full {
		t.Fatal("expected full client table")
	}
	if wait, full := limiter.allow(second, now.Add(rateLimitIdleTimeout+rateLimitCleanup)); wait != 0 || full {
		t.Fatalf("expired client was not removed: wait = %v, full = %t", wait, full)
	}
	if len(limiter.clients) != 1 {
		t.Fatalf("client count = %d, want 1", len(limiter.clients))
	}
}

func TestRateLimitMiddlewareConcurrentRequests(t *testing.T) {
	limiter := newClientRateLimiter(10)
	ip := netip.MustParseAddr("192.0.2.1")
	now := time.Unix(1_000, 0)
	var accepted atomic.Int32
	var rejected atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wait, full := limiter.allow(ip, now)
			switch {
			case wait == 0 && !full:
				accepted.Add(1)
			case wait > 0 && !full:
				rejected.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != rateLimitBurst || rejected.Load() != 100-rateLimitBurst {
		t.Fatalf("accepted = %d, rejected = %d", accepted.Load(), rejected.Load())
	}
}

type testQuoteService struct{}

func (testQuoteService) RequestUpdate(context.Context, string, string) (domain.QuoteUpdate, bool, error) {
	return domain.QuoteUpdate{}, false, domain.ErrNotFound
}

func (testQuoteService) GetUpdate(context.Context, string) (domain.QuoteUpdate, error) {
	return domain.QuoteUpdate{}, domain.ErrNotFound
}

func (testQuoteService) GetLatest(context.Context, string) (domain.QuoteUpdate, error) {
	return domain.QuoteUpdate{}, domain.ErrNotFound
}

func TestRouterLimitsAPIOnlyAndIgnoresForwardedFor(t *testing.T) {
	log := logger.NewNoop()
	handler := NewRouter(quotehandler.NewHandler(testQuoteService{}, log), health.NewHandler(log), log)
	request := func(path, remote, forwardedFor string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = remote
		req.Header.Set("X-Forwarded-For", forwardedFor)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}
	for i := 0; i < rateLimitBurst; i++ {
		response := request("/v1/quotes/latest?pair=EUR/MXN", "192.0.2.1:1234", "198.51.100.1")
		if response.Code != http.StatusNotFound {
			t.Fatalf("request %d: status = %d", i+1, response.Code)
		}
	}
	response := request("/v1/quotes/latest?pair=EUR/MXN", "192.0.2.1:5678", "198.51.100.2")
	if response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") != "1" {
		t.Fatalf("status = %d, Retry-After = %q", response.Code, response.Header().Get("Retry-After"))
	}
	var body map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body["error"] != "rate limit exceeded" {
		t.Fatalf("unexpected response: %s (error: %v)", response.Body.String(), err)
	}
	if response := request("/ping", "192.0.2.1:1234", ""); response.Code != http.StatusOK {
		t.Fatalf("ping was rate limited: status = %d", response.Code)
	}
	if response := request("/v1/quotes/latest?pair=EUR/MXN", "192.0.2.2:1234", ""); response.Code != http.StatusNotFound {
		t.Fatalf("other client: status = %d", response.Code)
	}
}

func TestRateLimitMiddlewareRejectsInvalidAddressAndFullTable(t *testing.T) {
	limiter := newClientRateLimiter(1)
	handler := limiter.middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, test := range []struct {
		address string
		status  int
	}{
		{address: "invalid", status: http.StatusBadRequest},
		{address: "192.0.2.1:1234", status: http.StatusNoContent},
		{address: "192.0.2.2:1234", status: http.StatusServiceUnavailable},
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = test.address
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("address %q: status = %d, want %d", test.address, response.Code, test.status)
		}
		if test.status == http.StatusServiceUnavailable && response.Header().Get("Retry-After") != "60" {
			t.Fatalf("capacity response Retry-After = %q", response.Header().Get("Retry-After"))
		}
	}
}

package app

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

type testServer struct {
	started         chan struct{}
	shutdownStarted chan struct{}
	shutdownRelease chan struct{}
	serveStopped    chan struct{}
	releaseOnce     sync.Once
}

func newTestServer() *testServer {
	return &testServer{
		started:         make(chan struct{}),
		shutdownStarted: make(chan struct{}),
		shutdownRelease: make(chan struct{}),
		serveStopped:    make(chan struct{}),
	}
}

func (s *testServer) ListenAndServe() error {
	close(s.started)
	<-s.serveStopped
	return http.ErrServerClosed
}

func (s *testServer) Shutdown(ctx context.Context) error {
	close(s.serveStopped)
	close(s.shutdownStarted)
	select {
	case <-s.shutdownRelease:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *testServer) release() {
	s.releaseOnce.Do(func() { close(s.shutdownRelease) })
}

type testWorker struct {
	started chan struct{}
	stopped chan struct{}
}

func (w *testWorker) Run(ctx context.Context) {
	close(w.started)
	<-ctx.Done()
	close(w.stopped)
}

func awaitSignal(t *testing.T, signal <-chan struct{}, name string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", name)
	}
}

func TestRunShutsDownHTTPBeforeStoppingWorkers(t *testing.T) {
	server := newTestServer()
	worker := &testWorker{started: make(chan struct{}), stopped: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	t.Cleanup(server.release)

	application := &App{server: server, shutdownTimeout: 3 * time.Second, logger: logger.NewNoop(), workers: []workerRunner{worker}}
	result := make(chan error, 1)
	go func() { result <- application.Run(ctx) }()

	awaitSignal(t, server.started, "HTTP server start")
	awaitSignal(t, worker.started, "worker start")
	cancel()
	awaitSignal(t, server.shutdownStarted, "HTTP shutdown")

	select {
	case <-worker.stopped:
		t.Fatal("worker stopped before HTTP shutdown completed")
	default:
	}

	server.release()
	awaitSignal(t, worker.stopped, "worker shutdown")
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("run application: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("application did not stop")
	}
}

func TestRunStopsWorkersWhenHTTPShutdownTimesOut(t *testing.T) {
	server := newTestServer()
	worker := &testWorker{started: make(chan struct{}), stopped: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	t.Cleanup(server.release)

	application := &App{server: server, shutdownTimeout: 50 * time.Millisecond, logger: logger.NewNoop(), workers: []workerRunner{worker}}
	result := make(chan error, 1)
	go func() { result <- application.Run(ctx) }()

	awaitSignal(t, server.started, "HTTP server start")
	awaitSignal(t, worker.started, "worker start")
	cancel()
	awaitSignal(t, server.shutdownStarted, "HTTP shutdown")
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want shutdown timeout", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("application did not stop")
	}
	awaitSignal(t, worker.stopped, "worker cancellation after HTTP timeout")
}

func TestRunRejectsNilHTTPServer(t *testing.T) {
	application := New(nil, time.Second, logger.NewNoop())
	if err := application.Run(context.Background()); err == nil {
		t.Fatal("expected an error for a nil HTTP server")
	}
}

// Package app manages service lifecycle and graceful shutdown.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

type workerRunner interface {
	Run(ctx context.Context)
}

type httpServer interface {
	ListenAndServe() error
	Shutdown(ctx context.Context) error
}

type App struct {
	server          httpServer
	serverAddr      string
	shutdownTimeout time.Duration
	logger          logger.Logger
	workers         []workerRunner
}

func New(
	server *http.Server,
	shutdownTimeout time.Duration,
	logger logger.Logger,
	workers ...workerRunner,
) *App {
	application := &App{
		shutdownTimeout: shutdownTimeout,
		logger:          logger,
		workers:         workers,
	}
	if server != nil {
		application.server = server
		application.serverAddr = server.Addr
	}
	return application
}

func (a *App) Run(ctx context.Context) error {
	if a.server == nil {
		return errors.New("HTTP server is not initialized")
	}

	workerContext, stopWorkers := context.WithCancel(context.WithoutCancel(ctx))
	defer stopWorkers()
	var wg sync.WaitGroup
	wg.Add(len(a.workers))
	for _, backgroundWorker := range a.workers {
		go func() {
			defer wg.Done()
			backgroundWorker.Run(workerContext)
		}()
	}

	serverError := make(chan error, 1)
	go func() {
		a.logger.Info("HTTP server started", "address", a.serverAddr)
		serverError <- a.server.ListenAndServe()
	}()

	var runError error
	select {
	case <-ctx.Done():
	case err := <-serverError:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			runError = fmt.Errorf("serve HTTP: %w", err)
		}
	}

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), a.shutdownTimeout)
	defer cancelShutdown()

	if err := a.server.Shutdown(shutdownContext); err != nil && runError == nil {
		runError = fmt.Errorf("shut down HTTP server: %w", err)
	}

	stopWorkers()
	workerDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(workerDone)
	}()
	select {
	case <-workerDone:
	case <-shutdownContext.Done():
		if runError == nil {
			runError = errors.New("workers did not stop before shutdown timeout")
		}
	}

	a.logger.Info("service stopped")
	return runError
}

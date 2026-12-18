// Package app manages service lifecycle and graceful shutdown.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

type App struct {
	server          *http.Server
	shutdownTimeout time.Duration
	logger          logger.Logger
}

func New(server *http.Server, shutdownTimeout time.Duration, log logger.Logger) *App {
	return &App{server: server, shutdownTimeout: shutdownTimeout, logger: log}
}

func (a *App) Run(ctx context.Context) error {
	if a.server == nil {
		return errors.New("HTTP server is not initialized")
	}
	errs := make(chan error, 1)
	go func() {
		a.logger.Info("HTTP server started", "address", a.server.Addr)
		errs <- a.server.ListenAndServe()
	}()
	var runErr error
	select {
	case <-ctx.Done():
	case err := <-errs:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			runErr = fmt.Errorf("serve HTTP: %w", err)
		}
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
	defer cancel()
	if err := a.server.Shutdown(shutdownCtx); err != nil && runErr == nil {
		runErr = fmt.Errorf("shut down HTTP server: %w", err)
	}
	a.logger.Info("service stopped")
	return runErr
}

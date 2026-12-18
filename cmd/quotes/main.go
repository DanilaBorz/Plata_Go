package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/DanilaBorz/Plata_Go/internal/app"
	"github.com/DanilaBorz/Plata_Go/internal/config"
	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
	"github.com/DanilaBorz/Plata_Go/internal/router"
	"github.com/DanilaBorz/Plata_Go/internal/server"
	"github.com/DanilaBorz/Plata_Go/pkg/observability/logger"
)

func main() {
	log := logger.NewSlog(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg, err := config.Load()
	if err != nil {
		log.Error("load configuration", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler := router.NewRouter(health.NewHandler(log), log)
	if err := app.New(server.New(cfg.HTTP, handler), cfg.HTTP.ShutdownTimeout, log).Run(ctx); err != nil {
		log.Error("service terminated", "error", err)
		os.Exit(1)
	}
}

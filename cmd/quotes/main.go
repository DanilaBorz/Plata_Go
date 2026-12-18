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
	quotehandler "github.com/DanilaBorz/Plata_Go/internal/handler/quote"
	quoterepository "github.com/DanilaBorz/Plata_Go/internal/repository/quote"
	"github.com/DanilaBorz/Plata_Go/internal/router"
	"github.com/DanilaBorz/Plata_Go/internal/server"
	quoteservice "github.com/DanilaBorz/Plata_Go/internal/service/quote"
	"github.com/DanilaBorz/Plata_Go/pkg/db"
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

	databasePool, err := db.NewPostgresPool(ctx, cfg.Database.URL, log)
	if err != nil {
		log.Error("connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer databasePool.Close()

	quoteRepository := quoterepository.NewRepository(databasePool)
	quoteHandler := quotehandler.NewHandler(quoteservice.NewService(quoteRepository), log)
	handler := router.NewRouter(quoteHandler, health.NewHandler(log), log)
	if err := app.New(server.New(cfg.HTTP, handler), cfg.HTTP.ShutdownTimeout, log).Run(ctx); err != nil {
		log.Error("service terminated", "error", err)
		os.Exit(1)
	}
}

package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/DanilaBorz/Plata_Go/internal/handler/health"
	"github.com/DanilaBorz/Plata_Go/internal/router"
)

func main() {
	handler := router.New(health.NewHandler())
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	log.Printf("HTTP server is listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve HTTP: %v", err)
	}
}

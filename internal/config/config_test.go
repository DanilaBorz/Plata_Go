package config_test

import (
	"testing"
	"time"

	"github.com/DanilaBorz/Plata_Go/internal/config"
)

func TestLoad(t *testing.T) {
	setValidEnv(t)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.HTTP.Port != "8080" || cfg.HTTP.ReadTimeout != 2*time.Second {
		t.Fatalf("unexpected HTTP config: %+v", cfg.HTTP)
	}
	if cfg.Database.URL != "postgres://quotes:quotes@localhost:5432/testdb?sslmode=disable" {
		t.Fatalf("database URL = %q", cfg.Database.URL)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	setValidEnv(t)
	t.Setenv("HTTP_PORT", "70000")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error")
	}
}

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("HTTP_PORT", "8080")
	t.Setenv("HTTP_READ_TIMEOUT", "2s")
	t.Setenv("HTTP_WRITE_TIMEOUT", "3s")
	t.Setenv("HTTP_IDLE_TIMEOUT", "30s")
	t.Setenv("SHUTDOWN_TIMEOUT", "5s")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("POSTGRES_USER", "quotes")
	t.Setenv("POSTGRES_PASSWORD", "quotes")
	t.Setenv("POSTGRES_DB", "testdb")
	t.Setenv("POSTGRES_SSLMODE", "disable")
}

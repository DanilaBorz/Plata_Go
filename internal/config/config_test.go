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
}

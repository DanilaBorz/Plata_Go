// Package config loads and validates application configuration.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTP     HTTP
	Database Database
}

type HTTP struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type Database struct{ URL string }

func Load() (*Config, error) {
	port, err := portEnv("HTTP_PORT")
	if err != nil {
		return nil, err
	}
	readTimeout, err := durationEnv("HTTP_READ_TIMEOUT")
	if err != nil {
		return nil, err
	}
	writeTimeout, err := durationEnv("HTTP_WRITE_TIMEOUT")
	if err != nil {
		return nil, err
	}
	idleTimeout, err := durationEnv("HTTP_IDLE_TIMEOUT")
	if err != nil {
		return nil, err
	}
	shutdownTimeout, err := durationEnv("SHUTDOWN_TIMEOUT")
	if err != nil {
		return nil, err
	}

	database, err := loadDatabase()
	if err != nil {
		return nil, err
	}
	return &Config{HTTP: HTTP{
		Port:            port,
		ReadTimeout:     readTimeout,
		WriteTimeout:    writeTimeout,
		IdleTimeout:     idleTimeout,
		ShutdownTimeout: shutdownTimeout,
	}, Database: database}, nil
}

func loadDatabase() (Database, error) {
	host, err := stringEnv("POSTGRES_HOST")
	if err != nil {
		return Database{}, err
	}
	port, err := portEnv("POSTGRES_PORT")
	if err != nil {
		return Database{}, err
	}
	user, err := stringEnv("POSTGRES_USER")
	if err != nil {
		return Database{}, err
	}
	password, err := stringEnv("POSTGRES_PASSWORD")
	if err != nil {
		return Database{}, err
	}
	databaseName, err := stringEnv("POSTGRES_DB")
	if err != nil {
		return Database{}, err
	}
	sslMode, err := stringEnv("POSTGRES_SSLMODE")
	if err != nil {
		return Database{}, err
	}

	databaseURL := url.URL{Scheme: "postgres", User: url.UserPassword(user, password), Host: net.JoinHostPort(host, port), Path: databaseName}
	query := databaseURL.Query()
	query.Set("sslmode", sslMode)
	databaseURL.RawQuery = query.Encode()
	return Database{URL: databaseURL.String()}, nil
}

func stringEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func portEnv(name string) (string, error) {
	value, err := stringEnv(name)
	if err != nil {
		return "", err
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 || parsed > 65535 {
		return "", fmt.Errorf("%s must be between 1 and 65535", name)
	}
	return strconv.Itoa(parsed), nil
}

func durationEnv(name string) (time.Duration, error) {
	value, err := stringEnv(name)
	if err != nil {
		return 0, err
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", name)
	}
	return parsed, nil
}

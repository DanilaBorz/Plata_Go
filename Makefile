ifneq (,$(wildcard .env))
include .env
export $(shell sed 's/=.*//' .env)
endif

.PHONY: help fmt lint test test-unit test-integ cover cover-html cover-clean clean build up down down-vol
.DEFAULT_GOAL := fmt

COVER_PROFILE ?= coverage.out
GOLANGCI_LINT_VERSION := v2.13.1
GOLANGCI_LINT_DIR := $(CURDIR)/.cache/tools/golangci-lint/$(GOLANGCI_LINT_VERSION)
GOLANGCI_LINT := $(GOLANGCI_LINT_DIR)/golangci-lint

# Keep subprocesses on the same toolchain selected by go.mod.
GO_ROOT := $(shell go env GOROOT 2>/dev/null)
ifneq ($(GO_ROOT),)
export PATH := $(GO_ROOT)/bin:$(PATH)
endif

fmt:
	@printf 'Форматирование Go-кода...\n'
	@gofmt -w cmd internal pkg

$(GOLANGCI_LINT):
	@printf 'Установка golangci-lint %s в .cache...\n' '$(GOLANGCI_LINT_VERSION)'
	@mkdir -p "$(GOLANGCI_LINT_DIR)"
	@curl -fsSL https://golangci-lint.run/install.sh -o "$(GOLANGCI_LINT_DIR)/install.sh"
	@sh "$(GOLANGCI_LINT_DIR)/install.sh" -b "$(GOLANGCI_LINT_DIR)" "$(GOLANGCI_LINT_VERSION)"

lint: $(GOLANGCI_LINT)
	@printf 'Проверка линтером...\n'
	@"$(GOLANGCI_LINT)" run

test: test-unit test-integ

test-unit:
	@printf 'Запуск unit-тестов с race detector...\n'
	@go test -race -count=1 $(shell go list ./internal/... | grep -v '/internal/repository')

test-integ:
	@printf 'Запуск интеграционных тестов PostgreSQL...\n'
	@go test -count=1 -timeout=3m ./internal/repository/...

cover:
	@printf 'Запуск тестов и сбор покрытия...\n'
	@go test -race -coverpkg=./internal/... -coverprofile="$(COVER_PROFILE)" ./...
	@printf '\nПокрытие по функциям:\n'
	@go tool cover -func="$(COVER_PROFILE)"

cover-html: cover
	@printf '\nОткрытие HTML-отчёта покрытия...\n'
	@go tool cover -html="$(COVER_PROFILE)"

cover-clean:
	@rm -f -- "$(COVER_PROFILE)"
	@printf 'Файл покрытия удалён: %s\n' "$(COVER_PROFILE)"

clean: cover-clean
	@rm -f -- bin/quotes
	@printf 'Бинарник удалён: bin/quotes\n'

build:
	@printf 'Сборка приложения...\n'
	@mkdir -p bin
	@go build -trimpath -o bin/quotes ./cmd/quotes
	@printf 'Готово: bin/quotes\n'

up:
	@printf 'Запуск PostgreSQL...\n'
	@docker compose up -d --wait postgres
	@printf 'Применение миграций...\n'
	@goose up
	@printf 'Сборка и запуск приложения...\n'
	@docker compose up --build app

down:
	@printf 'Остановка окружения...\n'
	@docker compose down

down-vol:
	@printf 'Остановка окружения и удаление томов...\n'
	@docker compose down -v

help:
	@printf '%s\n' \
		'Доступные команды:' \
		'  make help         Показать эту справку' \
		'  make up           Запустить PostgreSQL, миграции и приложение' \
		'  make down         Остановить Docker Compose' \
		'  make down-vol     Остановить Compose и удалить тома базы данных' \
		'  make build        Собрать bin/quotes' \
		'  make fmt          Отформатировать Go-код' \
		'  make lint         Запустить линтер' \
		'  make test         Запустить unit- и интеграционные тесты' \
		'  make test-unit    Запустить unit-тесты с race detector' \
		'  make test-integ   Запустить интеграционные тесты PostgreSQL' \
		'  make cover        Собрать и показать отчёт покрытия' \
		'  make cover-html   Открыть HTML-отчёт покрытия' \
		'  make cover-clean  Удалить файл покрытия' \
		'  make clean        Удалить бинарник и файл покрытия'

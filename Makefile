.PHONY: fmt test build run

fmt:
	gofmt -w cmd internal

test:
	go test ./...

build:
	mkdir -p bin
	go build -trimpath -o bin/quotes ./cmd/quotes

run:
	go run ./cmd/quotes

.PHONY: run test build migrate seed fmt

run:
	go run ./cmd/api

test:
	go test ./...

build:
	go build ./...

migrate:
	go run ./cmd/migrate up

seed:
	go run ./cmd/seed

fmt:
	gofmt -w ./cmd ./internal

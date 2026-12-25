.PHONY: run build test test-integration migrate-up sqlc docker-up docker-down

ifneq (,$(wildcard ./.env))
include .env
export
endif

DATABASE_URL ?= postgres://gochat:gochat@localhost:5432/gochat?sslmode=disable
PATH := $(shell go env GOPATH)/bin:$(PATH)

run:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

build:
	mkdir -p bin
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-integration:
	go test -count=1 ./internal/ws -run Integration

migrate-up:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate

sqlc:
	sqlc generate

docker-up:
	docker compose up -d --wait postgres

docker-down:
	docker compose down

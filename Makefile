.PHONY: help run api worker build test tidy migrate-up migrate-down migrate-create docker-up docker-down lint

# Default target
help:
	@echo "Available targets:"
	@echo "  make run          - Run both API and Worker (development)"
	@echo "  make api          - Run only the API server"
	@echo "  make worker       - Run only the background worker"
	@echo "  make build        - Build API and Worker binaries"
	@echo "  make test         - Run tests"
	@echo "  make tidy         - go mod tidy"
	@echo "  make migrate-up   - Apply all pending migrations"
	@echo "  make migrate-down - Rollback the last migration"
	@echo "  make migrate-create name=xxx - Create a new migration"
	@echo "  make docker-up    - Start Postgres + Redis with Docker Compose"
	@echo "  make docker-down  - Stop Docker Compose services"
	@echo "  make lint         - Run golangci-lint"

# Load .env if it exists
ifneq (,$(wildcard .env))
    include .env
    export
endif

# ---------- Run ----------
run:
	@echo "Starting API + Worker..."
	@$(MAKE) -j2 api worker

api:
	go run ./cmd/api

worker:
	go run ./cmd/worker

# ---------- Build ----------
build:
	@mkdir -p bin
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	@echo "Binaries built in ./bin/"

# ---------- Test & Quality ----------
test:
	go test ./... -v -race -count=1

tidy:
	go mod tidy

lint:
	golangci-lint run

# ---------- Database Migrations ----------
# Requires: go install -tags 'postgres' github.com/golang-migrate/migrate/
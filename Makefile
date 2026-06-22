.PHONY: up down build logs restart clean deps tidy

## Start all services (build + run)
up:
	docker compose up --build

## Start in detached mode
up-d:
	docker compose up --build -d

## Stop all services
down:
	docker compose down

## Stop and remove volumes
down-clean:
	docker compose down -v

## View logs for all services
logs:
	docker compose logs -f

## View logs for a specific service: make logs-mcp
logs-%:
	docker compose logs -f $*

## Rebuild and restart a single service: make restart-agent
restart-%:
	docker compose up --build -d $*

## Run ingestion pipeline manually
ingest:
	docker compose run --rm ingestion

## Go module tidy
tidy:
	go mod tidy

## Build all Go binaries locally (not in Docker)
build:
	go build -o bin/mcp-server ./cmd/mcp-server
	go build -o bin/agent      ./cmd/agent
	go build -o bin/auth-server ./cmd/auth-server
	go build -o bin/backend    ./cmd/backend
	go build -o bin/ingestion  ./cmd/ingestion

## Install React dependencies
frontend-install:
	cd frontend && npm install

## Run React dev server
frontend-dev:
	cd frontend && npm run dev

## Clean build artifacts
clean:
	rm -rf bin/ frontend/dist/ frontend/node_modules/

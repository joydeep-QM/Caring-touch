.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down migrate-create

# Variables
APP_NAME=caring-touch
API_BINARY=bin/api
WORKER_BINARY=bin/worker
DOCKER_COMPOSE=docker/docker-compose.yml

# Default target
help:
	@echo "Available commands:"
	@echo "  make build          - Build the application binaries"
	@echo "  make run-api        - Run the API server"
	@echo "  make run-worker     - Run the background worker"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make lint           - Run linter"
	@echo "  make fmt            - Format code"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make docker-up      - Start Docker services"
	@echo "  make docker-down    - Stop Docker services"
	@echo "  make docker-build   - Build Docker images"
	@echo "  make migrate-up     - Run database migrations up"
	@echo "  make migrate-down   - Run database migrations down"
	@echo "  make migrate-create - Create a new migration (name=migration_name)"
	@echo "  make deps           - Download dependencies"
	@echo "  make tidy           - Tidy dependencies"

# Build the application
build:
	@echo "Building API server..."
	@mkdir -p bin
	@go build -o $(API_BINARY) ./cmd/api
	@echo "Building background worker..."
	@go build -o $(WORKER_BINARY) ./cmd/worker
	@echo "Build complete!"

# Run the API server
run-api:
	@echo "Starting API server..."
	@go run ./cmd/api/main.go

# Run the background worker
run-worker:
	@echo "Starting background worker..."
	@go run ./cmd/worker/main.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete!"

# Docker commands
docker-up:
	@echo "Starting Docker services..."
	@docker-compose -f $(DOCKER_COMPOSE) up -d
	@echo "Docker services started!"

docker-down:
	@echo "Stopping Docker services..."
	@docker-compose -f $(DOCKER_COMPOSE) down
	@echo "Docker services stopped!"

docker-build:
	@echo "Building Docker images..."
	@docker-compose -f $(DOCKER_COMPOSE) build
	@echo "Docker images built!"

docker-logs:
	@docker-compose -f $(DOCKER_COMPOSE) logs -f

# Database migration commands (requires golang-migrate)
migrate-up:
	@echo "Running migrations up..."
	@migrate -path migrations -database "$(DATABASE_URL)" up
	@echo "Migrations complete!"

migrate-down:
	@echo "Running migrations down..."
	@migrate -path migrations -database "$(DATABASE_URL)" down
	@echo "Migrations rolled back!"

migrate-create:
	@echo "Creating migration: $(name)"
	@migrate create -ext sql -dir migrations -seq $(name)
	@echo "Migration files created!"

# Dependency management
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@echo "Dependencies downloaded!"

tidy:
	@echo "Tidying dependencies..."
	@go mod tidy
	@echo "Dependencies tidied!"

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	@cp .env.example .env
	@echo "Created .env file. Please update with your configuration."
	@make deps
	@make docker-up
	@echo "Development environment ready!"

# Database helpers
db-reset:
	@echo "Resetting database..."
	@make migrate-down
	@make migrate-up
	@echo "Database reset complete!"

# Install tools
install-tools:
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "Tools installed!"

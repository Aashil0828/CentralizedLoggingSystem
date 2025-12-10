.PHONY: help build run test clean docker-up docker-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building Log Server..."
	@go build -o bin/logserver cmd/server/main.go
	@echo "Build complete: bin/logserver"

run: ## Run the application
	@echo "Starting Log Server..."
	@go run cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	@go test ./internal/... -coverprofile=coverage.out -covermode=atomic
	@go tool cover -func=coverage.out | tail -1
	@echo "Coverage report saved to coverage.out"
	@echo "Run 'make coverage-html' to view HTML report"

coverage-html: ## Generate HTML coverage report
	@echo "Generating HTML coverage report..."
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report saved to coverage.html"

test-integration: ## Run integration tests (requires MongoDB)
	@echo "Running integration tests..."
	@INTEGRATION_TEST=true go test ./internal/storage -v

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean complete"

docker-up: ## Start MongoDB using Docker Compose
	@echo "Starting MongoDB..."
	@docker-compose up -d
	@echo "MongoDB started on localhost:27017"

docker-down: ## Stop MongoDB
	@echo "Stopping MongoDB..."
	@docker-compose down
	@echo "MongoDB stopped"

docker-logs: ## View MongoDB logs
	@docker-compose logs -f mongodb

install-deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed"

format: ## Format Go code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Code formatted"

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@golangci-lint run ./...

dev: docker-up ## Start development environment (MongoDB + Server)
	@echo "Waiting for MongoDB to be ready..."
	@sleep 3
	@make run

test-api: ## Run API test script
	@echo "Running API tests..."
	@./scripts/test_api.sh


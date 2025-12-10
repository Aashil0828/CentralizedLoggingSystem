# Makefile for LogClient Docker and Binary builds

.PHONY: help build-linux build-windows build-all docker-build-linux docker-build-windows docker-build-all docker-up docker-down docker-logs docker-restart clean test coverage

# Variables
LINUX_BINARY := bin/linux-log-client
WINDOWS_BINARY := bin/windows-log-client
LINUX_IMAGE := linux-log-client:latest
WINDOWS_IMAGE := windows-log-client:latest

# Default target
help:
	@echo "LogClient Build and Deployment Commands"
	@echo "========================================"
	@echo ""
	@echo "Binary Builds:"
	@echo "  make build-linux          - Build Linux log client binary"
	@echo "  make build-windows        - Build Windows log client binary"
	@echo "  make build-all            - Build both client binaries"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make docker-build-linux   - Build Linux client Docker image"
	@echo "  make docker-build-windows - Build Windows client Docker image"
	@echo "  make docker-build-all     - Build both Docker images"
	@echo "  make docker-up            - Start all containers with docker-compose"
	@echo "  make docker-down          - Stop all containers"
	@echo "  make docker-logs          - View container logs"
	@echo "  make docker-restart       - Restart all containers"
	@echo ""
	@echo "Testing:"
	@echo "  make test                 - Run all tests"
	@echo "  make coverage             - Run tests with coverage report"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean                - Remove binaries and build artifacts"
	@echo "  make docker-clean         - Remove Docker containers and images"
	@echo ""

# Binary builds
build-linux:
	@echo "Building Linux log client..."
	@mkdir -p bin
	go build -o $(LINUX_BINARY) ./cmd/linux-log-client
	@echo "✓ Linux client built: $(LINUX_BINARY)"

build-windows:
	@echo "Building Windows log client..."
	@mkdir -p bin
	go build -o $(WINDOWS_BINARY) ./cmd/windows-log-client
	@echo "✓ Windows client built: $(WINDOWS_BINARY)"

build-all: build-linux build-windows
	@echo "✓ All binaries built successfully"

# Docker builds
docker-build-linux:
	@echo "Building Linux log client Docker image..."
	docker build -f Dockerfile.linux -t $(LINUX_IMAGE) .
	@echo "✓ Linux Docker image built: $(LINUX_IMAGE)"

docker-build-windows:
	@echo "Building Windows log client Docker image..."
	docker build -f Dockerfile.windows -t $(WINDOWS_IMAGE) .
	@echo "✓ Windows Docker image built: $(WINDOWS_IMAGE)"

docker-build-all:
	@echo "Building all Docker images..."
	docker-compose build
	@echo "✓ All Docker images built successfully"

# Docker compose operations
docker-up:
	@echo "Starting all containers..."
	docker-compose up -d
	@echo "✓ Containers started. Use 'make docker-logs' to view logs"

docker-down:
	@echo "Stopping all containers..."
	docker-compose down
	@echo "✓ Containers stopped"

docker-logs:
	@echo "Viewing container logs (Ctrl+C to exit)..."
	docker-compose logs -f

docker-restart:
	@echo "Restarting all containers..."
	docker-compose restart
	@echo "✓ Containers restarted"

docker-ps:
	@echo "Container status:"
	docker-compose ps

# Testing
test:
	@echo "Running tests..."
	go test ./internal/... -v -timeout 3m

coverage:
	@echo "Running tests with coverage..."
	go test ./internal/... -cover
	@echo ""
	@echo "Generating detailed coverage report..."
	go test ./internal/... -coverprofile=coverage.out
	go tool cover -func=coverage.out
	@echo ""
	@echo "To view HTML coverage report, run:"
	@echo "  go tool cover -html=coverage.out"

# Cleanup
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out
	@echo "✓ Build artifacts removed"

docker-clean:
	@echo "Removing Docker containers and images..."
	docker-compose down -v
	docker rmi $(LINUX_IMAGE) $(WINDOWS_IMAGE) 2>/dev/null || true
	@echo "✓ Docker resources cleaned"

# Development helpers
run-linux: build-linux
	@echo "Running Linux log client..."
	./$(LINUX_BINARY) -config configs/linux-client-config.yaml

run-windows: build-windows
	@echo "Running Windows log client..."
	./$(WINDOWS_BINARY) -config configs/windows-client-config.yaml

# Install dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✓ Dependencies installed"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Code formatted"

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	golangci-lint run ./...
	@echo "✓ Linting complete"

# Full build and test
all: deps fmt build-all test
	@echo "✓ Full build and test complete"


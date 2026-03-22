.PHONY: all build test clean docker docker-build docker-run install lint fmt

# Variables
BINARY_NAME=sd-go
GO=go
GOFLAGS=-v
BUILD_DIR=./build
EXAMPLES_DIR=./examples

# Default target
all: build

# Build all examples
build:
	@echo "Building examples..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/simple $(EXAMPLES_DIR)/simple
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/img2img $(EXAMPLES_DIR)/img2img
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/upscale $(EXAMPLES_DIR)/upscale

# Run tests
test:
	@echo "Running tests..."
	$(GO) test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	$(GO) clean

# Install dependencies
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping..."; \
	fi

# Docker targets
docker-build:
	@echo "Building Docker image..."
	docker build -t sd-go:latest .

docker-build-dev:
	@echo "Building development Docker image..."
	docker build -f Dockerfile.dev -t sd-go:dev .

docker-run:
	@echo "Running Docker container..."
	docker run --rm -it \
		-v $(PWD)/models:/workspace/models:ro \
		-v $(PWD)/output:/workspace/output \
		sd-go:latest

docker-run-dev:
	@echo "Running development Docker container..."
	docker run --rm -it \
		-v $(PWD):/app \
		-v $(PWD)/models:/workspace/models:ro \
		-v $(PWD)/output:/workspace/output \
		sd-go:dev

# Docker Compose targets
docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping services..."
	docker-compose down

docker-logs:
	@echo "Showing logs..."
	docker-compose logs -f

# Multi-platform Docker build (requires buildx)
docker-buildx:
	@echo "Building multi-platform Docker images..."
	docker buildx build \
		--platform linux/amd64,linux/arm64 \
		-t sd-go:latest \
		--push .

# Development helpers
dev:
	@echo "Starting development server with hot reload..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "Installing air..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# Generate mocks (if needed)
mocks:
	@echo "Generating mocks..."
	@if command -v mockgen >/dev/null 2>&1; then \
		go generate ./...; \
	else \
		echo "mockgen not installed, skipping..."; \
	fi

# Benchmark
bench:
	@echo "Running benchmarks..."
	$(GO) test -bench=. -benchmem ./...

# Help
help:
	@echo "Available targets:"
	@echo "  all              - Build all examples (default)"
	@echo "  build            - Build all examples"
	@echo "  test             - Run tests"
	@echo "  test-coverage    - Run tests with coverage report"
	@echo "  clean            - Clean build artifacts"
	@echo "  deps             - Download and tidy dependencies"
	@echo "  fmt              - Format code"
	@echo "  lint             - Run linter"
	@echo "  docker-build     - Build Docker image"
	@echo "  docker-build-dev - Build development Docker image"
	@echo "  docker-run       - Run Docker container"
	@echo "  docker-run-dev   - Run development Docker container"
	@echo "  docker-up        - Start services with Docker Compose"
	@echo "  docker-down      - Stop Docker Compose services"
	@echo "  docker-logs      - Show Docker Compose logs"
	@echo "  docker-buildx    - Build multi-platform Docker images"
	@echo "  dev              - Start development server with hot reload"
	@echo "  mocks            - Generate mocks"
	@echo "  bench            - Run benchmarks"
	@echo "  help             - Show this help message"

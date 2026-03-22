.PHONY: all build test clean docker docker-cpu install deps

GO ?= go
GOFLAGS ?= -v
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

all: deps build

deps:
	$(GO) mod download
	$(GO) mod tidy

build:
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o bin/sdgo-server ./cmd/server

build-all:
	GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/sdgo-server-darwin-amd64 ./cmd/server
	GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -o bin/sdgo-server-darwin-arm64 ./cmd/server
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/sdgo-server-linux-amd64 ./cmd/server
	GOOS=linux GOARCH=arm64 $(GO) build $(LDFLAGS) -o bin/sdgo-server-linux-arm64 ./cmd/server
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/sdgo-server-windows-amd64.exe ./cmd/server

test:
	$(GO) test -v -race -coverprofile=coverage.out ./...

test-coverage: test
	$(GO) tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

docker:
	docker build -t sdgo:latest -f Dockerfile .

docker-cpu:
	docker build -t sdgo:cpu -f Dockerfile.cpu .

docker-run:
	docker run -d -p 8080:8080 \
		-v $(PWD)/models:/app/models \
		-v $(PWD)/output:/app/output \
		-e SD_MODEL_PATH=/app/models/model.safetensors \
		--gpus all \
		sdgo:latest

docker-run-cpu:
	docker run -d -p 8081:8080 \
		-v $(PWD)/models:/app/models \
		-v $(PWD)/output:/app/output \
		-e SD_MODEL_PATH=/app/models/model.safetensors \
		sdgo:cpu

docker-compose-up:
	docker-compose up -d

docker-compose-down:
	docker-compose down

install:
	$(GO) install $(LDFLAGS) ./cmd/server

lint:
	golangci-lint run ./...

fmt:
	$(GO) fmt ./...
	gofmt -s -w .

vet:
	$(GO) vet ./...

check: fmt vet lint test

help:
	@echo "Available targets:"
	@echo "  all            - Download dependencies and build"
	@echo "  deps           - Download Go module dependencies"
	@echo "  build          - Build the server binary"
	@echo "  build-all      - Build binaries for all platforms"
	@echo "  test           - Run tests with coverage"
	@echo "  test-coverage  - Generate HTML coverage report"
	@echo "  clean          - Remove build artifacts"
	@echo "  docker         - Build Docker image (GPU)"
	@echo "  docker-cpu     - Build Docker image (CPU only)"
	@echo "  docker-run     - Run Docker container (GPU)"
	@echo "  docker-run-cpu - Run Docker container (CPU)"
	@echo "  install        - Install the server binary"
	@echo "  lint           - Run linter"
	@echo "  fmt            - Format code"
	@echo "  vet            - Run go vet"
	@echo "  check          - Run fmt, vet, lint, and test"

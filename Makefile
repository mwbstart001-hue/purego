.PHONY: all build clean test deps

# Go参数
GO := go
GO_BUILD := $(GO) build
GO_TEST := $(GO) test
GO_CLEAN := $(GO) clean
GO_VET := $(GO) vet
GO_FMT := $(GO) fmt

# 目标平台
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64

# 输出目录
OUTPUT_DIR := bin
DIST_DIR := dist

# 版本信息
VERSION := 0.1.0
BUILD_TIME := $(shell date +%Y%m%d%H%M%S)
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# 编译标志
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

all: deps build test

deps:
	@echo "==> Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy

build:
	@echo "==> Building for current platform..."
	mkdir -p $(OUTPUT_DIR)
	$(GO_BUILD) $(LDFLAGS) -o $(OUTPUT_DIR)/ ./...

build-all:
	@echo "==> Building for all platforms..."
	mkdir -p $(DIST_DIR)
	for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} \
		$(GO_BUILD) $(LDFLAGS) -o $(DIST_DIR)/sdcli_$${platform%/*}_$${platform#*/} ./examples/...; \
	done

test:
	@echo "==> Running tests..."
	$(GO_TEST) -v ./...

test-coverage:
	@echo "==> Running tests with coverage..."
	$(GO_TEST) -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

vet:
	@echo "==> Running vet..."
	$(GO_VET) ./...

fmt:
	@echo "==> Formatting code..."
	$(GO_FMT) ./...

clean:
	@echo "==> Cleaning up..."
	$(GO_CLEAN) ./...
	rm -rf $(OUTPUT_DIR) $(DIST_DIR) coverage.out coverage.html

lint:
	@echo "==> Running lint..."
	which golangci-lint > /dev/null 2>&1 || $(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./...

docker-build:
	@echo "==> Building Docker image..."
	docker build -t stable-diffusion-go:$(VERSION) .

docker-run:
	@echo "==> Running Docker container..."
	docker run -it --rm stable-diffusion-go:$(VERSION)

help:
	@echo "Available targets:"
	@echo "  all           - Run deps, build, test"
	@echo "  deps          - Install dependencies"
	@echo "  build         - Build for current platform"
	@echo "  build-all     - Build for all platforms"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  vet           - Run go vet"
	@echo "  fmt           - Format code"
	@echo "  clean         - Clean up"
	@echo "  lint          - Run golangci-lint"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  help          - Show this help"

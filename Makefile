# Makefile for md-index CLI application
.PHONY: build build-static build-all test test-unit test-integration test-contract clean install dev-deps lint format security check tidy

# Build variables
APP_NAME := md-index
BINARY_DIR := bin
VERSION := $(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

# Go build flags
LDFLAGS := -s -w \
	-X 'main.version=$(VERSION)' \
	-X 'main.commit=$(COMMIT)' \
	-X 'main.buildTime=$(BUILD_TIME)'

# Static build flags (for pure Go binaries)
STATIC_LDFLAGS := $(LDFLAGS)
STATIC_BUILD_FLAGS := CGO_ENABLED=0

# Development build (with debug info)
DEV_LDFLAGS := -X 'main.version=$(VERSION)' \
	-X 'main.commit=$(COMMIT)' \
	-X 'main.buildTime=$(BUILD_TIME)'

# Platform targets
PLATFORMS := \
	darwin/amd64 \
	darwin/arm64 \
	linux/amd64 \
	linux/arm64 \
	windows/amd64

# Default target
all: clean test build

# Development build (faster, with debug info)
dev:
	@echo "Building development version..."
	@mkdir -p $(BINARY_DIR)
	go build -ldflags="$(DEV_LDFLAGS)" -o $(BINARY_DIR)/$(APP_NAME) ./cmd/$(APP_NAME)
	@echo "Development build complete: $(BINARY_DIR)/$(APP_NAME)"

# Standard build
build:
	@echo "Building $(APP_NAME) v$(VERSION)..."
	@mkdir -p $(BINARY_DIR)
	go build -ldflags="$(LDFLAGS)" -o $(BINARY_DIR)/$(APP_NAME) ./cmd/$(APP_NAME)
	@echo "Build complete: $(BINARY_DIR)/$(APP_NAME)"

# Static build (no CGO dependencies)
build-static:
	@echo "Building static $(APP_NAME) v$(VERSION)..."
	@mkdir -p $(BINARY_DIR)
	$(STATIC_BUILD_FLAGS) go build -ldflags="$(STATIC_LDFLAGS)" -a -installsuffix cgo -o $(BINARY_DIR)/$(APP_NAME)-static ./cmd/$(APP_NAME)
	@echo "Static build complete: $(BINARY_DIR)/$(APP_NAME)-static"

# Build for all platforms
build-all: clean
	@echo "Building $(APP_NAME) for all platforms..."
	@mkdir -p $(BINARY_DIR)
	$(foreach PLATFORM,$(PLATFORMS), \
		GOOS=$(word 1,$(subst /, ,$(PLATFORM))) \
		GOARCH=$(word 2,$(subst /, ,$(PLATFORM))) \
		$(STATIC_BUILD_FLAGS) \
		go build -ldflags="$(STATIC_LDFLAGS)" -a -installsuffix cgo \
		-o $(BINARY_DIR)/$(APP_NAME)-$(word 1,$(subst /, ,$(PLATFORM)))-$(word 2,$(subst /, ,$(PLATFORM)))$(if $(filter windows,$(word 1,$(subst /, ,$(PLATFORM)))),,.exe) \
		./cmd/$(APP_NAME) && \
	) true
	@echo "Multi-platform build complete"
	@ls -la $(BINARY_DIR)/

# Install binary to system
install: build-static
	@echo "Installing $(APP_NAME) to /usr/local/bin..."
	sudo cp $(BINARY_DIR)/$(APP_NAME)-static /usr/local/bin/$(APP_NAME)
	sudo chmod +x /usr/local/bin/$(APP_NAME)
	@echo "Installation complete"

# Development dependencies
dev-deps:
	@echo "Installing development dependencies..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	go install golang.org/x/tools/cmd/goimports@latest
	@echo "Development dependencies installed"

# Run all tests
test: build
	@echo "Running all tests..."
	PATH="$(PWD)/bin:$(PATH)" go test -v -race -coverprofile=coverage.out ./tests/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Test coverage report generated: coverage.html"

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test -v -race ./tests/unit/...

# Run integration tests only  
test-integration: build
	@echo "Running integration tests..."
	PATH="$(PWD)/bin:$(PATH)" go test -v -race ./tests/integration/...

# Run contract tests only
test-contract: build
	@echo "Running contract tests..."
	PATH="$(PWD)/bin:$(PATH)" go test -v -race ./tests/contract/...

# Run tests with short flag (faster)
test-short:
	@echo "Running short tests..."
	go test -short -v ./tests/...

# Lint code
lint:
	@echo "Running linter..."
	golangci-lint run ./...

# Format code
format:
	@echo "Formatting code..."
	gofmt -s -w .
	goimports -w .

# Security scan
security:
	@echo "Running security scan..."
	gosec ./...

# Check everything (format, lint, security, test)
check: format lint security test

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BINARY_DIR)/
	rm -f coverage.out coverage.html
	go clean ./...

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	go mod verify

# Show build info
info:
	@echo "Build Information:"
	@echo "  App Name: $(APP_NAME)"
	@echo "  Version:  $(VERSION)"
	@echo "  Commit:   $(COMMIT)"
	@echo "  Time:     $(BUILD_TIME)"
	@echo "  Platforms: $(PLATFORMS)"

# Quick development workflow
quick: format test-unit build
	@echo "Quick development build complete"

# Release workflow
release: clean check build-all
	@echo "Release build complete"
	@ls -la $(BINARY_DIR)/

# Docker build (if needed later)
docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .

# Help
help:
	@echo "Available targets:"
	@echo "  dev          - Build development version (fast, with debug info)"
	@echo "  build        - Build optimized binary"
	@echo "  build-static - Build static binary (no CGO dependencies)"
	@echo "  build-all    - Build for all platforms"
	@echo "  install      - Install binary to system (/usr/local/bin)"
	@echo ""
	@echo "  test         - Run all tests with coverage"
	@echo "  test-unit    - Run unit tests only"
	@echo "  test-integration - Run integration tests only"
	@echo "  test-contract - Run contract tests only"
	@echo "  test-short   - Run quick tests"
	@echo ""
	@echo "  lint         - Run golangci-lint"
	@echo "  format       - Format code with gofmt and goimports"
	@echo "  security     - Run security scan with gosec"
	@echo "  check        - Run format, lint, security, and test"
	@echo ""
	@echo "  clean        - Clean build artifacts"
	@echo "  tidy         - Tidy and verify dependencies"
	@echo "  dev-deps     - Install development tools"
	@echo "  info         - Show build information"
	@echo ""
	@echo "  quick        - Quick development workflow (format, test-unit, build)"
	@echo "  release      - Full release workflow (clean, check, build-all)"
	@echo "  help         - Show this help message"
# VEXIS Makefile
# Build commands for all platforms

.PHONY: all build build-windows build-linux build-darwin clean test run dev

# Version
VERSION := 1.0.0
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"

# Output directory
OUT_DIR := ./bin

# Go commands
GO := go
GOBUILD := $(GO) build $(LDFLAGS)
GOTEST := $(GO) test
GOMOD := $(GO) mod

all: clean build

# Build for current platform
build:
	@echo "Building VEXIS for current platform..."
	@mkdir -p $(OUT_DIR)
	$(GOBUILD) -o $(OUT_DIR)/vexis ./cmd/vexis

# Build for Windows
build-windows:
	@echo "Building VEXIS for Windows..."
	@mkdir -p $(OUT_DIR)
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(OUT_DIR)/vexis.exe ./cmd/vexis

# Build for Linux
build-linux:
	@echo "Building VEXIS for Linux..."
	@mkdir -p $(OUT_DIR)
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(OUT_DIR)/vexis-linux ./cmd/vexis

# Build for macOS
build-darwin:
	@echo "Building VEXIS for macOS..."
	@mkdir -p $(OUT_DIR)
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(OUT_DIR)/vexis-darwin-amd64 ./cmd/vexis
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(OUT_DIR)/vexis-darwin-arm64 ./cmd/vexis

# Build all platforms
build-all: build-windows build-linux build-darwin
	@echo "Built for all platforms!"

# Run the application
run:
	$(GO) run ./cmd/vexis

# Run in development mode with hot reload (requires air)
dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	air

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(OUT_DIR)
	@rm -f coverage.out coverage.html

# Install the binary to GOPATH/bin
install:
	$(GO) install ./cmd/vexis

# Format code
fmt:
	$(GO) fmt ./...

# Lint code (requires golangci-lint)
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run

# Generate documentation
docs:
	@which godoc > /dev/null || (echo "Installing godoc..." && go install golang.org/x/tools/cmd/godoc@latest)
	@echo "Starting godoc server at http://localhost:6060/pkg/github.com/vexis/vexislinux/"
	godoc -http=:6060

# Create a release package
release: build-all
	@echo "Creating release packages..."
	@mkdir -p $(OUT_DIR)/release
	@cd $(OUT_DIR) && zip -j release/vexis-windows-$(VERSION).zip vexis.exe
	@cd $(OUT_DIR) && tar -czf release/vexis-linux-$(VERSION).tar.gz vexis-linux
	@cd $(OUT_DIR) && tar -czf release/vexis-darwin-amd64-$(VERSION).tar.gz vexis-darwin-amd64
	@cd $(OUT_DIR) && tar -czf release/vexis-darwin-arm64-$(VERSION).tar.gz vexis-darwin-arm64
	@echo "Release packages created in $(OUT_DIR)/release/"

# Help
help:
	@echo "VEXIS Build Commands:"
	@echo ""
	@echo "  make              - Clean and build for current platform"
	@echo "  make build        - Build for current platform"
	@echo "  make build-windows- Build for Windows"
	@echo "  make build-linux  - Build for Linux"
	@echo "  make build-darwin - Build for macOS (both Intel and Apple Silicon)"
	@echo "  make build-all    - Build for all platforms"
	@echo "  make run          - Run the application"
	@echo "  make dev          - Run with hot reload (requires air)"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make deps         - Download dependencies"
	@echo "  make install      - Install to GOPATH/bin"
	@echo "  make release      - Create release packages"
	@echo ""

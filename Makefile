.PHONY: all build build-all clean test test-coverage deps install run tui dev fmt lint generate setup init-project docker-build help

BINARY_NAME := centipede
BUILD_DIR := build
MAIN_PACKAGE := ./cmd
VERSION := 0.3.0
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
GOBIN_DIR := $(shell go env GOPATH)/bin

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PACKAGE)
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(MAIN_PACKAGE)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PACKAGE)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PACKAGE)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PACKAGE)

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR) coverage.out coverage.html
	go clean

test:
	@echo "Running tests..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

deps:
	@echo "Downloading dependencies..."
	go mod download

install: build
	@echo "Installing $(BINARY_NAME) into $(GOBIN_DIR)..."
	@mkdir -p "$(GOBIN_DIR)"
	cp $(BUILD_DIR)/$(BINARY_NAME) "$(GOBIN_DIR)/$(BINARY_NAME)"

run:
	@echo "Running CLI..."
	go run $(MAIN_PACKAGE)

tui:
	@echo "Running TUI..."
	go run $(MAIN_PACKAGE) tui

dev: tui

fmt:
	@echo "Formatting code..."
	go fmt ./...

lint:
	@echo "Linting code..."
	golangci-lint run

generate:
	@echo "Generating code..."
	go generate ./...

setup:
	@echo "Setting up directories..."
	@mkdir -p data logs

init-project: setup
	@echo "Initializing project..."
	@cp -n .env.example .env || true
	@echo "Review .env and set GEMINI_API_KEY"

docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):$(VERSION) .

help:
	@echo "Available targets:"
	@echo "  build          - Build binary to ./build/centipede"
	@echo "  build-all      - Build cross-platform binaries"
	@echo "  clean          - Remove build artifacts"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  deps           - Download Go dependencies"
	@echo "  install        - Install binary into GOPATH/bin"
	@echo "  run            - Run CLI entrypoint"
	@echo "  tui            - Run interactive TUI (centipede tui)"
	@echo "  dev            - Alias for tui"
	@echo "  fmt            - Format Go source"
	@echo "  lint           - Lint codebase"
	@echo "  generate       - Run go generate"
	@echo "  setup          - Create runtime directories"
	@echo "  init-project   - Bootstrap local env file"
	@echo "  docker-build   - Build Docker image"

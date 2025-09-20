.PHONY: build clean test install run dev help

# Variables
BINARY_NAME=centipede
BUILD_DIR=build
MAIN_PACKAGE=./cmd/centipede
VERSION=$(shell git describe --tags --always --dirty)
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

# Default target
all: build

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PACKAGE)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PACKAGE)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PACKAGE)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PACKAGE)

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -f $(BINARY_NAME)
	@go clean

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Install the binary
install: build
	@echo "Installing $(BINARY_NAME)..."
	cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/

# Run the application in development mode
dev: build
	@echo "Running in development mode..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# Run the application
run:
	@echo "Running $(BINARY_NAME)..."
	go run $(MAIN_PACKAGE)

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Generate code (if needed)
generate:
	@echo "Generating code..."
	go generate ./...

# Create data directories
setup:
	@echo "Setting up directories..."
	@mkdir -p data
	@mkdir -p logs

# Initialize the project
init-project: setup
	@echo "Initializing Centipede project..."
	@cp .env.example .env
	@echo "Created .env file from .env.example"
	@echo "Please edit .env file and add your Gemini API key"

# Database migrations (placeholder)
migrate:
	@echo "Running database migrations..."
	# TODO: Implement database migrations

# Start file watcher for development
watch:
	@echo "Starting file watcher..."
	# TODO: Add air or similar tool for hot reloading

# Docker build (if needed in future)
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):$(VERSION) .

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build the application"
	@echo "  build-all    - Build for multiple platforms"
	@echo "  clean        - Clean build artifacts"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage"
	@echo "  deps         - Install dependencies"
	@echo "  install      - Install the binary"
	@echo "  dev          - Run in development mode"
	@echo "  run          - Run the application"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code"
	@echo "  setup        - Create data directories"
	@echo "  init-project - Initialize the project"
	@echo "  help         - Show this help"
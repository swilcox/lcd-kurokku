.PHONY: help build build-pi build-pi32 run run-config clean test fmt lint deps deploy example-config

# Binary name
BINARY=kurokku

# Build directory
BUILD_DIR=build

# Default target - show help
.DEFAULT_GOAL := help

# Help - show available targets
help:
	@echo "LCD-Kurokku - HD44780 LCD Display Driver"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build targets:"
	@echo "  build        Build for current platform"
	@echo "  build-pi     Build for Raspberry Pi (ARM64, Pi 4/5)"
	@echo "  build-pi32   Build for Raspberry Pi (32-bit ARM, older Pi)"
	@echo ""
	@echo "Run targets:"
	@echo "  run          Run with virtual display"
	@echo "  run-config   Run with virtual display and example config"
	@echo ""
	@echo "Development targets:"
	@echo "  test         Run tests"
	@echo "  fmt          Format code"
	@echo "  lint         Run linter (requires golangci-lint)"
	@echo "  deps         Install/tidy dependencies"
	@echo "  clean        Remove build artifacts"
	@echo ""
	@echo "Deployment targets:"
	@echo "  deploy       Build and deploy to Pi (requires PI_HOST=user@host)"
	@echo ""
	@echo "Other targets:"
	@echo "  example-config  Show example configuration"
	@echo ""
	@echo "Examples:"
	@echo "  make run                        # Run with virtual display"
	@echo "  make build-pi                   # Build for Raspberry Pi"
	@echo "  PI_HOST=pi@192.168.1.10 make deploy  # Deploy to Pi"

# Build for current platform
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/kurokku

# Build for Raspberry Pi (ARM64, default for Pi 4/5)
build-pi:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY)-pi ./cmd/kurokku

# Build for Raspberry Pi (32-bit ARM, for older Pi or 32-bit OS)
build-pi32:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm GOARM=7 go build -o $(BUILD_DIR)/$(BINARY)-pi32 ./cmd/kurokku

# Run with virtual display
run:
	go run ./cmd/kurokku -virtual

# Run with config file
run-config:
	go run ./cmd/kurokku -virtual -config configs/example.json

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	go clean

# Run tests
test:
	go test -v ./...

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod tidy
	go mod download

# Deploy to Pi (requires PI_HOST environment variable)
deploy: build-pi
	@if [ -z "$(PI_HOST)" ]; then echo "Error: PI_HOST not set. Usage: PI_HOST=user@host make deploy"; exit 1; fi
	scp $(BUILD_DIR)/$(BINARY)-pi $(PI_HOST):~/$(BINARY)
	@if [ -f config.json ]; then scp config.json $(PI_HOST):~/config.json; fi

# Generate example config
example-config:
	@cat configs/example.json

.PHONY: all build build-pi build-pi32 run clean test fmt lint

# Binary name
BINARY=kurokku

# Build directory
BUILD_DIR=build

# Default target
all: build

# Build for current platform
build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/kurokku

# Build for Raspberry Pi (ARM64, default for Pi 4/5)
build-pi:
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY)-pi ./cmd/kurokku

# Build for Raspberry Pi (32-bit ARM, for older Pi or 32-bit OS)
build-pi32:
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
	@if [ -z "$(PI_HOST)" ]; then echo "PI_HOST not set"; exit 1; fi
	scp $(BUILD_DIR)/$(BINARY)-pi $(PI_HOST):~/$(BINARY)
	scp config.json $(PI_HOST):~/config.json

# Generate example config
example-config:
	@cat configs/example.json

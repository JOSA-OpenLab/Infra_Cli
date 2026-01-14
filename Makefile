.PHONY: build run list clean install test

# Build the CLI
build:
	go build -o infra-cli main.go

# Run with default config
run: build
	./infra-cli

# List available tasks
list: build
	./infra-cli --list

# Clean build artifacts
clean:
	rm -f infra-cli

# Install dependencies
install:
	go mod download

# Run with custom config
run-config: build
	./infra-cli --config $(CONFIG)

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Help
help:
	@echo "Available targets:"
	@echo "  build       - Build the CLI binary"
	@echo "  run         - Build and run with default config"
	@echo "  list        - List all configured tasks"
	@echo "  clean       - Remove build artifacts"
	@echo "  install     - Install dependencies"
	@echo "  fmt         - Format Go code"
	@echo "  vet         - Run go vet"
	@echo "  run-config  - Run with custom config (e.g., make run-config CONFIG=custom.yaml)"

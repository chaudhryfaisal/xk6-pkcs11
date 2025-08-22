.PHONY: build test clean install-deps fmt lint docs test-integration benchmark

# Variables
BINARY_NAME=k6
GO_VERSION=1.19
XK6_VERSION=latest

# Build the extension with xk6
build:
	@echo "Building k6 with xk6-pkcs11 extension..."
	xk6 build --with github.com/grafana/xk6-pkcs11=. --verbose

# Install dependencies
install-deps:
	@echo "Installing dependencies..."
	go mod download
	@echo "Installing xk6..."
	go install go.k6.io/xk6/cmd/xk6@$(XK6_VERSION)

# Run unit tests
test:
	@echo "Running unit tests..."
	go test -v ./pkg/...

# Run integration tests (requires SoftHSM)
test-integration:
	@echo "Setting up test environment..."
	@./test/fixtures/setup.sh
	@echo "Running integration tests..."
	go test -v ./test/integration/...

# Run benchmarks
benchmark:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./test/integration/...

# Run all tests
test-all: test test-integration benchmark

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	go clean

# Generate documentation
docs:
	@echo "Generating documentation..."
	go doc -all ./pkg/... > docs/API.md

# Initialize go modules
init:
	@echo "Initializing Go modules..."
	go mod tidy

# Development build (faster, no optimization)
dev-build:
	@echo "Building development version..."
	xk6 build --with github.com/grafana/xk6-pkcs11=. --replace github.com/grafana/xk6-pkcs11=.

# Run example script
example:
	@echo "Running basic example..."
	./$(BINARY_NAME) run examples/basic/script.js

# Setup SoftHSM for testing
setup-softhsm:
	@echo "Setting up SoftHSM..."
	@./test/fixtures/setup.sh

# Help
help:
	@echo "Available targets:"
	@echo "  build           - Build k6 with xk6-pkcs11 extension"
	@echo "  install-deps    - Install Go dependencies and xk6"
	@echo "  test            - Run unit tests"
	@echo "  test-integration- Run integration tests (requires SoftHSM)"
	@echo "  benchmark       - Run performance benchmarks"
	@echo "  test-all        - Run all tests"
	@echo "  fmt             - Format code"
	@echo "  lint            - Lint code"
	@echo "  clean           - Clean build artifacts"
	@echo "  docs            - Generate documentation"
	@echo "  init            - Initialize Go modules"
	@echo "  dev-build       - Build development version"
	@echo "  example         - Run basic example"
	@echo "  setup-softhsm   - Setup SoftHSM for testing"
	@echo "  help            - Show this help"
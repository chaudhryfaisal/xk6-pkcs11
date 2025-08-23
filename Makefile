.PHONY: setup-softhsm build test example clean install-deps

# Variables
SOFTHSM_CONF_PATH := $(PWD)/softhsm2.conf
SOFTHSM_TOKEN_DIR := $(PWD)/tokens
SOFTHSM_LIB_PATH := /usr/lib/softhsm/libsofthsm2.so
K6_BINARY := ./k6

# Default target
all: generate-test-keys build example

# Install system dependencies
install-deps:
	@echo "Installing system dependencies..."
	@if command -v apt-get >/dev/null 2>&1; then \
		sudo apt-get update && sudo apt-get install -y softhsm2 openssl; \
	elif command -v yum >/dev/null 2>&1; then \
		sudo yum install -y softhsm openssl; \
	elif command -v brew >/dev/null 2>&1; then \
		brew install softhsm openssl; \
	else \
		echo "Please install SoftHSM and OpenSSL manually"; \
		exit 1; \
	fi
	@echo "Installing xk6..."
	@go install go.k6.io/xk6/cmd/xk6@latest

# Setup SoftHSM configuration and tokens
setup-softhsm:
	@echo "Setting up SoftHSM..."
	@rm -rf ${SOFTHSM_TOKEN_DIR} && mkdir -p $(SOFTHSM_TOKEN_DIR)
	@echo "directories.tokendir = $(SOFTHSM_TOKEN_DIR)" > $(SOFTHSM_CONF_PATH)
	@echo "objectstore.backend = file" >> $(SOFTHSM_CONF_PATH)
	@echo "log.level = INFO" >> $(SOFTHSM_CONF_PATH)
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && \
		softhsm2-util --init-token --slot 0 --label "test-token" --pin 1234 --so-pin 1234
	@echo "SoftHSM setup complete. Token directory: $(SOFTHSM_TOKEN_DIR)"
	@echo "Configuration file: $(SOFTHSM_CONF_PATH)"

# Generate test keys in SoftHSM
generate-test-keys: setup-softhsm
	@echo "Generating test keys in SoftHSM..."
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && \
		pkcs11-tool --module $(SOFTHSM_LIB_PATH) --login --pin 1234 \
		--keypairgen --key-type rsa:2048 --label "test-rsa-key" --id 01
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && \
		pkcs11-tool --module $(SOFTHSM_LIB_PATH) --login --pin 1234 \
		--keypairgen --key-type EC:secp256r1 --label "test-ec-key" --id 02
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && \
		pkcs11-tool --module $(SOFTHSM_LIB_PATH) --login --pin 1234 \
		--keygen --key-type AES:32 --label "test-aes-key" --id 03
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && \
		pkcs11-tool --module $(SOFTHSM_LIB_PATH) --login --pin 1234 \
		--keygen --key-type GENERIC:32 --label "test-hmac-key" --id 04
	@echo "Test keys generated successfully"

# List objects in SoftHSM (for debugging)
list-objects:
	@echo "Listing objects in SoftHSM..."
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && \
		pkcs11-tool --module $(SOFTHSM_LIB_PATH) --login --pin 1234 --list-objects

# Build k6 with xk6-pkcs11 extension
build:
	@echo "Building k6 with xk6-pkcs11 extension..."
	@CGO_ENABLED=1 xk6 build --with github.com/chaudhryfaisal/xk6-pkcs11=. --verbose
	@echo "Build complete. Binary: $(K6_BINARY)"

# Run Go tests
test:
	@echo "Running Go tests..."
	@go test -v ./...

# Run integration tests with SoftHSM
integration-test: build
	@echo "Running integration tests..."
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && $(K6_BINARY) run examples/simple-sign.js

# Run simple example
example: build
	@echo "Running simple signing example..."
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && $(K6_BINARY) run examples/simple-sign.js

# Run comprehensive example
comprehensive: build
	@echo "Running comprehensive example..."
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && $(K6_BINARY) run examples/comprehensive-test.js

# Run multi-VU benchmark example
benchmark: build
	@echo "Running multi-VU benchmark..."
	@export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH) && $(K6_BINARY) run examples/multi-vu-benchmark.js

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(K6_BINARY)
	@rm -rf $(SOFTHSM_TOKEN_DIR)
	@rm -f $(SOFTHSM_CONF_PATH)
	@rm -f *.log

# Development setup (install deps + setup softhsm + generate keys)
dev-setup: install-deps generate-test-keys
	@echo "Development environment setup complete!"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Run 'make build' to build k6 with the extension"
	@echo "  2. Run 'make example' to test the basic functionality"
	@echo "  3. Run 'make benchmark' for multi-VU testing"

# Show SoftHSM configuration
show-config:
	@echo "SoftHSM Configuration:"
	@echo "  Config file: $(SOFTHSM_CONF_PATH)"
	@echo "  Token directory: $(SOFTHSM_TOKEN_DIR)"
	@echo "  Library path: $(SOFTHSM_LIB_PATH)"
	@echo "  PIN: 1234"
	@echo ""
	@echo "Environment variables to set:"
	@echo "  export SOFTHSM2_CONF=$(SOFTHSM_CONF_PATH)"

# Help target
help:
	@echo "Available targets:"
	@echo "  dev-setup        - Complete development environment setup"
	@echo "  install-deps     - Install system dependencies (SoftHSM, xk6)"
	@echo "  setup-softhsm    - Setup SoftHSM configuration and token"
	@echo "  generate-test-keys - Generate RSA and EC test keys"
	@echo "  build            - Build k6 with xk6-pkcs11 extension"
	@echo "  test             - Run Go unit tests"
	@echo "  integration-test - Run integration tests with SoftHSM"
	@echo "  example          - Run simple signing example"
	@echo "  benchmark        - Run multi-VU benchmark"
	@echo "  list-objects     - List objects in SoftHSM token"
	@echo "  show-config      - Show SoftHSM configuration"
	@echo "  clean            - Clean build artifacts and tokens"
	@echo "  help             - Show this help message"
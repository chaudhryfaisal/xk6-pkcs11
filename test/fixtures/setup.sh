#!/bin/bash

# SoftHSM Test Environment Setup Script
# This script sets up a SoftHSM environment for testing the xk6-pkcs11 extension

set -e

echo "Setting up SoftHSM test environment..."

# Configuration
SOFTHSM_CONF_PATH="${SOFTHSM_CONF_PATH:-$(pwd)/test/fixtures/softhsm.conf}"
TOKEN_LABEL="TestToken"
USER_PIN="1234"
SO_PIN="5678"
SLOT_ID="0"

# Check if SoftHSM is installed
if ! command -v softhsm2-util &> /dev/null; then
    echo "Error: SoftHSM2 is not installed. Please install it first:"
    echo "  Ubuntu/Debian: sudo apt-get install softhsm2"
    echo "  CentOS/RHEL: sudo yum install softhsm"
    echo "  macOS: brew install softhsm"
    exit 1
fi

# Check if pkcs11-tool is available
if ! command -v pkcs11-tool &> /dev/null; then
    echo "Warning: pkcs11-tool not found. Installing opensc..."
    if command -v apt-get &> /dev/null; then
        sudo apt-get update && sudo apt-get install -y opensc
    elif command -v yum &> /dev/null; then
        sudo yum install -y opensc
    elif command -v brew &> /dev/null; then
        brew install opensc
    else
        echo "Error: Cannot install opensc automatically. Please install it manually."
        exit 1
    fi
fi

# Create SoftHSM configuration directory
mkdir -p "$(dirname "$SOFTHSM_CONF_PATH")"
mkdir -p "$(pwd)/test/fixtures/tokens"

# Create SoftHSM configuration file
cat > "$SOFTHSM_CONF_PATH" << EOF
# SoftHSM v2 configuration file

directories.tokendir = $(pwd)/test/fixtures/tokens
objectstore.backend = file
log.level = INFO
slots.removable = false
slots.mechanisms = ALL
library.reset_on_fork = false
EOF

echo "Created SoftHSM configuration at: $SOFTHSM_CONF_PATH"

# Set environment variable for SoftHSM configuration
export SOFTHSM2_CONF="$SOFTHSM_CONF_PATH"

# Find SoftHSM library path
SOFTHSM_LIB=""
for path in \
    "/usr/lib/softhsm/libsofthsm2.so" \
    "/usr/lib/x86_64-linux-gnu/softhsm/libsofthsm2.so" \
    "/usr/local/lib/softhsm/libsofthsm2.so" \
    "/opt/homebrew/lib/softhsm/libsofthsm2.so" \
    "/usr/lib64/pkcs11/libsofthsm2.so"; do
    if [ -f "$path" ]; then
        SOFTHSM_LIB="$path"
        break
    fi
done

if [ -z "$SOFTHSM_LIB" ]; then
    echo "Error: Could not find SoftHSM library. Please set PKCS11_LIB environment variable."
    exit 1
fi

echo "Found SoftHSM library at: $SOFTHSM_LIB"

# Initialize token (remove existing token first)
echo "Initializing SoftHSM token..."
softhsm2-util --delete-token --token "$TOKEN_LABEL" 2>/dev/null || true
softhsm2-util --init-token --slot "$SLOT_ID" --label "$TOKEN_LABEL" --pin "$USER_PIN" --so-pin "$SO_PIN"

echo "Token initialized successfully"

# Generate test keys
echo "Generating test keys..."

# RSA 2048-bit key pair for signing
echo "  - RSA 2048-bit signing key pair..."
pkcs11-tool --module "$SOFTHSM_LIB" --login --pin "$USER_PIN" \
    --keypairgen --key-type rsa:2048 --label "rsa-signing-key" \
    --usage-sign

# RSA 2048-bit key pair for encryption (separate key for better security practice)
echo "  - RSA 2048-bit encryption key pair..."
pkcs11-tool --module "$SOFTHSM_LIB" --login --pin "$USER_PIN" \
    --keypairgen --key-type rsa:2048 --label "rsa-encryption-key" \
    --usage-decrypt

# ECDSA P-256 key pair
echo "  - ECDSA P-256 key pair..."
pkcs11-tool --module "$SOFTHSM_LIB" --login --pin "$USER_PIN" \
    --keypairgen --key-type EC:prime256v1 --label "ecdsa-signing-key" \
    --usage-sign

# AES 256-bit key
echo "  - AES 256-bit key..."
pkcs11-tool --module "$SOFTHSM_LIB" --login --pin "$USER_PIN" \
    --keygen --key-type AES:32 --label "aes-encryption-key" \
    --mechanism AES-KEY-GEN --usage-decrypt

# HMAC SHA-256 key (32 bytes)
echo "  - HMAC SHA-256 key..."
pkcs11-tool --module "$SOFTHSM_LIB" --login --pin "$USER_PIN" \
    --keygen --key-type generic:32 --label "hmac-signing-key" \
    --usage-sign

echo "All test keys generated successfully"

# List all objects to verify
echo "Listing all objects in token:"
pkcs11-tool --module "$SOFTHSM_LIB" --login --pin "$USER_PIN" --list-objects

# Create environment file for easy testing
cat > "$(pwd)/test/fixtures/env.sh" << EOF
#!/bin/bash
# Environment variables for PKCS#11 testing

export SOFTHSM2_CONF="$SOFTHSM_CONF_PATH"
export PKCS11_LIB="$SOFTHSM_LIB"
export PKCS11_PIN="$USER_PIN"
export PKCS11_SLOT_ID="$SLOT_ID"
export PKCS11_TOKEN_LABEL="$TOKEN_LABEL"

echo "PKCS#11 test environment configured:"
echo "  Library: \$PKCS11_LIB"
echo "  PIN: \$PKCS11_PIN"
echo "  Slot: \$PKCS11_SLOT_ID"
echo "  Token: \$PKCS11_TOKEN_LABEL"
EOF

chmod +x "$(pwd)/test/fixtures/env.sh"

echo ""
echo "✅ SoftHSM test environment setup complete!"
echo ""
echo "To use this environment, run:"
echo "  source test/fixtures/env.sh"
echo ""
echo "Or set these environment variables:"
echo "  export PKCS11_LIB=\"$SOFTHSM_LIB\""
echo "  export PKCS11_PIN=\"$USER_PIN\""
echo "  export PKCS11_SLOT_ID=\"$SLOT_ID\""
echo "  export PKCS11_TOKEN_LABEL=\"$TOKEN_LABEL\""
echo ""
echo "You can now run the k6 tests with:"
echo "  ./k6 run examples/basic/script.js"
echo "  ./k6 run examples/load-test/script.js"
#!/bin/bash

# SoftHSM Setup Script for xk6-pkcs11
# This script sets up SoftHSM with test tokens and keys

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
SOFTHSM_CONF_PATH="$PROJECT_DIR/softhsm2.conf"
SOFTHSM_TOKEN_DIR="$PROJECT_DIR/tokens"
SOFTHSM_LIB_PATH="/usr/lib/softhsm/libsofthsm2.so"
TOKEN_LABEL="test-token"
PIN="1234"
SO_PIN="1234"

echo "🔧 Setting up SoftHSM for xk6-pkcs11..."

# Check if SoftHSM is installed
if ! command -v softhsm2-util &> /dev/null; then
    echo "❌ SoftHSM not found. Please install it first:"
    echo "   Ubuntu/Debian: sudo apt-get install softhsm2"
    echo "   CentOS/RHEL:   sudo yum install softhsm"
    echo "   macOS:         brew install softhsm"
    exit 1
fi

# Check if pkcs11-tool is available
if ! command -v pkcs11-tool &> /dev/null; then
    echo "⚠️  pkcs11-tool not found. Installing opensc..."
    if command -v apt-get &> /dev/null; then
        sudo apt-get update && sudo apt-get install -y opensc
    elif command -v yum &> /dev/null; then
        sudo yum install -y opensc
    elif command -v brew &> /dev/null; then
        brew install opensc
    else
        echo "❌ Please install opensc package manually"
        exit 1
    fi
fi

# Create token directory
echo "📁 Creating token directory: $SOFTHSM_TOKEN_DIR"
mkdir -p "$SOFTHSM_TOKEN_DIR"

# Create SoftHSM configuration
echo "📝 Creating SoftHSM configuration: $SOFTHSM_CONF_PATH"
cat > "$SOFTHSM_CONF_PATH" << EOF
# SoftHSM v2 configuration file for xk6-pkcs11

directories.tokendir = $SOFTHSM_TOKEN_DIR
objectstore.backend = file
log.level = INFO
slots.removable = false
EOF

# Set environment variable for this session
export SOFTHSM2_CONF="$SOFTHSM_CONF_PATH"

# Check if library exists
if [ ! -f "$SOFTHSM_LIB_PATH" ]; then
    echo "⚠️  SoftHSM library not found at $SOFTHSM_LIB_PATH"
    echo "   Trying alternative locations..."
    
    # Try alternative paths
    ALT_PATHS=(
        "/usr/lib/x86_64-linux-gnu/softhsm/libsofthsm2.so"
        "/usr/local/lib/softhsm/libsofthsm2.so"
        "/opt/homebrew/lib/softhsm/libsofthsm2.so"
        "/usr/lib64/pkcs11/libsofthsm2.so"
    )
    
    FOUND_LIB=""
    for path in "${ALT_PATHS[@]}"; do
        if [ -f "$path" ]; then
            FOUND_LIB="$path"
            echo "✅ Found SoftHSM library at: $path"
            break
        fi
    done
    
    if [ -z "$FOUND_LIB" ]; then
        echo "❌ SoftHSM library not found. Please locate libsofthsm2.so and update the Makefile"
        exit 1
    fi
    
    SOFTHSM_LIB_PATH="$FOUND_LIB"
fi

# Initialize token
echo "🔑 Initializing SoftHSM token..."
softhsm2-util --init-token --slot 0 --label "$TOKEN_LABEL" --pin "$PIN" --so-pin "$SO_PIN"

# List slots to verify
echo "📋 Listing available slots:"
softhsm2-util --show-slots

# Generate RSA key pair
echo "🔐 Generating RSA 2048-bit key pair..."
pkcs11-tool --module "$SOFTHSM_LIB_PATH" --login --pin "$PIN" \
    --keypairgen --key-type rsa:2048 --label "test-rsa-key" --id 01

# Generate EC key pair
echo "🔐 Generating EC secp256r1 key pair..."
pkcs11-tool --module "$SOFTHSM_LIB_PATH" --login --pin "$PIN" \
    --keypairgen --key-type EC:secp256r1 --label "test-ec-key" --id 02

# List generated objects
echo "📋 Listing generated objects:"
pkcs11-tool --module "$SOFTHSM_LIB_PATH" --login --pin "$PIN" --list-objects

# Create environment file
ENV_FILE="$PROJECT_DIR/.env"
echo "📝 Creating environment file: $ENV_FILE"
cat > "$ENV_FILE" << EOF
# SoftHSM Environment Variables for xk6-pkcs11
export SOFTHSM2_CONF=$SOFTHSM_CONF_PATH
export SOFTHSM_LIB_PATH=$SOFTHSM_LIB_PATH
export SOFTHSM_PIN=$PIN
EOF

echo ""
echo "✅ SoftHSM setup completed successfully!"
echo ""
echo "📋 Configuration Summary:"
echo "   Token Label:     $TOKEN_LABEL"
echo "   PIN:             $PIN"
echo "   Config File:     $SOFTHSM_CONF_PATH"
echo "   Token Directory: $SOFTHSM_TOKEN_DIR"
echo "   Library Path:    $SOFTHSM_LIB_PATH"
echo ""
echo "🔑 Generated Keys:"
echo "   RSA 2048-bit:    test-rsa-key (ID: 01)"
echo "   EC secp256r1:    test-ec-key (ID: 02)"
echo ""
echo "🚀 Next Steps:"
echo "   1. Source environment: source .env"
echo "   2. Build extension:    make build"
echo "   3. Run example:        make example"
echo ""
echo "💡 To use in your shell session:"
echo "   export SOFTHSM2_CONF=$SOFTHSM_CONF_PATH"
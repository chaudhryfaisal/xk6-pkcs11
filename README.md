# xk6-pkcs11

A k6 extension for benchmarking PKCS#11 providers (HSMs, SoftHSM) with support for cryptographic operations like signing, verification, encryption, and decryption.

## Features

- 🔐 **Full PKCS#11 Support**: Sign, verify, encrypt, decrypt operations
- 🚀 **Multi-VU Ready**: Each Virtual User maintains its own PKCS#11 session
- 📊 **Native k6 Metrics**: Built-in performance metrics for all operations
- 🔧 **Multiple Algorithms**: RSA (PKCS#1, PSS), ECDSA, AES (CBC, GCM), HMAC
- 🧪 **SoftHSM Integration**: Easy setup for development and testing
- ⚡ **High Performance**: Optimized for long-running benchmarks

## Quick Start

### Prerequisites

- Go 1.19+
- SoftHSM 2.x
- xk6 (for building k6 with extensions)

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/grafana/xk6-pkcs11.git
   cd xk6-pkcs11
   ```

2. **Set up development environment:**
   ```bash
   make dev-setup
   ```
   This will:
   - Install system dependencies (SoftHSM, xk6)
   - Configure SoftHSM with test tokens
   - Generate RSA and EC test keys

3. **Build k6 with the extension:**
   ```bash
   make build
   ```

4. **Run the basic example:**
   ```bash
   make example
   ```

## Usage

### Basic JavaScript API

```javascript
import pkcs11 from 'k6/x/pkcs11';

export default function() {
  // Initialize PKCS#11 library
  const p = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  
  // Open session
  const session = p.openSession(0);
  
  // Login
  p.login(session, pkcs11.CKU_USER, '1234');
  
  // Find signing key
  const privateKey = p.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
  const publicKey = p.findObject(session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
  
  // Sign and verify
  const signature = p.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, 'hello world');
  const isValid = p.verify(session, publicKey, pkcs11.CKM_RSA_PKCS, 'hello world', signature);
  
  // Cleanup
  p.closeSession(session);
  p.close();
}
```

### Available Constants

```javascript
// User types
pkcs11.CKU_USER  // Regular user
pkcs11.CKU_SO    // Security Officer

// Object classes
pkcs11.CKO_PRIVATE_KEY  // Private key objects
pkcs11.CKO_PUBLIC_KEY   // Public key objects
pkcs11.CKO_SECRET_KEY   // Secret key objects

// Key types
pkcs11.CKK_RSA  // RSA keys
pkcs11.CKK_EC   // Elliptic Curve keys
pkcs11.CKK_AES  // AES keys

// Mechanisms
pkcs11.CKM_RSA_PKCS      // RSA PKCS#1 v1.5
pkcs11.CKM_RSA_PKCS_PSS  // RSA PSS
pkcs11.CKM_ECDSA         // ECDSA
pkcs11.CKM_AES_CBC       // AES CBC
pkcs11.CKM_AES_GCM       // AES GCM
```

### API Reference

#### `pkcs11.init(libPath, pin)`
Initializes the PKCS#11 library.
- `libPath`: Path to PKCS#11 library (e.g., `/usr/lib/softhsm/libsofthsm2.so`)
- `pin`: Default PIN for operations
- Returns: PKCS11 instance

#### `p.openSession(slotId)`
Opens a new session on the specified slot.
- `slotId`: Slot number (usually 0 for SoftHSM)
- Returns: Session object

#### `p.login(session, userType, pin)`
Logs into the token.
- `session`: Session object from openSession
- `userType`: `pkcs11.CKU_USER` or `pkcs11.CKU_SO`
- `pin`: PIN for authentication

#### `p.findObject(session, label, objectClass)`
Finds a PKCS#11 object by label and class.
- `session`: Session object
- `label`: Object label (string)
- `objectClass`: Object class constant
- Returns: Object handle

#### `p.sign(session, key, mechanism, data)`
Signs data with the specified key and mechanism.
- `session`: Session object
- `key`: Private key object
- `mechanism`: Signing mechanism
- `data`: Data to sign (string)
- Returns: Base64-encoded signature

#### `p.verify(session, key, mechanism, data, signature)`
Verifies a signature.
- `session`: Session object
- `key`: Public key object
- `mechanism`: Verification mechanism
- `data`: Original data (string)
- `signature`: Base64-encoded signature
- Returns: Boolean (true if valid)

#### `p.encrypt(session, key, mechanism, data, iv?)`
Encrypts data.
- `session`: Session object
- `key`: Encryption key object
- `mechanism`: Encryption mechanism
- `data`: Data to encrypt (string)
- `iv`: Initialization vector (optional, base64-encoded)
- Returns: Base64-encoded ciphertext

#### `p.decrypt(session, key, mechanism, ciphertext, iv?)`
Decrypts data.
- `session`: Session object
- `key`: Decryption key object
- `mechanism`: Decryption mechanism
- `ciphertext`: Base64-encoded ciphertext
- `iv`: Initialization vector (optional, base64-encoded)
- Returns: Decrypted plaintext (string)

#### `p.closeSession(session)`
Closes a session and logs out.

#### `p.close()`
Finalizes the PKCS#11 context and cleans up resources.

## Examples

### Simple Signing Test
```bash
make example
```
Runs [`examples/simple-sign.js`](examples/simple-sign.js) - basic RSA signing and verification.

### Multi-VU Benchmark
```bash
make benchmark
```
Runs [`examples/multi-vu-benchmark.js`](examples/multi-vu-benchmark.js) - concurrent operations with multiple Virtual Users.

## Metrics

The extension provides native k6 metrics for all PKCS#11 operations:

- `pkcs11_operation_duration`: Histogram of operation latencies
- `pkcs11_operation_count`: Counter of operations by type
- `pkcs11_errors`: Counter of errors by type

Individual PKCS#11 function metrics:
- `pkcs11_c_initialize_duration`
- `pkcs11_c_opensession_duration`
- `pkcs11_c_login_duration`
- `pkcs11_c_sign_duration`
- `pkcs11_c_verify_duration`
- `pkcs11_c_encrypt_duration`
- `pkcs11_c_decrypt_duration`

## Development

### Makefile Targets

```bash
make help                # Show all available targets
make dev-setup          # Complete development environment setup
make build              # Build k6 with extension
make test               # Run Go unit tests
make integration-test   # Run integration tests with SoftHSM
make example            # Run simple example
make benchmark          # Run multi-VU benchmark
make generate-test-keys # Generate test keys in SoftHSM
make list-objects       # List objects in SoftHSM token
make clean              # Clean build artifacts
```

### SoftHSM Configuration

The Makefile automatically configures SoftHSM with:
- Token directory: `./tokens`
- Configuration file: `./softhsm2.conf`
- Default PIN: `1234`
- Test token label: `test-token`

### Adding New Algorithms

1. Add mechanism constants to [`pkcs11/module.go`](pkcs11/module.go)
2. Implement algorithm-specific logic in [`pkcs11/pkcs11.go`](pkcs11/pkcs11.go)
3. Add test cases and examples
4. Update documentation

## Architecture

The extension follows a modular architecture:

- **`pkcs11/module.go`**: k6 extension registration and JavaScript API exports
- **`pkcs11/pkcs11.go`**: Main PKCS#11 wrapper with crypto operations
- **`pkcs11/session.go`**: Session management (future enhancement)
- **`pkcs11/metrics.go`**: k6 metrics integration (future enhancement)

Each Virtual User (VU) in k6 gets its own PKCS#11 context and session, ensuring thread safety and isolation.

## Supported Algorithms

| Algorithm | Sign/Verify | Encrypt/Decrypt | Status |
|-----------|-------------|-----------------|--------|
| RSA PKCS#1 v1.5 | ✅ | ✅ | Implemented |
| RSA PSS | ✅ | ❌ | Implemented |
| ECDSA | ✅ | ❌ | Implemented |
| AES-CBC | ❌ | ✅ | Planned |
| AES-GCM | ❌ | ✅ | Planned |
| HMAC | ✅ | ❌ | Planned |

## Troubleshooting

### Common Issues

1. **"Failed to load PKCS#11 library"**
   - Ensure SoftHSM is installed: `make install-deps`
   - Check library path: `/usr/lib/softhsm/libsofthsm2.so`

2. **"Token not found"**
   - Run SoftHSM setup: `make setup-softhsm`
   - Check token status: `make list-objects`

3. **"Object not found"**
   - Generate test keys: `make generate-test-keys`
   - Verify objects exist: `make list-objects`

4. **Build errors**
   - Ensure Go 1.19+: `go version`
   - Install xk6: `go install go.k6.io/xk6/cmd/xk6@latest`

### Environment Variables

```bash
export SOFTHSM2_CONF=$(pwd)/softhsm2.conf  # SoftHSM configuration
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run `make test` and `make integration-test`
6. Submit a pull request

## License

This project is licensed under the Apache License 2.0 - see the LICENSE file for details.

## Related Projects

- [k6](https://k6.io/) - Modern load testing tool
- [xk6](https://github.com/grafana/xk6) - k6 extension builder
- [SoftHSM](https://www.opendnssec.org/softhsm/) - Software HSM implementation
- [PKCS#11](http://docs.oasis-open.org/pkcs11/pkcs11-base/v2.40/) - Cryptographic Token Interface Standard
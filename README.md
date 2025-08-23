# xk6-pkcs11

A comprehensive k6 extension for benchmarking PKCS#11 providers (HSMs, SoftHSM) with support for cryptographic operations including signing, verification, encryption, decryption, hashing, and HMAC operations.

## 🚀 Features

- 🔐 **Complete PKCS#11 Support**: Sign, verify, encrypt, decrypt, digest, and HMAC operations
- 🚀 **Multi-VU Ready**: Each Virtual User maintains its own PKCS#11 session for true parallel testing
- 📊 **Native k6 Metrics**: Built-in performance metrics for all operations with detailed timing and data flow tracking
- 🔧 **Multiple Algorithms**: RSA (PKCS#1, PSS), ECDSA, AES (CBC, GCM), SHA-256, HMAC
- 🧪 **SoftHSM Integration**: Easy setup for development and testing with automated key generation
- ⚡ **High Performance**: Optimized for long-running benchmarks with proper memory management
- 📈 **Comprehensive Metrics**: 30+ built-in metrics covering all PKCS#11 operations

## 📋 Table of Contents

- [Quick Start](#quick-start)
- [Installation](#installation)
- [Usage Examples](#usage-examples)
- [API Reference](#api-reference)
- [Metrics](#metrics)
- [Architecture](#architecture)
- [Supported Algorithms](#supported-algorithms)
- [Performance Benchmarking](#performance-benchmarking)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)

## 🚀 Quick Start

### Prerequisites

- Go 1.19+
- SoftHSM 2.x (for testing)
- xk6 (for building k6 with extensions)

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/chaudhryfaisal/xk6-pkcs11.git
   cd xk6-pkcs11
   ```

2. **Set up development environment:**
   ```bash
   make dev-setup
   ```
   This will:
   - Install system dependencies (SoftHSM, xk6)
   - Configure SoftHSM with test tokens
   - Generate RSA, EC, AES, and HMAC test keys

3. **Build k6 with the extension:**
   ```bash
   make build
   ```

4. **Run the basic example:**
   ```bash
   make example
   ```

## 📖 Usage Examples

### Basic RSA Signing Example

```javascript
import pkcs11 from 'k6/x/pkcs11';

export const options = {
  vus: 1,
  duration: '30s',
};

export default function() {
  // Initialize PKCS#11 library
  const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  
  // Get available slots and open session
  const slots = p11.getSlots();
  const session = p11.openSession(slots[0]);
  
  // Login as user
  p11.login(session, pkcs11.CKU_USER, '1234');
  
  // Find signing keys
  const privateKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
  const publicKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
  
  // Sign and verify data
  const data = 'Hello, PKCS#11 from k6!';
  const signature = p11.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, data);
  const isValid = p11.verify(session, publicKey, pkcs11.CKM_RSA_PKCS, data, signature);
  
  console.log(`Signature valid: ${isValid}`);
  
  // Cleanup
  p11.closeSession(session);
  p11.close();
}
```

### Real Output Example

```
         /\      Grafana   /‾‾/  
    /\  /  \     |\  __   /  /   
   /  \/    \    | |/ /  /   ‾‾\ 
  /          \   |   (  |  (‾)  |
 / __________ \  |_|\_\  \_____/ 

     execution: local
        script: examples/simple-sign.js
        output: -

     scenarios: (100.00%) 1 scenario, 1 max VUs, 35s max duration (incl. graceful stop):
              * default: 1 looping VUs for 5s (gracefulStop: 30s)

time="2025-08-22T23:37:40Z" level=info msg="VU 1: Initializing PKCS#11, session, login, and finding objects" source=console
time="2025-08-22T23:37:40Z" level=info msg="✅ VU 1: PKCS#11, session and objects initialized" source=console
time="2025-08-22T23:37:40Z" level=info msg="VU 1, Iter 0: Signature created: or0UGvLe9giAL1RHwUME3csn5TGjbzL0..." source=console
time="2025-08-22T23:37:40Z" level=info msg="VU 1, Iter 0: Signature verification: VALID" source=console
time="2025-08-22T23:37:40Z" level=info msg="✅ VU 1, Iter 0: PKCS#11 signing and verification test completed successfully!" source=console

  █ TOTAL RESULTS 

    CUSTOM
    pkcs11_data_in_total............: 420 B  84 B/s
    pkcs11_data_out_total...........: 3.8 kB 766 B/s
    pkcs11_get_slot_list_count......: 1      0.199342/s
    pkcs11_get_slot_list_duration...: avg=2.76µs   min=2.76µs   med=2.76µs   max=2.76µs   p(90)=2.76µs   p(95)=2.76µs  
    pkcs11_login_count..............: 1      0.199342/s
    pkcs11_login_duration...........: avg=832.62µs min=832.62µs med=832.62µs max=832.62µs p(90)=832.62µs p(95)=832.62µs
    pkcs11_open_session_count.......: 1      0.199342/s
    pkcs11_open_session_duration....: avg=2.2µs    min=2.2µs    med=2.2µs    max=2.2µs    p(90)=2.2µs    p(95)=2.2µs   
    pkcs11_sign_count...............: 5      0.996708/s
    pkcs11_sign_duration............: avg=795.48µs min=537.52µs med=549.61µs max=1.27ms   p(90)=1.19ms   p(95)=1.23ms  
    pkcs11_verify_count.............: 10     1.993415/s
    pkcs11_verify_duration..........: avg=40.01µs  min=23.43µs  med=26.26µs  max=136.66µs p(90)=63.48µs  p(95)=100.07µs
```

### Comprehensive Operations Example

```javascript
import pkcs11 from 'k6/x/pkcs11';
import encoding from 'k6/encoding';

export default function() {
  const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  const slots = p11.getSlots();
  const session = p11.openSession(slots[0]);
  p11.login(session, pkcs11.CKU_USER, '1234');
  
  // RSA Operations
  const rsaPrivateKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
  const rsaPublicKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
  
  const data = 'Test data for comprehensive operations';
  const signature = p11.sign(session, rsaPrivateKey, pkcs11.CKM_RSA_PKCS, data);
  const isValid = p11.verify(session, rsaPublicKey, pkcs11.CKM_RSA_PKCS, data, signature);
  
  // AES Operations
  const aesKey = p11.findObject(session, 'test-aes-key', pkcs11.CKO_SECRET_KEY);
  const iv = encoding.b64encode('1234567890123456'); // 16-byte IV
  const ciphertext = p11.encrypt(session, aesKey, pkcs11.CKM_AES_CBC, data, iv);
  const plaintext = p11.decrypt(session, aesKey, pkcs11.CKM_AES_CBC, ciphertext, iv);
  
  // Digest Operations
  const digest = p11.digest(session, pkcs11.CKM_SHA256, data);
  
  // HMAC Operations
  const hmacKey = p11.findObject(session, 'test-hmac-key', pkcs11.CKO_SECRET_KEY);
  const hmac = p11.hmac(session, hmacKey, pkcs11.CKM_SHA256_HMAC, data);
  
  console.log(`All operations completed successfully!`);
  
  p11.closeSession(session);
  p11.close();
}
```

## 📚 API Reference

### Initialization

#### `pkcs11.init(libPath, pin)`
Initializes the PKCS#11 library.

**Parameters:**
- `libPath` (string): Path to PKCS#11 library (e.g., `/usr/lib/softhsm/libsofthsm2.so`)
- `pin` (string): Default PIN for operations

**Returns:** PKCS11 instance

**Example:**
```javascript
const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
```

### Session Management

#### `p11.getSlots()`
Returns a list of available slots with tokens.

**Returns:** Array of slot IDs

#### `p11.openSession(slotId)`
Opens a new session on the specified slot.

**Parameters:**
- `slotId` (number): Slot number (usually 0 for SoftHSM)

**Returns:** Session object

#### `p11.login(session, userType, pin)`
Logs into the token.

**Parameters:**
- `session`: Session object from openSession
- `userType`: `pkcs11.CKU_USER` or `pkcs11.CKU_SO`
- `pin` (string): PIN for authentication

#### `p11.closeSession(session)`
Closes a session and logs out.

#### `p11.close()`
Finalizes the PKCS#11 context and cleans up resources.

### Object Discovery

#### `p11.findObject(session, label, objectClass)`
Finds a PKCS#11 object by label and class.

**Parameters:**
- `session`: Session object
- `label` (string): Object label
- `objectClass`: Object class constant (`CKO_PRIVATE_KEY`, `CKO_PUBLIC_KEY`, `CKO_SECRET_KEY`)

**Returns:** Object handle

### Cryptographic Operations

#### `p11.sign(session, key, mechanism, data)`
Signs data with the specified key and mechanism.

**Parameters:**
- `session`: Session object
- `key`: Private key object
- `mechanism`: Signing mechanism (`CKM_RSA_PKCS`, `CKM_RSA_PKCS_PSS`, `CKM_ECDSA`)
- `data` (string): Data to sign

**Returns:** Base64-encoded signature

#### `p11.verify(session, key, mechanism, data, signature)`
Verifies a signature.

**Parameters:**
- `session`: Session object
- `key`: Public key object
- `mechanism`: Verification mechanism
- `data` (string): Original data
- `signature` (string): Base64-encoded signature

**Returns:** Boolean (true if valid)

#### `p11.encrypt(session, key, mechanism, data, iv?)`
Encrypts data.

**Parameters:**
- `session`: Session object
- `key`: Encryption key object
- `mechanism`: Encryption mechanism (`CKM_RSA_PKCS`, `CKM_AES_CBC`, `CKM_AES_GCM`)
- `data` (string): Data to encrypt
- `iv` (string, optional): Initialization vector (base64-encoded)

**Returns:** Base64-encoded ciphertext

#### `p11.decrypt(session, key, mechanism, ciphertext, iv?)`
Decrypts data.

**Parameters:**
- `session`: Session object
- `key`: Decryption key object
- `mechanism`: Decryption mechanism
- `ciphertext` (string): Base64-encoded ciphertext
- `iv` (string, optional): Initialization vector (base64-encoded)

**Returns:** Decrypted plaintext (string)

### Digest Operations

#### `p11.digest(session, mechanism, data)`
Computes a message digest (hash) of the given data.

**Parameters:**
- `session`: Session object
- `mechanism`: Digest mechanism (`CKM_SHA_1`, `CKM_SHA256`, `CKM_SHA384`, `CKM_SHA512`, `CKM_MD5`)
- `data` (string): Data to hash

**Returns:** Base64-encoded digest

#### `p11.digestInit(session, mechanism)`
Initializes a message digest operation.

#### `p11.digestUpdate(session, data)`
Continues a multiple-part digest operation.

#### `p11.digestFinal(session)`
Finishes a multiple-part digest operation.

### HMAC Operations

#### `p11.hmac(session, key, mechanism, data)`
Computes an HMAC of the given data using the specified key.

**Parameters:**
- `session`: Session object
- `key`: HMAC key object
- `mechanism`: HMAC mechanism (`CKM_SHA_1_HMAC`, `CKM_SHA256_HMAC`, `CKM_SHA384_HMAC`, `CKM_SHA512_HMAC`, `CKM_MD5_HMAC`)
- `data` (string): Data to authenticate

**Returns:** Base64-encoded HMAC

### Constants

#### User Types
- `pkcs11.CKU_USER` - Regular user
- `pkcs11.CKU_SO` - Security Officer

#### Object Classes
- `pkcs11.CKO_PRIVATE_KEY` - Private key objects
- `pkcs11.CKO_PUBLIC_KEY` - Public key objects
- `pkcs11.CKO_SECRET_KEY` - Secret key objects

#### Key Types
- `pkcs11.CKK_RSA` - RSA keys
- `pkcs11.CKK_EC` - Elliptic Curve keys
- `pkcs11.CKK_AES` - AES keys
- `pkcs11.CKK_GENERIC` - Generic secret keys

#### Mechanisms
- `pkcs11.CKM_RSA_PKCS` - RSA PKCS#1 v1.5
- `pkcs11.CKM_RSA_PKCS_PSS` - RSA PSS
- `pkcs11.CKM_ECDSA` - ECDSA
- `pkcs11.CKM_AES_CBC` - AES CBC
- `pkcs11.CKM_AES_GCM` - AES GCM
- `pkcs11.CKM_SHA_1` - SHA-1 digest
- `pkcs11.CKM_SHA256` - SHA-256 digest
- `pkcs11.CKM_SHA384` - SHA-384 digest
- `pkcs11.CKM_SHA512` - SHA-512 digest
- `pkcs11.CKM_MD5` - MD5 digest
- `pkcs11.CKM_SHA_1_HMAC` - SHA-1 HMAC
- `pkcs11.CKM_SHA256_HMAC` - SHA-256 HMAC
- `pkcs11.CKM_SHA384_HMAC` - SHA-384 HMAC
- `pkcs11.CKM_SHA512_HMAC` - SHA-512 HMAC
- `pkcs11.CKM_MD5_HMAC` - MD5 HMAC

## 📊 Metrics

The extension provides comprehensive native k6 metrics for all PKCS#11 operations:

### Core Operation Metrics
- `pkcs11_get_slot_list_count` / `pkcs11_get_slot_list_duration` - Slot discovery operations
- `pkcs11_open_session_count` / `pkcs11_open_session_duration` - Session management
- `pkcs11_login_count` / `pkcs11_login_duration` - Authentication operations

### Cryptographic Operation Metrics
- `pkcs11_sign_init_count` / `pkcs11_sign_init_duration` - Signature initialization
- `pkcs11_sign_count` / `pkcs11_sign_duration` / `pkcs11_sign_data_size` - Signing operations
- `pkcs11_verify_init_count` / `pkcs11_verify_init_duration` - Verification initialization
- `pkcs11_verify_count` / `pkcs11_verify_duration` / `pkcs11_verify_data_size` - Verification operations
- `pkcs11_encrypt_init_count` / `pkcs11_encrypt_init_duration` - Encryption initialization
- `pkcs11_encrypt_count` / `pkcs11_encrypt_duration` / `pkcs11_encrypt_data_size` - Encryption operations
- `pkcs11_decrypt_init_count` / `pkcs11_decrypt_init_duration` - Decryption initialization
- `pkcs11_decrypt_count` / `pkcs11_decrypt_duration` / `pkcs11_decrypt_data_size` - Decryption operations

### Data Flow Metrics
- `pkcs11_data_in_total` / `pkcs11_data_out_total` - Total data processed
- `pkcs11_sign_data_in` / `pkcs11_sign_data_out` - Sign operation data flow
- `pkcs11_verify_data_in` / `pkcs11_verify_signature_size` - Verify operation data flow
- `pkcs11_encrypt_data_in` / `pkcs11_encrypt_data_out` - Encrypt operation data flow
- `pkcs11_decrypt_data_in` / `pkcs11_decrypt_data_out` - Decrypt operation data flow

### Digest and HMAC Metrics
- `pkcs11_digest_init_count` / `pkcs11_digest_init_duration` - Digest initialization
- `pkcs11_digest_update_count` / `pkcs11_digest_update_duration` - Digest updates
- `pkcs11_digest_final_count` / `pkcs11_digest_final_duration` - Digest finalization
- `pkcs11_hmac_init_count` / `pkcs11_hmac_init_duration` - HMAC initialization
- `pkcs11_hmac_count` / `pkcs11_hmac_duration` / `pkcs11_hmac_data_size` - HMAC operations

All metrics include contextual tags for detailed analysis:
- `operation` - The specific PKCS11 operation
- `lib_path` - Path to the PKCS11 library
- `slot_id` - PKCS11 slot identifier
- `mechanism` - Cryptographic mechanism used
- `key_type` - Type of key used
- `key_label` - Label of the key used

## 🏗️ Architecture

The extension follows a modular architecture designed for high performance and scalability:

```mermaid
graph TB
    subgraph "k6 Runtime"
        JS[JavaScript Test Script]
        K6[k6 Engine]
        VU1[VU 1]
        VU2[VU 2]
        VUN[VU N]
    end
    
    subgraph "xk6-pkcs11 Extension"
        MOD[module.go]
        API[JavaScript API]
        WRAP[PKCS11 Wrapper]
        SESS[Session Manager]
        OPS[Operations]
        MET[Metrics]
    end
    
    subgraph "PKCS#11 Layer"
        LIB[PKCS#11 Library]
        SOFT[SoftHSM]
        HSM[Hardware HSM]
    end
    
    JS --> API
    K6 --> MOD
    VU1 --> SESS
    VU2 --> SESS
    VUN --> SESS
    
    API --> WRAP
    WRAP --> SESS
    SESS --> OPS
    OPS --> MET
    OPS --> LIB
    
    LIB --> SOFT
    LIB --> HSM
    
    MET --> K6
```

### Key Components

- **`pkcs11/module.go`**: k6 extension registration and JavaScript API exports
- **`pkcs11/pkcs11.go`**: Main PKCS#11 wrapper with crypto operations
- **`pkcs11/metrics.go`**: Comprehensive k6 metrics integration
- **Session Management**: Each VU gets its own PKCS#11 context and session for thread safety
- **Global State Management**: Shared library contexts with proper synchronization

## 🔧 Supported Algorithms

| Algorithm | Sign/Verify | Encrypt/Decrypt | Digest | HMAC | Status |
|-----------|-------------|-----------------|--------|------|--------|
| RSA PKCS#1 v1.5 | ✅ | ✅ | ❌ | ❌ | Implemented |
| RSA PSS | ✅ | ❌ | ❌ | ❌ | Implemented |
| ECDSA | ✅ | ❌ | ❌ | ❌ | Implemented |
| AES-CBC | ❌ | ✅ | ❌ | ❌ | Implemented |
| AES-GCM | ❌ | ✅ | ❌ | ❌ | Planned |
| SHA-1 | ❌ | ❌ | ✅ | ✅ | Implemented |
| SHA-256 | ❌ | ❌ | ✅ | ✅ | Implemented |
| SHA-384 | ❌ | ❌ | ✅ | ✅ | Implemented |
| SHA-512 | ❌ | ❌ | ✅ | ✅ | Implemented |
| MD5 | ❌ | ❌ | ✅ | ✅ | Implemented |

## 🚀 Performance Benchmarking

### Makefile Targets

```bash
make help                # Show all available targets
make dev-setup          # Complete development environment setup
make build              # Build k6 with extension
make test               # Run Go unit tests
make integration-test   # Run integration tests with SoftHSM
make example            # Run simple example
make comprehensive      # Run comprehensive test with all operations
make benchmark          # Run multi-VU benchmark
make metrics-test       # Run metrics-focused test
make generate-test-keys # Generate test keys in SoftHSM
make list-objects       # List objects in SoftHSM token
make clean              # Clean build artifacts
```

### Performance Characteristics

Based on real benchmarking results:

- **RSA 2048-bit Signing**: ~795µs average (537µs-1.27ms range)
- **RSA 2048-bit Verification**: ~40µs average (23µs-136µs range)
- **Session Operations**: ~2-3µs for session management
- **Login Operations**: ~832µs average
- **Data Throughput**: 84 B/s input, 766 B/s output (example test)

### Multi-VU Scaling

The extension supports true parallel execution with:
- Independent PKCS#11 contexts per VU
- Shared library initialization with proper synchronization
- No contention between VUs for cryptographic operations
- Linear scaling with VU count

## 🛠️ Development

### SoftHSM Configuration

The Makefile automatically configures SoftHSM with:
- Token directory: `./tokens`
- Configuration file: `./softhsm2.conf`
- Default PIN: `1234`
- Test token label: `test-token`

### Generated Test Objects

| Object Label | Type | ID | Purpose |
|--------------|------|----|---------| 
| `test-rsa-key` | RSA 2048-bit Key Pair | 01 | Digital signatures and encryption |
| `test-ec-key` | EC secp256r1 Key Pair | 02 | ECDSA signatures |
| `test-aes-key` | AES 256-bit Secret Key | 03 | Symmetric encryption |
| `test-hmac-key` | Generic 256-bit Secret Key | 04 | HMAC operations |

### Adding New Algorithms

1. Add mechanism constants to [`pkcs11/module.go`](pkcs11/module.go)
2. Implement algorithm-specific logic in [`pkcs11/pkcs11.go`](pkcs11/pkcs11.go)
3. Add corresponding metrics in [`pkcs11/metrics.go`](pkcs11/metrics.go)
4. Add test cases and examples
5. Update documentation

## 🔍 Troubleshooting

### Common Issues

1. **"Failed to load PKCS#11 library"**
   - Ensure SoftHSM is installed: `make install-deps`
   - Check library path: `/usr/lib/softhsm/libsofthsm2.so`
   - Try alternative paths: `/usr/lib/x86_64-linux-gnu/softhsm/libsofthsm2.so`

2. **"No slots with tokens found"**
   - Run SoftHSM setup: `make setup-softhsm`
   - Check token status: `make list-objects`
   - Verify environment: `export SOFTHSM2_CONF=$(pwd)/softhsm2.conf`

3. **"Object not found"**
   - Generate test keys: `make generate-test-keys`
   - Verify objects exist: `make list-objects`
   - Check object labels match exactly (case-sensitive)

4. **Build errors**
   - Ensure Go 1.19+: `go version`
   - Install xk6: `go install go.k6.io/xk6/cmd/xk6@latest`
   - Enable CGO: `CGO_ENABLED=1`

5. **Segmentation faults**
   - Usually indicates PKCS#11 library issues
   - Check SoftHSM configuration and token state
   - Verify proper session cleanup in scripts

### Environment Variables

```bash
export SOFTHSM2_CONF=$(pwd)/softhsm2.conf  # SoftHSM configuration
export SOFTHSM_LIB_PATH=/usr/lib/softhsm/libsofthsm2.so  # Library path
```

### Debug Mode

For additional debugging information:
- Use `console.log()` in JavaScript for operation tracing
- Check k6 logs with `--verbose` flag
- Monitor PKCS#11 library logs (if supported)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests and update documentation
5. Run `make test` and `make integration-test`
6. Submit a pull request

## 📄 License

This project is licensed under the Apache License 2.0 - see the LICENSE file for details.

## 🔗 Related Projects

- [k6](https://k6.io/) - Modern load testing tool
- [xk6](https://github.com/grafana/xk6) - k6 extension builder
- [SoftHSM](https://www.opendnssec.org/softhsm/) - Software HSM implementation
- [PKCS#11](http://docs.oasis-open.org/pkcs11/pkcs11-base/v2.40/) - Cryptographic Token Interface Standard

## 📈 Project Status

- ✅ **Phase 1**: Core functionality implemented
- ✅ **Phase 2**: Comprehensive metrics and operations
- 🔄 **Phase 3**: Advanced features and optimizations
- 📋 **Future**: Hardware HSM testing and additional algorithms
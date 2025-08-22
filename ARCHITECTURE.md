# xk6-pkcs11 Architecture Plan

## Overview
This document outlines the architecture for the xk6-pkcs11 extension, a k6 extension for benchmarking PKCS#11 providers like HSMs and SoftHSM.

## Project Structure

```
xk6-pkcs11/
├── go.mod                          # Go module definition
├── go.sum                          # Go dependencies
├── Makefile                        # Build automation and SoftHSM setup
├── README.md                       # Project documentation
├── ARCHITECTURE.md                 # This file
├── .gitignore                      # Git ignore rules
├── prompt.md                       # Original requirements
├── pkcs11/                         # Main extension package
│   ├── module.go                   # k6 extension registration
│   ├── pkcs11.go                   # Main PKCS#11 wrapper
│   ├── session.go                  # Session management
│   ├── operations.go               # Crypto operations
│   ├── metrics.go                  # k6 metrics integration
│   └── types.go                    # Type definitions
├── examples/                       # Usage examples
│   ├── simple-sign.js              # Basic signing example
│   ├── multi-vu-benchmark.js       # Multi-VU benchmark
│   └── comprehensive-test.js       # Full feature test
├── tests/                          # Test files
│   ├── integration_test.go         # Integration tests
│   └── unit_test.go                # Unit tests
└── scripts/                       # Helper scripts
    ├── setup-softhsm.sh           # SoftHSM setup script
    └── generate-test-keys.sh       # Test key generation
```

## Core Components

### 1. k6 Extension Integration (`module.go`)
- Registers the extension with k6 using the xk6 framework
- Exports the PKCS#11 module to JavaScript as `k6/x/pkcs11`
- Handles extension lifecycle (init, cleanup)

### 2. PKCS#11 Wrapper (`pkcs11.go`)
- Wraps the Go PKCS#11 library (github.com/miekg/pkcs11)
- Provides high-level interface for JavaScript API
- Manages PKCS#11 library loading and initialization

### 3. Session Management (`session.go`)
- Handles PKCS#11 session lifecycle
- Supports multiple concurrent sessions for VUs
- Implements session pooling and cleanup

### 4. Crypto Operations (`operations.go`)
- Implements sign, verify, encrypt, decrypt operations
- Supports multiple algorithms (RSA, ECDSA, AES, HMAC)
- Handles mechanism selection and parameter setup

### 5. Metrics Integration (`metrics.go`)
- Integrates with k6's metrics system
- Tracks operation counts, latencies, and errors
- Provides detailed PKCS#11 function-level metrics

## JavaScript API Design

```javascript
// Initialize PKCS#11 library
const p = pkcs11.init("/usr/lib/softhsm/libsofthsm2.so", "1234");

// Open session
const session = p.openSession(0);

// Login
p.login(session, pkcs11.CKU_USER, "1234");

// Find objects
const signingKey = p.findObject(session, "signing-key", pkcs11.CKO_PRIVATE_KEY);
const verifyKey = p.findObject(session, "verify-key", pkcs11.CKO_PUBLIC_KEY);

// Perform operations
const signature = p.sign(session, signingKey, pkcs11.CKM_RSA_PKCS, "hello world");
const isValid = p.verify(session, verifyKey, pkcs11.CKM_RSA_PKCS, "hello world", signature);

// Cleanup
p.closeSession(session);
p.close();
```

## Key Technical Decisions

### 1. PKCS#11 Library Choice
- **Decision**: Use `github.com/miekg/pkcs11` as the Go PKCS#11 binding
- **Rationale**: Mature, well-maintained, and widely used in the Go ecosystem

### 2. Session Management Strategy
- **Decision**: One session per VU with session pooling
- **Rationale**: Ensures thread safety and supports k6's VU model

### 3. Error Handling
- **Decision**: Convert PKCS#11 errors to JavaScript exceptions
- **Rationale**: Provides clear error reporting in k6 scripts

### 4. Memory Management
- **Decision**: Implement explicit cleanup with finalizers as backup
- **Rationale**: Prevents memory leaks in long-running benchmarks

## Metrics Strategy

### Built-in k6 Metrics
- `pkcs11_operation_duration`: Histogram of operation latencies
- `pkcs11_operation_count`: Counter of operations by type
- `pkcs11_errors`: Counter of errors by type

### Custom Metrics
- `pkcs11_c_initialize_duration`: C_Initialize call latency
- `pkcs11_c_opensession_duration`: C_OpenSession call latency
- `pkcs11_c_login_duration`: C_Login call latency
- `pkcs11_c_sign_duration`: C_Sign call latency
- `pkcs11_c_verify_duration`: C_Verify call latency
- `pkcs11_c_encrypt_duration`: C_Encrypt call latency
- `pkcs11_c_decrypt_duration`: C_Decrypt call latency

## Algorithm Support Matrix

| Algorithm | Sign/Verify | Encrypt/Decrypt | Status |
|-----------|-------------|-----------------|--------|
| RSA PKCS#1 v1.5 | ✅ | ✅ | Phase 1 |
| RSA PSS | ✅ | ❌ | Phase 1 |
| ECDSA | ✅ | ❌ | Phase 1 |
| AES-CBC | ❌ | ✅ | Phase 2 |
| AES-GCM | ❌ | ✅ | Phase 2 |
| HMAC | ✅ | ❌ | Phase 2 |

## Development Phases

### Phase 1: Basic Implementation
1. Set up Go module and k6 extension structure
2. Implement basic PKCS#11 wrapper
3. Create simple JavaScript API
4. Support RSA PKCS#1 and ECDSA signing
5. Basic metrics integration
6. SoftHSM setup and simple example

### Phase 2: Full Feature Set
1. Add all remaining algorithms
2. Comprehensive error handling
3. Advanced session management
4. Full metrics suite
5. Performance optimizations
6. Comprehensive testing

### Phase 3: Production Ready
1. Memory leak prevention
2. Long-running benchmark support
3. Advanced configuration options
4. Documentation and examples
5. CI/CD setup

## Testing Strategy

### Unit Tests
- Test individual PKCS#11 operations
- Mock PKCS#11 library for isolated testing
- Validate error handling and edge cases

### Integration Tests
- Test with real SoftHSM instance
- Multi-VU scenarios
- Long-running tests for memory leaks
- Performance benchmarks

### Example Scripts
- Simple operations for getting started
- Complex multi-algorithm benchmarks
- Real-world usage patterns

## Build and Deployment

### Makefile Targets
- `make setup-softhsm`: Install and configure SoftHSM
- `make build`: Build k6 with extension
- `make test`: Run all tests
- `make example`: Run example scripts
- `make clean`: Clean build artifacts

### Dependencies
- Go 1.19+
- SoftHSM 2.x
- PKCS#11 development headers
- k6 (for testing)

## Security Considerations

1. **PIN Handling**: Secure PIN management in examples
2. **Key Material**: Proper cleanup of sensitive data
3. **Session Security**: Secure session management
4. **Error Information**: Avoid leaking sensitive info in errors

## Performance Considerations

1. **Session Pooling**: Reuse sessions where possible
2. **Memory Management**: Explicit cleanup and monitoring
3. **Concurrent Access**: Thread-safe operations
4. **Metrics Overhead**: Minimal impact on benchmark accuracy
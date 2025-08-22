# xk6-pkcs11 Architecture Design

## Overview

The xk6-pkcs11 extension provides PKCS#11 benchmarking capabilities for Grafana k6, enabling performance testing of Hardware Security Modules (HSMs) and software-based cryptographic providers.

## System Architecture

```mermaid
graph TB
    subgraph "k6 Runtime"
        JS[JavaScript Test Script]
        VU1[VU 1]
        VU2[VU 2]
        VUN[VU N]
    end
    
    subgraph "xk6-pkcs11 Extension"
        API[JavaScript API Layer]
        CLIENT[PKCS11 Client Manager]
        CACHE[Object Cache]
        METRICS[Custom Metrics]
        
        subgraph "Crypto Operations"
            RSA[RSA Operations]
            ECDSA[ECDSA Operations]
            AES[AES Operations]
            HMAC[HMAC Operations]
        end
    end
    
    subgraph "PKCS#11 Layer"
        LIB[miekg/pkcs11 Library]
        PROVIDER[PKCS#11 Provider]
    end
    
    subgraph "HSM/Crypto Provider"
        SOFTHSM[SoftHSM]
        THALES[Thales Luna]
        AWS[AWS CloudHSM]
        UTIMACO[Utimaco]
    end
    
    JS --> API
    VU1 --> CLIENT
    VU2 --> CLIENT
    VUN --> CLIENT
    
    API --> CLIENT
    CLIENT --> CACHE
    CLIENT --> METRICS
    CLIENT --> RSA
    CLIENT --> ECDSA
    CLIENT --> AES
    CLIENT --> HMAC
    
    RSA --> LIB
    ECDSA --> LIB
    AES --> LIB
    HMAC --> LIB
    
    LIB --> PROVIDER
    PROVIDER --> SOFTHSM
    PROVIDER --> THALES
    PROVIDER --> AWS
    PROVIDER --> UTIMACO
```

## Core Components

### 1. JavaScript API Layer (`api.go`)

Exposes the following functions to k6 JavaScript:

```javascript
// Client creation and management
const client = pkcs11.newClient(libPath, pin);
client.close();

// Object discovery
const rsaKey = client.findObject({
    label: "rsa-signing-key",
    keyType: "RSA",
    class: "PRIVATE_KEY"
});

// Cryptographic operations
const signature = client.sign(rsaKey, "RSA-SHA256", message);
const isValid = client.verify(publicKey, "RSA-SHA256", message, signature);
const ciphertext = client.encrypt(rsaKey, "RSA-PKCS1", plaintext);
const plaintext = client.decrypt(rsaKey, "RSA-PKCS1", ciphertext);
```

### 2. PKCS#11 Client Manager (`client.go`)

**Responsibilities:**
- Manage PKCS#11 library loading and initialization
- Handle session creation/destruction per VU
- Coordinate object discovery and caching
- Route operations to appropriate handlers
- Collect and emit metrics

**Key Features:**
- Thread-safe session management
- Automatic session cleanup on VU termination
- Connection pooling for high-concurrency scenarios
- Graceful error handling and recovery

### 3. Object Cache System (`cache.go`)

**Design:**
- Per-VU in-memory cache using `sync.Map`
- Cache key format: `{label}:{keyType}:{class}`
- Lazy loading with automatic discovery
- No TTL (objects remain cached for VU lifetime)

**Cache Structure:**
```go
type ObjectCache struct {
    objects sync.Map // map[string]pkcs11.ObjectHandle
    session pkcs11.SessionHandle
}

type CacheKey struct {
    Label   string
    KeyType string
    Class   string
}
```

### 4. Cryptographic Operations

#### RSA Operations (`rsa.go`)
- **Mechanisms:** CKM_RSA_PKCS, CKM_SHA256_RSA_PKCS
- **Operations:** Sign, Verify, Encrypt, Decrypt
- **Key Types:** RSA public/private key pairs

#### ECDSA Operations (`ecdsa.go`)
- **Mechanisms:** CKM_ECDSA_SHA256
- **Operations:** Sign, Verify
- **Key Types:** EC public/private key pairs

#### AES Operations (`aes.go`)
- **Mechanisms:** CKM_AES_CBC, CKM_AES_GCM
- **Operations:** Encrypt, Decrypt
- **Features:** IV generation/handling, GCM tag management

#### HMAC Operations (`hmac.go`)
- **Mechanisms:** CKM_SHA256_HMAC
- **Operations:** Sign (generate), Verify
- **Key Types:** Generic secret keys

### 5. Custom Metrics System (`metrics.go`)

**Metric Types:**
- Latency metrics for each operation+mechanism combination
- Error rate metrics
- Throughput metrics
- Session management metrics

**Metric Names:**
```
pkcs11_sign_rsa_sha256_duration
pkcs11_verify_rsa_sha256_duration
pkcs11_encrypt_rsa_pkcs1_duration
pkcs11_decrypt_rsa_pkcs1_duration
pkcs11_sign_ecdsa_sha256_duration
pkcs11_verify_ecdsa_sha256_duration
pkcs11_encrypt_aes_cbc_duration
pkcs11_decrypt_aes_cbc_duration
pkcs11_encrypt_aes_gcm_duration
pkcs11_decrypt_aes_gcm_duration
pkcs11_sign_hmac_sha256_duration
pkcs11_verify_hmac_sha256_duration
pkcs11_operation_errors_total
pkcs11_sessions_active
```

## Session Management Strategy

### Per-VU Session Lifecycle

```mermaid
sequenceDiagram
    participant VU as Virtual User
    participant Client as PKCS11 Client
    participant HSM as PKCS#11 Provider
    
    VU->>Client: newClient(libPath, pin)
    Client->>HSM: C_Initialize()
    Client->>HSM: C_OpenSession()
    Client->>HSM: C_Login(pin)
    Client-->>VU: client handle
    
    loop Benchmark Operations
        VU->>Client: findObject(template)
        Client->>HSM: C_FindObjectsInit()
        Client->>HSM: C_FindObjects()
        Client->>HSM: C_FindObjectsFinal()
        Client-->>VU: cached object handle
        
        VU->>Client: sign/verify/encrypt/decrypt
        Client->>HSM: C_SignInit/C_VerifyInit/etc.
        Client->>HSM: C_Sign/C_Verify/etc.
        Client-->>VU: operation result
    end
    
    VU->>Client: close()
    Client->>HSM: C_Logout()
    Client->>HSM: C_CloseSession()
    Client->>HSM: C_Finalize()
```

### Concurrency Considerations

- Each VU maintains its own PKCS#11 session
- No shared state between VUs except for library initialization
- Thread-safe object caching per VU
- Proper cleanup on VU termination or panic

## Error Handling Strategy

### Error Categories

1. **Library Errors:** PKCS#11 library loading failures
2. **Session Errors:** Login, session creation failures
3. **Object Errors:** Key discovery, invalid handles
4. **Operation Errors:** Cryptographic operation failures
5. **Configuration Errors:** Invalid parameters, missing environment variables

### Error Response Format

```go
type PKCS11Error struct {
    Code      uint32    `json:"code"`
    Message   string    `json:"message"`
    Operation string    `json:"operation"`
    Timestamp time.Time `json:"timestamp"`
}
```

## Configuration Management

### Environment Variables

```bash
# Required
PKCS11_LIB=/usr/lib/softhsm/libsofthsm2.so
PKCS11_PIN=1234

# Optional
PKCS11_SLOT_ID=0
PKCS11_TOKEN_LABEL=MyToken
PKCS11_LOG_LEVEL=INFO
```

### k6 Options Integration

```javascript
export let options = {
    ext: {
        pkcs11: {
            libPath: __ENV.PKCS11_LIB,
            pin: __ENV.PKCS11_PIN,
            slotId: parseInt(__ENV.PKCS11_SLOT_ID || "0"),
            logLevel: __ENV.PKCS11_LOG_LEVEL || "INFO"
        }
    }
};
```

## Performance Considerations

### Memory Management
- Minimal object allocations in hot paths
- Proper cleanup of PKCS#11 resources
- Bounded object cache per VU
- No memory leaks in long-running tests

### Latency Optimization
- Direct PKCS#11 API calls without unnecessary abstractions
- Efficient object handle caching
- Minimal JavaScript ↔ Go boundary crossings
- Pre-allocated buffers for common operations

### Scalability
- Support for 100+ concurrent VUs
- Linear scaling with VU count
- No global locks in operation paths
- Efficient session management

## Testing Strategy

### Unit Tests
- Individual operation testing with mock PKCS#11
- Error handling validation
- Cache behavior verification
- Metrics collection accuracy

### Integration Tests
- SoftHSM integration testing
- Multi-VU concurrency testing
- Long-running stability tests
- Memory leak detection

### Performance Benchmarks
- Baseline performance measurements
- Comparison with direct PKCS#11 usage
- Scalability testing with increasing VU counts
- Memory usage profiling

## Security Considerations

### PIN Management
- No PIN storage in logs or metrics
- Secure PIN passing from environment
- Session timeout handling
- Proper session cleanup

### Key Material Protection
- No key material exposure in logs
- Secure object handle management
- Proper cleanup of sensitive data
- Memory zeroing where applicable

## Future Extensibility

### Additional Algorithms
- Easy addition of new mechanisms
- Pluggable operation handlers
- Algorithm-specific configuration

### Provider-Specific Features
- HSM-specific optimizations
- Vendor-specific mechanisms
- Custom attribute handling

### Advanced Features
- Key generation capabilities
- Certificate operations
- Multi-token support
- High availability configurations
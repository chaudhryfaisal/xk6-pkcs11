# xk6-pkcs11 Implementation Plan

## Phase 1: Foundation and Core Infrastructure

### 1.1 Project Setup and Dependencies

**Goal:** Establish the basic project structure and build system.

**Tasks:**
- Initialize Go module with proper dependencies
- Set up xk6 extension registration
- Configure build system (Makefile, CI/CD)
- Establish testing framework

**Key Dependencies:**
```go
require (
    github.com/miekg/pkcs11 v1.1.1
    go.k6.io/k6 v0.47.0
    github.com/stretchr/testify v1.8.4
    github.com/sirupsen/logrus v1.9.3
)
```

### 1.2 Core PKCS#11 Client Architecture

**Goal:** Create the foundational PKCS#11 client with session management.

**Key Components:**
- Library loading and initialization
- Session lifecycle management
- Basic error handling framework
- Configuration management

**Implementation Priority:**
1. `pkg/pkcs11/config.go` - Configuration handling
2. `pkg/pkcs11/errors.go` - Error definitions
3. `pkg/pkcs11/client.go` - Core client implementation
4. `pkg/pkcs11/session.go` - Session management

## Phase 2: Object Discovery and Caching

### 2.1 Object Cache System

**Goal:** Implement efficient object discovery and caching per VU.

**Features:**
- Label-based object discovery
- Thread-safe caching per VU
- Lazy loading with automatic discovery
- Memory-efficient storage

**Cache Key Strategy:**
```go
type CacheKey struct {
    Label   string  // e.g., "rsa-signing-key"
    KeyType string  // e.g., "RSA", "EC", "AES"
    Class   string  // e.g., "PRIVATE_KEY", "PUBLIC_KEY", "SECRET_KEY"
}
```

### 2.2 Object Discovery Templates

**Supported Templates:**
```javascript
// RSA Private Key for Signing
{
    label: "rsa-signing-key",
    keyType: "RSA",
    class: "PRIVATE_KEY"
}

// RSA Public Key for Verification
{
    label: "rsa-verify-key", 
    keyType: "RSA",
    class: "PUBLIC_KEY"
}

// ECDSA Private Key
{
    label: "ecdsa-signing-key",
    keyType: "EC", 
    class: "PRIVATE_KEY"
}

// AES Secret Key
{
    label: "aes-encryption-key",
    keyType: "AES",
    class: "SECRET_KEY"
}

// HMAC Secret Key
{
    label: "hmac-signing-key",
    keyType: "GENERIC_SECRET",
    class: "SECRET_KEY"
}
```

## Phase 3: Cryptographic Operations Implementation

### 3.1 RSA Operations

**Supported Mechanisms:**
- `CKM_RSA_PKCS` (encrypt/decrypt)
- `CKM_SHA256_RSA_PKCS` (sign/verify)

**Implementation:**
```go
// pkg/pkcs11/operations/rsa.go
func (r *RSAOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error) {
    var mech []*pkcs11.Mechanism
    
    switch mechanism {
    case "RSA-SHA256":
        mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_SHA256_RSA_PKCS, nil)}
    default:
        return nil, fmt.Errorf("unsupported RSA mechanism: %s", mechanism)
    }
    
    err := r.ctx.SignInit(r.session, mech, objectHandle)
    if err != nil {
        return nil, fmt.Errorf("SignInit failed: %v", err)
    }
    
    signature, err := r.ctx.Sign(r.session, data)
    if err != nil {
        return nil, fmt.Errorf("Sign failed: %v", err)
    }
    
    return signature, nil
}
```

### 3.2 ECDSA Operations

**Supported Mechanisms:**
- `CKM_ECDSA_SHA256` (sign/verify)

**Key Features:**
- P-256, P-384, P-521 curve support
- DER-encoded signature format
- Automatic curve detection

### 3.3 AES Operations

**Supported Mechanisms:**
- `CKM_AES_CBC` (encrypt/decrypt with IV)
- `CKM_AES_GCM` (encrypt/decrypt with IV and tag)

**Implementation Features:**
```go
// AES-CBC with automatic IV generation
func (a *AESOperations) EncryptCBC(objectHandle pkcs11.ObjectHandle, plaintext []byte, iv []byte) ([]byte, error) {
    if iv == nil {
        iv = make([]byte, 16) // AES block size
        if _, err := rand.Read(iv); err != nil {
            return nil, fmt.Errorf("IV generation failed: %v", err)
        }
    }
    
    mech := []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_AES_CBC, iv)}
    
    err := a.ctx.EncryptInit(a.session, mech, objectHandle)
    if err != nil {
        return nil, fmt.Errorf("EncryptInit failed: %v", err)
    }
    
    ciphertext, err := a.ctx.Encrypt(a.session, plaintext)
    if err != nil {
        return nil, fmt.Errorf("Encrypt failed: %v", err)
    }
    
    // Prepend IV to ciphertext for convenience
    result := make([]byte, len(iv)+len(ciphertext))
    copy(result, iv)
    copy(result[len(iv):], ciphertext)
    
    return result, nil
}
```

### 3.4 HMAC Operations

**Supported Mechanisms:**
- `CKM_SHA256_HMAC` (sign/verify)

**Features:**
- Variable key sizes
- Constant-time verification
- Base64 encoding for signatures

## Phase 4: JavaScript API Integration

### 4.1 k6 Module Implementation

**Core Module Structure:**
```go
// pkg/k6/module.go
type RootModule struct{}

func New() *RootModule {
    return &RootModule{}
}

func (r *RootModule) NewModuleInstance(vu modules.VU) modules.Instance {
    return &ModuleInstance{
        vu: vu,
        exports: map[string]interface{}{
            "newClient": r.newClient,
        },
    }
}

type ModuleInstance struct {
    vu      modules.VU
    exports map[string]interface{}
}

func (mi *ModuleInstance) Exports() modules.Exports {
    return modules.Exports{Default: mi.exports}
}
```

### 4.2 JavaScript API Design

**Complete API Example:**
```javascript
import pkcs11 from 'k6/x/pkcs11';

export default function() {
    // Create client with library path and PIN
    const client = pkcs11.newClient(__ENV.PKCS11_LIB, __ENV.PKCS11_PIN);
    
    try {
        // Find cryptographic objects
        const rsaPrivateKey = client.findObject({
            label: "rsa-signing-key",
            keyType: "RSA",
            class: "PRIVATE_KEY"
        });
        
        const rsaPublicKey = client.findObject({
            label: "rsa-verify-key", 
            keyType: "RSA",
            class: "PUBLIC_KEY"
        });
        
        const aesKey = client.findObject({
            label: "aes-encryption-key",
            keyType: "AES",
            class: "SECRET_KEY"
        });
        
        // RSA Sign/Verify
        const message = "Hello, PKCS#11!";
        const signature = client.sign(rsaPrivateKey, "RSA-SHA256", message);
        const isValid = client.verify(rsaPublicKey, "RSA-SHA256", message, signature);
        console.log(`RSA signature valid: ${isValid}`);
        
        // RSA Encrypt/Decrypt
        const plaintext = "Secret message";
        const ciphertext = client.encrypt(rsaPublicKey, "RSA-PKCS1", plaintext);
        const decrypted = client.decrypt(rsaPrivateKey, "RSA-PKCS1", ciphertext);
        console.log(`RSA decryption successful: ${decrypted === plaintext}`);
        
        // AES Encrypt/Decrypt
        const aesPlaintext = "AES secret data";
        const aesCiphertext = client.encrypt(aesKey, "AES-CBC", aesPlaintext);
        const aesDecrypted = client.decrypt(aesKey, "AES-CBC", aesCiphertext);
        console.log(`AES decryption successful: ${aesDecrypted === aesPlaintext}`);
        
    } finally {
        // Always cleanup
        client.close();
    }
}
```

### 4.3 Advanced Usage Patterns

**Multi-Algorithm Benchmark:**
```javascript
import pkcs11 from 'k6/x/pkcs11';
import { check } from 'k6';

export let options = {
    vus: 10,
    duration: '30s',
};

export default function() {
    const client = pkcs11.newClient(__ENV.PKCS11_LIB, __ENV.PKCS11_PIN);
    
    try {
        // Cache all required objects once per VU
        const keys = {
            rsaSign: client.findObject({label: "rsa-sign", keyType: "RSA", class: "PRIVATE_KEY"}),
            rsaVerify: client.findObject({label: "rsa-verify", keyType: "RSA", class: "PUBLIC_KEY"}),
            ecdsaSign: client.findObject({label: "ecdsa-sign", keyType: "EC", class: "PRIVATE_KEY"}),
            ecdsaVerify: client.findObject({label: "ecdsa-verify", keyType: "EC", class: "PUBLIC_KEY"}),
            aes: client.findObject({label: "aes-key", keyType: "AES", class: "SECRET_KEY"}),
            hmac: client.findObject({label: "hmac-key", keyType: "GENERIC_SECRET", class: "SECRET_KEY"})
        };
        
        const testData = "Performance test data";
        
        // RSA operations
        const rsaSignature = client.sign(keys.rsaSign, "RSA-SHA256", testData);
        check(client.verify(keys.rsaVerify, "RSA-SHA256", testData, rsaSignature), {
            'RSA signature verification': (r) => r === true,
        });
        
        // ECDSA operations  
        const ecdsaSignature = client.sign(keys.ecdsaSign, "ECDSA-SHA256", testData);
        check(client.verify(keys.ecdsaVerify, "ECDSA-SHA256", testData, ecdsaSignature), {
            'ECDSA signature verification': (r) => r === true,
        });
        
        // AES operations
        const aesCiphertext = client.encrypt(keys.aes, "AES-CBC", testData);
        check(client.decrypt(keys.aes, "AES-CBC", aesCiphertext), {
            'AES decryption': (r) => r === testData,
        });
        
        // HMAC operations
        const hmacSignature = client.sign(keys.hmac, "HMAC-SHA256", testData);
        check(client.verify(keys.hmac, "HMAC-SHA256", testData, hmacSignature), {
            'HMAC verification': (r) => r === true,
        });
        
    } finally {
        client.close();
    }
}
```

## Phase 5: Metrics and Observability

### 5.1 Custom Metrics Implementation

**Metric Definitions:**
```go
// pkg/pkcs11/metrics.go
var (
    // Operation latency metrics
    SignLatency = stats.New("pkcs11_sign_duration", stats.Time)
    VerifyLatency = stats.New("pkcs11_verify_duration", stats.Time)
    EncryptLatency = stats.New("pkcs11_encrypt_duration", stats.Time)
    DecryptLatency = stats.New("pkcs11_decrypt_duration", stats.Time)
    
    // Mechanism-specific metrics
    RSASignLatency = stats.New("pkcs11_sign_rsa_sha256_duration", stats.Time)
    ECDSASignLatency = stats.New("pkcs11_sign_ecdsa_sha256_duration", stats.Time)
    AESCBCEncryptLatency = stats.New("pkcs11_encrypt_aes_cbc_duration", stats.Time)
    AESGCMEncryptLatency = stats.New("pkcs11_encrypt_aes_gcm_duration", stats.Time)
    HMACSignLatency = stats.New("pkcs11_sign_hmac_sha256_duration", stats.Time)
    
    // Error metrics
    OperationErrors = stats.New("pkcs11_operation_errors", stats.Counter)
    SessionErrors = stats.New("pkcs11_session_errors", stats.Counter)
    
    // Session metrics
    ActiveSessions = stats.New("pkcs11_sessions_active", stats.Gauge)
    SessionDuration = stats.New("pkcs11_session_duration", stats.Time)
)
```

### 5.2 Metrics Collection Strategy

**Automatic Metric Recording:**
```go
func (c *Client) recordOperation(operation, mechanism string, start time.Time, err error) {
    duration := time.Since(start)
    
    // Record general operation metric
    stats.PushIfNotDone(c.vu.Context(), c.vu.State(), stats.Sample{
        Metric: getOperationMetric(operation),
        Value:  stats.D(duration),
        Time:   time.Now(),
    })
    
    // Record mechanism-specific metric
    metricName := fmt.Sprintf("pkcs11_%s_%s_duration", operation, strings.ToLower(strings.ReplaceAll(mechanism, "-", "_")))
    if metric := getMetricByName(metricName); metric != nil {
        stats.PushIfNotDone(c.vu.Context(), c.vu.State(), stats.Sample{
            Metric: metric,
            Value:  stats.D(duration),
            Time:   time.Now(),
        })
    }
    
    // Record errors
    if err != nil {
        stats.PushIfNotDone(c.vu.Context(), c.vu.State(), stats.Sample{
            Metric: OperationErrors,
            Value:  1,
            Time:   time.Now(),
        })
    }
}
```

## Phase 6: Testing and Validation

### 6.1 Unit Testing Strategy

**Test Coverage Areas:**
- Client initialization and cleanup
- Object discovery and caching
- Each cryptographic operation
- Error handling scenarios
- Metrics collection accuracy

**Example Test Structure:**
```go
// test/unit/rsa_test.go
func TestRSAOperations(t *testing.T) {
    tests := []struct {
        name      string
        mechanism string
        keySize   int
        expectErr bool
    }{
        {"RSA-SHA256 2048-bit", "RSA-SHA256", 2048, false},
        {"RSA-SHA256 4096-bit", "RSA-SHA256", 4096, false},
        {"Invalid mechanism", "RSA-INVALID", 2048, true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### 6.2 Integration Testing with SoftHSM

**SoftHSM Setup Script:**
```bash
#!/bin/bash
# test/fixtures/setup.sh

# Initialize SoftHSM token
softhsm2-util --init-token --slot 0 --label "TestToken" --pin 1234 --so-pin 5678

# Generate test keys
pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 \
    --keypairgen --key-type rsa:2048 --label "rsa-signing-key"

pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 \
    --keypairgen --key-type EC:prime256v1 --label "ecdsa-signing-key"

pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 \
    --keygen --key-type AES:256 --label "aes-encryption-key"

pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 \
    --keygen --key-type generic:32 --label "hmac-signing-key"
```

### 6.3 Performance Benchmarking

**Benchmark Test Example:**
```go
// test/integration/benchmark_test.go
func BenchmarkRSASign(b *testing.B) {
    client := setupTestClient(b)
    defer client.Close()
    
    rsaKey := client.FindObject(map[string]interface{}{
        "label": "rsa-signing-key",
        "keyType": "RSA",
        "class": "PRIVATE_KEY",
    })
    
    data := []byte("benchmark test data")
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := client.Sign(rsaKey, "RSA-SHA256", data)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## Phase 7: Documentation and Examples

### 7.1 Comprehensive Documentation

**Documentation Structure:**
- API Reference with all methods and parameters
- Setup guides for different PKCS#11 providers
- Performance tuning recommendations
- Troubleshooting common issues
- Security best practices

### 7.2 Example Scripts

**Basic Usage Example:**
```javascript
// examples/basic/script.js
import pkcs11 from 'k6/x/pkcs11';

export default function() {
    const client = pkcs11.newClient(
        __ENV.PKCS11_LIB || '/usr/lib/softhsm/libsofthsm2.so',
        __ENV.PKCS11_PIN || '1234'
    );
    
    const rsaKey = client.findObject({
        label: 'rsa-signing-key',
        keyType: 'RSA', 
        class: 'PRIVATE_KEY'
    });
    
    const message = 'Hello, World!';
    const signature = client.sign(rsaKey, 'RSA-SHA256', message);
    
    console.log(`Signature length: ${signature.length} bytes`);
    
    client.close();
}
```

**Load Testing Example:**
```javascript
// examples/load-test/script.js
import pkcs11 from 'k6/x/pkcs11';
import { check, sleep } from 'k6';

export let options = {
    stages: [
        { duration: '2m', target: 10 },
        { duration: '5m', target: 50 },
        { duration: '2m', target: 100 },
        { duration: '5m', target: 100 },
        { duration: '2m', target: 0 },
    ],
};

export default function() {
    const client = pkcs11.newClient(__ENV.PKCS11_LIB, __ENV.PKCS11_PIN);
    
    try {
        // Simulate realistic HSM workload
        performCryptoOperations(client);
        sleep(Math.random() * 2); // Random think time
    } finally {
        client.close();
    }
}

function performCryptoOperations(client) {
    // Implementation of mixed crypto operations
}
```

## Implementation Timeline

**Phase 1-2: Foundation (Week 1-2)**
- Project setup and core infrastructure
- Basic PKCS#11 integration
- Object discovery and caching

**Phase 3: Crypto Operations (Week 3-4)**
- RSA operations implementation
- ECDSA operations implementation  
- AES and HMAC operations implementation

**Phase 4: k6 Integration (Week 5)**
- JavaScript API bindings
- k6 module implementation
- Basic testing integration

**Phase 5: Metrics and Observability (Week 6)**
- Custom metrics implementation
- Performance monitoring
- Error tracking

**Phase 6-7: Testing and Documentation (Week 7-8)**
- Comprehensive testing suite
- Documentation and examples
- Performance validation
- Security review

This implementation plan provides a structured approach to building a robust, performant, and well-tested k6 extension for PKCS#11 benchmarking.
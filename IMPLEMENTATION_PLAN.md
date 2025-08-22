# xk6-pkcs11 Implementation Plan

## System Architecture Overview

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

## Data Flow for Cryptographic Operations

```mermaid
sequenceDiagram
    participant JS as JavaScript Script
    participant API as JS API Layer
    participant WRAP as PKCS11 Wrapper
    participant SESS as Session Manager
    participant LIB as PKCS11 Library
    participant HSM as SoftHSM/HSM
    participant MET as Metrics
    
    JS->>API: pkcs11.init(libPath, pin)
    API->>WRAP: Initialize library
    WRAP->>LIB: C_Initialize()
    LIB->>HSM: Initialize
    HSM-->>LIB: Success
    LIB-->>WRAP: CKR_OK
    WRAP-->>API: Handle
    API-->>JS: PKCS11 Instance
    
    JS->>API: p.openSession(slotId)
    API->>SESS: CreateSession
    SESS->>LIB: C_OpenSession()
    LIB->>HSM: Open Session
    HSM-->>LIB: Session Handle
    LIB-->>SESS: Session ID
    SESS-->>API: Session Object
    API-->>JS: Session Handle
    
    JS->>API: p.sign(session, key, mechanism, data)
    API->>WRAP: Sign operation
    WRAP->>MET: Start timer
    WRAP->>LIB: C_SignInit()
    LIB->>HSM: Initialize signing
    WRAP->>LIB: C_Sign()
    LIB->>HSM: Perform signature
    HSM-->>LIB: Signature bytes
    LIB-->>WRAP: Signature
    WRAP->>MET: Record metrics
    WRAP-->>API: Base64 signature
    API-->>JS: Signature string
```

## Multi-VU Session Management

```mermaid
graph LR
    subgraph "k6 VUs"
        VU1[VU 1]
        VU2[VU 2]
        VU3[VU 3]
    end
    
    subgraph "Session Pool"
        POOL[Session Manager]
        S1[Session 1]
        S2[Session 2]
        S3[Session 3]
    end
    
    subgraph "PKCS#11 Provider"
        SLOT[Slot 0]
        TOKEN[Token]
    end
    
    VU1 --> POOL
    VU2 --> POOL
    VU3 --> POOL
    
    POOL --> S1
    POOL --> S2
    POOL --> S3
    
    S1 --> SLOT
    S2 --> SLOT
    S3 --> SLOT
    
    SLOT --> TOKEN
```

## Implementation Phases

### Phase 1: Foundation (Week 1)

**Goals:**
- Basic k6 extension structure
- Simple PKCS#11 integration
- One working example

**Deliverables:**
1. Go module setup with dependencies
2. Basic k6 extension registration
3. PKCS#11 library loading and initialization
4. Simple JavaScript API for init/session/sign
5. SoftHSM setup scripts
6. Basic RSA signing example

**Key Files to Create:**
- `go.mod` - Go module definition
- `pkcs11/module.go` - k6 extension entry point
- `pkcs11/pkcs11.go` - Basic PKCS#11 wrapper
- `Makefile` - Build automation
- `examples/simple-sign.js` - Basic example
- `scripts/setup-softhsm.sh` - SoftHSM setup

### Phase 2: Core Operations (Week 2)

**Goals:**
- Complete CRUD operations
- Multiple algorithms
- Proper error handling

**Deliverables:**
1. All four operations: sign, verify, encrypt, decrypt
2. RSA PKCS#1, RSA PSS, ECDSA support
3. Comprehensive error handling
4. Session management improvements
5. Basic metrics integration

**Key Files to Create:**
- `pkcs11/operations.go` - Crypto operations
- `pkcs11/session.go` - Session management
- `pkcs11/types.go` - Type definitions
- `pkcs11/errors.go` - Error handling

### Phase 3: Advanced Features (Week 3)

**Goals:**
- Full algorithm support
- Advanced metrics
- Multi-VU optimization

**Deliverables:**
1. AES-CBC, AES-GCM, HMAC support
2. Complete k6 metrics integration
3. Multi-VU session pooling
4. Performance optimizations
5. Comprehensive testing

**Key Files to Create:**
- `pkcs11/metrics.go` - Metrics implementation
- `pkcs11/algorithms.go` - Algorithm definitions
- `tests/integration_test.go` - Integration tests
- `examples/multi-vu-benchmark.js` - Multi-VU example

## Technical Implementation Details

### Go Module Structure

```go
// go.mod
module github.com/your-org/xk6-pkcs11

go 1.19

require (
    github.com/miekg/pkcs11 v1.1.1
    go.k6.io/k6 v0.45.0
)
```

### k6 Extension Registration

```go
// pkcs11/module.go
package pkcs11

import (
    "go.k6.io/k6/js/modules"
)

func init() {
    modules.Register("k6/x/pkcs11", new(RootModule))
}

type RootModule struct{}

func (*RootModule) NewModuleInstance(vu modules.VU) modules.Instance {
    return &ModuleInstance{
        vu: vu,
    }
}

type ModuleInstance struct {
    vu modules.VU
}

func (mi *ModuleInstance) Exports() modules.Exports {
    return modules.Exports{
        Named: map[string]interface{}{
            "init": mi.init,
        },
    }
}
```

### JavaScript API Interface

```javascript
// Expected JavaScript usage
import pkcs11 from 'k6/x/pkcs11';

export default function() {
    // Initialize PKCS#11
    const p = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
    
    // Open session
    const session = p.openSession(0);
    
    // Login
    p.login(session, pkcs11.CKU_USER, '1234');
    
    // Find signing key
    const key = p.findObject(session, 'test-key', pkcs11.CKO_PRIVATE_KEY);
    
    // Sign data
    const signature = p.sign(session, key, pkcs11.CKM_RSA_PKCS, 'hello world');
    
    // Verify signature
    const pubKey = p.findObject(session, 'test-key', pkcs11.CKO_PUBLIC_KEY);
    const isValid = p.verify(session, pubKey, pkcs11.CKM_RSA_PKCS, 'hello world', signature);
    
    // Cleanup
    p.closeSession(session);
    p.close();
}
```

### Metrics Integration Strategy

```go
// pkcs11/metrics.go
type Metrics struct {
    InitDuration     *metrics.Metric
    SessionDuration  *metrics.Metric
    SignDuration     *metrics.Metric
    VerifyDuration   *metrics.Metric
    EncryptDuration  *metrics.Metric
    DecryptDuration  *metrics.Metric
    OperationCount   *metrics.Metric
    ErrorCount       *metrics.Metric
}

func (m *Metrics) RecordOperation(operation string, duration time.Duration, err error) {
    tags := map[string]string{
        "operation": operation,
    }
    
    if err != nil {
        tags["error"] = "true"
        m.ErrorCount.Add(1, tags)
    } else {
        tags["error"] = "false"
    }
    
    m.OperationCount.Add(1, tags)
    
    switch operation {
    case "sign":
        m.SignDuration.Add(float64(duration.Milliseconds()), tags)
    case "verify":
        m.VerifyDuration.Add(float64(duration.Milliseconds()), tags)
    // ... other operations
    }
}
```

## Build and Test Strategy

### Makefile Structure

```makefile
# Key targets
.PHONY: setup-softhsm build test example clean

setup-softhsm:
	@echo "Setting up SoftHSM..."
	./scripts/setup-softhsm.sh

build:
	@echo "Building k6 with xk6-pkcs11..."
	xk6 build --with github.com/your-org/xk6-pkcs11=.

test:
	@echo "Running tests..."
	go test ./...
	make integration-test

example:
	@echo "Running simple example..."
	./k6 run examples/simple-sign.js

integration-test:
	@echo "Running integration tests..."
	./k6 run examples/comprehensive-test.js
```

### Testing Approach

1. **Unit Tests**: Test individual Go functions with mocked PKCS#11
2. **Integration Tests**: Test with real SoftHSM instance
3. **Performance Tests**: Benchmark operations for baseline metrics
4. **Multi-VU Tests**: Verify concurrent session handling
5. **Long-running Tests**: Memory leak detection

## Risk Mitigation

### Technical Risks

1. **PKCS#11 Library Compatibility**
   - Mitigation: Focus on SoftHSM initially, design for extensibility

2. **Memory Leaks in Long-running Tests**
   - Mitigation: Explicit cleanup, finalizers, memory profiling

3. **Thread Safety with Multiple VUs**
   - Mitigation: Session isolation, proper locking

4. **Performance Overhead from Metrics**
   - Mitigation: Efficient metrics collection, optional detailed metrics

### Implementation Risks

1. **Complex k6 Extension API**
   - Mitigation: Start simple, iterate based on examples

2. **PKCS#11 Error Handling Complexity**
   - Mitigation: Comprehensive error mapping, clear documentation

## Success Criteria

### Phase 1 Success
- [ ] k6 extension compiles and loads
- [ ] Basic RSA signing works end-to-end
- [ ] SoftHSM setup is automated
- [ ] Simple example runs successfully

### Phase 2 Success
- [ ] All four operations work (sign/verify/encrypt/decrypt)
- [ ] Multiple algorithms supported
- [ ] Error handling is robust
- [ ] Basic metrics are collected

### Phase 3 Success
- [ ] Full algorithm matrix implemented
- [ ] Multi-VU benchmarks work correctly
- [ ] Comprehensive metrics available
- [ ] Performance is acceptable for benchmarking
- [ ] Memory usage is stable in long-running tests

## Next Steps

After completing this architectural planning phase, the recommended approach is:

1. **Switch to Code Mode** to begin implementation
2. **Start with Phase 1** - focus on getting a basic working example
3. **Iterate quickly** - get something working before adding complexity
4. **Test early and often** - validate each component as it's built

The architecture provides a solid foundation for building a production-ready k6 extension for PKCS#11 benchmarking.
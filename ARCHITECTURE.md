# xk6-pkcs11 Architecture Documentation

This document provides a comprehensive overview of the xk6-pkcs11 extension architecture, including system design, data flows, implementation details, and real-world performance characteristics.

## 🏗️ System Overview

The xk6-pkcs11 extension is designed as a high-performance, scalable k6 extension that provides comprehensive PKCS#11 benchmarking capabilities. The architecture emphasizes thread safety, performance, and comprehensive metrics collection.

```mermaid
graph TB
    subgraph "k6 Runtime Environment"
        K6[k6 Engine]
        JS[JavaScript Test Scripts]
        VU1[Virtual User 1]
        VU2[Virtual User 2]
        VUN[Virtual User N]
        METRICS[k6 Metrics System]
    end
    
    subgraph "xk6-pkcs11 Extension"
        MOD[module.go<br/>Extension Registration]
        API[JavaScript API Layer]
        WRAP[PKCS11 Wrapper<br/>pkcs11.go]
        SESS[Session Manager]
        OPS[Crypto Operations]
        MET[Metrics Collector<br/>metrics.go]
    end
    
    subgraph "PKCS#11 Provider Layer"
        LIB[PKCS#11 Library<br/>libsofthsm2.so]
        SOFT[SoftHSM Token]
        HSM[Hardware HSM]
        TOKEN[Token Storage]
    end
    
    K6 --> MOD
    JS --> API
    VU1 --> SESS
    VU2 --> SESS
    VUN --> SESS
    
    API --> WRAP
    WRAP --> SESS
    SESS --> OPS
    OPS --> MET
    OPS --> LIB
    
    MET --> METRICS
    
    LIB --> SOFT
    LIB --> HSM
    SOFT --> TOKEN
    HSM --> TOKEN
    
    style K6 fill:#e1f5fe
    style MOD fill:#f3e5f5
    style LIB fill:#fff3e0
    style METRICS fill:#e8f5e8
```

## 🔧 Core Components

### 1. Extension Registration (`module.go`)

The module registration component handles k6 integration and provides the JavaScript API surface.

```mermaid
graph LR
    subgraph "k6 Extension System"
        REG[Extension Registry]
        VU_FACTORY[VU Factory]
    end
    
    subgraph "module.go"
        ROOT[RootModule]
        INST[ModuleInstance]
        EXPORTS[JavaScript Exports]
    end
    
    REG --> ROOT
    ROOT --> VU_FACTORY
    VU_FACTORY --> INST
    INST --> EXPORTS
    
    EXPORTS --> CONSTANTS[PKCS#11 Constants]
    EXPORTS --> INIT[init() Function]
```

**Key Features:**
- Registers extension as `k6/x/pkcs11`
- Creates isolated module instances per VU
- Exports PKCS#11 constants and functions
- Manages metrics registry integration

### 2. PKCS#11 Wrapper (`pkcs11.go`)

The main wrapper provides high-level PKCS#11 operations with comprehensive error handling and metrics collection.

```mermaid
graph TB
    subgraph "PKCS11 Wrapper"
        INIT[Library Initialization]
        GLOBAL[Global State Management]
        SESS_MGR[Session Management]
        OBJ_MGR[Object Management]
        CRYPTO[Cryptographic Operations]
        CLEANUP[Resource Cleanup]
    end
    
    subgraph "Global State"
        CTX_MAP[Context Map]
        INIT_MAP[Initialization Map]
        LOGIN_MAP[Login State Map]
        MUTEX[Synchronization]
    end
    
    subgraph "Operations"
        SIGN[Sign/Verify]
        ENCRYPT[Encrypt/Decrypt]
        DIGEST[Digest/Hash]
        HMAC[HMAC Operations]
    end
    
    INIT --> GLOBAL
    GLOBAL --> CTX_MAP
    GLOBAL --> INIT_MAP
    GLOBAL --> LOGIN_MAP
    GLOBAL --> MUTEX
    
    SESS_MGR --> OBJ_MGR
    OBJ_MGR --> CRYPTO
    
    CRYPTO --> SIGN
    CRYPTO --> ENCRYPT
    CRYPTO --> DIGEST
    CRYPTO --> HMAC
    
    CRYPTO --> CLEANUP
```

**Key Features:**
- Thread-safe global state management
- Per-VU session isolation
- Comprehensive error handling
- Automatic resource cleanup with finalizers

### 3. Metrics System (`metrics.go`)

The metrics system provides comprehensive performance tracking for all PKCS#11 operations.

```mermaid
graph LR
    subgraph "Metrics Collection"
        OPERATION[PKCS#11 Operation]
        TIMER[Duration Timer]
        COUNTER[Operation Counter]
        DATA[Data Size Tracker]
        TAGS[Context Tags]
    end
    
    subgraph "k6 Integration"
        REGISTRY[k6 Metrics Registry]
        SAMPLES[Sample Channel]
        OUTPUT[k6 Output]
    end
    
    OPERATION --> TIMER
    OPERATION --> COUNTER
    OPERATION --> DATA
    OPERATION --> TAGS
    
    TIMER --> REGISTRY
    COUNTER --> REGISTRY
    DATA --> REGISTRY
    TAGS --> REGISTRY
    
    REGISTRY --> SAMPLES
    SAMPLES --> OUTPUT
```

**Metrics Categories:**
- **Count Metrics**: Operation frequency tracking
- **Duration Metrics**: Performance timing (microseconds)
- **Data Metrics**: Input/output data sizes (bytes)
- **Flow Metrics**: Total data processing rates

## 🔄 Data Flow Architecture

### Cryptographic Operation Flow

```mermaid
sequenceDiagram
    participant JS as JavaScript Script
    participant API as JS API Layer
    participant WRAP as PKCS11 Wrapper
    participant SESS as Session Manager
    participant LIB as PKCS11 Library
    participant HSM as SoftHSM/HSM
    participant MET as Metrics System
    
    Note over JS,MET: Initialization Phase
    JS->>API: pkcs11.init(libPath, pin)
    API->>WRAP: Initialize library
    WRAP->>LIB: C_Initialize()
    LIB->>HSM: Initialize provider
    HSM-->>LIB: Success
    LIB-->>WRAP: CKR_OK
    WRAP-->>API: PKCS11 Instance
    API-->>JS: Handle
    
    Note over JS,MET: Session Setup
    JS->>API: p.openSession(slotId)
    API->>SESS: Create session
    SESS->>LIB: C_OpenSession()
    LIB->>HSM: Open session
    HSM-->>LIB: Session handle
    LIB-->>SESS: Session ID
    SESS-->>API: Session object
    API-->>JS: Session handle
    
    Note over JS,MET: Authentication
    JS->>API: p.login(session, userType, pin)
    API->>WRAP: Login operation
    WRAP->>MET: Start metrics
    WRAP->>LIB: C_Login()
    LIB->>HSM: Authenticate
    HSM-->>LIB: Success
    LIB-->>WRAP: CKR_OK
    WRAP->>MET: Record metrics
    WRAP-->>API: Success
    API-->>JS: Logged in
    
    Note over JS,MET: Cryptographic Operation
    JS->>API: p.sign(session, key, mechanism, data)
    API->>WRAP: Sign operation
    WRAP->>MET: Start timer
    WRAP->>LIB: C_SignInit()
    LIB->>HSM: Initialize signing
    HSM-->>LIB: Ready
    WRAP->>LIB: C_Sign()
    LIB->>HSM: Perform signature
    HSM-->>LIB: Signature bytes
    LIB-->>WRAP: Signature
    WRAP->>MET: Record metrics
    WRAP-->>API: Base64 signature
    API-->>JS: Signature string
```

### Multi-VU Session Management

```mermaid
graph TB
    subgraph "k6 Virtual Users"
        VU1[VU 1<br/>Thread 1]
        VU2[VU 2<br/>Thread 2]
        VU3[VU 3<br/>Thread 3]
    end
    
    subgraph "Extension Layer"
        INST1[Module Instance 1]
        INST2[Module Instance 2]
        INST3[Module Instance 3]
    end
    
    subgraph "Global State (Synchronized)"
        CTX[Shared PKCS#11 Context]
        LOGIN[Global Login State]
        MUTEX[Mutex Protection]
    end
    
    subgraph "Per-VU Resources"
        SESS1[Session 1]
        SESS2[Session 2]
        SESS3[Session 3]
        
        KEYS1[Cached Keys 1]
        KEYS2[Cached Keys 2]
        KEYS3[Cached Keys 3]
    end
    
    subgraph "PKCS#11 Provider"
        SLOT[Slot 0]
        TOKEN[Token]
        OBJECTS[Key Objects]
    end
    
    VU1 --> INST1
    VU2 --> INST2
    VU3 --> INST3
    
    INST1 --> CTX
    INST2 --> CTX
    INST3 --> CTX
    
    CTX --> MUTEX
    CTX --> LOGIN
    
    INST1 --> SESS1
    INST2 --> SESS2
    INST3 --> SESS3
    
    SESS1 --> KEYS1
    SESS2 --> KEYS2
    SESS3 --> KEYS3
    
    SESS1 --> SLOT
    SESS2 --> SLOT
    SESS3 --> SLOT
    
    SLOT --> TOKEN
    TOKEN --> OBJECTS
    
    style CTX fill:#ffebee
    style LOGIN fill:#ffebee
    style MUTEX fill:#ffebee
    style SESS1 fill:#e8f5e8
    style SESS2 fill:#e8f5e8
    style SESS3 fill:#e8f5e8
```

## 🎯 Performance Architecture

### Optimization Strategies

1. **Global State Sharing**
   - Single PKCS#11 library initialization
   - Shared authentication state
   - Reduced initialization overhead

2. **Per-VU Isolation**
   - Independent sessions per VU
   - Cached object handles
   - No cross-VU contention

3. **Efficient Metrics Collection**
   - Asynchronous metrics recording
   - Minimal overhead (<1%)
   - Rich contextual tagging

### Real Performance Characteristics

Based on actual benchmarking with SoftHSM:

```mermaid
graph LR
    subgraph "Operation Latencies (microseconds)"
        A[Slot List: 3µs]
        B[Session Open: 2µs]
        C[Login: 833µs]
        D[Sign Init: 141µs]
        E[Sign: 795µs]
        F[Verify Init: 35µs]
        G[Verify: 40µs]
    end
    
    subgraph "Data Throughput"
        H[Input: 84 B/s]
        I[Output: 766 B/s]
        J[Ratio: 9:1]
    end
    
    style C fill:#ffebee
    style E fill:#fff3e0
    style A fill:#e8f5e8
    style B fill:#e8f5e8
```

**Key Insights:**
- Login is the most expensive operation (~833µs)
- Signing is ~20x slower than verification
- Session operations are extremely fast (<3µs)
- Cryptographic output is ~9x larger than input

## 🔒 Security Architecture

### Security Considerations

1. **PIN Management**
   - PINs passed as parameters (not stored)
   - Secure cleanup of sensitive data
   - No PIN logging or persistence

2. **Key Material Protection**
   - Keys remain in PKCS#11 provider
   - No key extraction or caching
   - Proper session cleanup

3. **Session Security**
   - Isolated sessions per VU
   - Automatic logout on cleanup
   - Secure session state management

4. **Error Handling**
   - No sensitive information in error messages
   - Proper error propagation
   - Secure failure modes

### Thread Safety Model

```mermaid
graph TB
    subgraph "Thread Safety Layers"
        VU_ISOLATION[VU Isolation Layer]
        GLOBAL_SYNC[Global Synchronization]
        PKCS11_THREAD[PKCS#11 Thread Safety]
    end
    
    subgraph "Synchronization Primitives"
        MUTEX1[Global Context Mutex]
        MUTEX2[Login State Mutex]
        ATOMIC[Atomic Operations]
    end
    
    subgraph "Isolation Boundaries"
        VU_SESSIONS[Per-VU Sessions]
        VU_OBJECTS[Per-VU Object Cache]
        VU_METRICS[Per-VU Metrics Context]
    end
    
    VU_ISOLATION --> VU_SESSIONS
    VU_ISOLATION --> VU_OBJECTS
    VU_ISOLATION --> VU_METRICS
    
    GLOBAL_SYNC --> MUTEX1
    GLOBAL_SYNC --> MUTEX2
    GLOBAL_SYNC --> ATOMIC
    
    PKCS11_THREAD --> VU_ISOLATION
    VU_ISOLATION --> GLOBAL_SYNC
```

## 📊 Metrics Architecture

### Metrics Collection Pipeline

```mermaid
graph LR
    subgraph "Operation Layer"
        OP[PKCS#11 Operation]
        START[Start Timer]
        END[End Timer]
        DATA[Collect Data Size]
        TAGS[Add Context Tags]
    end
    
    subgraph "Metrics Layer"
        COUNTER[Increment Counter]
        DURATION[Record Duration]
        SIZE[Record Data Size]
        SAMPLE[Create Sample]
    end
    
    subgraph "k6 Integration"
        REGISTRY[Metrics Registry]
        CHANNEL[Sample Channel]
        OUTPUT[k6 Output]
    end
    
    OP --> START
    START --> END
    END --> DATA
    DATA --> TAGS
    
    TAGS --> COUNTER
    TAGS --> DURATION
    TAGS --> SIZE
    
    COUNTER --> SAMPLE
    DURATION --> SAMPLE
    SIZE --> SAMPLE
    
    SAMPLE --> REGISTRY
    REGISTRY --> CHANNEL
    CHANNEL --> OUTPUT
```

### Metrics Taxonomy

```mermaid
graph TB
    subgraph "Metric Types"
        COUNTER[Counters<br/>Operation Frequency]
        TREND[Trends<br/>Duration & Data Size]
        RATE[Rates<br/>Throughput]
    end
    
    subgraph "Operation Categories"
        CORE[Core Operations<br/>Init, Session, Login]
        CRYPTO[Cryptographic<br/>Sign, Verify, Encrypt, Decrypt]
        DIGEST[Digest Operations<br/>Hash, HMAC]
        FLOW[Data Flow<br/>Input/Output Tracking]
    end
    
    subgraph "Context Tags"
        OP_TAG[operation]
        LIB_TAG[lib_path]
        SLOT_TAG[slot_id]
        MECH_TAG[mechanism]
        KEY_TAG[key_type, key_label]
        ERR_TAG[error]
    end
    
    COUNTER --> CORE
    COUNTER --> CRYPTO
    COUNTER --> DIGEST
    
    TREND --> CORE
    TREND --> CRYPTO
    TREND --> DIGEST
    TREND --> FLOW
    
    RATE --> FLOW
    
    CORE --> OP_TAG
    CRYPTO --> MECH_TAG
    CRYPTO --> KEY_TAG
    DIGEST --> MECH_TAG
    
    OP_TAG --> LIB_TAG
    LIB_TAG --> SLOT_TAG
    SLOT_TAG --> ERR_TAG
```

## 🔧 Implementation Details

### Memory Management

1. **Global State**
   - Shared PKCS#11 contexts with reference counting
   - Automatic cleanup on process exit
   - Proper finalization handling

2. **Per-VU Resources**
   - Automatic session cleanup with finalizers
   - Object handle caching with lifecycle management
   - Memory leak prevention

3. **Metrics Memory**
   - Efficient sample creation
   - Minimal memory allocation
   - Garbage collection friendly

### Error Handling Strategy

```mermaid
graph TB
    subgraph "Error Sources"
        PKCS11_ERR[PKCS#11 Library Errors]
        GO_ERR[Go Runtime Errors]
        JS_ERR[JavaScript Errors]
    end
    
    subgraph "Error Processing"
        CONVERT[Error Conversion]
        ENRICH[Context Enrichment]
        TAG[Error Tagging]
    end
    
    subgraph "Error Propagation"
        METRICS[Metrics Recording]
        PANIC[Panic/Exception]
        LOG[Logging]
    end
    
    PKCS11_ERR --> CONVERT
    GO_ERR --> CONVERT
    JS_ERR --> CONVERT
    
    CONVERT --> ENRICH
    ENRICH --> TAG
    
    TAG --> METRICS
    TAG --> PANIC
    TAG --> LOG
```

### Configuration Management

1. **Library Configuration**
   - Dynamic library loading
   - Path resolution and validation
   - Alternative path fallback

2. **Token Configuration**
   - Automatic token discovery
   - Slot enumeration and selection
   - PIN management

3. **Algorithm Configuration**
   - Mechanism selection and validation
   - Parameter handling
   - Fallback strategies

## 🚀 Scalability Architecture

### Horizontal Scaling

The extension is designed for horizontal scaling across multiple VUs:

1. **VU Independence**
   - No shared mutable state between VUs
   - Independent session management
   - Isolated error handling

2. **Resource Efficiency**
   - Shared library initialization
   - Minimal per-VU overhead
   - Efficient memory usage

3. **Performance Linearity**
   - Linear scaling with VU count
   - No bottlenecks in critical paths
   - Optimal resource utilization

### Vertical Scaling

The extension efficiently utilizes system resources:

1. **CPU Utilization**
   - Minimal extension overhead
   - Efficient cryptographic operations
   - Optimized metrics collection

2. **Memory Usage**
   - Controlled memory allocation
   - Proper garbage collection
   - Memory leak prevention

3. **I/O Efficiency**
   - Minimal system calls
   - Efficient PKCS#11 library usage
   - Optimized data handling

## 🔮 Future Architecture Enhancements

### Planned Improvements

1. **Advanced Session Management**
   - Session pooling and reuse
   - Dynamic session allocation
   - Load balancing across sessions

2. **Enhanced Metrics**
   - Real-time metrics streaming
   - Custom aggregation functions
   - Integration with monitoring systems

3. **Extended Algorithm Support**
   - Additional cryptographic algorithms
   - Custom mechanism support
   - Algorithm-specific optimizations

4. **Hardware HSM Integration**
   - Network HSM support
   - High-availability configurations
   - Performance optimizations for hardware

### Architectural Evolution

```mermaid
graph LR
    subgraph "Current Architecture"
        CURRENT[Single Library<br/>Per-VU Sessions<br/>Basic Metrics]
    end
    
    subgraph "Phase 2 Enhancements"
        PHASE2[Session Pooling<br/>Advanced Metrics<br/>Error Recovery]
    end
    
    subgraph "Phase 3 Vision"
        PHASE3[Multi-Provider<br/>Real-time Monitoring<br/>Auto-scaling]
    end
    
    CURRENT --> PHASE2
    PHASE2 --> PHASE3
    
    style CURRENT fill:#e8f5e8
    style PHASE2 fill:#fff3e0
    style PHASE3 fill:#f3e5f5
```

## 📚 Related Documentation

- [Main README](README.md) - Complete project overview
- [Metrics Guide](METRICS.md) - Comprehensive metrics documentation
- [Performance Guide](PERFORMANCE.md) - Benchmarking and optimization
- [API Reference](API.md) - Complete API documentation
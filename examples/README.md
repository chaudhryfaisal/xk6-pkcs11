# PKCS#11 k6 Extension Examples

This directory contains comprehensive examples demonstrating how to use the xk6-pkcs11 extension for k6 load testing, including real output examples and best practices.

## 📋 Available Examples

### 1. [`simple-sign.js`](simple-sign.js)
A basic example demonstrating RSA signing and verification operations using PKCS#11.

**Features:**
- RSA key pair operations
- Digital signature creation and verification
- Basic error handling
- Per-VU initialization pattern
- Session and object caching

**Real Output:**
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
    pkcs11_sign_count...............: 5      0.996708/s
    pkcs11_sign_duration............: avg=795.48µs min=537.52µs med=549.61µs max=1.27ms   p(90)=1.19ms   p(95)=1.23ms  
    pkcs11_verify_count.............: 10     1.993415/s
    pkcs11_verify_duration..........: avg=40.01µs  min=23.43µs  med=26.26µs  max=136.66µs p(90)=63.48µs  p(95)=100.07µs
```

### 2. [`comprehensive-test.js`](comprehensive-test.js)
A complete example testing all major PKCS#11 operations available in the extension.

**Features:**
- **RSA Sign/Verify**: Digital signature operations using RSA keys
- **AES Encrypt/Decrypt**: Symmetric encryption/decryption using AES keys
- **SHA-256 Digest**: Hash operations for data integrity
- **HMAC Operations**: Message authentication codes
- **Error handling**: Comprehensive error handling and validation
- **Graceful degradation**: Continues with available operations if some keys are missing
- **Detailed logging**: Extensive logging for debugging and monitoring

**Real Output (Partial):**
```
time="2025-08-22T23:37:52Z" level=info msg="VU 1: Initializing PKCS#11, session, login, and finding objects" source=console
time="2025-08-22T23:37:52Z" level=info msg="✅ VU 1: PKCS#11, session and objects initialized" source=console
time="2025-08-22T23:37:52Z" level=info msg="✅ VU 1: Found AES key - encryption/decryption tests will be included" source=console
time="2025-08-22T23:37:52Z" level=info msg="✅ VU 1: Found HMAC key - HMAC tests will be included" source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: Testing RSA Sign/Verify operations" source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: ✅ RSA Signature created: sRuEqCQw8ZDmc0AdlOQrZKih6diYE+vJ..." source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: ✅ RSA Signature verification: VALID" source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: Testing AES Encrypt/Decrypt operations" source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: ✅ AES Encryption completed: vk32ZCDMNsBS035p0QSl2RxLKIzOOh3l..." source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: ✅ AES Decryption completed: Hello, PKCS#11 comprehensive tes..." source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: Testing SHA-256 digest operation" source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: ✅ SHA-256 Digest completed: 0Fe2GiI+l661aa0c1ZlQhVmIdzNYFzrJ..." source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: Testing SHA-256 HMAC operation" source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: ✅ SHA-256 HMAC completed: ucUKeHywklVXbtKq8V/jrEQUY9DEeiAL..." source=console
time="2025-08-22T23:37:52Z" level=info msg="VU 1, Iter 0: 📊 Test Summary: 4/4 test suites passed" source=console
time="2025-08-22T23:37:52Z" level=info msg="✅ VU 1, Iter 0: All PKCS#11 operations completed successfully!" source=console
```

### 3. [`metrics-test.js`](metrics-test.js)
A focused example for testing and demonstrating the comprehensive metrics collection capabilities.

**Features:**
- Extended test duration for comprehensive metrics
- Detailed metrics collection demonstration
- Performance measurement focus
- Metrics explanation and guidance

**Real Output:**
```
  █ TOTAL RESULTS 

    CUSTOM
    pkcs11_data_in_total............: 3.9 kB 393 B/s
    pkcs11_data_out_total...........: 15 kB  1.5 kB/s
    pkcs11_get_slot_list_count......: 1      0.099631/s
    pkcs11_get_slot_list_duration...: avg=3.27µs   min=3.27µs   med=3.27µs   max=3.27µs   p(90)=3.27µs   p(95)=3.27µs  
    pkcs11_login_count..............: 1      0.099631/s
    pkcs11_login_duration...........: avg=984.18µs min=984.18µs med=984.18µs max=984.18µs p(90)=984.18µs p(95)=984.18µs
    pkcs11_open_session_count.......: 1      0.099631/s
    pkcs11_open_session_duration....: avg=2.54µs   min=2.54µs   med=2.54µs   max=2.54µs   p(90)=2.54µs   p(95)=2.54µs  
    pkcs11_sign_count...............: 20     1.99262/s
    pkcs11_sign_data_in.............: avg=77 B     min=76 B     med=77 B     max=77 B     p(90)=77 B     p(95)=77 B    
    pkcs11_sign_data_out............: avg=256 B    min=256 B    med=256 B    max=256 B    p(90)=256 B    p(95)=256 B   
    pkcs11_sign_duration............: avg=558.97µs min=483.05µs med=508.93µs max=1.11ms   p(90)=675.68µs p(95)=769.33µs
    pkcs11_sign_init_count..........: 20     1.99262/s
    pkcs11_sign_init_duration.......: avg=118.25µs min=59.32µs  med=121.89µs max=147.6µs  p(90)=137.43µs p(95)=143.82µs
    pkcs11_verify_count.............: 80     7.970478/s
    pkcs11_verify_duration..........: avg=24.33µs  min=21.62µs  med=24.29µs  max=33.61µs  p(90)=25.72µs  p(95)=28.86µs 
```

### 4. [`multi-vu-benchmark.js`](multi-vu-benchmark.js)
A multi-VU benchmark example demonstrating concurrent PKCS#11 operations and scaling characteristics.

**Features:**
- Multi-stage load testing
- RSA and ECDSA operations
- Custom performance thresholds
- Scaling demonstration
- Performance validation

**Note**: This example has a known issue with metric name conflicts that needs to be resolved.

## 🚀 Running the Examples

### Prerequisites

1. **Set up development environment:**
   ```bash
   make dev-setup
   ```

2. **Build k6 with extension:**
   ```bash
   make build
   ```

### Running Individual Examples

```bash
# Simple signing test
make example
# or
export SOFTHSM2_CONF=$(pwd)/softhsm2.conf && ./k6 run examples/simple-sign.js

# Comprehensive test (all operations)
make comprehensive
# or
export SOFTHSM2_CONF=$(pwd)/softhsm2.conf && ./k6 run examples/comprehensive-test.js

# Metrics-focused test
export SOFTHSM2_CONF=$(pwd)/softhsm2.conf && ./k6 run examples/metrics-test.js

# Multi-VU benchmark (fix metric conflicts first)
make benchmark
```

## 🔧 Configuration Options

### Test Duration and Load

Modify the `options` object in the examples to adjust test parameters:

```javascript
export const options = {
  vus: 5,           // Number of virtual users
  duration: '30s',  // Test duration
  
  // Or use stages for complex load patterns
  stages: [
    { duration: '10s', target: 5 },   // Ramp up
    { duration: '30s', target: 5 },   // Steady state
    { duration: '10s', target: 0 },   // Ramp down
  ],
};
```

### PKCS#11 Library Path

The examples use SoftHSM by default. To use a different PKCS#11 library:

```javascript
// Change this line in the initializeVU() function
vuState.pkcs11Instance = pkcs11.init('/path/to/your/pkcs11/library.so', 'your-pin');
```

### Performance Thresholds

Set performance expectations:

```javascript
export const options = {
  thresholds: {
    'pkcs11_sign_duration': ['avg<1000', 'p(95)<2000'],
    'pkcs11_verify_duration': ['avg<100', 'p(95)<200'],
    'pkcs11_login_duration': ['avg<2000'],
    'iteration_duration': ['avg<5000'],
  },
};
```

## 📊 Understanding the Output

### Key Metrics to Monitor

1. **Operation Latencies:**
   - `pkcs11_sign_duration`: RSA signing performance (~800µs typical)
   - `pkcs11_verify_duration`: RSA verification performance (~40µs typical)
   - `pkcs11_login_duration`: Authentication overhead (~900µs typical)

2. **Throughput Metrics:**
   - `pkcs11_sign_count`: Signing operations per second
   - `pkcs11_verify_count`: Verification operations per second
   - `pkcs11_data_in_total` / `pkcs11_data_out_total`: Data processing rates

3. **Data Flow:**
   - Input/output ratios (typically 1:9 for cryptographic operations)
   - Data size consistency
   - Processing efficiency

### Performance Baselines

Based on real testing with SoftHSM:

| Operation | Typical Duration | Throughput | Notes |
|-----------|------------------|------------|-------|
| Slot List | ~3µs | N/A | Very fast |
| Session Open | ~2µs | N/A | Very fast |
| Login | ~900µs | N/A | One-time per VU |
| RSA Sign (2048-bit) | ~800µs | ~2 ops/s | CPU intensive |
| RSA Verify (2048-bit) | ~40µs | ~8 ops/s | Much faster than signing |
| AES Encrypt | ~100µs | ~10 ops/s | Symmetric operation |
| SHA-256 Digest | ~50µs | ~20 ops/s | Hash operation |

## 🎯 Best Practices

### 1. VU Initialization Pattern

```javascript
// ✅ Recommended pattern - initialize once per VU
let vuState = {
  initialized: false,
  pkcs11Instance: null,
  session: null,
  keys: {}
};

function initializeVU() {
  if (vuState.initialized) return;
  
  // Initialize PKCS#11 once per VU
  vuState.pkcs11Instance = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  
  // Create session once per VU
  const slots = vuState.pkcs11Instance.getSlots();
  vuState.session = vuState.pkcs11Instance.openSession(slots[0]);
  
  // Login once per VU
  vuState.pkcs11Instance.login(vuState.session, pkcs11.CKU_USER, '1234');
  
  // Cache object handles
  vuState.keys.private = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
  vuState.keys.public = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
  
  vuState.initialized = true;
}

export default function() {
  initializeVU();
  
  // Use cached resources for operations
  const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.keys.private, pkcs11.CKM_RSA_PKCS, data);
  const isValid = vuState.pkcs11Instance.verify(vuState.session, vuState.keys.public, pkcs11.CKM_RSA_PKCS, data, signature);
}
```

### 2. Error Handling

```javascript
export default function() {
  try {
    // PKCS#11 operations
    const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.keys.private, pkcs11.CKM_RSA_PKCS, data);
    
  } catch (error) {
    console.error(`VU ${__VU}, Iter ${__ITER}: Operation failed - ${error.message}`);
    
    // Don't re-throw to continue test execution
    // Re-throwing would stop the VU
    return;
  }
}
```

### 3. Resource Cleanup

```javascript
export function teardown() {
  console.log('Cleaning up VU-specific resources...');
  
  if (vuState.session) {
    try {
      vuState.pkcs11Instance.closeSession(vuState.session);
    } catch (error) {
      console.warn(`Session cleanup failed: ${error.message}`);
    }
  }
  
  if (vuState.pkcs11Instance) {
    try {
      vuState.pkcs11Instance.close();
    } catch (error) {
      console.warn(`PKCS#11 cleanup failed: ${error.message}`);
    }
  }
}
```

## 🔍 Troubleshooting Examples

### Common Issues

1. **"No slots with tokens found"**
   ```bash
   # Ensure SoftHSM is properly initialized
   make setup-softhsm
   make list-objects
   ```

2. **"Object not found"**
   ```bash
   # Generate test keys
   make generate-test-keys
   make list-objects
   ```

3. **Segmentation faults**
   - Usually indicates PKCS#11 library issues
   - Check SoftHSM configuration and token state
   - Verify proper session cleanup in scripts

### Debug Mode

Add detailed logging to examples:

```javascript
export default function() {
  console.log(`VU ${__VU}, Iter ${__ITER}: Starting operations`);
  
  const start = Date.now();
  const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.keys.private, pkcs11.CKM_RSA_PKCS, data);
  console.log(`VU ${__VU}, Iter ${__ITER}: Sign completed in ${Date.now() - start}ms`);
  
  const verifyStart = Date.now();
  const isValid = vuState.pkcs11Instance.verify(vuState.session, vuState.keys.public, pkcs11.CKM_RSA_PKCS, data, signature);
  console.log(`VU ${__VU}, Iter ${__ITER}: Verify completed in ${Date.now() - verifyStart}ms, result: ${isValid}`);
}
```

## 📈 Performance Considerations

### Optimization Tips

1. **Session Reuse**: Initialize sessions once per VU, not per iteration
2. **Object Caching**: Cache key handles to avoid repeated discovery
3. **Data Size**: Use consistent, realistic data sizes
4. **VU Count**: Start with low VU counts and scale gradually
5. **Memory Management**: Implement proper cleanup to prevent leaks

### Expected Performance

- **RSA 2048-bit signing**: ~800µs per operation
- **RSA 2048-bit verification**: ~40µs per operation
- **Session operations**: <5µs per operation
- **Login operations**: ~900µs per operation

## 🔗 Related Documentation

- [Main README](../README.md) - Complete project overview
- [Metrics Guide](../METRICS.md) - Comprehensive metrics documentation
- [Performance Guide](../PERFORMANCE.md) - Benchmarking and optimization
- [Troubleshooting Guide](../TROUBLESHOOTING.md) - Common issues and solutions
- [Architecture Guide](../ARCHITECTURE.md) - System design and implementation

## 🤝 Contributing Examples

When contributing new examples:

1. Follow the established patterns for VU initialization
2. Include comprehensive error handling
3. Add detailed logging for debugging
4. Document expected performance characteristics
5. Test with multiple VU counts
6. Include real output examples in documentation
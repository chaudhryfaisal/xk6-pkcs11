# PKCS#11 Metrics Documentation

This document provides comprehensive documentation for the xk6-pkcs11 extension's metrics system, including real examples from actual test runs and detailed analysis guidance.

## 📊 Overview

The xk6-pkcs11 extension provides 30+ native k6 metrics that are automatically collected during PKCS#11 operations. These metrics are seamlessly integrated with k6's metrics system and appear in standard k6 output alongside built-in metrics like `http_req_duration`.

## 🎯 Key Features

- **Native k6 Integration**: All metrics appear in standard k6 output
- **Comprehensive Coverage**: Metrics for every PKCS#11 operation
- **Detailed Tagging**: Rich contextual information for filtering and analysis
- **Performance Tracking**: Duration, count, and data size metrics
- **Data Flow Analysis**: Input/output data tracking for throughput analysis

## 📈 Metric Categories

### 1. Core PKCS#11 Operations

#### Slot and Session Management
```
pkcs11_get_slot_list_count......: 1      0.199342/s
pkcs11_get_slot_list_duration...: avg=2.76µs   min=2.76µs   med=2.76µs   max=2.76µs   p(90)=2.76µs   p(95)=2.76µs  
pkcs11_open_session_count.......: 1      0.199342/s
pkcs11_open_session_duration....: avg=2.2µs    min=2.2µs    med=2.2µs    max=2.2µs    p(90)=2.2µs    p(95)=2.2µs   
pkcs11_login_count..............: 1      0.199342/s
pkcs11_login_duration...........: avg=832.62µs min=832.62µs med=832.62µs max=832.62µs p(90)=832.62µs p(95)=832.62µs
```

**Analysis:**
- Slot discovery is very fast (~3µs)
- Session creation is extremely fast (~2µs)
- Login operations are the most expensive (~833µs) due to authentication overhead

### 2. Cryptographic Operations

#### Signing Operations
```
pkcs11_sign_init_count..........: 5      0.996708/s
pkcs11_sign_init_duration.......: avg=141.49µs min=60.4µs   med=146.14µs max=199.57µs p(90)=182.16µs p(95)=190.87µs
pkcs11_sign_count...............: 5      0.996708/s
pkcs11_sign_duration............: avg=795.48µs min=537.52µs med=549.61µs max=1.27ms   p(90)=1.19ms   p(95)=1.23ms  
pkcs11_sign_data_size...........: avg=35 B     min=35 B     med=35 B     max=35 B     p(90)=35 B     p(95)=35 B    
pkcs11_sign_data_in.............: avg=35 B     min=35 B     med=35 B     max=35 B     p(90)=35 B     p(95)=35 B    
pkcs11_sign_data_out............: avg=256 B    min=256 B    med=256 B    max=256 B    p(90)=256 B    p(95)=256 B   
```

**Analysis:**
- Sign initialization: ~141µs average (setup overhead)
- Actual signing: ~795µs average for RSA 2048-bit
- Consistent 256-byte signature output (RSA 2048-bit)
- Input data size varies with test content

#### Verification Operations
```
pkcs11_verify_init_count........: 10     1.993415/s
pkcs11_verify_init_duration.....: avg=35.08µs  min=15.77µs  med=27.99µs  max=75.62µs  p(90)=59.35µs  p(95)=67.48µs 
pkcs11_verify_count.............: 20     3.98683/s
pkcs11_verify_duration..........: avg=40.01µs  min=23.43µs  med=26.26µs  max=136.66µs p(90)=63.48µs  p(95)=100.07µs
pkcs11_verify_data_size.........: avg=25 B     min=14 B     med=25 B     max=35 B     p(90)=35 B     p(95)=35 B    
pkcs11_verify_signature_size....: avg=256 B    min=256 B    med=256 B    max=256 B    p(90)=256 B    p(95)=256 B   
```

**Analysis:**
- Verification is much faster than signing (~40µs vs ~795µs)
- Verification initialization is faster than sign initialization
- Higher verification count due to testing both valid and invalid signatures

### 3. Data Flow Metrics

#### Overall Data Processing
```
pkcs11_data_in_total............: 420 B  84 B/s
pkcs11_data_out_total...........: 3.8 kB 766 B/s
```

**Analysis:**
- Total input: 420 bytes processed
- Total output: 3.8 KB generated (signatures, encrypted data)
- Output/input ratio: ~9:1 (typical for cryptographic operations)

### 4. Extended Metrics Example (10-second test)

From a longer test run with 20 iterations:

```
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
pkcs11_sign_data_size...........: avg=77 B     min=76 B     med=77 B     max=77 B     p(90)=77 B     p(95)=77 B    
pkcs11_sign_duration............: avg=558.97µs min=483.05µs med=508.93µs max=1.11ms   p(90)=675.68µs p(95)=769.33µs
pkcs11_sign_init_count..........: 20     1.99262/s
pkcs11_sign_init_duration.......: avg=118.25µs min=59.32µs  med=121.89µs max=147.6µs  p(90)=137.43µs p(95)=143.82µs
pkcs11_verify_count.............: 80     7.970478/s
pkcs11_verify_data_in...........: avg=60 B     min=44 B     med=60 B     max=77 B     p(90)=77 B     p(95)=77 B    
pkcs11_verify_data_size.........: avg=60 B     min=44 B     med=60 B     max=77 B     p(90)=77 B     p(95)=77 B    
pkcs11_verify_duration..........: avg=24.33µs  min=21.62µs  med=24.29µs  max=33.61µs  p(90)=25.72µs  p(95)=28.86µs 
pkcs11_verify_init_count........: 40     3.985239/s
pkcs11_verify_init_duration.....: avg=21.29µs  min=15.05µs  med=21.08µs  max=42.68µs  p(90)=27.6µs   p(95)=32.02µs 
pkcs11_verify_signature_size....: avg=256 B    min=256 B    med=256 B    max=256 B    p(90)=256 B    p(95)=256 B   
```

## 🏷️ Metric Tags

All metrics include rich contextual tags for detailed analysis:

### Common Tags
- `operation`: The specific PKCS11 operation (e.g., "sign", "verify", "login")
- `lib_path`: Path to the PKCS11 library being used
- `slot_id`: PKCS11 slot identifier
- `error`: "true" if the operation failed (omitted if successful)

### Operation-Specific Tags
- `mechanism`: Cryptographic mechanism used (e.g., "1" for CKM_RSA_PKCS)
- `key_type`: Type of key used (e.g., "0" for RSA)
- `key_label`: Label of the key used (e.g., "test-rsa-key")
- `user_type`: Type of user for login operations
- `already_logged_in`: "true" if login was skipped due to existing session
- `verification_result`: "true"/"false" for verification operations

## 📊 Complete Metrics Reference

### Core PKCS#11 Operations

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_get_slot_list_count` | Counter | Number of GetSlotList calls |
| `pkcs11_get_slot_list_duration` | Trend | Duration of GetSlotList operations |
| `pkcs11_open_session_count` | Counter | Number of OpenSession calls |
| `pkcs11_open_session_duration` | Trend | Duration of OpenSession operations |
| `pkcs11_login_count` | Counter | Number of Login calls |
| `pkcs11_login_duration` | Trend | Duration of Login operations |
| `pkcs11_close_session_count` | Counter | Number of CloseSession calls |
| `pkcs11_close_session_duration` | Trend | Duration of CloseSession operations |

### Object Management Operations

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_find_objects_init_count` | Counter | Number of FindObjectsInit calls |
| `pkcs11_find_objects_init_duration` | Trend | Duration of FindObjectsInit operations |
| `pkcs11_find_objects_count` | Counter | Number of FindObjects calls |
| `pkcs11_find_objects_duration` | Trend | Duration of FindObjects operations |
| `pkcs11_find_objects_final_count` | Counter | Number of FindObjectsFinal calls |
| `pkcs11_find_objects_final_duration` | Trend | Duration of FindObjectsFinal operations |
| `pkcs11_get_attribute_value_count` | Counter | Number of GetAttributeValue calls |
| `pkcs11_get_attribute_value_duration` | Trend | Duration of GetAttributeValue operations |

### Cryptographic Operations

#### Signing Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_sign_init_count` | Counter | Number of SignInit calls |
| `pkcs11_sign_init_duration` | Trend | Duration of SignInit operations |
| `pkcs11_sign_count` | Counter | Number of Sign calls |
| `pkcs11_sign_duration` | Trend | Duration of Sign operations |
| `pkcs11_sign_data_size` | Trend | Size of data being signed (bytes) |
| `pkcs11_sign_data_in` | Trend | Input data size for sign operations |
| `pkcs11_sign_data_out` | Trend | Output signature size for sign operations |

#### Verification Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_verify_init_count` | Counter | Number of VerifyInit calls |
| `pkcs11_verify_init_duration` | Trend | Duration of VerifyInit operations |
| `pkcs11_verify_count` | Counter | Number of Verify calls |
| `pkcs11_verify_duration` | Trend | Duration of Verify operations |
| `pkcs11_verify_data_size` | Trend | Size of data being verified (bytes) |
| `pkcs11_verify_data_in` | Trend | Input data size for verify operations |
| `pkcs11_verify_signature_size` | Trend | Signature size for verify operations |

#### Encryption Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_encrypt_init_count` | Counter | Number of EncryptInit calls |
| `pkcs11_encrypt_init_duration` | Trend | Duration of EncryptInit operations |
| `pkcs11_encrypt_count` | Counter | Number of Encrypt calls |
| `pkcs11_encrypt_duration` | Trend | Duration of Encrypt operations |
| `pkcs11_encrypt_data_size` | Trend | Size of data being encrypted (bytes) |
| `pkcs11_encrypt_data_in` | Trend | Input plaintext size for encrypt operations |
| `pkcs11_encrypt_data_out` | Trend | Output ciphertext size for encrypt operations |

#### Decryption Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_decrypt_init_count` | Counter | Number of DecryptInit calls |
| `pkcs11_decrypt_init_duration` | Trend | Duration of DecryptInit operations |
| `pkcs11_decrypt_count` | Counter | Number of Decrypt calls |
| `pkcs11_decrypt_duration` | Trend | Duration of Decrypt operations |
| `pkcs11_decrypt_data_size` | Trend | Size of data being decrypted (bytes) |
| `pkcs11_decrypt_data_in` | Trend | Input ciphertext size for decrypt operations |
| `pkcs11_decrypt_data_out` | Trend | Output plaintext size for decrypt operations |

### Digest Operations

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_digest_init_count` | Counter | Number of DigestInit calls |
| `pkcs11_digest_init_duration` | Trend | Duration of DigestInit operations |
| `pkcs11_digest_update_count` | Counter | Number of DigestUpdate calls |
| `pkcs11_digest_update_duration` | Trend | Duration of DigestUpdate operations |
| `pkcs11_digest_final_count` | Counter | Number of DigestFinal calls |
| `pkcs11_digest_final_duration` | Trend | Duration of DigestFinal operations |
| `pkcs11_digest_count` | Counter | Number of complete Digest calls |
| `pkcs11_digest_duration` | Trend | Duration of complete Digest operations |
| `pkcs11_digest_data_size` | Trend | Size of data being digested (bytes) |
| `pkcs11_digest_data_in` | Trend | Input data size for digest operations |
| `pkcs11_digest_data_out` | Trend | Output hash size for digest operations |

### HMAC Operations

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_hmac_init_count` | Counter | Number of HMAC init calls |
| `pkcs11_hmac_init_duration` | Trend | Duration of HMAC init operations |
| `pkcs11_hmac_count` | Counter | Number of HMAC calls |
| `pkcs11_hmac_duration` | Trend | Duration of HMAC operations |
| `pkcs11_hmac_data_size` | Trend | Size of data being authenticated (bytes) |
| `pkcs11_hmac_data_in` | Trend | Input data size for HMAC operations |
| `pkcs11_hmac_data_out` | Trend | Output HMAC size for HMAC operations |

### Data Flow Metrics

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_data_in_total` | Counter | Total bytes of input data processed |
| `pkcs11_data_out_total` | Counter | Total bytes of output data produced |
| `pkcs11_data_in_rate` | Rate | Rate of input data processing (bytes/sec) |
| `pkcs11_data_out_rate` | Rate | Rate of output data processing (bytes/sec) |

## 🎯 Usage Examples

### Basic Metrics Collection

```javascript
import pkcs11 from 'k6/x/pkcs11';

export const options = {
  vus: 1,
  duration: '30s',
};

export default function() {
  const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  const slots = p11.getSlots(); // Generates pkcs11_get_slot_list_* metrics
  const session = p11.openSession(slots[0]); // Generates pkcs11_open_session_* metrics
  p11.login(session, pkcs11.CKU_USER, '1234'); // Generates pkcs11_login_* metrics
  
  const key = p11.findObject(session, 'my-key', pkcs11.CKO_PRIVATE_KEY);
  const signature = p11.sign(session, key, pkcs11.CKM_RSA_PKCS, 'test data');
  // Generates pkcs11_sign_init_* and pkcs11_sign_* metrics
}
```

### Filtering Metrics by Tags

You can use k6's built-in filtering to analyze specific scenarios:

```javascript
// In your k6 script options
export const options = {
  thresholds: {
    'pkcs11_sign_duration{mechanism:1}': ['avg<10'], // RSA PKCS#1 signing under 10ms
    'pkcs11_verify_duration{verification_result:true}': ['avg<5'], // Successful verifications under 5ms
    'pkcs11_login_duration': ['avg<1000'], // Login operations under 1 second
    'pkcs11_data_in_total': ['count>0'], // Ensure data is being processed
  },
};
```

### Custom Metrics Analysis

```javascript
import { Trend } from 'k6/metrics';

// Create custom metrics for additional analysis
const customSignLatency = new Trend('custom_sign_latency');

export default function() {
  const start = Date.now();
  // ... PKCS#11 operations
  const signature = p11.sign(session, key, pkcs11.CKM_RSA_PKCS, data);
  customSignLatency.add(Date.now() - start);
}
```

## 📈 Performance Analysis

### Key Performance Indicators

1. **Operation Latency**: Monitor `*_duration` metrics to identify slow operations
2. **Throughput**: Use `*_count` metrics to measure operations per second
3. **Data Processing**: Analyze `*_data_size` metrics for throughput analysis
4. **Error Rates**: Filter by `error:true` tag to monitor failure rates

### Optimization Insights

Based on real metrics analysis:

- **High `login_duration`**: May indicate HSM performance issues or network latency
- **Large `sign_data_size` with high `sign_duration`**: Consider data size optimization
- **Frequent `find_objects_*` calls**: Consider caching object handles
- **High error rates**: Check HSM configuration and network connectivity
- **Inconsistent durations**: May indicate resource contention or HSM load

### Benchmarking Guidelines

1. **Baseline Establishment**: Run single-VU tests to establish baseline performance
2. **Scaling Analysis**: Gradually increase VUs to identify scaling limits
3. **Long-term Stability**: Run extended tests to identify memory leaks or degradation
4. **Algorithm Comparison**: Compare different mechanisms using filtered metrics

## 🔧 Implementation Details

### Metrics Collection Architecture

```mermaid
graph LR
    A[PKCS#11 Operation] --> B[Metrics Collection]
    B --> C[k6 Registry]
    C --> D[k6 Output]
    
    B --> E[Tags Addition]
    E --> F[Context Enrichment]
    F --> C
    
    G[Error Handling] --> H[Error Tags]
    H --> C
```

### Performance Impact

The metrics collection has minimal performance overhead:
- Metrics are collected asynchronously where possible
- Only operations that are actually used generate metrics
- Tag creation is optimized for performance
- Typical overhead: <1% of operation time

### Thread Safety

The metrics implementation is thread-safe and works correctly with k6's VU model:
- Each VU maintains its own metrics context
- Global state is properly synchronized
- No race conditions in metrics collection

## 🛠️ Troubleshooting

### Missing Metrics

If metrics don't appear in k6 output:
1. Ensure the operation is actually being called
2. Check for errors in the k6 console output
3. Verify the PKCS11 library is properly loaded
4. Check that metrics are not filtered out by k6 configuration

### Unexpected Metric Values

- **Zero durations**: May indicate very fast operations or timing issues
- **Large data sizes**: Verify the data being processed is as expected
- **High error rates**: Check PKCS11 library logs and HSM status
- **Missing tags**: Ensure proper session and object initialization

### Performance Issues

If metrics collection impacts performance:
- The overhead should be minimal (<1% typically)
- Check for excessive tag creation
- Consider reducing the number of concurrent VUs
- Monitor memory usage for potential leaks

## 🚀 Future Enhancements

Planned improvements to the metrics system:
- Additional HSM-specific metrics (token info, slot status)
- Histogram metrics for detailed latency analysis
- Custom metric aggregation functions
- Integration with monitoring systems (Prometheus, InfluxDB)
- Real-time metrics streaming for live monitoring

## 📚 Related Documentation

- [Main README](README.md) - Complete project documentation
- [Architecture Guide](ARCHITECTURE.md) - System design and implementation
- [Performance Guide](PERFORMANCE.md) - Benchmarking and optimization
- [k6 Metrics Documentation](https://k6.io/docs/using-k6/metrics/) - k6 metrics system
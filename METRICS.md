# PKCS11 Metrics Documentation

This document describes the comprehensive metrics system implemented for the xk6-pkcs11 extension. The metrics are natively visible in k6 output, similar to built-in metrics like `http_req_duration`.

## Overview

The PKCS11 extension now provides detailed metrics for all PKCS11 operations, including:
- **Count metrics**: Number of times each operation was called
- **Duration metrics**: Time taken for each operation (in milliseconds)
- **Data size metrics**: Amount of data processed (in bytes)

## Available Metrics

### Core PKCS11 Operations

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_get_slot_list_count` | Counter | Number of GetSlotList calls |
| `pkcs11_get_slot_list_duration` | Trend | Duration of GetSlotList operations |
| `pkcs11_open_session_count` | Counter | Number of OpenSession calls |
| `pkcs11_open_session_duration` | Trend | Duration of OpenSession operations |
| `pkcs11_login_count` | Counter | Number of Login calls |
| `pkcs11_login_duration` | Trend | Duration of Login operations |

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

#### Verification Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_verify_init_count` | Counter | Number of VerifyInit calls |
| `pkcs11_verify_init_duration` | Trend | Duration of VerifyInit operations |
| `pkcs11_verify_count` | Counter | Number of Verify calls |
| `pkcs11_verify_duration` | Trend | Duration of Verify operations |
| `pkcs11_verify_data_size` | Trend | Size of data being verified (bytes) |

#### Encryption Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_encrypt_init_count` | Counter | Number of EncryptInit calls |
| `pkcs11_encrypt_init_duration` | Trend | Duration of EncryptInit operations |
| `pkcs11_encrypt_count` | Counter | Number of Encrypt calls |
| `pkcs11_encrypt_duration` | Trend | Duration of Encrypt operations |
| `pkcs11_encrypt_data_size` | Trend | Size of data being encrypted (bytes) |

#### Decryption Operations
| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_decrypt_init_count` | Counter | Number of DecryptInit calls |
| `pkcs11_decrypt_init_duration` | Trend | Duration of DecryptInit operations |
| `pkcs11_decrypt_count` | Counter | Number of Decrypt calls |
| `pkcs11_decrypt_duration` | Trend | Duration of Decrypt operations |
| `pkcs11_decrypt_data_size` | Trend | Size of data being decrypted (bytes) |

### Session Management

| Metric Name | Type | Description |
|-------------|------|-------------|
| `pkcs11_close_session_count` | Counter | Number of CloseSession calls |
| `pkcs11_close_session_duration` | Trend | Duration of CloseSession operations |

## Metric Tags

All metrics include contextual tags for detailed analysis:

### Common Tags
- `operation`: The specific PKCS11 operation (e.g., "sign", "verify", "login")
- `lib_path`: Path to the PKCS11 library being used
- `slot_id`: PKCS11 slot identifier
- `error`: "true" if the operation failed, omitted if successful

### Operation-Specific Tags
- `mechanism`: Cryptographic mechanism used (for crypto operations)
- `key_type`: Type of key used (for crypto operations)
- `key_label`: Label of the key used (for crypto operations)
- `user_type`: Type of user for login operations
- `already_logged_in`: "true" if login was skipped due to existing session
- `verification_result`: "true"/"false" for verification operations

## Usage Examples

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

### Viewing Metrics in k6 Output

When running k6 tests, metrics will appear in the summary output:

```
pkcs11_get_slot_list_count........: 1      1/s
pkcs11_get_slot_list_duration......: avg=2.34ms   min=2.34ms   med=2.34ms   max=2.34ms   p(90)=2.34ms   p(95)=2.34ms
pkcs11_open_session_count..........: 1      1/s
pkcs11_open_session_duration.......: avg=1.23ms   min=1.23ms   med=1.23ms   max=1.23ms   p(90)=1.23ms   p(95)=1.23ms
pkcs11_sign_count..................: 10     10/s
pkcs11_sign_duration...............: avg=5.67ms   min=4.12ms   med=5.45ms   max=8.91ms   p(90)=7.23ms   p(95)=8.12ms
pkcs11_sign_data_size..............: avg=256B     min=128B     med=256B     max=512B     p(90)=384B     p(95)=448B
```

### Filtering Metrics by Tags

You can use k6's built-in filtering to analyze specific scenarios:

```javascript
// In your k6 script options
export const options = {
  thresholds: {
    'pkcs11_sign_duration{mechanism:1}': ['avg<10'], // RSA PKCS#1 signing under 10ms
    'pkcs11_verify_duration{verification_result:true}': ['avg<5'], // Successful verifications under 5ms
  },
};
```

## Performance Analysis

### Key Performance Indicators

1. **Operation Latency**: Monitor `*_duration` metrics to identify slow operations
2. **Throughput**: Use `*_count` metrics to measure operations per second
3. **Data Processing**: Analyze `*_data_size` metrics for throughput analysis
4. **Error Rates**: Filter by `error:true` tag to monitor failure rates

### Optimization Insights

- **High `login_duration`**: May indicate HSM performance issues
- **Large `sign_data_size` with high `sign_duration`**: Consider data size optimization
- **Frequent `find_objects_*` calls**: Consider caching object handles
- **High error rates**: Check HSM configuration and network connectivity

## Implementation Details

### Metrics Collection

Metrics are collected using k6's native metrics system:
- **Counters**: Increment on each operation call
- **Trends**: Record duration and data size measurements
- **Tags**: Provide contextual information for filtering and analysis

### Performance Impact

The metrics collection has minimal performance overhead:
- Metrics are collected asynchronously
- Only operations that are actually used generate metrics
- Tag creation is optimized for performance

### Thread Safety

The metrics implementation is thread-safe and works correctly with k6's VU (Virtual User) model:
- Each VU maintains its own metrics context
- Global state is properly synchronized
- No race conditions in metrics collection

## Troubleshooting

### Missing Metrics

If metrics don't appear in k6 output:
1. Ensure the operation is actually being called
2. Check for errors in the k6 console output
3. Verify the PKCS11 library is properly loaded

### Unexpected Metric Values

- **Zero durations**: May indicate very fast operations or timing issues
- **Large data sizes**: Verify the data being processed is as expected
- **High error rates**: Check PKCS11 library logs and HSM status

### Performance Issues

If metrics collection impacts performance:
- The overhead should be minimal (<1% typically)
- Check for excessive tag creation
- Consider reducing the number of concurrent VUs

## Future Enhancements

Planned improvements to the metrics system:
- Additional HSM-specific metrics (token info, slot status)
- Histogram metrics for detailed latency analysis
- Custom metric aggregation functions
- Integration with monitoring systems (Prometheus, InfluxDB)
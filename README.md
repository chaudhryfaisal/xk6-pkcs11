# xk6-pkcs11: PKCS#11 Benchmarking Extension for k6

A powerful k6 extension for benchmarking PKCS#11 cryptographic operations across Hardware Security Modules (HSMs) and software-based cryptographic providers.

## 🚀 Features

- **Multi-VU Support**: Each Virtual User maintains its own PKCS#11 session for true parallel testing
- **Comprehensive Crypto Operations**: RSA, ECDSA, AES, and HMAC operations with multiple mechanisms
- **Smart Object Caching**: Efficient label-based key discovery with per-VU caching
- **Rich Metrics**: Detailed latency metrics for each operation and mechanism combination
- **Provider Agnostic**: Works with any PKCS#11 provider (SoftHSM, Thales Luna, AWS CloudHSM, Utimaco, etc.)
- **Production Ready**: Memory-efficient, thread-safe, and designed for long-running benchmarks

## 📋 Supported Operations & Algorithms

| Operation | RSA-SHA256 | ECDSA-SHA256 | AES-CBC | AES-GCM | HMAC-SHA256 |
|-----------|------------|--------------|---------|---------|-------------|
| Sign      | ✅         | ✅           | ❌      | ❌      | ✅          |
| Verify    | ✅         | ✅           | ❌      | ❌      | ✅          |
| Encrypt   | ✅         | ❌           | ✅      | ✅      | ❌          |
| Decrypt   | ✅         | ❌           | ✅      | ✅      | ❌          |

## 🛠 Installation

### Prerequisites

- Go 1.19 or later
- xk6 build tool
- PKCS#11 provider (SoftHSM for testing, HSM for production)

### Build the Extension

```bash
# Install xk6
go install go.k6.io/xk6/cmd/xk6@latest

# Build k6 with the PKCS#11 extension
xk6 build --with github.com/your-org/xk6-pkcs11@latest

# The resulting binary will be named 'k6'
```

### SoftHSM Setup (for testing)

```bash
# Install SoftHSM
sudo apt-get install softhsm2  # Ubuntu/Debian
brew install softhsm           # macOS

# Initialize token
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

## 📖 Quick Start

### Basic Usage

```javascript
import pkcs11 from 'k6/x/pkcs11';

export default function() {
    // Create PKCS#11 client
    const client = pkcs11.newClient(
        __ENV.PKCS11_LIB || '/usr/lib/softhsm/libsofthsm2.so',
        __ENV.PKCS11_PIN || '1234'
    );
    
    try {
        // Find cryptographic objects (cached per VU)
        const rsaPrivateKey = client.findObject({
            label: "rsa-signing-key",
            keyType: "RSA",
            class: "PRIVATE_KEY"
        });
        
        const rsaPublicKey = client.findObject({
            label: "rsa-signing-key",  // Same label, different class
            keyType: "RSA",
            class: "PUBLIC_KEY"
        });
        
        // Perform cryptographic operations
        const message = "Hello, PKCS#11 benchmarking!";
        
        // RSA Sign/Verify
        const signature = client.sign(rsaPrivateKey, "RSA-SHA256", message);
        const isValid = client.verify(rsaPublicKey, "RSA-SHA256", message, signature);
        
        console.log(`RSA signature verification: ${isValid}`);
        
        // RSA Encrypt/Decrypt
        const plaintext = "Secret data";
        const ciphertext = client.encrypt(rsaPublicKey, "RSA-PKCS1", plaintext);
        const decrypted = client.decrypt(rsaPrivateKey, "RSA-PKCS1", ciphertext);
        
        console.log(`RSA encryption/decryption: ${decrypted === plaintext}`);
        
    } finally {
        // Always cleanup resources
        client.close();
    }
}
```

### Load Testing Example

```javascript
import pkcs11 from 'k6/x/pkcs11';
import { check } from 'k6';

export let options = {
    vus: 50,              // 50 concurrent virtual users
    duration: '5m',       // Run for 5 minutes
};

export default function() {
    const client = pkcs11.newClient(__ENV.PKCS11_LIB, __ENV.PKCS11_PIN);
    
    try {
        // Cache objects once per VU initialization
        const keys = {
            rsaSign: client.findObject({label: "rsa-signing-key", keyType: "RSA", class: "PRIVATE_KEY"}),
            rsaVerify: client.findObject({label: "rsa-signing-key", keyType: "RSA", class: "PUBLIC_KEY"}),
            aes: client.findObject({label: "aes-encryption-key", keyType: "AES", class: "SECRET_KEY"}),
        };
        
        const testData = `Test data for VU ${__VU} iteration ${__ITER}`;
        
        // RSA operations
        const rsaSignature = client.sign(keys.rsaSign, "RSA-SHA256", testData);
        check(client.verify(keys.rsaVerify, "RSA-SHA256", testData, rsaSignature), {
            'RSA signature valid': (r) => r === true,
        });
        
        // AES operations
        const aesCiphertext = client.encrypt(keys.aes, "AES-CBC", testData);
        check(client.decrypt(keys.aes, "AES-CBC", aesCiphertext), {
            'AES decryption successful': (r) => r === testData,
        });
        
    } finally {
        client.close();
    }
}
```

## 📊 Metrics

The extension automatically collects detailed metrics for each operation:

### Operation-Specific Metrics
- `pkcs11_sign_rsa_sha256_duration` - RSA-SHA256 signing latency
- `pkcs11_verify_rsa_sha256_duration` - RSA-SHA256 verification latency
- `pkcs11_sign_ecdsa_sha256_duration` - ECDSA-SHA256 signing latency
- `pkcs11_encrypt_aes_cbc_duration` - AES-CBC encryption latency
- `pkcs11_decrypt_aes_cbc_duration` - AES-CBC decryption latency
- `pkcs11_encrypt_aes_gcm_duration` - AES-GCM encryption latency
- `pkcs11_decrypt_aes_gcm_duration` - AES-GCM decryption latency
- `pkcs11_sign_hmac_sha256_duration` - HMAC-SHA256 signing latency
- `pkcs11_verify_hmac_sha256_duration` - HMAC-SHA256 verification latency

### System Metrics
- `pkcs11_operation_errors_total` - Total operation errors
- `pkcs11_sessions_active` - Number of active PKCS#11 sessions
- `pkcs11_session_duration` - Session lifetime duration

## ⚙️ Configuration

### Environment Variables

```bash
# Required
export PKCS11_LIB="/path/to/pkcs11/library.so"
export PKCS11_PIN="your-pin"

# Optional
export PKCS11_SLOT_ID="0"
export PKCS11_TOKEN_LABEL="MyToken"
export PKCS11_LOG_LEVEL="INFO"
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
    },
    vus: 10,
    duration: '30s',
};
```

## 🏗 Architecture

The extension is built with a modular architecture designed for performance and reliability:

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
    
    subgraph "PKCS#11 Provider"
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
    
    RSA --> SOFTHSM
    ECDSA --> THALES
    AES --> AWS
    HMAC --> UTIMACO
```

### Key Design Principles

- **Per-VU Sessions**: Each Virtual User maintains its own PKCS#11 session for true parallelism
- **Smart Caching**: Objects are discovered once per VU and cached for the session lifetime
- **Thread Safety**: All operations are thread-safe with no shared mutable state between VUs
- **Resource Management**: Automatic cleanup of sessions and resources on VU termination
- **Error Resilience**: Comprehensive error handling with detailed error reporting

## 🧪 Testing

### Running Tests

```bash
# Unit tests
make test

# Integration tests (requires SoftHSM)
make test-integration

# Performance benchmarks
make benchmark

# All tests
make test-all
```

### Test Coverage

The extension includes comprehensive testing:

- **Unit Tests**: Individual component testing with mocked PKCS#11
- **Integration Tests**: Real PKCS#11 provider testing with SoftHSM
- **Performance Tests**: Latency and throughput benchmarking
- **Concurrency Tests**: Multi-VU stress testing
- **Memory Tests**: Long-running memory leak detection

## 🔒 Security Considerations

- **PIN Protection**: PINs are never logged or exposed in metrics
- **Session Security**: Proper session cleanup prevents resource leaks
- **Memory Safety**: Sensitive data is cleared from memory when possible
- **Error Handling**: Errors don't expose sensitive information

## 🚀 Performance

### Benchmarks

Typical performance characteristics (SoftHSM on modern hardware):

| Operation | Throughput | Latency (p95) |
|-----------|------------|---------------|
| RSA-2048 Sign | ~1,000 ops/sec | ~5ms |
| RSA-2048 Verify | ~15,000 ops/sec | ~1ms |
| ECDSA-P256 Sign | ~8,000 ops/sec | ~1ms |
| ECDSA-P256 Verify | ~4,000 ops/sec | ~2ms |
| AES-256-CBC Encrypt | ~50,000 ops/sec | ~0.1ms |
| AES-256-CBC Decrypt | ~50,000 ops/sec | ~0.1ms |

*Note: Performance varies significantly based on PKCS#11 provider and hardware*

### Optimization Tips

1. **Cache Objects**: Use `findObject()` once per VU, not per operation
2. **Batch Operations**: Group multiple operations in a single VU iteration
3. **Right-size VUs**: Start with low VU count and scale based on provider capacity
4. **Monitor Resources**: Watch HSM CPU/memory usage during testing

## 📚 Documentation

- [**Architecture Guide**](ARCHITECTURE.md) - Detailed system design and architecture
- [**Implementation Plan**](IMPLEMENTATION_PLAN.md) - Development roadmap and technical details
- [**Project Structure**](PROJECT_STRUCTURE.md) - Code organization and file structure
- [**API Reference**](docs/API.md) - Complete JavaScript API documentation
- [**Setup Guide**](docs/SETUP.md) - Installation and configuration instructions
- [**Examples**](examples/) - Usage examples and patterns
- [**Troubleshooting**](docs/TROUBLESHOOTING.md) - Common issues and solutions

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

### Development Setup

```bash
# Clone the repository
git clone https://github.com/your-org/xk6-pkcs11.git
cd xk6-pkcs11

# Install dependencies
make install-deps

# Run tests
make test

# Build the extension
make build
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [miekg/pkcs11](https://github.com/miekg/pkcs11) - Go PKCS#11 library
- [Grafana k6](https://k6.io/) - Modern load testing framework
- [xk6](https://github.com/grafana/xk6) - k6 extension builder

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/your-org/xk6-pkcs11/issues)
- **Discussions**: [GitHub Discussions](https://github.com/your-org/xk6-pkcs11/discussions)
- **Documentation**: [Project Wiki](https://github.com/your-org/xk6-pkcs11/wiki)

---

**Ready to benchmark your PKCS#11 infrastructure?** Start with our [Quick Start Guide](docs/SETUP.md) and explore the [examples](examples/) directory for inspiration.
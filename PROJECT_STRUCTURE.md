# xk6-pkcs11 Project Structure

## Directory Layout

```
xk6-pkcs11/
├── README.md                    # Project overview and quick start
├── ARCHITECTURE.md              # Detailed architecture documentation
├── LICENSE                      # MIT License
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
├── register.go                  # xk6 extension registration
├── Makefile                     # Build automation
├── .gitignore                   # Git ignore rules
├── .github/
│   └── workflows/
│       ├── ci.yml              # Continuous integration
│       └── release.yml         # Release automation
├── cmd/
│   └── example/
│       └── main.go             # Example k6 script
├── pkg/
│   ├── pkcs11/
│   │   ├── client.go           # Main PKCS#11 client
│   │   ├── session.go          # Session management
│   │   ├── cache.go            # Object caching
│   │   ├── errors.go           # Error definitions
│   │   ├── config.go           # Configuration handling
│   │   ├── metrics.go          # Custom metrics
│   │   └── operations/
│   │       ├── rsa.go          # RSA operations
│   │       ├── ecdsa.go        # ECDSA operations
│   │       ├── aes.go          # AES operations
│   │       ├── hmac.go         # HMAC operations
│   │       └── common.go       # Common operation utilities
│   └── k6/
│       ├── module.go           # k6 module implementation
│       ├── api.go              # JavaScript API bindings
│       └── types.go            # Type definitions for JS
├── test/
│   ├── unit/
│   │   ├── client_test.go      # Client unit tests
│   │   ├── cache_test.go       # Cache unit tests
│   │   └── operations_test.go  # Operations unit tests
│   ├── integration/
│   │   ├── softhsm_test.go     # SoftHSM integration tests
│   │   └── benchmark_test.go   # Performance benchmarks
│   └── fixtures/
│       ├── softhsm.conf        # SoftHSM configuration
│       └── setup.sh            # Test environment setup
├── examples/
│   ├── basic/
│   │   └── script.js           # Basic usage example
│   ├── advanced/
│   │   └── script.js           # Advanced usage example
│   └── load-test/
│       └── script.js           # Load testing example
└── docs/
    ├── API.md                  # JavaScript API documentation
    ├── SETUP.md                # Setup and configuration guide
    ├── EXAMPLES.md             # Usage examples
    └── TROUBLESHOOTING.md      # Common issues and solutions
```

## Key Files Description

### Core Implementation Files

#### `register.go` - xk6 Extension Registration
```go
package pkcs11

import (
    "go.k6.io/k6/js/modules"
    "github.com/your-org/xk6-pkcs11/pkg/k6"
)

func init() {
    modules.Register("k6/x/pkcs11", k6.New())
}
```

#### `pkg/k6/module.go` - k6 Module Implementation
- Implements `modules.Module` interface
- Handles module initialization and cleanup
- Manages VU-specific instances

#### `pkg/pkcs11/client.go` - Main PKCS#11 Client
- PKCS#11 library loading and initialization
- Session management coordination
- Operation routing and error handling
- Resource cleanup

#### `pkg/pkcs11/session.go` - Session Management
- Per-VU session creation and management
- Login/logout handling
- Session state tracking
- Cleanup on VU termination

#### `pkg/pkcs11/cache.go` - Object Caching
- Thread-safe object handle caching
- Label-based key discovery
- Cache invalidation strategies
- Memory-efficient storage

### Operation Handlers

#### `pkg/pkcs11/operations/rsa.go`
```go
type RSAOperations struct {
    session pkcs11.SessionHandle
    ctx     *pkcs11.Ctx
}

func (r *RSAOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error)
func (r *RSAOperations) Verify(objectHandle pkcs11.ObjectHandle, mechanism string, data, signature []byte) (bool, error)
func (r *RSAOperations) Encrypt(objectHandle pkcs11.ObjectHandle, mechanism string, plaintext []byte) ([]byte, error)
func (r *RSAOperations) Decrypt(objectHandle pkcs11.ObjectHandle, mechanism string, ciphertext []byte) ([]byte, error)
```

#### `pkg/pkcs11/operations/ecdsa.go`
```go
type ECDSAOperations struct {
    session pkcs11.SessionHandle
    ctx     *pkcs11.Ctx
}

func (e *ECDSAOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error)
func (e *ECDSAOperations) Verify(objectHandle pkcs11.ObjectHandle, mechanism string, data, signature []byte) (bool, error)
```

#### `pkg/pkcs11/operations/aes.go`
```go
type AESOperations struct {
    session pkcs11.SessionHandle
    ctx     *pkcs11.Ctx
}

func (a *AESOperations) Encrypt(objectHandle pkcs11.ObjectHandle, mechanism string, plaintext, iv []byte) ([]byte, error)
func (a *AESOperations) Decrypt(objectHandle pkcs11.ObjectHandle, mechanism string, ciphertext, iv []byte) ([]byte, error)
func (a *AESOperations) GenerateIV(mechanism string) ([]byte, error)
```

#### `pkg/pkcs11/operations/hmac.go`
```go
type HMACOperations struct {
    session pkcs11.SessionHandle
    ctx     *pkcs11.Ctx
}

func (h *HMACOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error)
func (h *HMACOperations) Verify(objectHandle pkcs11.ObjectHandle, mechanism string, data, signature []byte) (bool, error)
```

### JavaScript API Layer

#### `pkg/k6/api.go` - JavaScript Bindings
```go
type PKCS11API struct {
    vu modules.VU
}

func (p *PKCS11API) NewClient(libPath, pin string) *Client
func (p *PKCS11API) GetMetrics() map[string]interface{}

type Client struct {
    client *pkcs11.Client
    vu     modules.VU
}

func (c *Client) FindObject(template map[string]interface{}) *Object
func (c *Client) Sign(object *Object, mechanism string, message []byte) []byte
func (c *Client) Verify(object *Object, mechanism string, message, signature []byte) bool
func (c *Client) Encrypt(object *Object, mechanism string, plaintext []byte, iv []byte) []byte
func (c *Client) Decrypt(object *Object, mechanism string, ciphertext []byte, iv []byte) []byte
func (c *Client) Close()
```

### Configuration and Utilities

#### `pkg/pkcs11/config.go`
```go
type Config struct {
    LibraryPath string
    PIN         string
    SlotID      uint
    TokenLabel  string
    LogLevel    string
}

func LoadConfig() (*Config, error)
func (c *Config) Validate() error
```

#### `pkg/pkcs11/metrics.go`
```go
type MetricsCollector struct {
    registry *metrics.Registry
}

func NewMetricsCollector(registry *metrics.Registry) *MetricsCollector
func (m *MetricsCollector) RecordOperation(operation, mechanism string, duration time.Duration, err error)
func (m *MetricsCollector) RecordSessionEvent(event string)
```

#### `pkg/pkcs11/errors.go`
```go
type PKCS11Error struct {
    Code      uint32
    Message   string
    Operation string
    Timestamp time.Time
}

func (e *PKCS11Error) Error() string
func NewPKCS11Error(code uint32, operation string) *PKCS11Error
```

## Build Configuration

### `go.mod`
```go
module github.com/your-org/xk6-pkcs11

go 1.19

require (
    github.com/miekg/pkcs11 v1.1.1
    go.k6.io/k6 v0.47.0
)

require (
    // Additional dependencies
)
```

### `Makefile`
```makefile
.PHONY: build test clean install-deps

# Build the extension
build:
	xk6 build --with github.com/your-org/xk6-pkcs11=.

# Run tests
test:
	go test ./...

# Run integration tests
test-integration:
	./test/fixtures/setup.sh
	go test ./test/integration/...

# Clean build artifacts
clean:
	rm -f k6

# Install dependencies
install-deps:
	go mod download
	go install go.k6.io/xk6/cmd/xk6@latest

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Generate documentation
docs:
	go doc -all ./pkg/... > docs/API.md
```

## Testing Strategy

### Unit Tests Structure
```
test/unit/
├── client_test.go          # Client functionality
├── cache_test.go           # Object caching
├── session_test.go         # Session management
├── rsa_test.go            # RSA operations
├── ecdsa_test.go          # ECDSA operations
├── aes_test.go            # AES operations
├── hmac_test.go           # HMAC operations
└── metrics_test.go        # Metrics collection
```

### Integration Tests Structure
```
test/integration/
├── softhsm_test.go        # SoftHSM integration
├── concurrent_test.go     # Multi-VU testing
├── longrun_test.go        # Long-running stability
└── benchmark_test.go      # Performance benchmarks
```

### Test Fixtures
```
test/fixtures/
├── softhsm.conf           # SoftHSM configuration
├── setup.sh               # Environment setup script
├── teardown.sh            # Cleanup script
└── keys/                  # Pre-generated test keys
    ├── rsa-2048.key
    ├── ecdsa-p256.key
    └── aes-256.key
```

## Documentation Structure

### User Documentation
- `README.md`: Quick start and overview
- `docs/SETUP.md`: Installation and configuration
- `docs/API.md`: Complete JavaScript API reference
- `docs/EXAMPLES.md`: Usage examples and patterns
- `docs/TROUBLESHOOTING.md`: Common issues and solutions

### Developer Documentation
- `ARCHITECTURE.md`: System design and architecture
- `CONTRIBUTING.md`: Development guidelines
- `docs/DEVELOPMENT.md`: Development environment setup
- Inline code documentation with Go doc comments

## Release Strategy

### Version Management
- Semantic versioning (v1.0.0, v1.1.0, etc.)
- Git tags for releases
- Automated changelog generation

### CI/CD Pipeline
- Automated testing on multiple Go versions
- Cross-platform builds (Linux, macOS, Windows)
- Security scanning and dependency updates
- Automated releases to GitHub

### Distribution
- GitHub Releases with pre-built binaries
- Docker images for testing environments
- Documentation hosting on GitHub Pages
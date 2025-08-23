# Troubleshooting Guide

This comprehensive troubleshooting guide covers common issues, error scenarios, and solutions for the xk6-pkcs11 extension, based on real-world usage and testing experience.

## 🚨 Common Issues and Solutions

### 1. Library Loading Issues

#### Error: "Failed to load PKCS#11 library"
```
panic: Failed to load PKCS#11 library: /usr/lib/softhsm/libsofthsm2.so
```

**Causes:**
- PKCS#11 library not installed
- Incorrect library path
- Permission issues
- Architecture mismatch

**Solutions:**

1. **Install SoftHSM:**
   ```bash
   # Ubuntu/Debian
   sudo apt-get update && sudo apt-get install -y softhsm2
   
   # CentOS/RHEL
   sudo yum install -y softhsm
   
   # macOS
   brew install softhsm
   ```

2. **Find correct library path:**
   ```bash
   # Common locations
   find /usr -name "libsofthsm2.so" 2>/dev/null
   
   # Alternative paths to try:
   /usr/lib/softhsm/libsofthsm2.so
   /usr/lib/x86_64-linux-gnu/softhsm/libsofthsm2.so
   /usr/local/lib/softhsm/libsofthsm2.so
   /opt/homebrew/lib/softhsm/libsofthsm2.so
   /usr/lib64/pkcs11/libsofthsm2.so
   ```

3. **Check permissions:**
   ```bash
   ls -la /usr/lib/softhsm/libsofthsm2.so
   # Should be readable by your user
   ```

4. **Verify architecture:**
   ```bash
   file /usr/lib/softhsm/libsofthsm2.so
   ldd /usr/lib/softhsm/libsofthsm2.so
   ```

### 2. Token and Slot Issues

#### Error: "No slots with tokens found"
```javascript
time="2025-08-22T23:37:40Z" level=error msg="No slots with tokens found" source=console
```

**Causes:**
- SoftHSM not initialized
- Missing token configuration
- Incorrect SOFTHSM2_CONF environment variable

**Solutions:**

1. **Initialize SoftHSM:**
   ```bash
   make setup-softhsm
   # or manually:
   export SOFTHSM2_CONF=$(pwd)/softhsm2.conf
   softhsm2-util --init-token --slot 0 --label "test-token" --pin 1234 --so-pin 1234
   ```

2. **Check token status:**
   ```bash
   export SOFTHSM2_CONF=$(pwd)/softhsm2.conf
   softhsm2-util --show-slots
   ```

3. **Verify configuration:**
   ```bash
   cat softhsm2.conf
   # Should contain:
   # directories.tokendir = ./tokens
   # objectstore.backend = file
   ```

4. **List available slots in JavaScript:**
   ```javascript
   const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
   const slots = p11.getSlots();
   console.log(`Found ${slots.length} slots:`, slots);
   ```

### 3. Authentication Issues

#### Error: "Failed to login"
```
panic: Failed to login: pkcs11: 0x160: CKR_PIN_INCORRECT
```

**Causes:**
- Incorrect PIN
- Token locked
- User already logged in
- SO PIN used instead of user PIN

**Solutions:**

1. **Verify PIN:**
   ```bash
   # Check if PIN is correct
   pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 --list-objects
   ```

2. **Check token status:**
   ```bash
   softhsm2-util --show-slots
   # Look for token state information
   ```

3. **Reset token if locked:**
   ```bash
   softhsm2-util --delete-token --token "test-token"
   softhsm2-util --init-token --slot 0 --label "test-token" --pin 1234 --so-pin 1234
   ```

4. **Handle already logged in scenario:**
   ```javascript
   try {
     p11.login(session, pkcs11.CKU_USER, '1234');
   } catch (error) {
     if (error.message.includes('CKR_USER_ALREADY_LOGGED_IN')) {
       console.log('User already logged in, continuing...');
     } else {
       throw error;
     }
   }
   ```

### 4. Object Discovery Issues

#### Error: "Object not found"
```
panic: Object not found: label=test-rsa-key, class=3
```

**Causes:**
- Keys not generated
- Incorrect object label
- Wrong object class
- Case sensitivity issues

**Solutions:**

1. **Generate test keys:**
   ```bash
   make generate-test-keys
   # or manually:
   pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 \
     --keypairgen --key-type rsa:2048 --label "test-rsa-key" --id 01
   ```

2. **List available objects:**
   ```bash
   make list-objects
   # or manually:
   pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 --list-objects
   ```

3. **Check object labels and classes:**
   ```javascript
   // Ensure exact label match (case-sensitive)
   const privateKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
   const publicKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
   ```

4. **Verify object classes:**
   ```javascript
   // Available object classes:
   pkcs11.CKO_PRIVATE_KEY  // 3
   pkcs11.CKO_PUBLIC_KEY   // 2
   pkcs11.CKO_SECRET_KEY   // 4
   ```

### 5. Build and Compilation Issues

#### Error: "CGO_ENABLED=0 but CGO required"
```
# github.com/miekg/pkcs11
cgo: C compiler "gcc" not found: exec: "gcc": executable file not found in $PATH
```

**Causes:**
- CGO disabled
- Missing C compiler
- Missing development headers

**Solutions:**

1. **Enable CGO:**
   ```bash
   export CGO_ENABLED=1
   make build
   ```

2. **Install build tools:**
   ```bash
   # Ubuntu/Debian
   sudo apt-get install -y build-essential
   
   # CentOS/RHEL
   sudo yum groupinstall -y "Development Tools"
   
   # macOS
   xcode-select --install
   ```

3. **Install development headers:**
   ```bash
   # Ubuntu/Debian
   sudo apt-get install -y libsofthsm2-dev
   
   # CentOS/RHEL
   sudo yum install -y softhsm-devel
   ```

#### Error: "xk6 command not found"
```bash
make: xk6: command not found
```

**Solution:**
```bash
go install go.k6.io/xk6/cmd/xk6@latest
# Ensure $GOPATH/bin is in your PATH
export PATH=$PATH:$(go env GOPATH)/bin
```

### 6. Runtime Issues

#### Error: Segmentation Fault
```
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x10 pc=0xcbef86]
```

**Causes:**
- PKCS#11 library issues
- Improper session cleanup
- Memory corruption
- Thread safety violations

**Solutions:**

1. **Check PKCS#11 library:**
   ```bash
   # Verify library integrity
   ldd /usr/lib/softhsm/libsofthsm2.so
   ```

2. **Implement proper cleanup:**
   ```javascript
   export function teardown() {
     if (vuState.session) {
       vuState.pkcs11Instance.closeSession(vuState.session);
     }
     if (vuState.pkcs11Instance) {
       vuState.pkcs11Instance.close();
     }
   }
   ```

3. **Use defensive programming:**
   ```javascript
   export default function() {
     try {
       // PKCS#11 operations
     } catch (error) {
       console.error(`Operation failed: ${error.message}`);
       // Don't re-throw to avoid stopping the test
     }
   }
   ```

#### Error: "metric already exists"
```
GoError: metric 'pkcs11_sign_duration' already exists but with a value type time, instead of default
```

**Cause:**
- Conflicting custom metrics with built-in metrics

**Solution:**
```javascript
// ❌ Don't create metrics that conflict with built-in ones
const signDuration = new Trend('pkcs11_sign_duration'); // Conflicts!

// ✅ Use different names for custom metrics
const customSignDuration = new Trend('custom_sign_duration');
const appSignLatency = new Trend('app_sign_latency');
```

### 7. Performance Issues

#### Issue: Very slow operations
```
pkcs11_sign_duration: avg=10000µs (expected ~800µs)
```

**Causes:**
- HSM overload
- Network latency
- Resource contention
- Inefficient test design

**Solutions:**

1. **Check system resources:**
   ```bash
   top -p $(pgrep k6)
   iostat -x 1
   free -h
   ```

2. **Reduce VU count:**
   ```javascript
   export const options = {
     vus: 1, // Start with single VU
     duration: '30s',
   };
   ```

3. **Optimize test script:**
   ```javascript
   // ✅ Cache objects per VU
   let vuState = { initialized: false, keys: {} };
   
   function initializeVU() {
     if (!vuState.initialized) {
       // Initialize once per VU
       vuState.keys.private = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
       vuState.initialized = true;
     }
   }
   ```

#### Issue: Memory leaks
```
Memory usage growing: 100MB -> 200MB -> 400MB
```

**Solutions:**

1. **Implement proper cleanup:**
   ```javascript
   export function teardown() {
     // Clean up VU-specific resources
     if (vuState.session) {
       vuState.pkcs11Instance.closeSession(vuState.session);
       vuState.session = null;
     }
     if (vuState.pkcs11Instance) {
       vuState.pkcs11Instance.close();
       vuState.pkcs11Instance = null;
     }
   }
   ```

2. **Monitor memory usage:**
   ```bash
   # During test execution
   watch -n 1 'ps aux | grep k6'
   ```

## 🔧 Debugging Techniques

### 1. Enable Verbose Logging

```javascript
export default function() {
  console.log(`VU ${__VU}, Iter ${__ITER}: Starting PKCS#11 operations`);
  
  try {
    const start = Date.now();
    const signature = p11.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, data);
    console.log(`VU ${__VU}, Iter ${__ITER}: Sign completed in ${Date.now() - start}ms`);
    
    const verifyStart = Date.now();
    const isValid = p11.verify(session, publicKey, pkcs11.CKM_RSA_PKCS, data, signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: Verify completed in ${Date.now() - verifyStart}ms, result: ${isValid}`);
    
  } catch (error) {
    console.error(`VU ${__VU}, Iter ${__ITER}: Error - ${error.message}`);
    throw error;
  }
}
```

### 2. Environment Debugging

```bash
# Check environment variables
echo "SOFTHSM2_CONF: $SOFTHSM2_CONF"
echo "CGO_ENABLED: $CGO_ENABLED"

# Verify SoftHSM configuration
cat $SOFTHSM2_CONF

# Check token status
softhsm2-util --show-slots

# List objects
pkcs11-tool --module /usr/lib/softhsm/libsofthsm2.so --login --pin 1234 --list-objects
```

### 3. System-level Debugging

```bash
# Check library dependencies
ldd /usr/lib/softhsm/libsofthsm2.so

# Monitor system calls
strace -e trace=open,openat ./k6 run examples/simple-sign.js 2>&1 | grep softhsm

# Monitor file access
lsof -p $(pgrep k6) | grep softhsm
```

## 📊 Error Analysis and Monitoring

### Common Error Patterns

#### 1. PKCS#11 Error Codes
```javascript
// Common PKCS#11 errors and their meanings:
// CKR_PIN_INCORRECT (0x160) - Wrong PIN
// CKR_USER_ALREADY_LOGGED_IN (0x100) - Already authenticated
// CKR_TOKEN_NOT_PRESENT (0xE0) - No token in slot
// CKR_OBJECT_HANDLE_INVALID (0x82) - Invalid object handle
// CKR_MECHANISM_INVALID (0x70) - Unsupported mechanism
```

#### 2. Error Handling Best Practices
```javascript
export default function() {
  try {
    // PKCS#11 operations
    const signature = p11.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, data);
    
  } catch (error) {
    // Log error details
    console.error(`PKCS#11 error: ${error.message}`);
    
    // Check for specific error types
    if (error.message.includes('CKR_PIN_INCORRECT')) {
      console.error('Authentication failed - check PIN');
    } else if (error.message.includes('CKR_OBJECT_HANDLE_INVALID')) {
      console.error('Invalid object handle - reinitialize objects');
    }
    
    // Don't re-throw to continue test execution
    return;
  }
}
```

### Error Rate Monitoring

```javascript
import { Rate } from 'k6/metrics';

const errorRate = new Rate('pkcs11_errors');

export default function() {
  try {
    // PKCS#11 operations
    const signature = p11.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, data);
    errorRate.add(false); // Success
    
  } catch (error) {
    errorRate.add(true); // Error
    console.error(`Error: ${error.message}`);
  }
}

export const options = {
  thresholds: {
    'pkcs11_errors': ['rate<0.1'], // Less than 10% error rate
  },
};
```

## 🛠️ Advanced Troubleshooting

### 1. Custom Diagnostics

```javascript
// Diagnostic function to check PKCS#11 state
function diagnosticCheck() {
  try {
    console.log('=== PKCS#11 Diagnostic Check ===');
    
    // Check library loading
    const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
    console.log('✅ Library loaded successfully');
    
    // Check slot availability
    const slots = p11.getSlots();
    console.log(`✅ Found ${slots.length} slots:`, slots);
    
    // Check session creation
    const session = p11.openSession(slots[0]);
    console.log('✅ Session created successfully');
    
    // Check authentication
    p11.login(session, pkcs11.CKU_USER, '1234');
    console.log('✅ Login successful');
    
    // Check object discovery
    const privateKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
    console.log('✅ Private key found');
    
    const publicKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
    console.log('✅ Public key found');
    
    // Test basic operation
    const signature = p11.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, 'test');
    console.log('✅ Signing operation successful');
    
    const isValid = p11.verify(session, publicKey, pkcs11.CKM_RSA_PKCS, 'test', signature);
    console.log(`✅ Verification successful: ${isValid}`);
    
    // Cleanup
    p11.closeSession(session);
    p11.close();
    console.log('✅ Cleanup successful');
    
    console.log('=== All checks passed ===');
    
  } catch (error) {
    console.error(`❌ Diagnostic failed: ${error.message}`);
    throw error;
  }
}

export function setup() {
  diagnosticCheck();
}
```

### 2. Performance Profiling

```javascript
import { Trend } from 'k6/metrics';

const operationBreakdown = {
  init: new Trend('op_init_time'),
  findKey: new Trend('op_find_key_time'),
  sign: new Trend('op_sign_time'),
  verify: new Trend('op_verify_time'),
  cleanup: new Trend('op_cleanup_time'),
};

export default function() {
  let start = Date.now();
  
  // Measure initialization
  const p11 = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  operationBreakdown.init.add(Date.now() - start);
  
  // Measure key discovery
  start = Date.now();
  const privateKey = p11.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
  operationBreakdown.findKey.add(Date.now() - start);
  
  // Measure signing
  start = Date.now();
  const signature = p11.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, data);
  operationBreakdown.sign.add(Date.now() - start);
  
  // Continue with other operations...
}
```

## 📋 Troubleshooting Checklist

### Pre-Test Checklist
- [ ] SoftHSM installed and configured
- [ ] Test keys generated
- [ ] Environment variables set
- [ ] Library path verified
- [ ] Build successful

### Runtime Issue Checklist
- [ ] Check error messages for PKCS#11 error codes
- [ ] Verify token and slot status
- [ ] Check object availability
- [ ] Monitor resource usage
- [ ] Review test script logic

### Performance Issue Checklist
- [ ] Baseline single-VU performance
- [ ] Check for memory leaks
- [ ] Verify proper cleanup
- [ ] Monitor system resources
- [ ] Optimize test design

### Post-Issue Checklist
- [ ] Document the issue and solution
- [ ] Update test scripts if needed
- [ ] Verify fix with test run
- [ ] Share knowledge with team

## 🆘 Getting Help

### Information to Collect

When reporting issues, please include:

1. **Environment Information:**
   ```bash
   uname -a
   go version
   ./k6 version
   softhsm2-util --version
   ```

2. **Configuration:**
   ```bash
   cat softhsm2.conf
   echo $SOFTHSM2_CONF
   softhsm2-util --show-slots
   ```

3. **Error Details:**
   - Complete error message
   - Stack trace if available
   - Test script that reproduces the issue
   - k6 output with verbose logging

4. **System State:**
   ```bash
   ps aux | grep k6
   free -h
   df -h
   ```

### Community Resources

- [k6 Community Forum](https://community.k6.io/)
- [GitHub Issues](https://github.com/grafana/xk6-pkcs11/issues)
- [k6 Documentation](https://k6.io/docs/)
- [PKCS#11 Specification](http://docs.oasis-open.org/pkcs11/pkcs11-base/v2.40/)

## 📚 Related Documentation

- [Main README](README.md) - Complete project overview
- [Performance Guide](PERFORMANCE.md) - Benchmarking and optimization
- [Metrics Guide](METRICS.md) - Comprehensive metrics documentation
- [Architecture Guide](ARCHITECTURE.md) - System design and implementation
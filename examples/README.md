# PKCS#11 k6 Extension Examples

This directory contains examples demonstrating how to use the xk6-pkcs11 extension for k6 load testing.

## Examples

### 1. simple-sign.js
A basic example that demonstrates RSA signing and verification operations using PKCS#11.

**Features:**
- RSA key pair operations
- Digital signature creation and verification
- Basic error handling
- Per-VU initialization pattern

### 2. comprehensive-test.js
A complete example that tests all major PKCS#11 operations available in the extension.

**Features:**
- **RSA Sign/Verify**: Digital signature operations using RSA keys
- **AES Encrypt/Decrypt**: Symmetric encryption/decryption using AES keys
- **Error handling**: Comprehensive error handling and validation
- **Graceful degradation**: Continues with available operations if some keys are missing
- **Detailed logging**: Extensive logging for debugging and monitoring

## Prerequisites

### 1. SoftHSM Setup
Before running these examples, you need to set up SoftHSM with the required keys:

```bash
# Run the setup script
./scripts/setup-softhsm.sh
```

This script will:
- Initialize SoftHSM token
- Create RSA key pair (for sign/verify operations)
- Create AES key (for encrypt/decrypt operations)

### 2. Required Keys

The examples expect the following objects in the PKCS#11 token:

| Object Label | Type | Purpose |
|--------------|------|---------|
| `test-rsa-key` | RSA Key Pair | Digital signatures (sign/verify) |
| `test-aes-key` | AES Secret Key | Symmetric encryption (encrypt/decrypt) |

## Running the Examples

### Basic Sign/Verify Test
```bash
k6 run examples/simple-sign.js
```

### Comprehensive Test (All Operations)
```bash
k6 run examples/comprehensive-test.js
```

## Example Output

### Successful Run
```
VU 1: Initializing PKCS#11, session, login, and finding objects
✅ VU 1: PKCS#11, session and objects initialized
✅ VU 1: Found AES key - encryption/decryption tests will be included
VU 1, Iter 1: Starting comprehensive PKCS#11 test with data: "Hello, PKCS#11 comprehensive test from k6! VU 1, I..."
VU 1, Iter 1: Testing RSA Sign/Verify operations
VU 1, Iter 1: ✅ RSA Signature created: dGVzdCBzaWduYXR1cmUgZGF0YQ==...
VU 1, Iter 1: ✅ RSA Signature verification: VALID
VU 1, Iter 1: ✅ RSA Invalid data verification: INVALID (should be INVALID)
VU 1, Iter 1: ✅ RSA Sign/Verify test completed successfully
VU 1, Iter 1: Testing AES Encrypt/Decrypt operations
VU 1, Iter 1: ✅ AES Encryption completed: YWJjZGVmZ2hpams=...
VU 1, Iter 1: ✅ AES Decryption completed: Hello, PKCS#11 comprehensive test...
VU 1, Iter 1: ✅ AES Encrypt/Decrypt test completed successfully
VU 1, Iter 1: 📊 Test Summary: 2/2 test suites passed
✅ VU 1, Iter 1: All PKCS#11 operations completed successfully!
```

### Graceful Degradation (Missing AES Key)
```
VU 1: AES key not found, encryption/decryption tests will be skipped: Object not found: label=test-aes-key, class=4
⚠️  VU 1: AES key not found - only sign/verify tests will be performed
VU 1, Iter 1: ⚠️  Skipping AES Encrypt/Decrypt test - AES key not available
VU 1, Iter 1: 📊 Test Summary: 1/1 test suites passed
✅ VU 1, Iter 1: All PKCS#11 operations completed successfully!
```

## Configuration Options

### Test Duration and Load
Modify the `options` object in the examples to adjust test parameters:

```javascript
export const options = {
  vus: 5,           // Number of virtual users
  duration: '30s',  // Test duration
};
```

### PKCS#11 Library Path
The examples use SoftHSM by default. To use a different PKCS#11 library:

```javascript
// Change this line in the initializeVU() function
vuState.pkcs11Instance = pkcs11.init('/path/to/your/pkcs11/library.so', 'your-pin');
```

### Supported Mechanisms

The extension supports the following PKCS#11 mechanisms:

| Mechanism | Constant | Purpose |
|-----------|----------|---------|
| RSA PKCS#1 v1.5 | `pkcs11.CKM_RSA_PKCS` | RSA signatures |
| RSA PSS | `pkcs11.CKM_RSA_PKCS_PSS` | RSA PSS signatures |
| ECDSA | `pkcs11.CKM_ECDSA` | Elliptic curve signatures |
| AES CBC | `pkcs11.CKM_AES_CBC` | AES encryption with CBC mode |
| AES GCM | `pkcs11.CKM_AES_GCM` | AES encryption with GCM mode |

## Troubleshooting

### Common Issues

1. **"No slots with tokens found"**
   - Ensure SoftHSM is properly initialized
   - Run the setup script: `./scripts/setup-softhsm.sh`

2. **"Object not found"**
   - Verify that the required keys exist in the token
   - Check key labels match exactly (case-sensitive)

3. **"Failed to initialize PKCS#11"**
   - Verify the PKCS#11 library path is correct
   - Ensure the library file exists and is readable

4. **"Failed to login"**
   - Check that the PIN is correct
   - Verify the token is not locked

### Debug Mode
For additional debugging information, you can add more detailed logging by modifying the examples or checking the k6 logs with increased verbosity.

## Performance Considerations

- **VU Initialization**: PKCS#11 contexts are initialized once per VU, not per iteration
- **Session Management**: Sessions are reused across iterations within the same VU
- **Key Caching**: Keys are found once during VU initialization and reused
- **Memory Usage**: The extension manages PKCS#11 contexts efficiently to minimize memory overhead

## Security Notes

- These examples use hardcoded PINs for demonstration purposes
- In production, use secure PIN management
- Consider using environment variables for sensitive configuration
- Ensure proper key lifecycle management in your PKCS#11 implementation
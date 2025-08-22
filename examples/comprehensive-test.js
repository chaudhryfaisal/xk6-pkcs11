import { sleep } from 'k6';
import pkcs11 from 'k6/x/pkcs11';
import encoding from 'k6/encoding';

export const options = {
  vus: 1,
  duration: '5s',
};

// Per-VU state - initialized once per VU
let vuState = {
  initialized: false,
  pkcs11Instance: null,
  session: null,
  rsaPrivateKey: null,
  rsaPublicKey: null,
  aesKey: null,
  hmacKey: null
};

export function setup() {
  console.log("Setup function - PKCS#11 comprehensive test will be initialized per VU");
  console.log("This test will cover: Sign, Verify, Encrypt, Decrypt, Digest, and HMAC operations");
  return { message: 'Setup complete' };
}

function initializeVU() {
  if (vuState.initialized) {
    return;
  }
  
  console.log(`VU ${__VU}: Initializing PKCS#11, session, login, and finding objects`);
  
  try {
    // Initialize PKCS#11 once per VU (not per iteration)
    vuState.pkcs11Instance = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
    
    // Get available slots and use the first one with a token
    const slots = vuState.pkcs11Instance.getSlots();
    if (slots.length === 0) {
      throw new Error('No slots with tokens found');
    }
    const slotID = slots[0];
    
    // Open session (once per VU)
    vuState.session = vuState.pkcs11Instance.openSession(slotID);
    
    // Login as user (once per VU)
    vuState.pkcs11Instance.login(vuState.session, pkcs11.CKU_USER, '1234');
    
    // Find RSA private key for signing (once per VU)
    vuState.rsaPrivateKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
    
    // Find RSA public key for verification (once per VU)
    vuState.rsaPublicKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
    
    // Find AES key for encryption/decryption (once per VU)
    try {
      vuState.aesKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-aes-key', pkcs11.CKO_SECRET_KEY);
    } catch (error) {
      console.warn(`VU ${__VU}: AES key not found, encryption/decryption tests will be skipped: ${error.message}`);
      vuState.aesKey = null;
    }
    
    // Find HMAC key for HMAC operations (once per VU)
    try {
      vuState.hmacKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-hmac-key', pkcs11.CKO_SECRET_KEY);
    } catch (error) {
      console.warn(`VU ${__VU}: HMAC key not found, HMAC tests will be skipped: ${error.message}`);
      vuState.hmacKey = null;
    }
    
    vuState.initialized = true;
    console.log(`✅ VU ${__VU}: PKCS#11, session and objects initialized`);
    
    if (vuState.aesKey) {
      console.log(`✅ VU ${__VU}: Found AES key - encryption/decryption tests will be included`);
    } else {
      console.log(`⚠️  VU ${__VU}: AES key not found - encryption/decryption tests will be skipped`);
    }
    
    if (vuState.hmacKey) {
      console.log(`✅ VU ${__VU}: Found HMAC key - HMAC tests will be included`);
    } else {
      console.log(`⚠️  VU ${__VU}: HMAC key not found - HMAC tests will be skipped`);
    }
    
  } catch (error) {
    console.error(`❌ VU ${__VU}: Failed to initialize - ${error.message}`);
    throw error;
  }
}

function testSignAndVerify(testData) {
  console.log(`VU ${__VU}, Iter ${__ITER}: Testing RSA Sign/Verify operations`);
  
  try {
    // Sign the data using RSA private key
    const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.rsaPrivateKey, pkcs11.CKM_RSA_PKCS, testData);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ RSA Signature created: ${signature.substring(0, 32)}...`);
    
    // Verify the signature using RSA public key
    const isValid = vuState.pkcs11Instance.verify(vuState.session, vuState.rsaPublicKey, pkcs11.CKM_RSA_PKCS, testData, signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ RSA Signature verification: ${isValid ? 'VALID' : 'INVALID'}`);
    
    if (!isValid) {
      throw new Error('RSA signature verification failed!');
    }
    
    // Test with different data (should fail verification)
    const invalidVerification = vuState.pkcs11Instance.verify(vuState.session, vuState.rsaPublicKey, pkcs11.CKM_RSA_PKCS, 'Different data', signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ RSA Invalid data verification: ${invalidVerification ? 'VALID' : 'INVALID'} (should be INVALID)`);
    
    if (invalidVerification) {
      throw new Error('RSA signature verification should have failed for different data!');
    }
    
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ RSA Sign/Verify test completed successfully`);
    return true;
    
  } catch (error) {
    console.error(`VU ${__VU}, Iter ${__ITER}: ❌ RSA Sign/Verify test failed: ${error.message}`);
    throw error;
  }
}

function testEncryptAndDecrypt(testData) {
  if (!vuState.aesKey) {
    console.log(`VU ${__VU}, Iter ${__ITER}: ⚠️  Skipping AES Encrypt/Decrypt test - AES key not available`);
    return false;
  }
  
  console.log(`VU ${__VU}, Iter ${__ITER}: Testing AES Encrypt/Decrypt operations`);
  
  try {
    // Generate a simple IV for AES CBC (16 bytes for AES)
    // In a real scenario, you would use a proper random IV
    const iv = encoding.b64encode('1234567890123456'); // Base64 encoded 16-byte IV
    
    // Pad the data to be a multiple of 16 bytes (AES block size) using PKCS#7 padding
    function padData(data) {
      const blockSize = 16;
      const dataLength = data.length;
      const paddingLength = blockSize - (dataLength % blockSize);
      
      // Create padded string by adding padding characters
      let paddedData = data;
      for (let i = 0; i < paddingLength; i++) {
        paddedData += String.fromCharCode(paddingLength);
      }
      return paddedData;
    }
    
    // Unpad the data after decryption
    function unpadData(data) {
      if (data.length === 0) return data;
      const paddingLength = data.charCodeAt(data.length - 1);
      return data.substring(0, data.length - paddingLength);
    }
    
    const paddedTestData = padData(testData);
    
    // Encrypt the padded data using AES key
    const ciphertext = vuState.pkcs11Instance.encrypt(vuState.session, vuState.aesKey, pkcs11.CKM_AES_CBC, paddedTestData, iv);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ AES Encryption completed: ${ciphertext.substring(0, 32)}...`);
    
    // Decrypt the ciphertext using the same AES key
    const decryptedPaddedData = vuState.pkcs11Instance.decrypt(vuState.session, vuState.aesKey, pkcs11.CKM_AES_CBC, ciphertext, iv);
    const decryptedData = unpadData(decryptedPaddedData);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ AES Decryption completed: ${decryptedData.substring(0, 32)}...`);
    
    // Verify that decrypted data matches original
    if (decryptedData !== testData) {
      throw new Error(`AES decryption failed: expected "${testData}", got "${decryptedData}"`);
    }
    
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ AES Encrypt/Decrypt test completed successfully`);
    return true;
    
  } catch (error) {
    console.error(`VU ${__VU}, Iter ${__ITER}: ❌ AES Encrypt/Decrypt test failed: ${error.message}`);
    throw error;
  }
}

function testDigestAndHMAC(testData) {
  console.log(`VU ${__VU}, Iter ${__ITER}: Testing Digest and HMAC operations`);
  
  let digestSuccess = false;
  let hmacSuccess = false;
  
  try {
    // Test 1: SHA-256 Digest
    console.log(`VU ${__VU}, Iter ${__ITER}: Testing SHA-256 digest operation`);
    const digest = vuState.pkcs11Instance.digest(vuState.session, pkcs11.CKM_SHA256, testData);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ SHA-256 Digest completed: ${digest.substring(0, 32)}...`);
    
    // Verify digest is consistent (compute again and compare)
    const digest2 = vuState.pkcs11Instance.digest(vuState.session, pkcs11.CKM_SHA256, testData);
    if (digest !== digest2) {
      throw new Error('SHA-256 digest is not consistent!');
    }
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ SHA-256 Digest consistency verified`);
    
    // Test with different data (should produce different digest)
    const differentDigest = vuState.pkcs11Instance.digest(vuState.session, pkcs11.CKM_SHA256, testData + ' different');
    if (digest === differentDigest) {
      throw new Error('SHA-256 digest should be different for different data!');
    }
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ SHA-256 Digest uniqueness verified`);
    
    digestSuccess = true;
    
  } catch (error) {
    console.error(`VU ${__VU}, Iter ${__ITER}: ❌ Digest test failed: ${error.message}`);
    throw error;
  }
  
  // Test 2: HMAC operations
  if (!vuState.hmacKey) {
    console.log(`VU ${__VU}, Iter ${__ITER}: ⚠️  Skipping HMAC test - HMAC key not available`);
    return { digestSuccess, hmacSuccess: false };
  }
  
  try {
    console.log(`VU ${__VU}, Iter ${__ITER}: Testing SHA-256 HMAC operation`);
    const hmac = vuState.pkcs11Instance.hmac(vuState.session, vuState.hmacKey, pkcs11.CKM_SHA256_HMAC, testData);
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ SHA-256 HMAC completed: ${hmac.substring(0, 32)}...`);
    
    // Verify HMAC is consistent (compute again and compare)
    const hmac2 = vuState.pkcs11Instance.hmac(vuState.session, vuState.hmacKey, pkcs11.CKM_SHA256_HMAC, testData);
    if (hmac !== hmac2) {
      throw new Error('SHA-256 HMAC is not consistent!');
    }
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ SHA-256 HMAC consistency verified`);
    
    // Test with different data (should produce different HMAC)
    const differentHMAC = vuState.pkcs11Instance.hmac(vuState.session, vuState.hmacKey, pkcs11.CKM_SHA256_HMAC, testData + ' different');
    if (hmac === differentHMAC) {
      throw new Error('SHA-256 HMAC should be different for different data!');
    }
    console.log(`VU ${__VU}, Iter ${__ITER}: ✅ SHA-256 HMAC uniqueness verified`);
    
    hmacSuccess = true;
    
  } catch (error) {
    console.error(`VU ${__VU}, Iter ${__ITER}: ❌ HMAC test failed: ${error.message}`);
    throw error;
  }
  
  console.log(`VU ${__VU}, Iter ${__ITER}: ✅ Digest and HMAC tests completed successfully`);
  return { digestSuccess, hmacSuccess };
}

export default function (opts) {
  // Initialize VU-specific resources once per VU
  initializeVU();

  try {
    // Test data for this iteration
    const testData = `Hello, PKCS#11 comprehensive test from k6! VU ${__VU}, Iteration ${__ITER}`;
    console.log(`VU ${__VU}, Iter ${__ITER}: Starting comprehensive PKCS#11 test with data: "${testData.substring(0, 50)}..."`);
    
    // Test 1: RSA Sign and Verify operations
    const signVerifySuccess = testSignAndVerify(testData);
    
    // Test 2: AES Encrypt and Decrypt operations
    const encryptDecryptSuccess = testEncryptAndDecrypt(testData);
    
    // Test 3: Digest and HMAC operations
    const digestHMACResult = testDigestAndHMAC(testData);
    
    // Summary
    let testsRun = 0;
    let testsSucceeded = 0;
    
    if (signVerifySuccess) {
      testsRun++;
      testsSucceeded++;
    }
    
    if (vuState.aesKey) {
      testsRun++;
      if (encryptDecryptSuccess) {
        testsSucceeded++;
      }
    }
    
    // Digest test always runs
    testsRun++;
    if (digestHMACResult.digestSuccess) {
      testsSucceeded++;
    }
    
    // HMAC test only if key is available
    if (vuState.hmacKey) {
      testsRun++;
      if (digestHMACResult.hmacSuccess) {
        testsSucceeded++;
      }
    }
    
    console.log(`VU ${__VU}, Iter ${__ITER}: 📊 Test Summary: ${testsSucceeded}/${testsRun} test suites passed`);
    
    if (testsSucceeded === testsRun) {
      console.log(`✅ VU ${__VU}, Iter ${__ITER}: All PKCS#11 operations completed successfully!`);
    } else {
      throw new Error(`Some tests failed: ${testsSucceeded}/${testsRun} passed`);
    }
    
  } catch (error) {
    console.error(`❌ VU ${__VU}, Iter ${__ITER}: Comprehensive test failed: ${error.message}`);
    throw error;
  }
  
  sleep(1);
}

export function teardown(data) {
  console.log('Teardown function - VU-specific PKCS#11 instances will be cleaned up automatically');
  console.log('📋 Test Summary:');
  console.log('  ✅ RSA Sign/Verify operations tested');
  console.log('  ✅ AES Encrypt/Decrypt operations tested (if AES key available)');
  console.log('  ✅ SHA-256 Digest operations tested');
  console.log('  ✅ SHA-256 HMAC operations tested (if HMAC key available)');
  console.log('  ✅ Error handling and validation tested');
  console.log('Comprehensive PKCS#11 test completed');
}
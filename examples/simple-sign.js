import { sleep } from 'k6';
import pkcs11 from 'k6/x/pkcs11';

export const options = {
  vus: 1,
  duration: '5s',
};

// Per-VU state - initialized once per VU
let vuState = {
  initialized: false,
  pkcs11Instance: null,
  session: null,
  privateKey: null,
  publicKey: null
};

export function setup() {
  console.log("Setup function - PKCS#11 will be initialized per VU");
  // Note: Due to k6's architecture, we can't share PKCS#11 instances between setup and VUs
  // Each VU will initialize its own instance, but we'll do it only once per VU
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
    vuState.privateKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
    
    // Find RSA public key for verification (once per VU)
    vuState.publicKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
    
    vuState.initialized = true;
    console.log(`✅ VU ${__VU}: PKCS#11, session and objects initialized`);
  } catch (error) {
    console.error(`❌ VU ${__VU}: Failed to initialize - ${error.message}`);
    throw error;
  }
}

export default function (opts) {
  // Initialize VU-specific resources once per VU
  initializeVU();

  try {
    
    // Test data to sign (this happens on every iteration)
    const testData = `Hello, PKCS#11 from k6! Iteration ${__ITER}`;
    
    // Sign the data using VU-specific session and keys
    const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.privateKey, pkcs11.CKM_RSA_PKCS, testData);
    console.log(`VU ${__VU}, Iter ${__ITER}: Signature created: ${signature.substring(0, 32)}...`);
    
    // Verify the signature
    const isValid = vuState.pkcs11Instance.verify(vuState.session, vuState.publicKey, pkcs11.CKM_RSA_PKCS, testData, signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: Signature verification: ${isValid ? 'VALID' : 'INVALID'}`);
    
    if (!isValid) {
      throw new Error('Signature verification failed!');
    }
    
    // Test with different data (should fail verification)
    const invalidVerification = vuState.pkcs11Instance.verify(vuState.session, vuState.publicKey, pkcs11.CKM_RSA_PKCS, 'Different data', signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: Invalid data verification: ${invalidVerification ? 'VALID' : 'INVALID'} (should be INVALID)`);
    
    console.log(`✅ VU ${__VU}, Iter ${__ITER}: PKCS#11 signing and verification test completed successfully!`);
    
  } catch (error) {
    console.error(`❌ VU ${__VU}, Iter ${__ITER}: Test failed: ${error.message}`);
    throw error;
  }
  
  sleep(1);
}

export function teardown(data) {
  console.log('Teardown function - Note: VU-specific PKCS#11 instances will be cleaned up automatically');
  console.log('Test completed');
}
import { sleep } from 'k6';
import pkcs11 from 'k6/x/pkcs11';

export const options = {
  vus: 1,
  duration: '10s',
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
  console.log("Setup function - PKCS#11 metrics test will be initialized per VU");
  return { message: 'Setup complete' };
}

function initializeVU() {
  if (vuState.initialized) {
    return;
  }
  
  console.log(`VU ${__VU}: Initializing PKCS#11 with metrics tracking`);
  
  try {
    // Initialize PKCS#11 once per VU (not per iteration)
    vuState.pkcs11Instance = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
    
    // Get available slots and use the first one with a token
    const slots = vuState.pkcs11Instance.getSlots();
    if (slots.length === 0) {
      throw new Error('No slots with tokens found');
    }
    const slotID = slots[0];
    console.log(`VU ${__VU}: Found ${slots.length} slots, using slot ${slotID}`);
    
    // Open session (once per VU)
    vuState.session = vuState.pkcs11Instance.openSession(slotID);
    
    // Login as user (once per VU)
    vuState.pkcs11Instance.login(vuState.session, pkcs11.CKU_USER, '1234');
    
    // Find RSA private key for signing (once per VU)
    vuState.privateKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
    
    // Find RSA public key for verification (once per VU)
    vuState.publicKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
    
    vuState.initialized = true;
    console.log(`✅ VU ${__VU}: PKCS#11 initialized with metrics tracking`);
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
    const testData = `Metrics test data from k6! VU ${__VU}, Iteration ${__ITER}, Time: ${new Date().toISOString()}`;
    
    console.log(`VU ${__VU}, Iter ${__ITER}: Testing PKCS#11 operations with metrics`);
    
    // Sign the data using VU-specific session and keys
    // This will generate metrics for:
    // - pkcs11_sign_init_count, pkcs11_sign_init_duration
    // - pkcs11_sign_count, pkcs11_sign_duration, pkcs11_sign_data_size
    const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.privateKey, pkcs11.CKM_RSA_PKCS, testData);
    console.log(`VU ${__VU}, Iter ${__ITER}: Signature created (${testData.length} bytes data)`);
    
    // Verify the signature
    // This will generate metrics for:
    // - pkcs11_verify_init_count, pkcs11_verify_init_duration
    // - pkcs11_verify_count, pkcs11_verify_duration, pkcs11_verify_data_size
    const isValid = vuState.pkcs11Instance.verify(vuState.session, vuState.publicKey, pkcs11.CKM_RSA_PKCS, testData, signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: Signature verification: ${isValid ? 'VALID' : 'INVALID'}`);
    
    if (!isValid) {
      throw new Error('Signature verification failed!');
    }
    
    // Test with different data (should fail verification)
    const invalidData = 'Different data that should fail verification';
    const invalidVerification = vuState.pkcs11Instance.verify(vuState.session, vuState.publicKey, pkcs11.CKM_RSA_PKCS, invalidData, signature);
    console.log(`VU ${__VU}, Iter ${__ITER}: Invalid data verification: ${invalidVerification ? 'VALID' : 'INVALID'} (should be INVALID)`);
    
    console.log(`✅ VU ${__VU}, Iter ${__ITER}: PKCS#11 metrics test completed successfully!`);
    
  } catch (error) {
    console.error(`❌ VU ${__VU}, Iter ${__ITER}: Test failed: ${error.message}`);
    throw error;
  }
  
  sleep(0.5); // Shorter sleep for more operations
}

export function teardown(data) {
  console.log('Teardown function - Metrics should now be available in k6 output');
  console.log('Look for metrics like:');
  console.log('- pkcs11_get_slot_list_count, pkcs11_get_slot_list_duration');
  console.log('- pkcs11_open_session_count, pkcs11_open_session_duration');
  console.log('- pkcs11_login_count, pkcs11_login_duration');
  console.log('- pkcs11_sign_init_count, pkcs11_sign_init_duration');
  console.log('- pkcs11_sign_count, pkcs11_sign_duration, pkcs11_sign_data_size');
  console.log('- pkcs11_verify_init_count, pkcs11_verify_init_duration');
  console.log('- pkcs11_verify_count, pkcs11_verify_duration, pkcs11_verify_data_size');
  console.log('Test completed');
}
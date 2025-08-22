import pkcs11 from 'k6/x/pkcs11';
import { check } from 'k6';
import { Trend } from 'k6/metrics';

// Custom metrics for tracking PKCS#11 operation performance
const signDuration = new Trend('pkcs11_sign_duration');
const verifyDuration = new Trend('pkcs11_verify_duration');

export const options = {
  stages: [
    { duration: '10s', target: 5 },   // Ramp up to 5 VUs
    { duration: '30s', target: 5 },   // Stay at 5 VUs
    { duration: '10s', target: 10 },  // Ramp up to 10 VUs
    { duration: '30s', target: 10 },  // Stay at 10 VUs
    { duration: '10s', target: 0 },   // Ramp down
  ],
  thresholds: {
    'pkcs11_sign_duration': ['p(95)<100'], // 95% of sign operations under 100ms
    'pkcs11_verify_duration': ['p(95)<50'], // 95% of verify operations under 50ms
  },
};

// Per-VU state - initialized once per VU
let vuState = {
  initialized: false,
  pkcs11Instance: null,
  session: null,
  privateKey: null,
  publicKey: null,
  ecPrivateKey: null,
  ecPublicKey: null
};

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
    
    // Find RSA keys for signing (once per VU)
    vuState.privateKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
    vuState.publicKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
    
    // Try to find EC keys (once per VU)
    try {
      vuState.ecPrivateKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-ec-key', pkcs11.CKO_PRIVATE_KEY);
      vuState.ecPublicKey = vuState.pkcs11Instance.findObject(vuState.session, 'test-ec-key', pkcs11.CKO_PUBLIC_KEY);
    } catch (error) {
      console.log(`VU ${__VU}: EC keys not found: ${error.message}`);
    }
    
    vuState.initialized = true;
    console.log(`✅ VU ${__VU}: PKCS#11, session and objects initialized`);
  } catch (error) {
    console.error(`❌ VU ${__VU}: Failed to initialize - ${error.message}`);
    throw error;
  }
}

export default function () {
  // Initialize VU-specific resources once per VU
  initializeVU();

  try {
    // Generate unique test data for this iteration
    const testData = `VU-${__VU}-Iteration-${__ITER}-${Date.now()}`;
    
    // Perform signing operation with timing using VU-specific session and keys
    const signStart = Date.now();
    const signature = vuState.pkcs11Instance.sign(vuState.session, vuState.privateKey, pkcs11.CKM_RSA_PKCS, testData);
    signDuration.add(Date.now() - signStart);
    
    // Verify the signature with timing
    const verifyStart = Date.now();
    const isValid = vuState.pkcs11Instance.verify(vuState.session, vuState.publicKey, pkcs11.CKM_RSA_PKCS, testData, signature);
    verifyDuration.add(Date.now() - verifyStart);
    
    // Check that operations succeeded
    check(isValid, {
      'signature verification successful': (valid) => valid === true,
    });
    
    // Test EC signing if EC keys are available
    if (vuState.ecPrivateKey && vuState.ecPublicKey) {
      try {
        const ecSignStart = Date.now();
        const ecSignature = vuState.pkcs11Instance.sign(vuState.session, vuState.ecPrivateKey, pkcs11.CKM_ECDSA, testData);
        signDuration.add(Date.now() - ecSignStart);
        
        const ecVerifyStart = Date.now();
        const ecIsValid = vuState.pkcs11Instance.verify(vuState.session, vuState.ecPublicKey, pkcs11.CKM_ECDSA, testData, ecSignature);
        verifyDuration.add(Date.now() - ecVerifyStart);
        
        check(ecIsValid, {
          'EC signature verification successful': (valid) => valid === true,
        });
        
      } catch (error) {
        console.log(`VU ${__VU}, Iter ${__ITER}: EC operations failed: ${error.message}`);
      }
    }
    
  } catch (error) {
    console.error(`❌ VU ${__VU}, Iter ${__ITER}: Test failed: ${error.message}`);
    throw error;
  }
}

export function setup() {
  console.log('Starting multi-VU PKCS#11 benchmark...');
  console.log('This test will simulate multiple virtual users performing concurrent PKCS#11 operations');
}

export function teardown() {
  console.log('Multi-VU benchmark completed');
}
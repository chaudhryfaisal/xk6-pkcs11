import pkcs11 from 'k6/x/pkcs11';
import { check } from 'k6';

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

export default function () {
  // Each VU gets its own PKCS#11 context and session
  const p = pkcs11.init('/usr/lib/softhsm/libsofthsm2.so', '1234');
  
  try {
    // Open session for this VU
    const session = p.openSession(0);
    
    // Login as user
    p.login(session, pkcs11.CKU_USER, '1234');
    
    // Find keys (each VU will find the same keys but use separate sessions)
    const privateKey = p.findObject(session, 'test-rsa-key', pkcs11.CKO_PRIVATE_KEY);
    const publicKey = p.findObject(session, 'test-rsa-key', pkcs11.CKO_PUBLIC_KEY);
    
    // Generate unique test data for this iteration
    const testData = `VU-${__VU}-Iteration-${__ITER}-${Date.now()}`;
    
    // Perform signing operation
    const signature = p.sign(session, privateKey, pkcs11.CKM_RSA_PKCS, testData);
    
    // Verify the signature
    const isValid = p.verify(session, publicKey, pkcs11.CKM_RSA_PKCS, testData, signature);
    
    // Check that operations succeeded
    check(isValid, {
      'signature verification successful': (valid) => valid === true,
    });
    
    // Test EC signing if EC key exists
    try {
      const ecPrivateKey = p.findObject(session, 'test-ec-key', pkcs11.CKO_PRIVATE_KEY);
      const ecPublicKey = p.findObject(session, 'test-ec-key', pkcs11.CKO_PUBLIC_KEY);
      
      const ecSignature = p.sign(session, ecPrivateKey, pkcs11.CKM_ECDSA, testData);
      const ecIsValid = p.verify(session, ecPublicKey, pkcs11.CKM_ECDSA, testData, ecSignature);
      
      check(ecIsValid, {
        'EC signature verification successful': (valid) => valid === true,
      });
      
    } catch (error) {
      console.log(`EC key not found or EC operations failed: ${error.message}`);
    }
    
    // Close session
    p.closeSession(session);
    
  } catch (error) {
    console.error(`VU ${__VU} failed: ${error.message}`);
    throw error;
  } finally {
    // Always cleanup
    p.close();
  }
}

export function setup() {
  console.log('Starting multi-VU PKCS#11 benchmark...');
  console.log('This test will simulate multiple virtual users performing concurrent PKCS#11 operations');
}

export function teardown() {
  console.log('Multi-VU benchmark completed');
}
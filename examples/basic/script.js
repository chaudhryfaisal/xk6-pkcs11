import pkcs11 from 'k6/x/pkcs11';
import { check } from 'k6';

export let options = {
    vus: 1,
    duration: '10s',
};

export default function() {
    // Create PKCS#11 client
    const client = pkcs11.newClient(
        __ENV.PKCS11_LIB || '/usr/lib/softhsm/libsofthsm2.so',
        __ENV.PKCS11_PIN || '1234'
    );
    
    try {
        console.log('PKCS#11 client initialized successfully');
        
        // Find RSA signing key
        const rsaPrivateKey = client.findObject({
            label: "rsa-signing-key",
            keyType: "RSA",
            class: "PRIVATE_KEY"
        });
        
        const rsaPublicKey = client.findObject({
            label: "rsa-signing-key",
            keyType: "RSA", 
            class: "PUBLIC_KEY"
        });
        
        console.log('RSA keys found successfully');
        
        // Test RSA signing and verification
        const message = "Hello, PKCS#11 benchmarking!";
        const signature = client.sign(rsaPrivateKey, "RSA-SHA256", message);
        const isValid = client.verify(rsaPublicKey, "RSA-SHA256", message, signature);
        
        check(isValid, {
            'RSA signature is valid': (r) => r === true,
        });
        
        console.log(`RSA signature verification: ${isValid}`);
        
        // Test RSA encryption and decryption
        const plaintext = "Secret message for encryption";
        const ciphertext = client.encrypt(rsaPublicKey, "RSA-PKCS1", plaintext);
        const decrypted = client.decrypt(rsaPrivateKey, "RSA-PKCS1", ciphertext);
        
        check(decrypted === plaintext, {
            'RSA encryption/decryption successful': (r) => r === true,
        });
        
        console.log(`RSA encryption/decryption: ${decrypted === plaintext}`);
        
        // Find AES key
        const aesKey = client.findObject({
            label: "aes-encryption-key",
            keyType: "AES",
            class: "SECRET_KEY"
        });
        
        console.log('AES key found successfully');
        
        // Test AES encryption and decryption
        const aesPlaintext = "AES secret data";
        const aesCiphertext = client.encrypt(aesKey, "AES-CBC", aesPlaintext);
        const aesDecrypted = client.decrypt(aesKey, "AES-CBC", aesCiphertext);
        
        check(aesDecrypted === aesPlaintext, {
            'AES encryption/decryption successful': (r) => r === true,
        });
        
        console.log(`AES encryption/decryption: ${aesDecrypted === aesPlaintext}`);
        
        // Find HMAC key
        const hmacKey = client.findObject({
            label: "hmac-signing-key",
            keyType: "GENERIC_SECRET",
            class: "SECRET_KEY"
        });
        
        console.log('HMAC key found successfully');
        
        // Test HMAC signing and verification
        const hmacData = "Data to authenticate";
        const hmacSignature = client.sign(hmacKey, "HMAC-SHA256", hmacData);
        const hmacValid = client.verify(hmacKey, "HMAC-SHA256", hmacData, hmacSignature);
        
        check(hmacValid, {
            'HMAC signature is valid': (r) => r === true,
        });
        
        console.log(`HMAC verification: ${hmacValid}`);
        
        console.log('All cryptographic operations completed successfully!');
        
    } catch (error) {
        console.error(`Error: ${error}`);
        throw error;
    } finally {
        // Always cleanup
        client.close();
        console.log('PKCS#11 client closed');
    }
}
import pkcs11 from 'k6/x/pkcs11';
import { check, sleep } from 'k6';

export let options = {
    stages: [
        { duration: '30s', target: 10 },   // Ramp up to 10 VUs
        { duration: '2m', target: 50 },    // Scale to 50 VUs
        { duration: '1m', target: 100 },   // Scale to 100 VUs
        { duration: '2m', target: 100 },   // Stay at 100 VUs
        { duration: '30s', target: 0 },    // Ramp down
    ],
    thresholds: {
        'pkcs11_sign_rsa_sha256_duration': ['p(95)<100ms'],
        'pkcs11_verify_rsa_sha256_duration': ['p(95)<50ms'],
        'pkcs11_encrypt_aes_cbc_duration': ['p(95)<10ms'],
        'pkcs11_decrypt_aes_cbc_duration': ['p(95)<10ms'],
        'pkcs11_operation_errors': ['rate<0.01'], // Less than 1% errors
    },
};

export default function() {
    const client = pkcs11.newClient(__ENV.PKCS11_LIB, __ENV.PKCS11_PIN);
    
    try {
        // Cache all required objects once per VU
        const keys = {
            rsaSign: client.findObject({
                label: "rsa-signing-key", 
                keyType: "RSA", 
                class: "PRIVATE_KEY"
            }),
            rsaVerify: client.findObject({
                label: "rsa-signing-key", 
                keyType: "RSA", 
                class: "PUBLIC_KEY"
            }),
            ecdsaSign: client.findObject({
                label: "ecdsa-signing-key", 
                keyType: "EC", 
                class: "PRIVATE_KEY"
            }),
            ecdsaVerify: client.findObject({
                label: "ecdsa-signing-key", 
                keyType: "EC", 
                class: "PUBLIC_KEY"
            }),
            aes: client.findObject({
                label: "aes-encryption-key", 
                keyType: "AES", 
                class: "SECRET_KEY"
            }),
            hmac: client.findObject({
                label: "hmac-signing-key", 
                keyType: "GENERIC_SECRET", 
                class: "SECRET_KEY"
            })
        };
        
        // Generate unique test data for this iteration
        const testData = `Performance test data for VU ${__VU} iteration ${__ITER}`;
        
        // RSA operations
        const rsaSignature = client.sign(keys.rsaSign, "RSA-SHA256", testData);
        check(client.verify(keys.rsaVerify, "RSA-SHA256", testData, rsaSignature), {
            'RSA signature verification': (r) => r === true,
        });
        
        // ECDSA operations  
        const ecdsaSignature = client.sign(keys.ecdsaSign, "ECDSA-SHA256", testData);
        check(client.verify(keys.ecdsaVerify, "ECDSA-SHA256", testData, ecdsaSignature), {
            'ECDSA signature verification': (r) => r === true,
        });
        
        // AES operations
        const aesCiphertext = client.encrypt(keys.aes, "AES-CBC", testData);
        check(client.decrypt(keys.aes, "AES-CBC", aesCiphertext), {
            'AES decryption': (r) => r === testData,
        });
        
        // AES-GCM operations
        const aesGcmCiphertext = client.encrypt(keys.aes, "AES-GCM", testData);
        check(client.decrypt(keys.aes, "AES-GCM", aesGcmCiphertext), {
            'AES-GCM decryption': (r) => r === testData,
        });
        
        // HMAC operations
        const hmacSignature = client.sign(keys.hmac, "HMAC-SHA256", testData);
        check(client.verify(keys.hmac, "HMAC-SHA256", testData, hmacSignature), {
            'HMAC verification': (r) => r === true,
        });
        
        // RSA encryption/decryption (smaller data due to key size limits)
        const shortData = `Short data ${__ITER}`;
        const rsaCiphertext = client.encrypt(keys.rsaVerify, "RSA-PKCS1", shortData);
        check(client.decrypt(keys.rsaSign, "RSA-PKCS1", rsaCiphertext), {
            'RSA encryption/decryption': (r) => r === shortData,
        });
        
        // Random think time to simulate realistic usage
        sleep(Math.random() * 0.5); // 0-500ms think time
        
    } catch (error) {
        console.error(`VU ${__VU} Error: ${error}`);
        throw error;
    } finally {
        client.close();
    }
}

export function handleSummary(data) {
    return {
        'summary.json': JSON.stringify(data, null, 2),
        stdout: textSummary(data, { indent: ' ', enableColors: true }),
    };
}

function textSummary(data, options = {}) {
    const indent = options.indent || '';
    const enableColors = options.enableColors || false;
    
    let summary = `${indent}PKCS#11 Load Test Summary\n`;
    summary += `${indent}========================\n\n`;
    
    // VU and iteration info
    summary += `${indent}Virtual Users: ${data.metrics.vus?.values?.value || 'N/A'}\n`;
    summary += `${indent}Iterations: ${data.metrics.iterations?.values?.count || 'N/A'}\n`;
    summary += `${indent}Duration: ${data.state?.testRunDurationMs ? (data.state.testRunDurationMs / 1000).toFixed(2) + 's' : 'N/A'}\n\n`;
    
    // PKCS#11 specific metrics
    const pkcs11Metrics = Object.keys(data.metrics).filter(key => key.startsWith('pkcs11_'));
    
    if (pkcs11Metrics.length > 0) {
        summary += `${indent}PKCS#11 Operation Metrics:\n`;
        summary += `${indent}-------------------------\n`;
        
        pkcs11Metrics.forEach(metricName => {
            const metric = data.metrics[metricName];
            if (metric && metric.values) {
                const avg = metric.values.avg ? metric.values.avg.toFixed(2) : 'N/A';
                const p95 = metric.values['p(95)'] ? metric.values['p(95)'].toFixed(2) : 'N/A';
                const max = metric.values.max ? metric.values.max.toFixed(2) : 'N/A';
                
                summary += `${indent}  ${metricName}:\n`;
                summary += `${indent}    avg: ${avg}ms, p95: ${p95}ms, max: ${max}ms\n`;
            }
        });
    }
    
    return summary;
}
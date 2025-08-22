## 📌 PKCS#11 Benchmarking Extension (xk6-pkcs11) – Requirements

write an extenion for grafana k6 tool to benchmark pkcs11
1. **General**
   * Extension must integrate with **k6** as `k6/x/pkcs11`.
   * Must support **benchmarking of any PKCS#11 provider** (e.g., HSMs, softHSM).
   * Must run with **multiple VUs**, each creating its **own PKCS#11 session**.
   * Provide clear **errors and logging** when operations fail.

2. **Object Discovery & Initialization**

   * Discover cryptographic objects (keys) **once per VU** by **label**.
   * Cache object handles so repeated operations don’t re-search.
   * Allow configuration of labels via JS (e.g., `{ rsaLabel: "verify-rsa-2048" }`).

3. **Supported Operations**

   * **Sign**
   * **Verify**
   * **Encrypt**
   * **Decrypt**

4. **Supported Algorithms**

   * **RSA-SHA256** (sign/verify, encrypt/decrypt)
   * **ECDSA-SHA256** (sign/verify)
   * **AES-CBC** (encrypt/decrypt)
   * **AES-GCM** (encrypt/decrypt)
   * **HMAC-SHA256** (sign/verify)

5. **JS API**

   * `pkcs11.newClient(libPath, pin)` → returns client handle.
   * object = client.findObject(template_params...)
   * `client.sign(object, mechanism, message)` → returns base64 signature.
   * `client.verify(object, mechanism, message, signature)` → returns bool.
   * `client.encrypt(object, mechanism, message, optional_iv)` → returns ciphertext (base64).
   * `client.decrypt(object, mechanism, ciphertext, optional_iv)` → returns plaintext.
   * `client.close()` → cleanup session.
   * Mechanism must be passed as string (e.g., `"AES-CBC"`, `"RSA-SHA256"`).

6. **Metrics**

   * Each operation + mechanism must have **separate latency metrics**, e.g.:

     * `pkcs11_encrypt_aes_cbc_latency`
     * `pkcs11_encrypt_aes_gcm_latency`
     * `pkcs11_sign_rsa_sha256_latency`
     * `pkcs11_sign_ecdsa_sha256_latency`
     * `pkcs11_hmac_sha256_latency`
   * Metrics must be **natively visible in k6 output** (like http\_req\_duration).

7. **Benchmarking Behavior**

   * Each VU maintains its **own session** with the PKCS#11 provider.
   * Sessions must be **cleanly logged in/out**.
   * Multiple operations can run in parallel without collisions.
   * Must support **long-running benchmarks** (hours) without memory leaks.

8. **Configuration via Environment Variables / k6 Options**

   * Library path (`PKCS11_LIB`)
   * User PIN (`PKCS11_PIN`)

---


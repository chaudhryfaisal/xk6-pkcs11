## 📌 PKCS#11 Benchmarking Extension (xk6-pkcs11) – Requirements
create xk6-mqtt k6 extention to benchmark pkcs11
first write simple example end to end , compile it as k6 extention before implementing full functionality
include simple Makefile with softhsm setup and build target 

1. **General**
   * Extension must integrate with **k6** as `k6/x/pkcs11`.
   * Must support **benchmarking of any PKCS#11 provider** (e.g., HSMs, softHSM).
   * Must run with **multiple VUs**, each creating its **own PKCS#11 session**.

2. **Object Discovery & Initialization**
   * Discover cryptographic objects (keys) **once per VU** by **label** and **key_type**.
   
3. **Supported Operations**

   * **Sign**
   * **Verify**
   * **Encrypt**
   * **Decrypt**

4. **Supported Algorithms**

   * **RSA, PKCS1 and PSS** (sign/verify, encrypt/decrypt)
   * **ECDSA** (sign/verify)
   * **AES-CBC** (encrypt/decrypt)
   * **AES-GCM** (encrypt/decrypt)
   * **HMAC** (sign/verify)

5. **JS API**

   * `p=pkcs11.init(libPath, pin)` → returns pkcs11 handle.
   * `session=p.openSession(slotId)`
   * `p.login(session, CLU_USER, "1234")`
   * `object=p.findObject(session, label, key_type)`
   * `p.sign(session,object, mechanism, message)` → returns base64 signature.
   * `p.verify(session,object, mechanism, message, signature)` → returns bool.
   * `p.encrypt(session,object, mechanism, message, optional_iv)` → returns ciphertext (base64).
   * `p.decrypt(session,object, mechanism, ciphertext, optional_iv)` → returns plaintext.
   * `p.closeSession()` → cleanup session.
   * `p.close()` → cleanup pkcs11 handle.

6. **Metrics**

   * Each pkcs11 method should have metrics (count, latency ... ) e.g.:
     * `C_Initialize`, `C_OpenSession`, `C_Login`, `C_SignInit`, `C_Sign` ....
   * Metrics must be **natively visible in k6 output** (like http\_req\_duration).

7. **Benchmarking Behavior**
   * Each VU maintains its **own session** with the PKCS#11 provider.
   * Multiple operations can run in parallel without collisions.
   * Must support **long-running benchmarks** (hours) without memory leaks.


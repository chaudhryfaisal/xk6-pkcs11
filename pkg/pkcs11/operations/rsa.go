package operations

import (
	"crypto/sha256"
	"fmt"

	"github.com/miekg/pkcs11"
)

// RSAOperations handles RSA cryptographic operations
type RSAOperations struct {
	Session pkcs11.SessionHandle
	Ctx     *pkcs11.Ctx
}

// Sign performs RSA signing operation
func (r *RSAOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error) {
	if !validateMechanism("sign", mechanism) {
		return nil, fmt.Errorf("unsupported RSA signing mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism
	var dataToSign []byte

	switch mechanism {
	case MechanismRSASHA256:
		// For RSA-SHA256, we need to hash the data first
		hash := sha256.Sum256(data)
		dataToSign = hash[:]
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_SHA256_RSA_PKCS, nil)}
	default:
		return nil, fmt.Errorf("unsupported RSA signing mechanism: %s", mechanism)
	}

	// Initialize signing operation
	if err := r.Ctx.SignInit(r.Session, mech, objectHandle); err != nil {
		return nil, fmt.Errorf("SignInit failed: %v", err)
	}

	// Perform signing
	signature, err := r.Ctx.Sign(r.Session, dataToSign)
	if err != nil {
		return nil, fmt.Errorf("Sign failed: %v", err)
	}

	return signature, nil
}

// Verify performs RSA signature verification
func (r *RSAOperations) Verify(objectHandle pkcs11.ObjectHandle, mechanism string, data, signature []byte) (bool, error) {
	if !validateMechanism("verify", mechanism) {
		return false, fmt.Errorf("unsupported RSA verification mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism
	var dataToVerify []byte

	switch mechanism {
	case MechanismRSASHA256:
		// For RSA-SHA256, we need to hash the data first
		hash := sha256.Sum256(data)
		dataToVerify = hash[:]
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_SHA256_RSA_PKCS, nil)}
	default:
		return false, fmt.Errorf("unsupported RSA verification mechanism: %s", mechanism)
	}

	// Initialize verification operation
	if err := r.Ctx.VerifyInit(r.Session, mech, objectHandle); err != nil {
		return false, fmt.Errorf("VerifyInit failed: %v", err)
	}

	// Perform verification
	err := r.Ctx.Verify(r.Session, dataToVerify, signature)
	if err != nil {
		// Verification failure is not an error, just return false
		if pkcs11Err, ok := err.(pkcs11.Error); ok && pkcs11Err == pkcs11.CKR_SIGNATURE_INVALID {
			return false, nil
		}
		return false, fmt.Errorf("Verify failed: %v", err)
	}

	return true, nil
}

// Encrypt performs RSA encryption
func (r *RSAOperations) Encrypt(objectHandle pkcs11.ObjectHandle, mechanism string, plaintext []byte) ([]byte, error) {
	if !validateMechanism("encrypt", mechanism) {
		return nil, fmt.Errorf("unsupported RSA encryption mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism

	switch mechanism {
	case MechanismRSAPKCS1:
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_RSA_PKCS, nil)}
	default:
		return nil, fmt.Errorf("unsupported RSA encryption mechanism: %s", mechanism)
	}

	// Initialize encryption operation
	if err := r.Ctx.EncryptInit(r.Session, mech, objectHandle); err != nil {
		return nil, fmt.Errorf("EncryptInit failed: %v", err)
	}

	// Perform encryption
	ciphertext, err := r.Ctx.Encrypt(r.Session, plaintext)
	if err != nil {
		return nil, fmt.Errorf("Encrypt failed: %v", err)
	}

	return ciphertext, nil
}

// Decrypt performs RSA decryption
func (r *RSAOperations) Decrypt(objectHandle pkcs11.ObjectHandle, mechanism string, ciphertext []byte) ([]byte, error) {
	if !validateMechanism("decrypt", mechanism) {
		return nil, fmt.Errorf("unsupported RSA decryption mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism

	switch mechanism {
	case MechanismRSAPKCS1:
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_RSA_PKCS, nil)}
	default:
		return nil, fmt.Errorf("unsupported RSA decryption mechanism: %s", mechanism)
	}

	// Initialize decryption operation
	if err := r.Ctx.DecryptInit(r.Session, mech, objectHandle); err != nil {
		return nil, fmt.Errorf("DecryptInit failed: %v", err)
	}

	// Perform decryption
	plaintext, err := r.Ctx.Decrypt(r.Session, ciphertext)
	if err != nil {
		return nil, fmt.Errorf("Decrypt failed: %v", err)
	}

	return plaintext, nil
}
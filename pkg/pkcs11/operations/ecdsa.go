package operations

import (
	"crypto/sha256"
	"fmt"

	"github.com/miekg/pkcs11"
)

// ECDSAOperations handles ECDSA cryptographic operations
type ECDSAOperations struct {
	Session pkcs11.SessionHandle
	Ctx     *pkcs11.Ctx
}

// Sign performs ECDSA signing operation
func (e *ECDSAOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error) {
	if !validateMechanism("sign", mechanism) {
		return nil, fmt.Errorf("unsupported ECDSA signing mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism
	var dataToSign []byte

	switch mechanism {
	case MechanismECDSASHA256:
		// For ECDSA-SHA256, we need to hash the data first
		hash := sha256.Sum256(data)
		dataToSign = hash[:]
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_ECDSA_SHA256, nil)}
	default:
		return nil, fmt.Errorf("unsupported ECDSA signing mechanism: %s", mechanism)
	}

	// Initialize signing operation
	if err := e.Ctx.SignInit(e.Session, mech, objectHandle); err != nil {
		return nil, fmt.Errorf("SignInit failed: %v", err)
	}

	// Perform signing
	signature, err := e.Ctx.Sign(e.Session, dataToSign)
	if err != nil {
		return nil, fmt.Errorf("Sign failed: %v", err)
	}

	return signature, nil
}

// Verify performs ECDSA signature verification
func (e *ECDSAOperations) Verify(objectHandle pkcs11.ObjectHandle, mechanism string, data, signature []byte) (bool, error) {
	if !validateMechanism("verify", mechanism) {
		return false, fmt.Errorf("unsupported ECDSA verification mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism
	var dataToVerify []byte

	switch mechanism {
	case MechanismECDSASHA256:
		// For ECDSA-SHA256, we need to hash the data first
		hash := sha256.Sum256(data)
		dataToVerify = hash[:]
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_ECDSA_SHA256, nil)}
	default:
		return false, fmt.Errorf("unsupported ECDSA verification mechanism: %s", mechanism)
	}

	// Initialize verification operation
	if err := e.Ctx.VerifyInit(e.Session, mech, objectHandle); err != nil {
		return false, fmt.Errorf("VerifyInit failed: %v", err)
	}

	// Perform verification
	err := e.Ctx.Verify(e.Session, dataToVerify, signature)
	if err != nil {
		// Verification failure is not an error, just return false
		if pkcs11Err, ok := err.(pkcs11.Error); ok && pkcs11Err == pkcs11.CKR_SIGNATURE_INVALID {
			return false, nil
		}
		return false, fmt.Errorf("Verify failed: %v", err)
	}

	return true, nil
}
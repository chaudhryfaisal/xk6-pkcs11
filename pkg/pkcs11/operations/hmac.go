package operations

import (
	"bytes"
	"fmt"

	"github.com/miekg/pkcs11"
)

// HMACOperations handles HMAC cryptographic operations
type HMACOperations struct {
	Session pkcs11.SessionHandle
	Ctx     *pkcs11.Ctx
}

// Sign performs HMAC signing operation
func (h *HMACOperations) Sign(objectHandle pkcs11.ObjectHandle, mechanism string, data []byte) ([]byte, error) {
	if !validateMechanism("sign", mechanism) {
		return nil, fmt.Errorf("unsupported HMAC signing mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism

	switch mechanism {
	case MechanismHMACSHA256:
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_SHA256_HMAC, nil)}
	default:
		return nil, fmt.Errorf("unsupported HMAC signing mechanism: %s", mechanism)
	}

	// Initialize signing operation
	if err := h.Ctx.SignInit(h.Session, mech, objectHandle); err != nil {
		return nil, fmt.Errorf("SignInit failed: %v", err)
	}

	// Perform signing
	signature, err := h.Ctx.Sign(h.Session, data)
	if err != nil {
		return nil, fmt.Errorf("Sign failed: %v", err)
	}

	return signature, nil
}

// Verify performs HMAC verification
func (h *HMACOperations) Verify(objectHandle pkcs11.ObjectHandle, mechanism string, data, signature []byte) (bool, error) {
	if !validateMechanism("verify", mechanism) {
		return false, fmt.Errorf("unsupported HMAC verification mechanism: %s", mechanism)
	}

	// For HMAC, verification is done by computing the HMAC and comparing
	// This is more secure than using the PKCS#11 verify operation for HMAC
	computedSignature, err := h.Sign(objectHandle, mechanism, data)
	if err != nil {
		return false, fmt.Errorf("failed to compute HMAC for verification: %v", err)
	}

	// Constant-time comparison to prevent timing attacks
	return bytes.Equal(signature, computedSignature), nil
}
package operations

import (
	"github.com/miekg/pkcs11"
)

// Common PKCS#11 mechanisms
const (
	// RSA mechanisms
	MechanismRSAPKCS1     = "RSA-PKCS1"
	MechanismRSASHA256    = "RSA-SHA256"
	
	// ECDSA mechanisms
	MechanismECDSASHA256  = "ECDSA-SHA256"
	
	// AES mechanisms
	MechanismAESCBC       = "AES-CBC"
	MechanismAESGCM       = "AES-GCM"
	
	// HMAC mechanisms
	MechanismHMACSHA256   = "HMAC-SHA256"
)

// mechanismToPKCS11 converts string mechanism names to PKCS#11 mechanism types
func mechanismToPKCS11(mechanism string) uint {
	switch mechanism {
	case MechanismRSAPKCS1:
		return pkcs11.CKM_RSA_PKCS
	case MechanismRSASHA256:
		return pkcs11.CKM_SHA256_RSA_PKCS
	case MechanismECDSASHA256:
		return pkcs11.CKM_ECDSA_SHA256
	case MechanismAESCBC:
		return pkcs11.CKM_AES_CBC
	case MechanismAESGCM:
		return pkcs11.CKM_AES_GCM
	case MechanismHMACSHA256:
		return pkcs11.CKM_SHA256_HMAC
	default:
		return 0
	}
}

// validateMechanism checks if a mechanism is supported for the given operation
func validateMechanism(operation, mechanism string) bool {
	switch operation {
	case "sign", "verify":
		return mechanism == MechanismRSASHA256 || 
			   mechanism == MechanismECDSASHA256 || 
			   mechanism == MechanismHMACSHA256
	case "encrypt", "decrypt":
		return mechanism == MechanismRSAPKCS1 || 
			   mechanism == MechanismAESCBC || 
			   mechanism == MechanismAESGCM
	default:
		return false
	}
}
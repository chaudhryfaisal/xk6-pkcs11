package operations

import (
	"crypto/rand"
	"fmt"

	"github.com/miekg/pkcs11"
)

// AESOperations handles AES cryptographic operations
type AESOperations struct {
	Session pkcs11.SessionHandle
	Ctx     *pkcs11.Ctx
}

// Encrypt performs AES encryption
func (a *AESOperations) Encrypt(objectHandle pkcs11.ObjectHandle, mechanism string, plaintext, iv []byte) ([]byte, error) {
	if !validateMechanism("encrypt", mechanism) {
		return nil, fmt.Errorf("unsupported AES encryption mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism
	var result []byte

	switch mechanism {
	case MechanismAESCBC:
		// Generate IV if not provided
		if iv == nil {
			iv = make([]byte, 16) // AES block size
			if _, err := rand.Read(iv); err != nil {
				return nil, fmt.Errorf("failed to generate IV: %v", err)
			}
		}
		
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_AES_CBC, iv)}
		
		// Initialize encryption
		if err := a.Ctx.EncryptInit(a.Session, mech, objectHandle); err != nil {
			return nil, fmt.Errorf("EncryptInit failed: %v", err)
		}
		
		// Perform encryption
		ciphertext, err := a.Ctx.Encrypt(a.Session, plaintext)
		if err != nil {
			return nil, fmt.Errorf("Encrypt failed: %v", err)
		}
		
		// Prepend IV to ciphertext for convenience
		result = make([]byte, len(iv)+len(ciphertext))
		copy(result, iv)
		copy(result[len(iv):], ciphertext)
		
	case MechanismAESGCM:
		// Generate IV if not provided (12 bytes for GCM)
		if iv == nil {
			iv = make([]byte, 12) // GCM standard IV size
			if _, err := rand.Read(iv); err != nil {
				return nil, fmt.Errorf("failed to generate IV: %v", err)
			}
		}
		
		// Create GCM parameters
		gcmParams := pkcs11.NewGCMParams(iv, nil, 128) // 128-bit tag
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_AES_GCM, gcmParams)}
		
		// Initialize encryption
		if err := a.Ctx.EncryptInit(a.Session, mech, objectHandle); err != nil {
			return nil, fmt.Errorf("EncryptInit failed: %v", err)
		}
		
		// Perform encryption
		ciphertext, err := a.Ctx.Encrypt(a.Session, plaintext)
		if err != nil {
			return nil, fmt.Errorf("Encrypt failed: %v", err)
		}
		
		// For GCM, prepend IV to ciphertext (ciphertext already includes tag)
		result = make([]byte, len(iv)+len(ciphertext))
		copy(result, iv)
		copy(result[len(iv):], ciphertext)
		
	default:
		return nil, fmt.Errorf("unsupported AES encryption mechanism: %s", mechanism)
	}

	return result, nil
}

// Decrypt performs AES decryption
func (a *AESOperations) Decrypt(objectHandle pkcs11.ObjectHandle, mechanism string, ciphertext, iv []byte) ([]byte, error) {
	if !validateMechanism("decrypt", mechanism) {
		return nil, fmt.Errorf("unsupported AES decryption mechanism: %s", mechanism)
	}

	var mech []*pkcs11.Mechanism
	var actualCiphertext []byte
	var actualIV []byte

	switch mechanism {
	case MechanismAESCBC:
		if iv != nil {
			// IV provided separately
			actualIV = iv
			actualCiphertext = ciphertext
		} else {
			// IV prepended to ciphertext
			if len(ciphertext) < 16 {
				return nil, fmt.Errorf("ciphertext too short for AES-CBC")
			}
			actualIV = ciphertext[:16]
			actualCiphertext = ciphertext[16:]
		}
		
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_AES_CBC, actualIV)}
		
	case MechanismAESGCM:
		if iv != nil {
			// IV provided separately
			actualIV = iv
			actualCiphertext = ciphertext
		} else {
			// IV prepended to ciphertext
			if len(ciphertext) < 12 {
				return nil, fmt.Errorf("ciphertext too short for AES-GCM")
			}
			actualIV = ciphertext[:12]
			actualCiphertext = ciphertext[12:]
		}
		
		// Create GCM parameters
		gcmParams := pkcs11.NewGCMParams(actualIV, nil, 128) // 128-bit tag
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_AES_GCM, gcmParams)}
		
	default:
		return nil, fmt.Errorf("unsupported AES decryption mechanism: %s", mechanism)
	}

	// Initialize decryption
	if err := a.Ctx.DecryptInit(a.Session, mech, objectHandle); err != nil {
		return nil, fmt.Errorf("DecryptInit failed: %v", err)
	}

	// Perform decryption
	plaintext, err := a.Ctx.Decrypt(a.Session, actualCiphertext)
	if err != nil {
		return nil, fmt.Errorf("Decrypt failed: %v", err)
	}

	return plaintext, nil
}

// GenerateIV generates a random IV for the specified mechanism
func (a *AESOperations) GenerateIV(mechanism string) ([]byte, error) {
	var ivSize int
	
	switch mechanism {
	case MechanismAESCBC:
		ivSize = 16 // AES block size
	case MechanismAESGCM:
		ivSize = 12 // GCM standard IV size
	default:
		return nil, fmt.Errorf("unsupported mechanism for IV generation: %s", mechanism)
	}
	
	iv := make([]byte, ivSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, fmt.Errorf("failed to generate IV: %v", err)
	}
	
	return iv, nil
}
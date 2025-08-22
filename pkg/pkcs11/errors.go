package pkcs11

import (
	"fmt"
	"time"

	"github.com/miekg/pkcs11"
)

// PKCS11Error represents a PKCS#11 specific error
type PKCS11Error struct {
	Code      uint32    `json:"code"`
	Message   string    `json:"message"`
	Operation string    `json:"operation"`
	Timestamp time.Time `json:"timestamp"`
}

// Error implements the error interface
func (e *PKCS11Error) Error() string {
	return fmt.Sprintf("PKCS#11 error in %s: %s (code: 0x%08X)", e.Operation, e.Message, e.Code)
}

// NewPKCS11Error creates a new PKCS11Error from a PKCS#11 return code
func NewPKCS11Error(code uint32, operation string) *PKCS11Error {
	return &PKCS11Error{
		Code:      code,
		Message:   pkcs11ErrorMessage(code),
		Operation: operation,
		Timestamp: time.Now(),
	}
}

// WrapPKCS11Error wraps a PKCS#11 error with additional context
func WrapPKCS11Error(err error, operation string) error {
	if err == nil {
		return nil
	}

	if pkcs11Err, ok := err.(pkcs11.Error); ok {
		return NewPKCS11Error(uint32(pkcs11Err), operation)
	}

	return fmt.Errorf("%s failed: %v", operation, err)
}

// pkcs11ErrorMessage returns a human-readable message for PKCS#11 error codes
func pkcs11ErrorMessage(code uint32) string {
	switch code {
	case pkcs11.CKR_OK:
		return "Success"
	case pkcs11.CKR_CANCEL:
		return "Cancel"
	case pkcs11.CKR_HOST_MEMORY:
		return "Host memory error"
	case pkcs11.CKR_SLOT_ID_INVALID:
		return "Invalid slot ID"
	case pkcs11.CKR_GENERAL_ERROR:
		return "General error"
	case pkcs11.CKR_FUNCTION_FAILED:
		return "Function failed"
	case pkcs11.CKR_ARGUMENTS_BAD:
		return "Bad arguments"
	case pkcs11.CKR_NO_EVENT:
		return "No event"
	case pkcs11.CKR_NEED_TO_CREATE_THREADS:
		return "Need to create threads"
	case pkcs11.CKR_CANT_LOCK:
		return "Cannot lock"
	case pkcs11.CKR_ATTRIBUTE_READ_ONLY:
		return "Attribute read only"
	case pkcs11.CKR_ATTRIBUTE_SENSITIVE:
		return "Attribute sensitive"
	case pkcs11.CKR_ATTRIBUTE_TYPE_INVALID:
		return "Invalid attribute type"
	case pkcs11.CKR_ATTRIBUTE_VALUE_INVALID:
		return "Invalid attribute value"
	case pkcs11.CKR_DATA_INVALID:
		return "Invalid data"
	case pkcs11.CKR_DATA_LEN_RANGE:
		return "Data length out of range"
	case pkcs11.CKR_DEVICE_ERROR:
		return "Device error"
	case pkcs11.CKR_DEVICE_MEMORY:
		return "Device memory error"
	case pkcs11.CKR_DEVICE_REMOVED:
		return "Device removed"
	case pkcs11.CKR_ENCRYPTED_DATA_INVALID:
		return "Invalid encrypted data"
	case pkcs11.CKR_ENCRYPTED_DATA_LEN_RANGE:
		return "Encrypted data length out of range"
	case pkcs11.CKR_FUNCTION_CANCELED:
		return "Function canceled"
	case pkcs11.CKR_FUNCTION_NOT_PARALLEL:
		return "Function not parallel"
	case pkcs11.CKR_FUNCTION_NOT_SUPPORTED:
		return "Function not supported"
	case pkcs11.CKR_KEY_HANDLE_INVALID:
		return "Invalid key handle"
	case pkcs11.CKR_KEY_SIZE_RANGE:
		return "Key size out of range"
	case pkcs11.CKR_KEY_TYPE_INCONSISTENT:
		return "Inconsistent key type"
	case pkcs11.CKR_KEY_NOT_NEEDED:
		return "Key not needed"
	case pkcs11.CKR_KEY_CHANGED:
		return "Key changed"
	case pkcs11.CKR_KEY_NEEDED:
		return "Key needed"
	case pkcs11.CKR_KEY_INDIGESTIBLE:
		return "Key indigestible"
	case pkcs11.CKR_KEY_FUNCTION_NOT_PERMITTED:
		return "Key function not permitted"
	case pkcs11.CKR_KEY_NOT_WRAPPABLE:
		return "Key not wrappable"
	case pkcs11.CKR_KEY_UNEXTRACTABLE:
		return "Key unextractable"
	case pkcs11.CKR_MECHANISM_INVALID:
		return "Invalid mechanism"
	case pkcs11.CKR_MECHANISM_PARAM_INVALID:
		return "Invalid mechanism parameter"
	case pkcs11.CKR_OBJECT_HANDLE_INVALID:
		return "Invalid object handle"
	case pkcs11.CKR_OPERATION_ACTIVE:
		return "Operation active"
	case pkcs11.CKR_OPERATION_NOT_INITIALIZED:
		return "Operation not initialized"
	case pkcs11.CKR_PIN_INCORRECT:
		return "Incorrect PIN"
	case pkcs11.CKR_PIN_INVALID:
		return "Invalid PIN"
	case pkcs11.CKR_PIN_LEN_RANGE:
		return "PIN length out of range"
	case pkcs11.CKR_PIN_EXPIRED:
		return "PIN expired"
	case pkcs11.CKR_PIN_LOCKED:
		return "PIN locked"
	case pkcs11.CKR_SESSION_CLOSED:
		return "Session closed"
	case pkcs11.CKR_SESSION_COUNT:
		return "Session count error"
	case pkcs11.CKR_SESSION_HANDLE_INVALID:
		return "Invalid session handle"
	case pkcs11.CKR_SESSION_PARALLEL_NOT_SUPPORTED:
		return "Parallel sessions not supported"
	case pkcs11.CKR_SESSION_READ_ONLY:
		return "Session read only"
	case pkcs11.CKR_SESSION_EXISTS:
		return "Session exists"
	case pkcs11.CKR_SESSION_READ_ONLY_EXISTS:
		return "Read-only session exists"
	case pkcs11.CKR_SESSION_READ_WRITE_SO_EXISTS:
		return "Read-write SO session exists"
	case pkcs11.CKR_SIGNATURE_INVALID:
		return "Invalid signature"
	case pkcs11.CKR_SIGNATURE_LEN_RANGE:
		return "Signature length out of range"
	case pkcs11.CKR_TEMPLATE_INCOMPLETE:
		return "Incomplete template"
	case pkcs11.CKR_TEMPLATE_INCONSISTENT:
		return "Inconsistent template"
	case pkcs11.CKR_TOKEN_NOT_PRESENT:
		return "Token not present"
	case pkcs11.CKR_TOKEN_NOT_RECOGNIZED:
		return "Token not recognized"
	case pkcs11.CKR_TOKEN_WRITE_PROTECTED:
		return "Token write protected"
	case pkcs11.CKR_UNWRAPPING_KEY_HANDLE_INVALID:
		return "Invalid unwrapping key handle"
	case pkcs11.CKR_UNWRAPPING_KEY_SIZE_RANGE:
		return "Unwrapping key size out of range"
	case pkcs11.CKR_UNWRAPPING_KEY_TYPE_INCONSISTENT:
		return "Inconsistent unwrapping key type"
	case pkcs11.CKR_USER_ALREADY_LOGGED_IN:
		return "User already logged in"
	case pkcs11.CKR_USER_NOT_LOGGED_IN:
		return "User not logged in"
	case pkcs11.CKR_USER_PIN_NOT_INITIALIZED:
		return "User PIN not initialized"
	case pkcs11.CKR_USER_TYPE_INVALID:
		return "Invalid user type"
	case pkcs11.CKR_USER_ANOTHER_ALREADY_LOGGED_IN:
		return "Another user already logged in"
	case pkcs11.CKR_USER_TOO_MANY_TYPES:
		return "Too many user types"
	case pkcs11.CKR_WRAPPED_KEY_INVALID:
		return "Invalid wrapped key"
	case pkcs11.CKR_WRAPPED_KEY_LEN_RANGE:
		return "Wrapped key length out of range"
	case pkcs11.CKR_WRAPPING_KEY_HANDLE_INVALID:
		return "Invalid wrapping key handle"
	case pkcs11.CKR_WRAPPING_KEY_SIZE_RANGE:
		return "Wrapping key size out of range"
	case pkcs11.CKR_WRAPPING_KEY_TYPE_INCONSISTENT:
		return "Inconsistent wrapping key type"
	case pkcs11.CKR_RANDOM_SEED_NOT_SUPPORTED:
		return "Random seed not supported"
	case pkcs11.CKR_RANDOM_NO_RNG:
		return "No random number generator"
	case pkcs11.CKR_DOMAIN_PARAMS_INVALID:
		return "Invalid domain parameters"
	case pkcs11.CKR_BUFFER_TOO_SMALL:
		return "Buffer too small"
	case pkcs11.CKR_SAVED_STATE_INVALID:
		return "Invalid saved state"
	case pkcs11.CKR_INFORMATION_SENSITIVE:
		return "Information sensitive"
	case pkcs11.CKR_STATE_UNSAVEABLE:
		return "State unsaveable"
	case pkcs11.CKR_CRYPTOKI_NOT_INITIALIZED:
		return "Cryptoki not initialized"
	case pkcs11.CKR_CRYPTOKI_ALREADY_INITIALIZED:
		return "Cryptoki already initialized"
	case pkcs11.CKR_MUTEX_BAD:
		return "Bad mutex"
	case pkcs11.CKR_MUTEX_NOT_LOCKED:
		return "Mutex not locked"
	default:
		return fmt.Sprintf("Unknown PKCS#11 error (code: 0x%08X)", code)
	}
}

// IsRetryableError determines if a PKCS#11 error is retryable
func IsRetryableError(err error) bool {
	if pkcs11Err, ok := err.(*PKCS11Error); ok {
		switch pkcs11Err.Code {
		case pkcs11.CKR_DEVICE_MEMORY,
			pkcs11.CKR_HOST_MEMORY,
			pkcs11.CKR_FUNCTION_CANCELED,
			pkcs11.CKR_OPERATION_ACTIVE:
			return true
		}
	}
	return false
}

// IsFatalError determines if a PKCS#11 error is fatal and requires session restart
func IsFatalError(err error) bool {
	if pkcs11Err, ok := err.(*PKCS11Error); ok {
		switch pkcs11Err.Code {
		case pkcs11.CKR_DEVICE_ERROR,
			pkcs11.CKR_DEVICE_REMOVED,
			pkcs11.CKR_SESSION_CLOSED,
			pkcs11.CKR_SESSION_HANDLE_INVALID,
			pkcs11.CKR_TOKEN_NOT_PRESENT,
			pkcs11.CKR_TOKEN_NOT_RECOGNIZED:
			return true
		}
	}
	return false
}
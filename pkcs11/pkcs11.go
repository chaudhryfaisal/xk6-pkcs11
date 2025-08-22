package pkcs11

import (
	"encoding/base64"
	"fmt"
	"runtime"
	"sync"

	"github.com/miekg/pkcs11"
	"go.k6.io/k6/js/modules"
)

// Global state for PKCS#11 library management
var (
	globalCtxMutex   sync.RWMutex
	globalCtxMap     = make(map[string]*pkcs11.Ctx)
	globalInitMap    = make(map[string]bool)
	globalLoginMutex sync.Mutex
	globalLoginMap   = make(map[string]map[uint]bool) // libPath -> slotID -> logged in
)

// PKCS11 represents a PKCS#11 context for a VU
type PKCS11 struct {
	vu      modules.VU
	ctx     *pkcs11.Ctx
	libPath string
	pin     string
}

// Session represents a PKCS#11 session
type Session struct {
	handle pkcs11.SessionHandle
	slotID uint
}

// Object represents a PKCS#11 object (key, certificate, etc.)
type Object struct {
	handle   pkcs11.ObjectHandle
	keyType  uint
	label    string
	objClass uint
}

// getOrCreateGlobalCtx gets or creates a global PKCS#11 context for the given library path
func getOrCreateGlobalCtx(libPath string) *pkcs11.Ctx {
	globalCtxMutex.Lock()
	defer globalCtxMutex.Unlock()

	// Check if context already exists
	if ctx, exists := globalCtxMap[libPath]; exists {
		return ctx
	}

	// Create new context
	ctx := pkcs11.New(libPath)
	if ctx == nil {
		panic(fmt.Sprintf("Failed to load PKCS#11 library: %s", libPath))
	}

	// Initialize only if not already initialized
	if !globalInitMap[libPath] {
		err := ctx.Initialize()
		if err != nil {
			panic(fmt.Sprintf("Failed to initialize PKCS#11: %v", err))
		}
		globalInitMap[libPath] = true
	}

	globalCtxMap[libPath] = ctx
	return ctx
}

// NewPKCS11 creates a new PKCS#11 instance
func NewPKCS11(vu modules.VU, libPath, pin string) *PKCS11 {
	p := &PKCS11{
		vu:      vu,
		libPath: libPath,
		pin:     pin,
	}

	// Get or create global context (thread-safe)
	p.ctx = getOrCreateGlobalCtx(libPath)

	// Set finalizer to ensure cleanup
	runtime.SetFinalizer(p, (*PKCS11).finalize)

	return p
}

// GetSlots returns a list of available slots with tokens (exported for JavaScript)
func (p *PKCS11) GetSlots() []uint {
	slots, err := p.ctx.GetSlotList(true) // true = only slots with tokens
	if err != nil {
		panic(fmt.Sprintf("Failed to get slot list: %v", err))
	}
	return slots
}

// OpenSession opens a new PKCS#11 session (exported for JavaScript)
func (p *PKCS11) OpenSession(slotID uint) *Session {
	sessionHandle, err := p.ctx.OpenSession(slotID, pkcs11.CKF_SERIAL_SESSION|pkcs11.CKF_RW_SESSION)
	if err != nil {
		panic(fmt.Sprintf("Failed to open session: %v", err))
	}

	return &Session{
		handle: sessionHandle,
		slotID: slotID,
	}
}

// Login performs user login to the token (exported for JavaScript)
func (p *PKCS11) Login(session *Session, userType uint, pin string) {
	globalLoginMutex.Lock()
	defer globalLoginMutex.Unlock()

	// Initialize slot map if it doesn't exist
	if globalLoginMap[p.libPath] == nil {
		globalLoginMap[p.libPath] = make(map[uint]bool)
	}

	// Check if already logged in for this slot
	if globalLoginMap[p.libPath][session.slotID] {
		// Already logged in, skip
		return
	}

	err := p.ctx.Login(session.handle, userType, pin)
	if err != nil {
		// If already logged in, that's okay for our use case
		if err.Error() == "pkcs11: 0x100: CKR_USER_ALREADY_LOGGED_IN" {
			globalLoginMap[p.libPath][session.slotID] = true
			return
		}
		panic(fmt.Sprintf("Failed to login: %v", err))
	}

	// Mark as logged in
	globalLoginMap[p.libPath][session.slotID] = true
}

// FindObject finds a PKCS#11 object by label and type (exported for JavaScript)
func (p *PKCS11) FindObject(session *Session, label string, objClass uint) *Object {
	template := []*pkcs11.Attribute{
		pkcs11.NewAttribute(pkcs11.CKA_LABEL, label),
		pkcs11.NewAttribute(pkcs11.CKA_CLASS, objClass),
	}

	err := p.ctx.FindObjectsInit(session.handle, template)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize object search: %v", err))
	}
	defer p.ctx.FindObjectsFinal(session.handle)

	objects, _, err := p.ctx.FindObjects(session.handle, 1)
	if err != nil {
		panic(fmt.Sprintf("Failed to find objects: %v", err))
	}

	if len(objects) == 0 {
		panic(fmt.Sprintf("Object not found: label=%s, class=%d", label, objClass))
	}

	// Get key type
	keyTypeAttr := []*pkcs11.Attribute{
		pkcs11.NewAttribute(pkcs11.CKA_KEY_TYPE, nil),
	}
	attrs, err := p.ctx.GetAttributeValue(session.handle, objects[0], keyTypeAttr)
	if err != nil {
		panic(fmt.Sprintf("Failed to get key type: %v", err))
	}

	var keyType uint
	if len(attrs) > 0 && len(attrs[0].Value) >= 4 {
		// Convert bytes to uint (assuming little-endian)
		keyType = uint(attrs[0].Value[0]) | uint(attrs[0].Value[1])<<8 | 
				  uint(attrs[0].Value[2])<<16 | uint(attrs[0].Value[3])<<24
	}

	return &Object{
		handle:   objects[0],
		keyType:  keyType,
		label:    label,
		objClass: objClass,
	}
}

// Sign performs a digital signature operation (exported for JavaScript)
func (p *PKCS11) Sign(session *Session, key *Object, mechanism uint, data string) string {
	mech := []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, nil)}

	err := p.ctx.SignInit(session.handle, mech, key.handle)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize signing: %v", err))
	}

	signature, err := p.ctx.Sign(session.handle, []byte(data))
	if err != nil {
		panic(fmt.Sprintf("Failed to sign data: %v", err))
	}

	return base64.StdEncoding.EncodeToString(signature)
}

// Verify performs a signature verification operation (exported for JavaScript)
func (p *PKCS11) Verify(session *Session, key *Object, mechanism uint, data string, signature string) bool {
	mech := []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, nil)}

	err := p.ctx.VerifyInit(session.handle, mech, key.handle)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize verification: %v", err))
	}

	sigBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		panic(fmt.Sprintf("Failed to decode signature: %v", err))
	}

	err = p.ctx.Verify(session.handle, []byte(data), sigBytes)
	return err == nil
}

// Encrypt performs an encryption operation (exported for JavaScript)
func (p *PKCS11) Encrypt(session *Session, key *Object, mechanism uint, data string, iv string) string {
	var mech []*pkcs11.Mechanism
	if iv != "" {
		ivBytes, err := base64.StdEncoding.DecodeString(iv)
		if err != nil {
			panic(fmt.Sprintf("Failed to decode IV: %v", err))
		}
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, ivBytes)}
	} else {
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, nil)}
	}

	err := p.ctx.EncryptInit(session.handle, mech, key.handle)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize encryption: %v", err))
	}

	ciphertext, err := p.ctx.Encrypt(session.handle, []byte(data))
	if err != nil {
		panic(fmt.Sprintf("Failed to encrypt data: %v", err))
	}

	return base64.StdEncoding.EncodeToString(ciphertext)
}

// Decrypt performs a decryption operation (exported for JavaScript)
func (p *PKCS11) Decrypt(session *Session, key *Object, mechanism uint, ciphertext string, iv string) string {
	var mech []*pkcs11.Mechanism
	if iv != "" {
		ivBytes, err := base64.StdEncoding.DecodeString(iv)
		if err != nil {
			panic(fmt.Sprintf("Failed to decode IV: %v", err))
		}
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, ivBytes)}
	} else {
		mech = []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, nil)}
	}

	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		panic(fmt.Sprintf("Failed to decode ciphertext: %v", err))
	}

	err = p.ctx.DecryptInit(session.handle, mech, key.handle)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize decryption: %v", err))
	}

	plaintext, err := p.ctx.Decrypt(session.handle, ciphertextBytes)
	if err != nil {
		panic(fmt.Sprintf("Failed to decrypt data: %v", err))
	}

	return string(plaintext)
}

// CloseSession closes a PKCS#11 session (exported for JavaScript)
func (p *PKCS11) CloseSession(session *Session) {
	if session != nil {
		// Note: We don't logout here since login state is shared globally
		// and other VUs might still be using the same slot
		p.ctx.CloseSession(session.handle)
	}
}

// Close finalizes the PKCS#11 context (exported for JavaScript)
func (p *PKCS11) Close() {
	// Note: We don't finalize the global context here since it's shared
	// The global context will be cleaned up when the process exits
	// We only clean up the VU-specific reference
	if p.ctx != nil {
		p.ctx = nil
	}
	runtime.SetFinalizer(p, nil)
}

// finalize is called by the garbage collector
func (p *PKCS11) finalize() {
	p.Close()
}

// CleanupGlobalState cleans up global PKCS#11 state (for testing/cleanup)
func CleanupGlobalState() {
	globalCtxMutex.Lock()
	globalLoginMutex.Lock()
	defer globalCtxMutex.Unlock()
	defer globalLoginMutex.Unlock()

	for libPath, ctx := range globalCtxMap {
		if ctx != nil && globalInitMap[libPath] {
			ctx.Finalize()
			ctx.Destroy()
		}
	}

	globalCtxMap = make(map[string]*pkcs11.Ctx)
	globalInitMap = make(map[string]bool)
	globalLoginMap = make(map[string]map[uint]bool)
}
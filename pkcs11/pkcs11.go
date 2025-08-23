package pkcs11

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/pkcs11"
	"go.k6.io/k6/js/modules"
	"go.k6.io/k6/metrics"
)

// Error definitions for better error handling
var (
	ErrInvalidLibraryPath = errors.New("invalid PKCS#11 library path")
	ErrLibraryNotFound    = errors.New("PKCS#11 library not found")
	ErrInitializationFailed = errors.New("PKCS#11 initialization failed")
	ErrNoSlotsFound       = errors.New("no slots with tokens found")
	ErrSessionCreationFailed = errors.New("session creation failed")
	ErrLoginFailed        = errors.New("login failed")
	ErrObjectNotFound     = errors.New("object not found")
	ErrInvalidInput       = errors.New("invalid input parameter")
	ErrOperationFailed    = errors.New("cryptographic operation failed")
)

// Configuration constants
const (
	DefaultSessionFlags = pkcs11.CKF_SERIAL_SESSION | pkcs11.CKF_RW_SESSION
	MaxRetryAttempts    = 3
	RetryDelay          = 100 * time.Millisecond
)

// Global state for PKCS#11 library management with improved concurrency
var (
	globalCtxMutex   sync.RWMutex
	globalCtxMap     = make(map[string]*pkcs11.Ctx)
	globalInitMap    = make(map[string]bool)
	globalLoginMutex sync.RWMutex // Changed to RWMutex for better read performance
	globalLoginMap   = make(map[string]map[uint]bool) // libPath -> slotID -> logged in
	globalRefCount   = make(map[string]*int64)        // Reference counting for contexts
	globalShutdown   int64                            // Atomic flag for shutdown state
)

// Pool for base64 encoding/decoding to reduce allocations
var base64Pool = sync.Pool{
	New: func() interface{} {
		// Pre-allocate buffer for typical signature sizes (256 bytes)
		return make([]byte, 0, 512)
	},
}

// getBase64Buffer gets a reusable buffer from the pool
func getBase64Buffer() []byte {
	return base64Pool.Get().([]byte)
}

// putBase64Buffer returns a buffer to the pool after resetting it
func putBase64Buffer(buf []byte) {
	if cap(buf) <= 1024 { // Only return reasonably sized buffers
		buf = buf[:0]
		base64Pool.Put(buf)
	}
}

// isShuttingDown checks if the system is shutting down
func isShuttingDown() bool {
	return atomic.LoadInt64(&globalShutdown) != 0
}

// setShutdown marks the system as shutting down
func setShutdown() {
	atomic.StoreInt64(&globalShutdown, 1)
}

// PKCS11 represents a PKCS#11 context for a VU
type PKCS11 struct {
	vu       modules.VU
	ctx      *pkcs11.Ctx
	libPath  string
	pin      string
	metrics  *PKCS11Metrics
	registry *metrics.Registry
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

// validateLibraryPath validates the PKCS#11 library path
func validateLibraryPath(libPath string) error {
	if libPath == "" {
		return ErrInvalidLibraryPath
	}
	
	// Trim whitespace and validate
	libPath = strings.TrimSpace(libPath)
	if libPath == "" {
		return ErrInvalidLibraryPath
	}
	
	// Basic security check - prevent path traversal
	if strings.Contains(libPath, "..") {
		return ErrInvalidLibraryPath
	}
	
	return nil
}

// getOrCreateGlobalCtx gets or creates a global PKCS#11 context for the given library path
// with improved error handling and reference counting
func getOrCreateGlobalCtx(libPath string) (*pkcs11.Ctx, error) {
	// Validate input
	if err := validateLibraryPath(libPath); err != nil {
		return nil, fmt.Errorf("%w: %s", err, libPath)
	}
	
	// Check if shutting down
	if isShuttingDown() {
		return nil, errors.New("system is shutting down")
	}

	// First, try to get existing context with read lock
	globalCtxMutex.RLock()
	if ctx, exists := globalCtxMap[libPath]; exists {
		// Increment reference count
		if refCount, ok := globalRefCount[libPath]; ok {
			atomic.AddInt64(refCount, 1)
		}
		globalCtxMutex.RUnlock()
		return ctx, nil
	}
	globalCtxMutex.RUnlock()

	// Need to create new context, acquire write lock
	globalCtxMutex.Lock()
	defer globalCtxMutex.Unlock()

	// Double-check after acquiring write lock
	if ctx, exists := globalCtxMap[libPath]; exists {
		if refCount, ok := globalRefCount[libPath]; ok {
			atomic.AddInt64(refCount, 1)
		}
		return ctx, nil
	}

	// Create new context with retry logic
	var ctx *pkcs11.Ctx
	var err error
	
	for attempt := 0; attempt < MaxRetryAttempts; attempt++ {
		ctx = pkcs11.New(libPath)
		if ctx != nil {
			break
		}
		
		if attempt < MaxRetryAttempts-1 {
			time.Sleep(RetryDelay)
		}
	}
	
	if ctx == nil {
		return nil, fmt.Errorf("%w: %s", ErrLibraryNotFound, libPath)
	}

	// Initialize only if not already initialized
	if !globalInitMap[libPath] {
		err = ctx.Initialize()
		if err != nil {
			ctx.Destroy() // Clean up on failure
			return nil, fmt.Errorf("%w: %v", ErrInitializationFailed, err)
		}
		globalInitMap[libPath] = true
	}

	// Store context and initialize reference count
	globalCtxMap[libPath] = ctx
	refCount := int64(1)
	globalRefCount[libPath] = &refCount
	
	log.Printf("Created new PKCS#11 context for library: %s", libPath)
	return ctx, nil
}

// releaseGlobalCtx decrements the reference count for a context
func releaseGlobalCtx(libPath string) {
	globalCtxMutex.Lock()
	defer globalCtxMutex.Unlock()
	
	if refCount, ok := globalRefCount[libPath]; ok {
		newCount := atomic.AddInt64(refCount, -1)
		if newCount <= 0 {
			// Clean up context when no more references
			if ctx, exists := globalCtxMap[libPath]; exists {
				ctx.Finalize()
				ctx.Destroy()
				delete(globalCtxMap, libPath)
				delete(globalInitMap, libPath)
				delete(globalRefCount, libPath)
				log.Printf("Cleaned up PKCS#11 context for library: %s", libPath)
			}
		}
	}
}

// NewPKCS11 creates a new PKCS#11 instance with enhanced error handling
func NewPKCS11(vu modules.VU, libPath, pin string, pkcs11Metrics *PKCS11Metrics, registry *metrics.Registry) (*PKCS11, error) {
	// Validate inputs
	if libPath == "" {
		return nil, ErrInvalidLibraryPath
	}
	if pin == "" {
		return nil, fmt.Errorf("%w: PIN cannot be empty", ErrInvalidInput)
	}
	if pkcs11Metrics == nil || registry == nil {
		return nil, fmt.Errorf("%w: metrics or registry cannot be nil", ErrInvalidInput)
	}

	p := &PKCS11{
		vu:       vu,
		libPath:  libPath,
		pin:      pin,
		metrics:  pkcs11Metrics,
		registry: registry,
	}

	// Get or create global context (thread-safe)
	ctx, err := getOrCreateGlobalCtx(libPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize PKCS#11 context: %w", err)
	}
	p.ctx = ctx

	// Set finalizer to ensure cleanup
	runtime.SetFinalizer(p, (*PKCS11).finalize)

	return p, nil
}

// GetSlots returns a list of available slots with tokens (exported for JavaScript)
func (p *PKCS11) GetSlots() []uint {
	if p.ctx == nil {
		panic("PKCS#11 context not initialized")
	}
	
	if isShuttingDown() {
		panic("system is shutting down")
	}
	
	var slots []uint
	var err error
	
	// Use object pool for tags
	tags := getTagMap()
	defer putTagMap(tags)
	
	tags["operation"] = "get_slot_list"
	tags["lib_path"] = p.libPath
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.GetSlotListCount,
		p.metrics.GetSlotListDuration,
		tags,
		func() error {
			slots, err = p.ctx.GetSlotList(true) // true = only slots with tokens
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to get slot list: %v", measureErr))
	}
	
	if len(slots) == 0 {
		panic(ErrNoSlotsFound.Error())
	}
	
	return slots
}

// OpenSession opens a new PKCS#11 session (exported for JavaScript)
func (p *PKCS11) OpenSession(slotID uint) *Session {
	if p.ctx == nil {
		panic("PKCS#11 context not initialized")
	}
	
	if isShuttingDown() {
		panic("system is shutting down")
	}
	
	var sessionHandle pkcs11.SessionHandle
	var err error
	
	// Use object pool for tags
	tags := getTagMap()
	defer putTagMap(tags)
	
	tags["operation"] = "open_session"
	tags["lib_path"] = p.libPath
	tags["slot_id"] = fmt.Sprintf("%d", slotID)
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.OpenSessionCount,
		p.metrics.OpenSessionDuration,
		tags,
		func() error {
			sessionHandle, err = p.ctx.OpenSession(slotID, DefaultSessionFlags)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("%v: %v", ErrSessionCreationFailed, measureErr))
	}

	return &Session{
		handle: sessionHandle,
		slotID: slotID,
	}
}

// Login performs user login to the token (exported for JavaScript)
func (p *PKCS11) Login(session *Session, userType uint, pin string) {
	if p.ctx == nil {
		panic("PKCS#11 context not initialized")
	}
	
	if session == nil {
		panic("session cannot be nil")
	}
	
	if pin == "" {
		panic("PIN cannot be empty")
	}
	
	if isShuttingDown() {
		panic("system is shutting down")
	}

	// Check if already logged in (read lock first for performance)
	globalLoginMutex.RLock()
	if globalLoginMap[p.libPath] != nil && globalLoginMap[p.libPath][session.slotID] {
		globalLoginMutex.RUnlock()
		
		// Already logged in, skip - still count this as a metric
		tags := getTagMap()
		defer putTagMap(tags)
		
		tags["operation"] = "login"
		tags["lib_path"] = p.libPath
		tags["slot_id"] = fmt.Sprintf("%d", session.slotID)
		tags["user_type"] = fmt.Sprintf("%d", userType)
		tags["already_logged_in"] = "true"
		
		// Send metrics for skipped login
		metricSamples := getSampleSlice()
		defer putSampleSlice(metricSamples)
		
		metricSamples = append(metricSamples, MetricSample{Metric: p.metrics.LoginCount, Value: 1, Tags: tags})
		SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, metricSamples)
		return
	}
	globalLoginMutex.RUnlock()

	// Need to login, acquire write lock
	globalLoginMutex.Lock()
	defer globalLoginMutex.Unlock()

	// Double-check after acquiring write lock
	if globalLoginMap[p.libPath] != nil && globalLoginMap[p.libPath][session.slotID] {
		return
	}

	// Initialize slot map if it doesn't exist
	if globalLoginMap[p.libPath] == nil {
		globalLoginMap[p.libPath] = make(map[uint]bool)
	}

	// Use object pool for tags
	tags := getTagMap()
	defer putTagMap(tags)
	
	tags["operation"] = "login"
	tags["lib_path"] = p.libPath
	tags["slot_id"] = fmt.Sprintf("%d", session.slotID)
	tags["user_type"] = fmt.Sprintf("%d", userType)
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.LoginCount,
		p.metrics.LoginDuration,
		tags,
		func() error {
			err := p.ctx.Login(session.handle, userType, pin)
			if err != nil {
				// If already logged in, that's okay for our use case
				if strings.Contains(err.Error(), "CKR_USER_ALREADY_LOGGED_IN") {
					globalLoginMap[p.libPath][session.slotID] = true
					return nil
				}
				return fmt.Errorf("%w: %v", ErrLoginFailed, err)
			}
			// Mark as logged in
			globalLoginMap[p.libPath][session.slotID] = true
			return nil
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to login: %v", measureErr))
	}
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
	// Input validation
	if p.ctx == nil {
		panic("PKCS#11 context not initialized")
	}
	if session == nil {
		panic("session cannot be nil")
	}
	if key == nil {
		panic("key cannot be nil")
	}
	if data == "" {
		panic("data cannot be empty")
	}
	if isShuttingDown() {
		panic("system is shutting down")
	}

	mech := []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, nil)}
	dataBytes := []byte(data)
	dataSize := len(dataBytes)
	
	var signature []byte
	var err error
	
	// Use object pool for base tags
	baseTags := getTagMap()
	defer putTagMap(baseTags)
	
	baseTags["lib_path"] = p.libPath
	baseTags["slot_id"] = fmt.Sprintf("%d", session.slotID)
	baseTags["mechanism"] = fmt.Sprintf("%d", mechanism)
	baseTags["key_type"] = fmt.Sprintf("%d", key.keyType)
	baseTags["key_label"] = key.label

	// Measure SignInit operation
	signInitTags := getTagMap()
	defer putTagMap(signInitTags)
	
	// Copy base tags efficiently
	for k, v := range baseTags {
		signInitTags[k] = v
	}
	signInitTags["operation"] = "sign_init"
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.SignInitCount,
		p.metrics.SignInitDuration,
		signInitTags,
		func() error {
			err = p.ctx.SignInit(session.handle, mech, key.handle)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("%v: %v", ErrOperationFailed, measureErr))
	}

	// Measure Sign operation with data size
	signTags := getTagMap()
	defer putTagMap(signTags)
	
	// Copy base tags efficiently
	for k, v := range baseTags {
		signTags[k] = v
	}
	signTags["operation"] = "sign"
	
	measureErr = MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.SignCount,
		p.metrics.SignDuration,
		signTags,
		func() error {
			signature, err = p.ctx.Sign(session.handle, dataBytes)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("%v: %v", ErrOperationFailed, measureErr))
	}

	// Track data in/out metrics for sign operation
	signatureSize := len(signature)
	totalDataSize := dataSize + signatureSize
	
	// Send individual metrics
	metricSamples := getSampleSlice()
	defer putSampleSlice(metricSamples)
	
	metricSamples = append(metricSamples,
		MetricSample{Metric: p.metrics.SignDataIn, Value: float64(dataSize), Tags: signTags},
		MetricSample{Metric: p.metrics.SignDataOut, Value: float64(signatureSize), Tags: signTags},
		MetricSample{Metric: p.metrics.SignDataTotal, Value: float64(totalDataSize), Tags: signTags},
		MetricSample{Metric: p.metrics.DataInTotal, Value: float64(dataSize), Tags: signTags},
		MetricSample{Metric: p.metrics.DataOutTotal, Value: float64(signatureSize), Tags: signTags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, metricSamples)

	// Use optimized base64 encoding with buffer pool
	buf := getBase64Buffer()
	defer putBase64Buffer(buf)
	
	// Encode to base64 efficiently
	encodedLen := base64.StdEncoding.EncodedLen(len(signature))
	if cap(buf) < encodedLen {
		buf = make([]byte, encodedLen)
	} else {
		buf = buf[:encodedLen]
	}
	
	base64.StdEncoding.Encode(buf, signature)
	return string(buf)
}

// Verify performs a signature verification operation (exported for JavaScript)
func (p *PKCS11) Verify(session *Session, key *Object, mechanism uint, data string, signature string) bool {
	mech := []*pkcs11.Mechanism{pkcs11.NewMechanism(mechanism, nil)}
	dataBytes := []byte(data)
	dataSize := len(dataBytes)
	
	var err error
	var sigBytes []byte
	
	// Decode signature first
	sigBytes, err = base64.StdEncoding.DecodeString(signature)
	if err != nil {
		panic(fmt.Sprintf("Failed to decode signature: %v", err))
	}
	
	// Common tags for both operations
	baseTags := map[string]string{
		"lib_path":   p.libPath,
		"slot_id":    fmt.Sprintf("%d", session.slotID),
		"mechanism":  fmt.Sprintf("%d", mechanism),
		"key_type":   fmt.Sprintf("%d", key.keyType),
		"key_label":  key.label,
	}

	// Measure VerifyInit operation
	verifyInitTags := make(map[string]string)
	for k, v := range baseTags {
		verifyInitTags[k] = v
	}
	verifyInitTags["operation"] = "verify_init"
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.VerifyInitCount,
		p.metrics.VerifyInitDuration,
		verifyInitTags,
		func() error {
			err = p.ctx.VerifyInit(session.handle, mech, key.handle)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to initialize verification: %v", measureErr))
	}

	// Measure Verify operation with data size
	verifyTags := make(map[string]string)
	for k, v := range baseTags {
		verifyTags[k] = v
	}
	verifyTags["operation"] = "verify"
	
	var verifyResult bool
	measureErr = MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.VerifyCount,
		p.metrics.VerifyDuration,
		verifyTags,
		func() error {
			err = p.ctx.Verify(session.handle, dataBytes, sigBytes)
			verifyResult = err == nil
			// Don't return the error here as verification failure is not an error in our metrics
			return nil
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to verify signature: %v", measureErr))
	}

	// Track data in/out metrics for verify operation
	signatureSize := len(sigBytes)
	totalDataSize := dataSize + signatureSize
	
	// Send individual metrics
	verifyMetricSamples := getSampleSlice()
	defer putSampleSlice(verifyMetricSamples)
	
	verifyMetricSamples = append(verifyMetricSamples,
		MetricSample{Metric: p.metrics.VerifyDataIn, Value: float64(dataSize), Tags: verifyTags},
		MetricSample{Metric: p.metrics.VerifyDataOut, Value: float64(signatureSize), Tags: verifyTags},
		MetricSample{Metric: p.metrics.VerifyDataTotal, Value: float64(totalDataSize), Tags: verifyTags},
		MetricSample{Metric: p.metrics.VerifySignatureSizeTotal, Value: float64(signatureSize), Tags: verifyTags},
		MetricSample{Metric: p.metrics.DataInTotal, Value: float64(dataSize), Tags: verifyTags},
		MetricSample{Metric: p.metrics.DataOutTotal, Value: float64(signatureSize), Tags: verifyTags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, verifyMetricSamples)

	// Add verification result to tags for final metric
	finalTags := make(map[string]string)
	for k, v := range verifyTags {
		finalTags[k] = v
	}
	finalTags["verification_result"] = fmt.Sprintf("%t", verifyResult)
	
	// Send additional metric with verification result
	metricSamples := []MetricSample{
		{Metric: p.metrics.VerifyCount, Value: 1, Tags: finalTags},
	}
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, metricSamples)

	return verifyResult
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

	dataBytes := []byte(data)
	dataSize := len(dataBytes)
	
	var ciphertext []byte
	var err error
	
	// Common tags for both operations
	baseTags := map[string]string{
		"lib_path":   p.libPath,
		"slot_id":    fmt.Sprintf("%d", session.slotID),
		"mechanism":  fmt.Sprintf("%d", mechanism),
		"key_type":   fmt.Sprintf("%d", key.keyType),
		"key_label":  key.label,
	}

	// Measure EncryptInit operation
	encryptInitTags := make(map[string]string)
	for k, v := range baseTags {
		encryptInitTags[k] = v
	}
	encryptInitTags["operation"] = "encrypt_init"
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.EncryptInitCount,
		p.metrics.EncryptInitDuration,
		encryptInitTags,
		func() error {
			err = p.ctx.EncryptInit(session.handle, mech, key.handle)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to initialize encryption: %v", measureErr))
	}

	// Measure Encrypt operation with data size
	encryptTags := make(map[string]string)
	for k, v := range baseTags {
		encryptTags[k] = v
	}
	encryptTags["operation"] = "encrypt"
	
	measureErr = MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.EncryptCount,
		p.metrics.EncryptDuration,
		encryptTags,
		func() error {
			ciphertext, err = p.ctx.Encrypt(session.handle, dataBytes)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to encrypt data: %v", measureErr))
	}

	// Track data in/out metrics for encrypt operation
	ciphertextSize := len(ciphertext)
	totalDataSize := dataSize + ciphertextSize
	
	// Send individual metrics
	encryptMetricSamples := getSampleSlice()
	defer putSampleSlice(encryptMetricSamples)
	
	encryptMetricSamples = append(encryptMetricSamples,
		MetricSample{Metric: p.metrics.EncryptDataIn, Value: float64(dataSize), Tags: encryptTags},
		MetricSample{Metric: p.metrics.EncryptDataOut, Value: float64(ciphertextSize), Tags: encryptTags},
		MetricSample{Metric: p.metrics.EncryptDataTotal, Value: float64(totalDataSize), Tags: encryptTags},
		MetricSample{Metric: p.metrics.DataInTotal, Value: float64(dataSize), Tags: encryptTags},
		MetricSample{Metric: p.metrics.DataOutTotal, Value: float64(ciphertextSize), Tags: encryptTags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, encryptMetricSamples)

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
	
	dataSize := len(ciphertextBytes)
	
	var plaintext []byte
	
	// Common tags for both operations
	baseTags := map[string]string{
		"lib_path":   p.libPath,
		"slot_id":    fmt.Sprintf("%d", session.slotID),
		"mechanism":  fmt.Sprintf("%d", mechanism),
		"key_type":   fmt.Sprintf("%d", key.keyType),
		"key_label":  key.label,
	}

	// Measure DecryptInit operation
	decryptInitTags := make(map[string]string)
	for k, v := range baseTags {
		decryptInitTags[k] = v
	}
	decryptInitTags["operation"] = "decrypt_init"
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.DecryptInitCount,
		p.metrics.DecryptInitDuration,
		decryptInitTags,
		func() error {
			err = p.ctx.DecryptInit(session.handle, mech, key.handle)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to initialize decryption: %v", measureErr))
	}

	// Measure Decrypt operation with data size
	decryptTags := make(map[string]string)
	for k, v := range baseTags {
		decryptTags[k] = v
	}
	decryptTags["operation"] = "decrypt"
	
	measureErr = MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.DecryptCount,
		p.metrics.DecryptDuration,
		decryptTags,
		func() error {
			plaintext, err = p.ctx.Decrypt(session.handle, ciphertextBytes)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("Failed to decrypt data: %v", measureErr))
	}

	// Track data in/out metrics for decrypt operation
	plaintextSize := len(plaintext)
	totalDataSize := dataSize + plaintextSize
	
	// Send individual metrics
	decryptMetricSamples := getSampleSlice()
	defer putSampleSlice(decryptMetricSamples)
	
	decryptMetricSamples = append(decryptMetricSamples,
		MetricSample{Metric: p.metrics.DecryptDataIn, Value: float64(dataSize), Tags: decryptTags},
		MetricSample{Metric: p.metrics.DecryptDataOut, Value: float64(plaintextSize), Tags: decryptTags},
		MetricSample{Metric: p.metrics.DecryptDataTotal, Value: float64(totalDataSize), Tags: decryptTags},
		MetricSample{Metric: p.metrics.DataInTotal, Value: float64(dataSize), Tags: decryptTags},
		MetricSample{Metric: p.metrics.DataOutTotal, Value: float64(plaintextSize), Tags: decryptTags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, decryptMetricSamples)

	return string(plaintext)
}

// Digest computes a message digest (hash) of the given data (exported for JavaScript)
func (p *PKCS11) Digest(session *Session, mechanism uint, data string) string {
	if p.ctx == nil {
		panic("PKCS#11 not initialized")
	}
	
	dataBytes := []byte(data)
	dataSize := len(dataBytes)
	
	// Initialize digest operation
	p.DigestInit(session, mechanism)
	
	// Update with data
	p.DigestUpdate(session, data)
	
	// Finalize and get result
	result := p.DigestFinal(session)
	
	// Calculate and record the total data size (input + output) for the complete digest operation
	resultBytes, err := base64.StdEncoding.DecodeString(result)
	if err == nil {
		outputSize := len(resultBytes)
		totalDataSize := dataSize + outputSize
		
		// Send the correct total metric
		tags := map[string]string{
			"lib_path":  p.libPath,
			"slot_id":   fmt.Sprintf("%d", session.slotID),
			"mechanism": fmt.Sprintf("0x%08X", mechanism),
			"operation": "digest_complete",
		}
		
		metricSamples := getSampleSlice()
		defer putSampleSlice(metricSamples)
		
		metricSamples = append(metricSamples,
			MetricSample{Metric: p.metrics.DigestDataTotal, Value: float64(totalDataSize), Tags: tags},
		)
		
		SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, metricSamples)
	}
	
	return result
}

// DigestInit initializes a message digest operation (exported for JavaScript)
func (p *PKCS11) DigestInit(session *Session, mechanism uint) {
	if p.ctx == nil {
		panic("PKCS#11 not initialized")
	}

	tags := map[string]string{
		"lib_path":   p.libPath,
		"slot_id":    fmt.Sprintf("%d", session.slotID),
		"mechanism":  fmt.Sprintf("0x%08X", mechanism),
		"operation":  "digest_init",
	}

	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.DigestInitCount, p.metrics.DigestInitDuration,
		tags,
		func() error {
			return p.ctx.DigestInit(session.handle, []*pkcs11.Mechanism{{Mechanism: mechanism}})
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("digest init failed: %v", measureErr))
	}
}

// DigestUpdate continues a multiple-part digest operation (exported for JavaScript)
func (p *PKCS11) DigestUpdate(session *Session, data string) {
	if p.ctx == nil {
		panic("PKCS#11 not initialized")
	}

	dataBytes := []byte(data)
	
	tags := map[string]string{
		"lib_path":  p.libPath,
		"slot_id":   fmt.Sprintf("%d", session.slotID),
		"operation": "digest_update",
	}
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.DigestUpdateCount, p.metrics.DigestUpdateDuration,
		tags,
		func() error {
			return p.ctx.DigestUpdate(session.handle, dataBytes)
		},
	)
	
	// Track input data for digest operation
	digestInputSize := len(dataBytes)
	
	// Send individual metrics
	digestInputMetricSamples := getSampleSlice()
	defer putSampleSlice(digestInputMetricSamples)
	
	digestInputMetricSamples = append(digestInputMetricSamples,
		MetricSample{Metric: p.metrics.DigestDataIn, Value: float64(digestInputSize), Tags: tags},
		MetricSample{Metric: p.metrics.DataInTotal, Value: float64(digestInputSize), Tags: tags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, digestInputMetricSamples)
	
	if measureErr != nil {
		panic(fmt.Sprintf("digest update failed: %v", measureErr))
	}
}

// DigestFinal finishes a multiple-part digest operation (exported for JavaScript)
func (p *PKCS11) DigestFinal(session *Session) string {
	if p.ctx == nil {
		panic("PKCS#11 not initialized")
	}

	var digestBytes []byte
	var err error
	
	tags := map[string]string{
		"lib_path":  p.libPath,
		"slot_id":   fmt.Sprintf("%d", session.slotID),
		"operation": "digest_final",
	}
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.DigestFinalCount, p.metrics.DigestFinalDuration,
		tags,
		func() error {
			digestBytes, err = p.ctx.DigestFinal(session.handle)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("digest final failed: %v", measureErr))
	}

	// Track output data for digest operation
	digestSize := len(digestBytes)
	
	// Send individual metrics
	digestMetricSamples := getSampleSlice()
	defer putSampleSlice(digestMetricSamples)
	
	digestMetricSamples = append(digestMetricSamples,
		MetricSample{Metric: p.metrics.DigestDataOut, Value: float64(digestSize), Tags: tags},
		MetricSample{Metric: p.metrics.DataOutTotal, Value: float64(digestSize), Tags: tags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, digestMetricSamples)

	return base64.StdEncoding.EncodeToString(digestBytes)
}

// Hmac computes an HMAC of the given data using the specified key (exported for JavaScript)
func (p *PKCS11) Hmac(session *Session, key *Object, mechanism uint, data string) string {
	if p.ctx == nil {
		panic("PKCS#11 not initialized")
	}

	dataBytes := []byte(data)
	
	// Measure the HMAC operation
	var hmacBytes []byte
	var err error
	
	// Common tags for both operations
	baseTags := map[string]string{
		"lib_path":   p.libPath,
		"slot_id":    fmt.Sprintf("%d", session.slotID),
		"mechanism":  fmt.Sprintf("0x%08X", mechanism),
		"key_type":   fmt.Sprintf("%d", key.keyType),
		"key_label":  key.label,
	}

	// Measure SignInit operation for HMAC
	hmacInitTags := make(map[string]string)
	for k, v := range baseTags {
		hmacInitTags[k] = v
	}
	hmacInitTags["operation"] = "hmac_init"
	
	measureErr := MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.HMACInitCount, p.metrics.HMACInitDuration,
		hmacInitTags,
		func() error {
			err = p.ctx.SignInit(session.handle, []*pkcs11.Mechanism{{Mechanism: mechanism}}, key.handle)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("HMAC init failed: %v", measureErr))
	}

	// Measure Sign operation for HMAC with data size
	hmacTags := make(map[string]string)
	for k, v := range baseTags {
		hmacTags[k] = v
	}
	hmacTags["operation"] = "hmac"
	
	measureErr = MeasureDuration(
		p.vu.Context(),
		p.vu.State().Samples,
		p.registry,
		p.metrics.HMACCount, p.metrics.HMACDuration,
		hmacTags,
		func() error {
			// Use Sign operation for HMAC (HMAC is a type of signing operation in PKCS#11)
			hmacBytes, err = p.ctx.Sign(session.handle, dataBytes)
			return err
		},
	)
	
	if measureErr != nil {
		panic(fmt.Sprintf("HMAC operation failed: %v", measureErr))
	}

	// Track data in/out metrics for HMAC operation
	hmacSize := len(hmacBytes)
	totalDataSize := len(dataBytes) + hmacSize
	
	// Send individual metrics
	hmacMetricSamples := getSampleSlice()
	defer putSampleSlice(hmacMetricSamples)
	
	hmacMetricSamples = append(hmacMetricSamples,
		MetricSample{Metric: p.metrics.HMACDataIn, Value: float64(len(dataBytes)), Tags: hmacTags},
		MetricSample{Metric: p.metrics.HMACDataOut, Value: float64(hmacSize), Tags: hmacTags},
		MetricSample{Metric: p.metrics.HMACDataTotal, Value: float64(totalDataSize), Tags: hmacTags},
		MetricSample{Metric: p.metrics.DataInTotal, Value: float64(len(dataBytes)), Tags: hmacTags},
		MetricSample{Metric: p.metrics.DataOutTotal, Value: float64(hmacSize), Tags: hmacTags},
	)
	
	SendMetrics(p.vu.Context(), p.vu.State().Samples, p.registry, hmacMetricSamples)

	return base64.StdEncoding.EncodeToString(hmacBytes)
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
	if p.ctx != nil {
		// Release the reference to the global context
		releaseGlobalCtx(p.libPath)
		p.ctx = nil
	}
	runtime.SetFinalizer(p, nil)
}

// finalize is called by the garbage collector
func (p *PKCS11) finalize() {
	p.Close()
}

// Shutdown gracefully shuts down all PKCS#11 contexts
func Shutdown() {
	setShutdown()
	
	globalCtxMutex.Lock()
	defer globalCtxMutex.Unlock()
	
	log.Printf("Shutting down PKCS#11 contexts...")
	
	for libPath, ctx := range globalCtxMap {
		if ctx != nil && globalInitMap[libPath] {
			ctx.Finalize()
			ctx.Destroy()
			log.Printf("Finalized PKCS#11 context for library: %s", libPath)
		}
	}
	
	// Clear all maps
	globalCtxMap = make(map[string]*pkcs11.Ctx)
	globalInitMap = make(map[string]bool)
	globalRefCount = make(map[string]*int64)
	
	globalLoginMutex.Lock()
	globalLoginMap = make(map[string]map[uint]bool)
	globalLoginMutex.Unlock()
	
	log.Printf("PKCS#11 shutdown complete")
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
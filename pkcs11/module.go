package pkcs11

import (
	"fmt"
	
	"go.k6.io/k6/js/modules"
	"go.k6.io/k6/metrics"
)

func init() {
	modules.Register("k6/x/pkcs11", new(RootModule))
}

// RootModule is the global module instance that will create module
// instances for each VU.
type RootModule struct{}

// NewModuleInstance implements the modules.Module interface to return
// a new instance for each VU.
func (*RootModule) NewModuleInstance(vu modules.VU) modules.Instance {
	var registry *metrics.Registry
	var pkcs11Metrics *PKCS11Metrics
	
	// Handle nil VU case (for testing)
	if vu != nil && vu.InitEnv() != nil {
		// Use the VU's InitEnv registry to ensure metrics are properly collected
		registry = vu.InitEnv().Registry
		
		// Initialize PKCS11 metrics
		pkcs11Metrics = NewPKCS11Metrics(registry)
	}
	
	return &ModuleInstance{
		vu:            vu,
		pkcs11Metrics: pkcs11Metrics,
		registry:      registry,
	}
}

// ModuleInstance represents an instance of the PKCS#11 module for each VU.
type ModuleInstance struct {
	vu            modules.VU
	pkcs11Metrics *PKCS11Metrics
	registry      *metrics.Registry
}

// Exports returns the exports of the k6 module.
func (mi *ModuleInstance) Exports() modules.Exports {
	return modules.Exports{
		Named: map[string]interface{}{
			"init":     mi.init,
			"CKU_USER": uint(1), // PKCS#11 user type constant
			"CKU_SO":   uint(0), // PKCS#11 security officer type constant
			
			// Object types
			"CKO_PRIVATE_KEY": uint(3),
			"CKO_PUBLIC_KEY":  uint(2),
			"CKO_SECRET_KEY":  uint(4),
			
			// Key types
			"CKK_RSA":     uint(0),
			"CKK_EC":      uint(3),
			"CKK_AES":     uint(31),
			"CKK_GENERIC": uint(16),
			
			// Mechanisms
			"CKM_RSA_PKCS":     uint(1),
			"CKM_RSA_PKCS_PSS": uint(13),
			"CKM_ECDSA":        uint(4161),
			"CKM_AES_CBC":      uint(4226),
			"CKM_AES_GCM":      uint(4229),
			
			// Digest mechanisms
			"CKM_SHA_1":   uint(544),
			"CKM_SHA256":  uint(592),
			"CKM_SHA384":  uint(608),
			"CKM_SHA512":  uint(624),
			"CKM_MD5":     uint(528),
			
			// HMAC mechanisms
			"CKM_SHA_1_HMAC":   uint(545),
			"CKM_SHA256_HMAC":  uint(593),
			"CKM_SHA384_HMAC":  uint(609),
			"CKM_SHA512_HMAC":  uint(625),
			"CKM_MD5_HMAC":     uint(529),
		},
	}
}

// init initializes a new PKCS#11 context
func (mi *ModuleInstance) init(libPath, pin string) *PKCS11 {
	if mi.vu == nil || mi.pkcs11Metrics == nil || mi.registry == nil {
		// Return a minimal instance for testing
		return &PKCS11{
			libPath: libPath,
			pin:     pin,
		}
	}
	
	// Handle the new error return from NewPKCS11
	p11, err := NewPKCS11(mi.vu, libPath, pin, mi.pkcs11Metrics, mi.registry)
	if err != nil {
		// In k6 context, we need to panic on initialization errors
		// as the JavaScript layer expects a valid instance
		panic(fmt.Sprintf("Failed to initialize PKCS#11: %v", err))
	}
	
	return p11
}
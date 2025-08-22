package pkcs11

import (
	"go.k6.io/k6/js/modules"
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
	return &ModuleInstance{
		vu: vu,
	}
}

// ModuleInstance represents an instance of the PKCS#11 module for each VU.
type ModuleInstance struct {
	vu modules.VU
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
			"CKK_RSA": uint(0),
			"CKK_EC":  uint(3),
			"CKK_AES": uint(31),
			
			// Mechanisms
			"CKM_RSA_PKCS":     uint(1),
			"CKM_RSA_PKCS_PSS": uint(13),
			"CKM_ECDSA":        uint(4161),
			"CKM_AES_CBC":      uint(4226),
			"CKM_AES_GCM":      uint(4229),
		},
	}
}

// init initializes a new PKCS#11 context
func (mi *ModuleInstance) init(libPath, pin string) *PKCS11 {
	return NewPKCS11(mi.vu, libPath, pin)
}
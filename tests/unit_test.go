package tests

import (
	"testing"

	"github.com/chaudhryfaisal/xk6-pkcs11/pkcs11"
)

func TestModuleRegistration(t *testing.T) {
	// Test that the module can be instantiated
	rootModule := &pkcs11.RootModule{}
	if rootModule == nil {
		t.Fatal("Failed to create RootModule")
	}

	// Test that we can create a module instance
	// Note: This would normally require a VU context, but for unit testing
	// we can test the basic structure
	instance := rootModule.NewModuleInstance(nil)
	if instance == nil {
		t.Fatal("Failed to create ModuleInstance")
	}

	// Test that exports are available
	exports := instance.Exports()
	if exports.Named == nil {
		t.Fatal("No named exports found")
	}

	// Check for required exports
	requiredExports := []string{
		"init",
		"CKU_USER",
		"CKU_SO",
		"CKO_PRIVATE_KEY",
		"CKO_PUBLIC_KEY",
		"CKO_SECRET_KEY",
		"CKK_RSA",
		"CKK_EC",
		"CKK_AES",
		"CKM_RSA_PKCS",
		"CKM_RSA_PKCS_PSS",
		"CKM_ECDSA",
		"CKM_AES_CBC",
		"CKM_AES_GCM",
	}

	for _, exportName := range requiredExports {
		if _, exists := exports.Named[exportName]; !exists {
			t.Errorf("Required export '%s' not found", exportName)
		}
	}
}

func TestConstants(t *testing.T) {
	rootModule := &pkcs11.RootModule{}
	instance := rootModule.NewModuleInstance(nil)
	exports := instance.Exports()

	// Test constant values
	testCases := []struct {
		name     string
		expected uint
	}{
		{"CKU_USER", 1},
		{"CKU_SO", 0},
		{"CKO_PRIVATE_KEY", 3},
		{"CKO_PUBLIC_KEY", 2},
		{"CKO_SECRET_KEY", 4},
		{"CKK_RSA", 0},
		{"CKK_EC", 3},
		{"CKK_AES", 31},
		{"CKM_RSA_PKCS", 1},
		{"CKM_RSA_PKCS_PSS", 13},
		{"CKM_ECDSA", 4161},
		{"CKM_AES_CBC", 4226},
		{"CKM_AES_GCM", 4229},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			value, exists := exports.Named[tc.name]
			if !exists {
				t.Fatalf("Constant %s not found", tc.name)
			}

			uintValue, ok := value.(uint)
			if !ok {
				t.Fatalf("Constant %s is not uint type", tc.name)
			}

			if uintValue != tc.expected {
				t.Errorf("Constant %s: expected %d, got %d", tc.name, tc.expected, uintValue)
			}
		})
	}
}

// Note: Integration tests with actual PKCS#11 operations would go in integration_test.go
// and would require SoftHSM to be set up

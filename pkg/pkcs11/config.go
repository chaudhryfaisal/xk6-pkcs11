package pkcs11

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds the PKCS#11 configuration parameters
type Config struct {
	LibraryPath string
	PIN         string
	SlotID      uint
	TokenLabel  string
	LogLevel    string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	config := &Config{
		LibraryPath: os.Getenv("PKCS11_LIB"),
		PIN:         os.Getenv("PKCS11_PIN"),
		TokenLabel:  os.Getenv("PKCS11_TOKEN_LABEL"),
		LogLevel:    getEnvOrDefault("PKCS11_LOG_LEVEL", "INFO"),
	}

	// Parse slot ID
	slotIDStr := getEnvOrDefault("PKCS11_SLOT_ID", "0")
	slotID, err := strconv.ParseUint(slotIDStr, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid PKCS11_SLOT_ID: %v", err)
	}
	config.SlotID = uint(slotID)

	return config, config.Validate()
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.LibraryPath == "" {
		return fmt.Errorf("PKCS11_LIB environment variable is required")
	}

	if c.PIN == "" {
		return fmt.Errorf("PKCS11_PIN environment variable is required")
	}

	// Check if library file exists
	if _, err := os.Stat(c.LibraryPath); os.IsNotExist(err) {
		return fmt.Errorf("PKCS#11 library not found at path: %s", c.LibraryPath)
	}

	return nil
}

// getEnvOrDefault returns the environment variable value or a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
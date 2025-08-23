package pkcs11

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds configuration for PKCS#11 operations
type Config struct {
	// Library configuration
	LibraryPath          string        `json:"library_path"`
	DefaultPIN           string        `json:"default_pin"`
	AlternativeLibPaths  []string      `json:"alternative_lib_paths"`
	
	// Session configuration
	SessionFlags         uint          `json:"session_flags"`
	MaxSessions          int           `json:"max_sessions"`
	SessionTimeout       time.Duration `json:"session_timeout"`
	
	// Operation configuration
	MaxRetryAttempts     int           `json:"max_retry_attempts"`
	RetryDelay           time.Duration `json:"retry_delay"`
	OperationTimeout     time.Duration `json:"operation_timeout"`
	
	// Security configuration
	AllowPathTraversal   bool          `json:"allow_path_traversal"`
	RequireSecureMemory  bool          `json:"require_secure_memory"`
	LogSensitiveData     bool          `json:"log_sensitive_data"`
	
	// Performance configuration
	EnableObjectPools    bool          `json:"enable_object_pools"`
	MaxPoolSize          int           `json:"max_pool_size"`
	EnableMetrics        bool          `json:"enable_metrics"`
	MetricsBufferSize    int           `json:"metrics_buffer_size"`
	
	// Logging configuration
	LogLevel             string        `json:"log_level"`
	LogFormat            string        `json:"log_format"`
	EnableStructuredLogs bool          `json:"enable_structured_logs"`
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		LibraryPath:          "/usr/lib/softhsm/libsofthsm2.so",
		DefaultPIN:           "",
		AlternativeLibPaths:  []string{
			"/usr/lib/x86_64-linux-gnu/softhsm/libsofthsm2.so",
			"/usr/local/lib/softhsm/libsofthsm2.so",
			"/opt/softhsm/lib/softhsm/libsofthsm2.so",
		},
		SessionFlags:         DefaultSessionFlags,
		MaxSessions:          100,
		SessionTimeout:       30 * time.Minute,
		MaxRetryAttempts:     MaxRetryAttempts,
		RetryDelay:           RetryDelay,
		OperationTimeout:     30 * time.Second,
		AllowPathTraversal:   false,
		RequireSecureMemory:  true,
		LogSensitiveData:     false,
		EnableObjectPools:    true,
		MaxPoolSize:          1000,
		EnableMetrics:        true,
		MetricsBufferSize:    10000,
		LogLevel:             "INFO",
		LogFormat:            "json",
		EnableStructuredLogs: true,
	}
}

// LoadFromEnv loads configuration from environment variables
func (c *Config) LoadFromEnv() error {
	if libPath := os.Getenv("PKCS11_LIBRARY_PATH"); libPath != "" {
		c.LibraryPath = libPath
	}
	
	if pin := os.Getenv("PKCS11_DEFAULT_PIN"); pin != "" {
		c.DefaultPIN = pin
	}
	
	if altPaths := os.Getenv("PKCS11_ALTERNATIVE_PATHS"); altPaths != "" {
		c.AlternativeLibPaths = strings.Split(altPaths, ",")
		// Trim whitespace from each path
		for i, path := range c.AlternativeLibPaths {
			c.AlternativeLibPaths[i] = strings.TrimSpace(path)
		}
	}
	
	if maxSessions := os.Getenv("PKCS11_MAX_SESSIONS"); maxSessions != "" {
		if val, err := strconv.Atoi(maxSessions); err == nil && val > 0 {
			c.MaxSessions = val
		}
	}
	
	if sessionTimeout := os.Getenv("PKCS11_SESSION_TIMEOUT"); sessionTimeout != "" {
		if val, err := time.ParseDuration(sessionTimeout); err == nil {
			c.SessionTimeout = val
		}
	}
	
	if maxRetries := os.Getenv("PKCS11_MAX_RETRY_ATTEMPTS"); maxRetries != "" {
		if val, err := strconv.Atoi(maxRetries); err == nil && val >= 0 {
			c.MaxRetryAttempts = val
		}
	}
	
	if retryDelay := os.Getenv("PKCS11_RETRY_DELAY"); retryDelay != "" {
		if val, err := time.ParseDuration(retryDelay); err == nil {
			c.RetryDelay = val
		}
	}
	
	if opTimeout := os.Getenv("PKCS11_OPERATION_TIMEOUT"); opTimeout != "" {
		if val, err := time.ParseDuration(opTimeout); err == nil {
			c.OperationTimeout = val
		}
	}
	
	if allowTraversal := os.Getenv("PKCS11_ALLOW_PATH_TRAVERSAL"); allowTraversal != "" {
		c.AllowPathTraversal = strings.ToLower(allowTraversal) == "true"
	}
	
	if requireSecure := os.Getenv("PKCS11_REQUIRE_SECURE_MEMORY"); requireSecure != "" {
		c.RequireSecureMemory = strings.ToLower(requireSecure) == "true"
	}
	
	if logSensitive := os.Getenv("PKCS11_LOG_SENSITIVE_DATA"); logSensitive != "" {
		c.LogSensitiveData = strings.ToLower(logSensitive) == "true"
	}
	
	if enablePools := os.Getenv("PKCS11_ENABLE_OBJECT_POOLS"); enablePools != "" {
		c.EnableObjectPools = strings.ToLower(enablePools) == "true"
	}
	
	if maxPoolSize := os.Getenv("PKCS11_MAX_POOL_SIZE"); maxPoolSize != "" {
		if val, err := strconv.Atoi(maxPoolSize); err == nil && val > 0 {
			c.MaxPoolSize = val
		}
	}
	
	if enableMetrics := os.Getenv("PKCS11_ENABLE_METRICS"); enableMetrics != "" {
		c.EnableMetrics = strings.ToLower(enableMetrics) == "true"
	}
	
	if metricsBuffer := os.Getenv("PKCS11_METRICS_BUFFER_SIZE"); metricsBuffer != "" {
		if val, err := strconv.Atoi(metricsBuffer); err == nil && val > 0 {
			c.MetricsBufferSize = val
		}
	}
	
	if logLevel := os.Getenv("PKCS11_LOG_LEVEL"); logLevel != "" {
		c.LogLevel = strings.ToUpper(logLevel)
	}
	
	if logFormat := os.Getenv("PKCS11_LOG_FORMAT"); logFormat != "" {
		c.LogFormat = strings.ToLower(logFormat)
	}
	
	if structuredLogs := os.Getenv("PKCS11_ENABLE_STRUCTURED_LOGS"); structuredLogs != "" {
		c.EnableStructuredLogs = strings.ToLower(structuredLogs) == "true"
	}
	
	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.LibraryPath == "" {
		return fmt.Errorf("library_path cannot be empty")
	}
	
	if !c.AllowPathTraversal && strings.Contains(c.LibraryPath, "..") {
		return fmt.Errorf("path traversal not allowed in library_path")
	}
	
	if c.MaxSessions <= 0 {
		return fmt.Errorf("max_sessions must be positive")
	}
	
	if c.SessionTimeout <= 0 {
		return fmt.Errorf("session_timeout must be positive")
	}
	
	if c.MaxRetryAttempts < 0 {
		return fmt.Errorf("max_retry_attempts cannot be negative")
	}
	
	if c.RetryDelay < 0 {
		return fmt.Errorf("retry_delay cannot be negative")
	}
	
	if c.OperationTimeout <= 0 {
		return fmt.Errorf("operation_timeout must be positive")
	}
	
	if c.MaxPoolSize <= 0 {
		return fmt.Errorf("max_pool_size must be positive")
	}
	
	if c.MetricsBufferSize <= 0 {
		return fmt.Errorf("metrics_buffer_size must be positive")
	}
	
	validLogLevels := map[string]bool{
		"DEBUG": true, "INFO": true, "WARN": true, "ERROR": true, "FATAL": true,
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid log_level: %s", c.LogLevel)
	}
	
	validLogFormats := map[string]bool{
		"json": true, "text": true, "console": true,
	}
	if !validLogFormats[c.LogFormat] {
		return fmt.Errorf("invalid log_format: %s", c.LogFormat)
	}
	
	return nil
}

// WithContext adds configuration to context
func (c *Config) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, configKey{}, c)
}

// FromContext retrieves configuration from context
func FromContext(ctx context.Context) (*Config, bool) {
	config, ok := ctx.Value(configKey{}).(*Config)
	return config, ok
}

// configKey is used as a key for storing config in context
type configKey struct{}

// Global configuration instance
var globalConfig *Config

// SetGlobalConfig sets the global configuration
func SetGlobalConfig(config *Config) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	globalConfig = config
	return nil
}

// GetGlobalConfig returns the global configuration
func GetGlobalConfig() *Config {
	if globalConfig == nil {
		globalConfig = DefaultConfig()
		globalConfig.LoadFromEnv()
	}
	return globalConfig
}

// InitializeConfig initializes the global configuration
func InitializeConfig() error {
	config := DefaultConfig()
	if err := config.LoadFromEnv(); err != nil {
		return fmt.Errorf("failed to load configuration from environment: %w", err)
	}
	
	if err := config.Validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}
	
	return SetGlobalConfig(config)
}
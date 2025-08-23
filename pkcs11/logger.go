package pkcs11

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel parses a string into a LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return DEBUG
	case "INFO":
		return INFO
	case "WARN", "WARNING":
		return WARN
	case "ERROR":
		return ERROR
	case "FATAL":
		return FATAL
	default:
		return INFO
	}
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp   time.Time              `json:"timestamp"`
	Level       string                 `json:"level"`
	Message     string                 `json:"message"`
	Component   string                 `json:"component"`
	Operation   string                 `json:"operation,omitempty"`
	LibraryPath string                 `json:"library_path,omitempty"`
	SlotID      string                 `json:"slot_id,omitempty"`
	Duration    string                 `json:"duration,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
	Caller      string                 `json:"caller,omitempty"`
}

// Logger provides structured logging for PKCS#11 operations
type Logger struct {
	level      LogLevel
	format     string
	structured bool
	mutex      sync.RWMutex
	output     *log.Logger
}

// NewLogger creates a new logger with the specified configuration
func NewLogger(config *Config) *Logger {
	logger := &Logger{
		level:      ParseLogLevel(config.LogLevel),
		format:     config.LogFormat,
		structured: config.EnableStructuredLogs,
		output:     log.New(os.Stdout, "", 0),
	}
	
	return logger
}

// SetLevel sets the logging level
func (l *Logger) SetLevel(level LogLevel) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.level = level
}

// GetLevel returns the current logging level
func (l *Logger) GetLevel() LogLevel {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.level
}

// IsEnabled checks if logging is enabled for the given level
func (l *Logger) IsEnabled(level LogLevel) bool {
	return level >= l.GetLevel()
}

// log writes a log entry
func (l *Logger) log(level LogLevel, component, message string, fields map[string]interface{}) {
	if !l.IsEnabled(level) {
		return
	}
	
	entry := LogEntry{
		Timestamp: time.Now().UTC(),
		Level:     level.String(),
		Message:   message,
		Component: component,
		Fields:    fields,
	}
	
	// Add caller information for debugging
	if level <= DEBUG {
		if _, file, line, ok := runtime.Caller(3); ok {
			entry.Caller = fmt.Sprintf("%s:%d", file, line)
		}
	}
	
	l.writeEntry(entry)
}

// writeEntry writes the log entry in the configured format
func (l *Logger) writeEntry(entry LogEntry) {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	
	if l.structured && l.format == "json" {
		if data, err := json.Marshal(entry); err == nil {
			l.output.Println(string(data))
		}
	} else {
		// Text format
		var msg strings.Builder
		msg.WriteString(fmt.Sprintf("[%s] %s [%s] %s",
			entry.Timestamp.Format(time.RFC3339),
			entry.Level,
			entry.Component,
			entry.Message))
		
		if entry.Error != "" {
			msg.WriteString(fmt.Sprintf(" error=%s", entry.Error))
		}
		
		if entry.Operation != "" {
			msg.WriteString(fmt.Sprintf(" operation=%s", entry.Operation))
		}
		
		if entry.Duration != "" {
			msg.WriteString(fmt.Sprintf(" duration=%s", entry.Duration))
		}
		
		if len(entry.Fields) > 0 {
			for k, v := range entry.Fields {
				msg.WriteString(fmt.Sprintf(" %s=%v", k, v))
			}
		}
		
		l.output.Println(msg.String())
	}
}

// Debug logs a debug message
func (l *Logger) Debug(component, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(DEBUG, component, message, f)
}

// Info logs an info message
func (l *Logger) Info(component, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(INFO, component, message, f)
}

// Warn logs a warning message
func (l *Logger) Warn(component, message string, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	}
	l.log(WARN, component, message, f)
}

// Error logs an error message
func (l *Logger) Error(component, message string, err error, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	} else {
		f = make(map[string]interface{})
	}
	
	if err != nil {
		f["error"] = err.Error()
	}
	
	l.log(ERROR, component, message, f)
}

// Fatal logs a fatal message
func (l *Logger) Fatal(component, message string, err error, fields ...map[string]interface{}) {
	var f map[string]interface{}
	if len(fields) > 0 {
		f = fields[0]
	} else {
		f = make(map[string]interface{})
	}
	
	if err != nil {
		f["error"] = err.Error()
	}
	
	l.log(FATAL, component, message, f)
}

// LogOperation logs the start and completion of an operation
func (l *Logger) LogOperation(component, operation string, fields map[string]interface{}) func(error) {
	start := time.Now()
	
	if l.IsEnabled(DEBUG) {
		l.Debug(component, fmt.Sprintf("Starting %s", operation), fields)
	}
	
	return func(err error) {
		duration := time.Since(start)
		
		resultFields := make(map[string]interface{})
		for k, v := range fields {
			resultFields[k] = v
		}
		resultFields["duration"] = duration.String()
		resultFields["operation"] = operation
		
		if err != nil {
			l.Error(component, fmt.Sprintf("Failed %s", operation), err, resultFields)
		} else {
			l.Info(component, fmt.Sprintf("Completed %s", operation), resultFields)
		}
	}
}

// WithContext adds logger to context
func (l *Logger) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

// FromContext retrieves logger from context
func LoggerFromContext(ctx context.Context) (*Logger, bool) {
	logger, ok := ctx.Value(loggerKey{}).(*Logger)
	return logger, ok
}

// loggerKey is used as a key for storing logger in context
type loggerKey struct{}

// Global logger instance
var globalLogger *Logger
var loggerOnce sync.Once

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	loggerOnce.Do(func() {
		config := GetGlobalConfig()
		globalLogger = NewLogger(config)
	})
	return globalLogger
}

// SetLogger sets the global logger
func SetLogger(logger *Logger) {
	globalLogger = logger
}

// Convenience functions for global logger
func Debug(component, message string, fields ...map[string]interface{}) {
	GetLogger().Debug(component, message, fields...)
}

func Info(component, message string, fields ...map[string]interface{}) {
	GetLogger().Info(component, message, fields...)
}

func Warn(component, message string, fields ...map[string]interface{}) {
	GetLogger().Warn(component, message, fields...)
}

func Error(component, message string, err error, fields ...map[string]interface{}) {
	GetLogger().Error(component, message, err, fields...)
}

func Fatal(component, message string, err error, fields ...map[string]interface{}) {
	GetLogger().Fatal(component, message, err, fields...)
}

func LogOperation(component, operation string, fields map[string]interface{}) func(error) {
	return GetLogger().LogOperation(component, operation, fields)
}
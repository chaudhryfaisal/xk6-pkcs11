package pkcs11

import (
	"context"
	"testing"
	"time"

	"go.k6.io/k6/metrics"
)

// MockPKCS11Ctx is a mock implementation for testing
type MockPKCS11Ctx struct {
	initCalled      bool
	finalizeCalled  bool
	getSlotsCalled  bool
	slots           []uint
	initError       error
	getSlotsError   error
}

func (m *MockPKCS11Ctx) Initialize() error {
	m.initCalled = true
	return m.initError
}

func (m *MockPKCS11Ctx) Finalize() error {
	m.finalizeCalled = true
	return nil
}

func (m *MockPKCS11Ctx) Destroy() {
	// Mock implementation
}

func (m *MockPKCS11Ctx) GetSlotList(tokenPresent bool) ([]uint, error) {
	m.getSlotsCalled = true
	return m.slots, m.getSlotsError
}

func TestValidateLibraryPath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "valid path",
			path:    "/usr/lib/softhsm/libsofthsm2.so",
			wantErr: false,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			path:    "   ",
			wantErr: true,
		},
		{
			name:    "path traversal",
			path:    "/usr/lib/../../../etc/passwd",
			wantErr: true,
		},
		{
			name:    "relative path traversal",
			path:    "../lib/softhsm2.so",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLibraryPath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateLibraryPath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestObjectPools(t *testing.T) {
	t.Run("tag map pool", func(t *testing.T) {
		// Get a tag map from pool
		tags1 := getTagMap()
		if tags1 == nil {
			t.Fatal("getTagMap() returned nil")
		}

		// Add some data
		tags1["key1"] = "value1"
		tags1["key2"] = "value2"

		// Return to pool
		putTagMap(tags1)

		// Get another map (should be the same underlying map, but cleared)
		tags2 := getTagMap()
		if len(tags2) != 0 {
			t.Errorf("Expected empty map from pool, got %d items", len(tags2))
		}
	})

	t.Run("sample slice pool", func(t *testing.T) {
		// Get a sample slice from pool
		samples1 := getSampleSlice()
		if samples1 == nil {
			t.Fatal("getSampleSlice() returned nil")
		}

		// Add some data
		samples1 = append(samples1, MetricSample{Value: 1.0})
		samples1 = append(samples1, MetricSample{Value: 2.0})

		// Return to pool
		putSampleSlice(samples1)

		// Get another slice (should be the same underlying slice, but reset)
		samples2 := getSampleSlice()
		if len(samples2) != 0 {
			t.Errorf("Expected empty slice from pool, got %d items", len(samples2))
		}
	})

	t.Run("base64 buffer pool", func(t *testing.T) {
		// Get a buffer from pool
		buf1 := getBase64Buffer()
		if buf1 == nil {
			t.Fatal("getBase64Buffer() returned nil")
		}

		// Use the buffer
		buf1 = append(buf1, []byte("test data")...)

		// Return to pool
		putBase64Buffer(buf1)

		// Get another buffer (should be the same underlying buffer, but reset)
		buf2 := getBase64Buffer()
		if len(buf2) != 0 {
			t.Errorf("Expected empty buffer from pool, got %d bytes", len(buf2))
		}
	})
}

func TestShutdownState(t *testing.T) {
	// Initially not shutting down
	if isShuttingDown() {
		t.Error("Expected not shutting down initially")
	}

	// Set shutdown
	setShutdown()

	// Should now be shutting down
	if !isShuttingDown() {
		t.Error("Expected shutting down after setShutdown()")
	}

	// Reset for other tests
	globalShutdown = 0
}

func TestErrorDefinitions(t *testing.T) {
	errors := []error{
		ErrInvalidLibraryPath,
		ErrLibraryNotFound,
		ErrInitializationFailed,
		ErrNoSlotsFound,
		ErrSessionCreationFailed,
		ErrLoginFailed,
		ErrObjectNotFound,
		ErrInvalidInput,
		ErrOperationFailed,
	}

	for _, err := range errors {
		if err == nil {
			t.Error("Error definition is nil")
		}
		if err.Error() == "" {
			t.Error("Error message is empty")
		}
	}
}

func TestNewPKCS11Validation(t *testing.T) {
	registry := metrics.NewRegistry()
	pkcs11Metrics := NewPKCS11Metrics(registry)

	tests := []struct {
		name        string
		libPath     string
		pin         string
		metrics     *PKCS11Metrics
		registry    *metrics.Registry
		wantErr     bool
	}{
		{
			name:     "valid parameters",
			libPath:  "/usr/lib/softhsm/libsofthsm2.so",
			pin:      "1234",
			metrics:  pkcs11Metrics,
			registry: registry,
			wantErr:  true, // Will fail because library doesn't exist in test
		},
		{
			name:     "empty library path",
			libPath:  "",
			pin:      "1234",
			metrics:  pkcs11Metrics,
			registry: registry,
			wantErr:  true,
		},
		{
			name:     "empty pin",
			libPath:  "/usr/lib/softhsm/libsofthsm2.so",
			pin:      "",
			metrics:  pkcs11Metrics,
			registry: registry,
			wantErr:  true,
		},
		{
			name:     "nil metrics",
			libPath:  "/usr/lib/softhsm/libsofthsm2.so",
			pin:      "1234",
			metrics:  nil,
			registry: registry,
			wantErr:  true,
		},
		{
			name:     "nil registry",
			libPath:  "/usr/lib/softhsm/libsofthsm2.so",
			pin:      "1234",
			metrics:  pkcs11Metrics,
			registry: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPKCS11(nil, tt.libPath, tt.pin, tt.metrics, tt.registry)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewPKCS11() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMetricSample(t *testing.T) {
	registry := metrics.NewRegistry()
	metric := registry.MustNewMetric("test_metric", metrics.Counter)

	sample := MetricSample{
		Metric: metric,
		Value:  42.0,
		Tags:   map[string]string{"test": "value"},
	}

	if sample.Metric != metric {
		t.Error("Metric not set correctly")
	}
	if sample.Value != 42.0 {
		t.Error("Value not set correctly")
	}
	if sample.Tags["test"] != "value" {
		t.Error("Tags not set correctly")
	}
}

func TestSendMetricsDefensiveChecks(t *testing.T) {
	registry := metrics.NewRegistry()
	samples := make(chan metrics.SampleContainer, 10)
	ctx := context.Background()

	// Test with nil context
	SendMetrics(nil, samples, registry, []MetricSample{})

	// Test with nil samples channel
	SendMetrics(ctx, nil, registry, []MetricSample{})

	// Test with nil registry
	SendMetrics(ctx, samples, nil, []MetricSample{})

	// Test with empty samples
	SendMetrics(ctx, samples, registry, []MetricSample{})

	// Test with nil metric in sample
	metric := registry.MustNewMetric("test_metric", metrics.Counter)
	samples_with_nil := []MetricSample{
		{Metric: nil, Value: 1.0},
		{Metric: metric, Value: 2.0, Tags: map[string]string{"test": "value"}},
	}
	SendMetrics(ctx, samples, registry, samples_with_nil)

	// Should have received one sample (the valid one)
	select {
	case <-samples:
		// Expected
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected to receive a sample")
	}
}

func BenchmarkTagMapPool(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tags := getTagMap()
		tags["key1"] = "value1"
		tags["key2"] = "value2"
		tags["key3"] = "value3"
		putTagMap(tags)
	}
}

func BenchmarkTagMapDirect(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tags := make(map[string]string)
		tags["key1"] = "value1"
		tags["key2"] = "value2"
		tags["key3"] = "value3"
	}
}

func BenchmarkSampleSlicePool(b *testing.B) {
	registry := metrics.NewRegistry()
	metric := registry.MustNewMetric("test_metric", metrics.Counter)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		samples := getSampleSlice()
		samples = append(samples, MetricSample{Metric: metric, Value: 1.0})
		samples = append(samples, MetricSample{Metric: metric, Value: 2.0})
		putSampleSlice(samples)
	}
}

func BenchmarkSampleSliceDirect(b *testing.B) {
	registry := metrics.NewRegistry()
	metric := registry.MustNewMetric("test_metric", metrics.Counter)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		samples := make([]MetricSample, 0, 4)
		samples = append(samples, MetricSample{Metric: metric, Value: 1.0})
		samples = append(samples, MetricSample{Metric: metric, Value: 2.0})
	}
}

func BenchmarkBase64BufferPool(b *testing.B) {
	data := []byte("this is some test data for base64 encoding")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := getBase64Buffer()
		// Simulate base64 encoding
		if cap(buf) < len(data)*2 {
			buf = make([]byte, len(data)*2)
		} else {
			buf = buf[:len(data)*2]
		}
		copy(buf, data)
		putBase64Buffer(buf)
	}
}

func BenchmarkBase64BufferDirect(b *testing.B) {
	data := []byte("this is some test data for base64 encoding")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := make([]byte, len(data)*2)
		copy(buf, data)
	}
}
package pkcs11

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.k6.io/k6/metrics"
)

// BenchmarkMetricsCollection benchmarks the metrics collection system
func BenchmarkMetricsCollection(b *testing.B) {
	registry := metrics.NewRegistry()
	pkcs11Metrics := NewPKCS11Metrics(registry)
	samples := make(chan metrics.SampleContainer, 1000)
	ctx := context.Background()

	b.Run("SendMetrics", func(b *testing.B) {
		metricSamples := []MetricSample{
			{Metric: pkcs11Metrics.SignCount, Value: 1, Tags: map[string]string{"operation": "sign"}},
			{Metric: pkcs11Metrics.SignDuration, Value: 1000, Tags: map[string]string{"operation": "sign"}},
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			SendMetrics(ctx, samples, registry, metricSamples)
		}
	})

	b.Run("MeasureDuration", func(b *testing.B) {
		tags := map[string]string{"operation": "test"}
		operation := func() error {
			time.Sleep(1 * time.Microsecond)
			return nil
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			MeasureDuration(ctx, samples, registry, pkcs11Metrics.SignCount, pkcs11Metrics.SignDuration, tags, operation)
		}
	})

	b.Run("MeasureDurationWithDataSize", func(b *testing.B) {
		tags := map[string]string{"operation": "test"}
		operation := func() error {
			time.Sleep(1 * time.Microsecond)
			return nil
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			MeasureDurationWithDataSize(ctx, samples, registry, pkcs11Metrics.SignCount, pkcs11Metrics.SignDuration, pkcs11Metrics.SignDataSize, tags, 1024, operation)
		}
	})
}

// BenchmarkObjectPoolsVsDirectAllocation compares object pools with direct allocation
func BenchmarkObjectPoolsVsDirectAllocation(b *testing.B) {
	b.Run("TagMapPool", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tags := getTagMap()
			tags["lib_path"] = "/usr/lib/softhsm/libsofthsm2.so"
			tags["slot_id"] = "0"
			tags["mechanism"] = "1"
			tags["key_type"] = "0"
			tags["key_label"] = "test-key"
			tags["operation"] = "sign"
			putTagMap(tags)
		}
	})

	b.Run("TagMapDirect", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tags := make(map[string]string, 8)
			tags["lib_path"] = "/usr/lib/softhsm/libsofthsm2.so"
			tags["slot_id"] = "0"
			tags["mechanism"] = "1"
			tags["key_type"] = "0"
			tags["key_label"] = "test-key"
			tags["operation"] = "sign"
		}
	})

	b.Run("SampleSlicePool", func(b *testing.B) {
		registry := metrics.NewRegistry()
		metric := registry.MustNewMetric("test_metric", metrics.Counter)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			samples := getSampleSlice()
			samples = append(samples, MetricSample{Metric: metric, Value: 1.0})
			samples = append(samples, MetricSample{Metric: metric, Value: 2.0})
			samples = append(samples, MetricSample{Metric: metric, Value: 3.0})
			samples = append(samples, MetricSample{Metric: metric, Value: 4.0})
			putSampleSlice(samples)
		}
	})

	b.Run("SampleSliceDirect", func(b *testing.B) {
		registry := metrics.NewRegistry()
		metric := registry.MustNewMetric("test_metric", metrics.Counter)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			samples := make([]MetricSample, 0, 4)
			samples = append(samples, MetricSample{Metric: metric, Value: 1.0})
			samples = append(samples, MetricSample{Metric: metric, Value: 2.0})
			samples = append(samples, MetricSample{Metric: metric, Value: 3.0})
			samples = append(samples, MetricSample{Metric: metric, Value: 4.0})
		}
	})
}

// BenchmarkConcurrency benchmarks concurrent access patterns
func BenchmarkConcurrency(b *testing.B) {
	b.Run("GlobalStateAccess", func(b *testing.B) {
		libPath := "/usr/lib/softhsm/libsofthsm2.so"

		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				// Simulate checking if shutting down
				_ = isShuttingDown()

				// Simulate read access to global state
				globalCtxMutex.RLock()
				_ = globalCtxMap[libPath]
				globalCtxMutex.RUnlock()
			}
		})
	})

	b.Run("LoginStateAccess", func(b *testing.B) {
		libPath := "/usr/lib/softhsm/libsofthsm2.so"
		slotID := uint(0)

		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				// Simulate read access to login state
				globalLoginMutex.RLock()
				if globalLoginMap[libPath] != nil {
					_ = globalLoginMap[libPath][slotID]
				}
				globalLoginMutex.RUnlock()
			}
		})
	})
}

// BenchmarkStringOperations benchmarks string operations used in hot paths
func BenchmarkStringOperations(b *testing.B) {
	b.Run("FormatSlotID", func(b *testing.B) {
		slotID := uint(12345)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = formatSlotID(slotID)
		}
	})

	b.Run("FormatMechanism", func(b *testing.B) {
		mechanism := uint(0x00000001)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = formatMechanism(mechanism)
		}
	})

	b.Run("FormatKeyType", func(b *testing.B) {
		keyType := uint(0x00000000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = formatKeyType(keyType)
		}
	})
}

// BenchmarkValidation benchmarks input validation functions
func BenchmarkValidation(b *testing.B) {
	b.Run("ValidateLibraryPath", func(b *testing.B) {
		paths := []string{
			"/usr/lib/softhsm/libsofthsm2.so",
			"/usr/lib/x86_64-linux-gnu/softhsm/libsofthsm2.so",
			"/opt/softhsm/lib/softhsm/libsofthsm2.so",
			"",
			"../../../etc/passwd",
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			path := paths[i%len(paths)]
			_ = validateLibraryPath(path)
		}
	})
}

// BenchmarkLogging benchmarks the logging system
func BenchmarkLogging(b *testing.B) {
	config := DefaultConfig()
	logger := NewLogger(config)

	b.Run("InfoLogging", func(b *testing.B) {
		fields := map[string]interface{}{
			"operation": "sign",
			"duration":  "1.5ms",
			"slot_id":   0,
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			logger.Info("pkcs11", "Operation completed", fields)
		}
	})

	b.Run("DebugLoggingDisabled", func(b *testing.B) {
		logger.SetLevel(INFO) // Debug should be disabled
		fields := map[string]interface{}{
			"operation": "sign",
			"duration":  "1.5ms",
			"slot_id":   0,
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			logger.Debug("pkcs11", "Debug message", fields)
		}
	})

	b.Run("LogOperation", func(b *testing.B) {
		fields := map[string]interface{}{
			"slot_id": 0,
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			done := logger.LogOperation("pkcs11", "sign", fields)
			done(nil)
		}
	})
}

// BenchmarkConfiguration benchmarks configuration operations
func BenchmarkConfiguration(b *testing.B) {
	b.Run("GetGlobalConfig", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = GetGlobalConfig()
		}
	})

	b.Run("ConfigValidation", func(b *testing.B) {
		config := DefaultConfig()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = config.Validate()
		}
	})

	b.Run("LoadFromEnv", func(b *testing.B) {
		config := DefaultConfig()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = config.LoadFromEnv()
		}
	})
}

// Helper functions for benchmarking
func formatSlotID(slotID uint) string {
	// Optimized version could use a string builder or pre-allocated buffer
	return fmt.Sprintf("%d", slotID)
}

func formatMechanism(mechanism uint) string {
	// Optimized version could use a string builder or pre-allocated buffer
	return fmt.Sprintf("%d", mechanism)
}

func formatKeyType(keyType uint) string {
	// Optimized version could use a string builder or pre-allocated buffer
	return fmt.Sprintf("%d", keyType)
}

// BenchmarkMemoryAllocations measures memory allocations in hot paths
func BenchmarkMemoryAllocations(b *testing.B) {
	registry := metrics.NewRegistry()
	pkcs11Metrics := NewPKCS11Metrics(registry)
	samples := make(chan metrics.SampleContainer, 1000)
	ctx := context.Background()

	b.Run("MetricsWithPools", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			// Use object pools
			tags := getTagMap()
			tags["operation"] = "sign"
			tags["lib_path"] = "/usr/lib/softhsm/libsofthsm2.so"

			metricSamples := getSampleSlice()
			metricSamples = append(metricSamples, MetricSample{
				Metric: pkcs11Metrics.SignCount,
				Value:  1,
				Tags:   tags,
			})

			SendMetrics(ctx, samples, registry, metricSamples)

			putTagMap(tags)
			putSampleSlice(metricSamples)
		}
	})

	b.Run("MetricsWithoutPools", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			// Direct allocation
			tags := map[string]string{
				"operation": "sign",
				"lib_path":  "/usr/lib/softhsm/libsofthsm2.so",
			}

			metricSamples := []MetricSample{
				{
					Metric: pkcs11Metrics.SignCount,
					Value:  1,
					Tags:   tags,
				},
			}

			SendMetrics(ctx, samples, registry, metricSamples)
		}
	})
}

// BenchmarkErrorHandling benchmarks error handling patterns
func BenchmarkErrorHandling(b *testing.B) {
	b.Run("ErrorWrapping", func(b *testing.B) {
		baseErr := ErrOperationFailed
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = fmt.Errorf("%w: additional context", baseErr)
		}
	})

	b.Run("ErrorChecking", func(b *testing.B) {
		err := ErrOperationFailed
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = err != nil
		}
	})
}
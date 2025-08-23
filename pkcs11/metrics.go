
package pkcs11

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.k6.io/k6/metrics"
)

// Pool for reusing tag maps to reduce allocations
var tagMapPool = sync.Pool{
	New: func() interface{} {
		return make(map[string]string, 8) // Pre-allocate for common case
	},
}

// Pool for reusing metric sample slices
var sampleSlicePool = sync.Pool{
	New: func() interface{} {
		return make([]MetricSample, 0, 4) // Pre-allocate for common case
	},
}

// getTagMap gets a reusable tag map from the pool
func getTagMap() map[string]string {
	return tagMapPool.Get().(map[string]string)
}

// putTagMap returns a tag map to the pool after clearing it
func putTagMap(m map[string]string) {
	// Clear the map but keep the allocated memory
	for k := range m {
		delete(m, k)
	}
	tagMapPool.Put(m)
}

// getSampleSlice gets a reusable sample slice from the pool
func getSampleSlice() []MetricSample {
	return sampleSlicePool.Get().([]MetricSample)
}

// putSampleSlice returns a sample slice to the pool after resetting it
func putSampleSlice(s []MetricSample) {
	// Reset slice but keep the allocated memory
	s = s[:0]
	sampleSlicePool.Put(s)
}

// PKCS11Metrics holds all the custom metrics for PKCS11 operations
type PKCS11Metrics struct {
	// Core PKCS11 operation metrics
	InitializeCount    *metrics.Metric
	InitializeDuration *metrics.Metric
	
	GetSlotListCount    *metrics.Metric
	GetSlotListDuration *metrics.Metric
	
	OpenSessionCount    *metrics.Metric
	OpenSessionDuration *metrics.Metric
	
	LoginCount    *metrics.Metric
	LoginDuration *metrics.Metric
	
	FindObjectsInitCount    *metrics.Metric
	FindObjectsInitDuration *metrics.Metric
	
	FindObjectsCount    *metrics.Metric
	FindObjectsDuration *metrics.Metric
	
	FindObjectsFinalCount    *metrics.Metric
	FindObjectsFinalDuration *metrics.Metric
	
	GetAttributeValueCount    *metrics.Metric
	GetAttributeValueDuration *metrics.Metric
	
	// Cryptographic operation metrics
	SignInitCount    *metrics.Metric
	SignInitDuration *metrics.Metric
	
	SignCount    *metrics.Metric
	SignDuration *metrics.Metric
	
	VerifyInitCount    *metrics.Metric
	VerifyInitDuration *metrics.Metric
	
	VerifyCount    *metrics.Metric
	VerifyDuration *metrics.Metric
	
	EncryptInitCount    *metrics.Metric
	EncryptInitDuration *metrics.Metric
	
	EncryptCount    *metrics.Metric
	EncryptDuration *metrics.Metric
	
	DecryptInitCount    *metrics.Metric
	DecryptInitDuration *metrics.Metric
	
	DecryptCount    *metrics.Metric
	DecryptDuration *metrics.Metric
	
	// Message Digest (Hashing) operation metrics
	DigestInitCount    *metrics.Metric
	DigestInitDuration *metrics.Metric
	
	DigestUpdateCount    *metrics.Metric
	DigestUpdateDuration *metrics.Metric
	
	DigestFinalCount    *metrics.Metric
	DigestFinalDuration *metrics.Metric
	
	DigestCount    *metrics.Metric
	DigestDuration *metrics.Metric
	
	// HMAC operation metrics
	HMACInitCount    *metrics.Metric
	HMACInitDuration *metrics.Metric
	
	HMACUpdateCount    *metrics.Metric
	HMACUpdateDuration *metrics.Metric
	
	HMACFinalCount    *metrics.Metric
	HMACFinalDuration *metrics.Metric
	
	HMACCount    *metrics.Metric
	HMACDuration *metrics.Metric
	
	// Data flow metrics - track total data processed
	DataInTotal     *metrics.Metric  // Total bytes of input data processed
	DataOutTotal    *metrics.Metric  // Total bytes of output data produced
	DataInRate      *metrics.Metric  // Rate of input data processing (bytes/sec)
	DataOutRate     *metrics.Metric  // Rate of output data processing (bytes/sec)
	
	// Operation-specific input/output data metrics
	SignDataIn      *metrics.Metric  // Input data size for sign operations
	SignDataOut     *metrics.Metric  // Output signature size for sign operations
	SignDataTotal   *metrics.Metric  // Total data size (input + output) for sign operations
	
	VerifyDataIn    *metrics.Metric  // Input data size for verify operations
	VerifyDataOut   *metrics.Metric  // Output data size for verify operations
	VerifyDataTotal *metrics.Metric  // Total data size (input + output) for verify operations
	VerifySignatureSizeTotal *metrics.Metric  // Total signature size for verify operations
	
	EncryptDataIn   *metrics.Metric  // Input plaintext size for encrypt operations
	EncryptDataOut  *metrics.Metric  // Output ciphertext size for encrypt operations
	EncryptDataTotal *metrics.Metric  // Total data size (input + output) for encrypt operations
	
	DecryptDataIn   *metrics.Metric  // Input ciphertext size for decrypt operations
	DecryptDataOut  *metrics.Metric  // Output plaintext size for decrypt operations
	DecryptDataTotal *metrics.Metric  // Total data size (input + output) for decrypt operations
	
	// Digest operation input/output data metrics
	DigestDataIn    *metrics.Metric  // Input data size for digest operations
	DigestDataOut   *metrics.Metric  // Output hash size for digest operations
	DigestDataTotal *metrics.Metric  // Total data size (input + output) for digest operations
	
	// HMAC operation input/output data metrics
	HMACDataIn      *metrics.Metric  // Input data size for HMAC operations
	HMACDataOut     *metrics.Metric  // Output HMAC size for HMAC operations
	HMACDataTotal   *metrics.Metric  // Total data size (input + output) for HMAC operations
	
	// Session management metrics
	CloseSessionCount    *metrics.Metric
	CloseSessionDuration *metrics.Metric
}

// NewPKCS11Metrics creates and registers all PKCS11 metrics with the k6 metrics registry
func NewPKCS11Metrics(registry *metrics.Registry) *PKCS11Metrics {
	return &PKCS11Metrics{
		// Core PKCS11 operation metrics
		InitializeCount:    registry.MustNewMetric("pkcs11_initialize_count", metrics.Counter),
		InitializeDuration: registry.MustNewMetric("pkcs11_initialize_duration", metrics.Trend, metrics.Time),
		
		GetSlotListCount:    registry.MustNewMetric("pkcs11_get_slot_list_count", metrics.Counter),
		GetSlotListDuration: registry.MustNewMetric("pkcs11_get_slot_list_duration", metrics.Trend, metrics.Time),
		
		OpenSessionCount:    registry.MustNewMetric("pkcs11_open_session_count", metrics.Counter),
		OpenSessionDuration: registry.MustNewMetric("pkcs11_open_session_duration", metrics.Trend, metrics.Time),
		
		LoginCount:    registry.MustNewMetric("pkcs11_login_count", metrics.Counter),
		LoginDuration: registry.MustNewMetric("pkcs11_login_duration", metrics.Trend, metrics.Time),
		
		FindObjectsInitCount:    registry.MustNewMetric("pkcs11_find_objects_init_count", metrics.Counter),
		FindObjectsInitDuration: registry.MustNewMetric("pkcs11_find_objects_init_duration", metrics.Trend, metrics.Time),
		
		FindObjectsCount:    registry.MustNewMetric("pkcs11_find_objects_count", metrics.Counter),
		FindObjectsDuration: registry.MustNewMetric("pkcs11_find_objects_duration", metrics.Trend, metrics.Time),
		
		FindObjectsFinalCount:    registry.MustNewMetric("pkcs11_find_objects_final_count", metrics.Counter),
		FindObjectsFinalDuration: registry.MustNewMetric("pkcs11_find_objects_final_duration", metrics.Trend, metrics.Time),
		
		GetAttributeValueCount:    registry.MustNewMetric("pkcs11_get_attribute_value_count", metrics.Counter),
		GetAttributeValueDuration: registry.MustNewMetric("pkcs11_get_attribute_value_duration", metrics.Trend, metrics.Time),
		
		// Cryptographic operation metrics
		SignInitCount:    registry.MustNewMetric("pkcs11_sign_init_count", metrics.Counter),
		SignInitDuration: registry.MustNewMetric("pkcs11_sign_init_duration", metrics.Trend, metrics.Time),
		
		SignCount:    registry.MustNewMetric("pkcs11_sign_count", metrics.Counter),
		SignDuration: registry.MustNewMetric("pkcs11_sign_duration", metrics.Trend, metrics.Time),
		
		VerifyInitCount:    registry.MustNewMetric("pkcs11_verify_init_count", metrics.Counter),
		VerifyInitDuration: registry.MustNewMetric("pkcs11_verify_init_duration", metrics.Trend, metrics.Time),
		
		VerifyCount:    registry.MustNewMetric("pkcs11_verify_count", metrics.Counter),
		VerifyDuration: registry.MustNewMetric("pkcs11_verify_duration", metrics.Trend, metrics.Time),
		
		EncryptInitCount:    registry.MustNewMetric("pkcs11_encrypt_init_count", metrics.Counter),
		EncryptInitDuration: registry.MustNewMetric("pkcs11_encrypt_init_duration", metrics.Trend, metrics.Time),
		
		EncryptCount:    registry.MustNewMetric("pkcs11_encrypt_count", metrics.Counter),
		EncryptDuration: registry.MustNewMetric("pkcs11_encrypt_duration", metrics.Trend, metrics.Time),
		
		DecryptInitCount:    registry.MustNewMetric("pkcs11_decrypt_init_count", metrics.Counter),
		DecryptInitDuration: registry.MustNewMetric("pkcs11_decrypt_init_duration", metrics.Trend, metrics.Time),
		
		DecryptCount:    registry.MustNewMetric("pkcs11_decrypt_count", metrics.Counter),
		DecryptDuration: registry.MustNewMetric("pkcs11_decrypt_duration", metrics.Trend, metrics.Time),
		
		// Message Digest (Hashing) operation metrics
		DigestInitCount:    registry.MustNewMetric("pkcs11_digest_init_count", metrics.Counter),
		DigestInitDuration: registry.MustNewMetric("pkcs11_digest_init_duration", metrics.Trend, metrics.Time),
		
		DigestUpdateCount:    registry.MustNewMetric("pkcs11_digest_update_count", metrics.Counter),
		DigestUpdateDuration: registry.MustNewMetric("pkcs11_digest_update_duration", metrics.Trend, metrics.Time),
		
		DigestFinalCount:    registry.MustNewMetric("pkcs11_digest_final_count", metrics.Counter),
		DigestFinalDuration: registry.MustNewMetric("pkcs11_digest_final_duration", metrics.Trend, metrics.Time),
		
		DigestCount:    registry.MustNewMetric("pkcs11_digest_count", metrics.Counter),
		DigestDuration: registry.MustNewMetric("pkcs11_digest_duration", metrics.Trend, metrics.Time),
		
		// HMAC operation metrics
		HMACInitCount:    registry.MustNewMetric("pkcs11_hmac_init_count", metrics.Counter),
		HMACInitDuration: registry.MustNewMetric("pkcs11_hmac_init_duration", metrics.Trend, metrics.Time),
		
		HMACUpdateCount:    registry.MustNewMetric("pkcs11_hmac_update_count", metrics.Counter),
		HMACUpdateDuration: registry.MustNewMetric("pkcs11_hmac_update_duration", metrics.Trend, metrics.Time),
		
		HMACFinalCount:    registry.MustNewMetric("pkcs11_hmac_final_count", metrics.Counter),
		HMACFinalDuration: registry.MustNewMetric("pkcs11_hmac_final_duration", metrics.Trend, metrics.Time),
		
		HMACCount:    registry.MustNewMetric("pkcs11_hmac_count", metrics.Counter),
		HMACDuration: registry.MustNewMetric("pkcs11_hmac_duration", metrics.Trend, metrics.Time),
		
		// Data flow metrics - track total data processed
		DataInTotal:     registry.MustNewMetric("pkcs11_data_in_total", metrics.Counter, metrics.Data),
		DataOutTotal:    registry.MustNewMetric("pkcs11_data_out_total", metrics.Counter, metrics.Data),
		DataInRate:      registry.MustNewMetric("pkcs11_data_in_rate", metrics.Rate, metrics.Data),
		DataOutRate:     registry.MustNewMetric("pkcs11_data_out_rate", metrics.Rate, metrics.Data),
		
		// Operation-specific input/output data metrics
		SignDataIn:      registry.MustNewMetric("pkcs11_sign_data_in", metrics.Counter, metrics.Data),
		SignDataOut:     registry.MustNewMetric("pkcs11_sign_data_out", metrics.Counter, metrics.Data),
		SignDataTotal:   registry.MustNewMetric("pkcs11_sign_data_total", metrics.Counter, metrics.Data),
		
		VerifyDataIn:    registry.MustNewMetric("pkcs11_verify_data_in", metrics.Counter, metrics.Data),
		VerifyDataOut:   registry.MustNewMetric("pkcs11_verify_data_out", metrics.Counter, metrics.Data),
		VerifyDataTotal: registry.MustNewMetric("pkcs11_verify_data_total", metrics.Counter, metrics.Data),
		VerifySignatureSizeTotal: registry.MustNewMetric("pkcs11_verify_signature_size_total", metrics.Counter, metrics.Data),
		
		EncryptDataIn:   registry.MustNewMetric("pkcs11_encrypt_data_in", metrics.Counter, metrics.Data),
		EncryptDataOut:  registry.MustNewMetric("pkcs11_encrypt_data_out", metrics.Counter, metrics.Data),
		EncryptDataTotal: registry.MustNewMetric("pkcs11_encrypt_data_total", metrics.Counter, metrics.Data),
		
		DecryptDataIn:   registry.MustNewMetric("pkcs11_decrypt_data_in", metrics.Counter, metrics.Data),
		DecryptDataOut:  registry.MustNewMetric("pkcs11_decrypt_data_out", metrics.Counter, metrics.Data),
		DecryptDataTotal: registry.MustNewMetric("pkcs11_decrypt_data_total", metrics.Counter, metrics.Data),
		
		// Digest operation input/output data metrics
		DigestDataIn:    registry.MustNewMetric("pkcs11_digest_data_in", metrics.Counter, metrics.Data),
		DigestDataOut:   registry.MustNewMetric("pkcs11_digest_data_out", metrics.Counter, metrics.Data),
		DigestDataTotal: registry.MustNewMetric("pkcs11_digest_data_total", metrics.Counter, metrics.Data),
		
		// HMAC operation input/output data metrics
		HMACDataIn:      registry.MustNewMetric("pkcs11_hmac_data_in", metrics.Counter, metrics.Data),
		HMACDataOut:     registry.MustNewMetric("pkcs11_hmac_data_out", metrics.Counter, metrics.Data),
		HMACDataTotal:   registry.MustNewMetric("pkcs11_hmac_data_total", metrics.Counter, metrics.Data),
		
		// Session management metrics
		CloseSessionCount:    registry.MustNewMetric("pkcs11_close_session_count", metrics.Counter),
		CloseSessionDuration: registry.MustNewMetric("pkcs11_close_session_duration", metrics.Trend, metrics.Time),
	}
}

// MetricSample represents a sample to be sent to k6 metrics
type MetricSample struct {
	Metric *metrics.Metric
	Value  float64
	Tags   map[string]string
}

// SendMetrics sends metrics samples to k6 with optimized memory usage
func SendMetrics(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, metricSamples []MetricSample) {
	if len(metricSamples) == 0 {
		return
	}
	
	// Add defensive checks to prevent nil pointer dereference
	if ctx == nil || samples == nil || registry == nil {
		return
	}
	
	// Pre-allocate slice with exact capacity to avoid reallocations
	sampleSlice := make([]metrics.Sample, 0, len(metricSamples))
	now := time.Now() // Cache time to avoid multiple syscalls
	
	for _, ms := range metricSamples {
		// Add defensive checks for each metric sample
		if ms.Metric == nil {
			continue
		}
		
		tags := registry.RootTagSet()
		if tags == nil {
			continue
		}
		
		// Safely add tags - optimized loop
		for k, v := range ms.Tags {
			if k != "" && v != "" {
				tags = tags.With(k, v)
			}
		}
		
		sample := metrics.Sample{
			TimeSeries: metrics.TimeSeries{
				Metric: ms.Metric,
				Tags:   tags,
			},
			Value: ms.Value,
			Time:  now, // Use cached time
		}
		
		sampleSlice = append(sampleSlice, sample)
	}
	
	if len(sampleSlice) == 0 {
		return
	}
	
	// Use defer to catch any panic during sample sending
	defer func() {
		if r := recover(); r != nil {
			// Log panic but don't crash the entire process
			fmt.Printf("PKCS11 metrics error: %v\n", r)
		}
	}()
	
	select {
	case samples <- metrics.Samples(sampleSlice):
	case <-ctx.Done():
	}
}

// MeasureDuration is a helper function to measure operation duration and send metrics
func MeasureDuration(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, countMetric, durationMetric *metrics.Metric, tags map[string]string, operation func() error) error {
	// Add defensive checks
	if ctx == nil || samples == nil || registry == nil {
		if operation != nil {
			return operation()
		}
		return nil
	}
	
	if countMetric == nil || durationMetric == nil {
		if operation != nil {
			return operation()
		}
		return nil
	}
	
	start := time.Now()
	err := operation()
	duration := time.Since(start)
	
	// Use object pool for metric samples
	metricSamples := getSampleSlice()
	defer putSampleSlice(metricSamples)
	
	if err != nil {
		// Use object pool for error tags
		errorTags := getTagMap()
		defer putTagMap(errorTags)
		
		// Copy tags efficiently
		for k, v := range tags {
			errorTags[k] = v
		}
		errorTags["error"] = "true"
		
		metricSamples = append(metricSamples,
			MetricSample{Metric: countMetric, Value: 1, Tags: errorTags},
			MetricSample{Metric: durationMetric, Value: metrics.D(duration), Tags: errorTags},
		)
	} else {
		metricSamples = append(metricSamples,
			MetricSample{Metric: countMetric, Value: 1, Tags: tags},
			MetricSample{Metric: durationMetric, Value: metrics.D(duration), Tags: tags},
		)
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
	return err
}

// MeasureDurationWithDataInOut is a helper function to measure operation duration with separate input/output data sizes
func MeasureDurationWithDataInOut(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, countMetric, durationMetric, dataInMetric, dataOutMetric, dataInTotalMetric, dataOutTotalMetric *metrics.Metric, tags map[string]string, dataInSize, dataOutSize int, operation func() error) error {
	// Add defensive checks
	if ctx == nil || samples == nil || registry == nil {
		if operation != nil {
			return operation()
		}
		return nil
	}
	
	start := time.Now()
	err := operation()
	duration := time.Since(start)
	
	// Use object pool for metric samples
	metricSamples := getSampleSlice()
	defer putSampleSlice(metricSamples)
	
	var finalTags map[string]string = tags
	var errorTags map[string]string
	
	if err != nil {
		// Use object pool for error tags
		errorTags = getTagMap()
		defer putTagMap(errorTags)
		
		// Copy tags efficiently
		for k, v := range tags {
			errorTags[k] = v
		}
		errorTags["error"] = "true"
		finalTags = errorTags
	}
	
	// Only add metrics that are not nil
	if countMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: countMetric, Value: 1, Tags: finalTags})
	}
	if durationMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: durationMetric, Value: metrics.D(duration), Tags: finalTags})
	}
	if dataInMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataInMetric, Value: float64(dataInSize), Tags: finalTags})
	}
	if dataOutMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataOutMetric, Value: float64(dataOutSize), Tags: finalTags})
	}
	if dataInTotalMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataInTotalMetric, Value: float64(dataInSize), Tags: finalTags})
	}
	if dataOutTotalMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataOutTotalMetric, Value: float64(dataOutSize), Tags: finalTags})
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
	return err
}

// TrackDataFlow is a helper function to track data in/out flow metrics
func TrackDataFlow(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, dataInTotalMetric, dataOutTotalMetric *metrics.Metric, tags map[string]string, dataInSize, dataOutSize int) {
	// Use object pool for metric samples
	metricSamples := getSampleSlice()
	defer putSampleSlice(metricSamples)
	
	if dataInTotalMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataInTotalMetric, Value: float64(dataInSize), Tags: tags})
	}
	if dataOutTotalMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataOutTotalMetric, Value: float64(dataOutSize), Tags: tags})
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
}

// MeasureDataInOut is a helper function to measure data input/output sizes for operations
func MeasureDataInOut(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, dataInMetric, dataOutMetric, dataInTotalMetric, dataOutTotalMetric *metrics.Metric, tags map[string]string, dataInSize, dataOutSize int) {
	// Add defensive checks
	if ctx == nil || samples == nil || registry == nil {
		return
	}
	
	// Use object pool for metric samples
	metricSamples := getSampleSlice()
	defer putSampleSlice(metricSamples)
	
	// Only add metrics that are not nil
	if dataInMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataInMetric, Value: float64(dataInSize), Tags: tags})
	}
	if dataOutMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataOutMetric, Value: float64(dataOutSize), Tags: tags})
	}
	if dataInTotalMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataInTotalMetric, Value: float64(dataInSize), Tags: tags})
	}
	if dataOutTotalMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataOutTotalMetric, Value: float64(dataOutSize), Tags: tags})
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
}

// MeasureDurationWithDataSize is a helper function to measure operation duration and data size
func MeasureDurationWithDataSize(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, countMetric, durationMetric, dataSizeMetric *metrics.Metric, tags map[string]string, dataSize int, operation func() error) error {
	// Add defensive checks
	if ctx == nil || samples == nil || registry == nil {
		if operation != nil {
			return operation()
		}
		return nil
	}
	
	start := time.Now()
	err := operation()
	duration := time.Since(start)
	
	// Use object pool for metric samples
	metricSamples := getSampleSlice()
	defer putSampleSlice(metricSamples)
	
	var finalTags map[string]string = tags
	var errorTags map[string]string
	
	if err != nil {
		// Use object pool for error tags
		errorTags = getTagMap()
		defer putTagMap(errorTags)
		
		// Copy tags efficiently
		for k, v := range tags {
			errorTags[k] = v
		}
		errorTags["error"] = "true"
		finalTags = errorTags
	}
	
	// Only add metrics that are not nil
	if countMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: countMetric, Value: 1, Tags: finalTags})
	}
	if durationMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: durationMetric, Value: metrics.D(duration), Tags: finalTags})
	}
	if dataSizeMetric != nil {
		metricSamples = append(metricSamples, MetricSample{Metric: dataSizeMetric, Value: float64(dataSize), Tags: finalTags})
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
	return err
}
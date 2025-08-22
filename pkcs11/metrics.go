
package pkcs11

import (
	"context"
	"time"

	"go.k6.io/k6/metrics"
)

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
	SignDataSize *metrics.Metric
	
	VerifyInitCount    *metrics.Metric
	VerifyInitDuration *metrics.Metric
	
	VerifyCount    *metrics.Metric
	VerifyDuration *metrics.Metric
	VerifyDataSize *metrics.Metric
	
	EncryptInitCount    *metrics.Metric
	EncryptInitDuration *metrics.Metric
	
	EncryptCount    *metrics.Metric
	EncryptDuration *metrics.Metric
	EncryptDataSize *metrics.Metric
	
	DecryptInitCount    *metrics.Metric
	DecryptInitDuration *metrics.Metric
	
	DecryptCount    *metrics.Metric
	DecryptDuration *metrics.Metric
	DecryptDataSize *metrics.Metric
	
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
		SignDataSize: registry.MustNewMetric("pkcs11_sign_data_size", metrics.Trend, metrics.Data),
		
		VerifyInitCount:    registry.MustNewMetric("pkcs11_verify_init_count", metrics.Counter),
		VerifyInitDuration: registry.MustNewMetric("pkcs11_verify_init_duration", metrics.Trend, metrics.Time),
		
		VerifyCount:    registry.MustNewMetric("pkcs11_verify_count", metrics.Counter),
		VerifyDuration: registry.MustNewMetric("pkcs11_verify_duration", metrics.Trend, metrics.Time),
		VerifyDataSize: registry.MustNewMetric("pkcs11_verify_data_size", metrics.Trend, metrics.Data),
		
		EncryptInitCount:    registry.MustNewMetric("pkcs11_encrypt_init_count", metrics.Counter),
		EncryptInitDuration: registry.MustNewMetric("pkcs11_encrypt_init_duration", metrics.Trend, metrics.Time),
		
		EncryptCount:    registry.MustNewMetric("pkcs11_encrypt_count", metrics.Counter),
		EncryptDuration: registry.MustNewMetric("pkcs11_encrypt_duration", metrics.Trend, metrics.Time),
		EncryptDataSize: registry.MustNewMetric("pkcs11_encrypt_data_size", metrics.Trend, metrics.Data),
		
		DecryptInitCount:    registry.MustNewMetric("pkcs11_decrypt_init_count", metrics.Counter),
		DecryptInitDuration: registry.MustNewMetric("pkcs11_decrypt_init_duration", metrics.Trend, metrics.Time),
		
		DecryptCount:    registry.MustNewMetric("pkcs11_decrypt_count", metrics.Counter),
		DecryptDuration: registry.MustNewMetric("pkcs11_decrypt_duration", metrics.Trend, metrics.Time),
		DecryptDataSize: registry.MustNewMetric("pkcs11_decrypt_data_size", metrics.Trend, metrics.Data),
		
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

// SendMetrics sends metrics samples to k6
func SendMetrics(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, metricSamples []MetricSample) {
	if len(metricSamples) == 0 {
		return
	}
	
	sampleSlice := make([]metrics.Sample, len(metricSamples))
	for i, ms := range metricSamples {
		tags := registry.RootTagSet()
		for k, v := range ms.Tags {
			tags = tags.With(k, v)
		}
		
		sampleSlice[i] = metrics.Sample{
			TimeSeries: metrics.TimeSeries{
				Metric: ms.Metric,
				Tags:   tags,
			},
			Value: ms.Value,
			Time:  time.Now(),
		}
	}
	
	select {
	case samples <- metrics.Samples(sampleSlice):
	case <-ctx.Done():
	}
}

// MeasureDuration is a helper function to measure operation duration and send metrics
func MeasureDuration(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, countMetric, durationMetric *metrics.Metric, tags map[string]string, operation func() error) error {
	start := time.Now()
	err := operation()
	duration := time.Since(start)
	
	metricSamples := []MetricSample{
		{Metric: countMetric, Value: 1, Tags: tags},
		{Metric: durationMetric, Value: metrics.D(duration), Tags: tags},
	}
	
	if err != nil {
		// Add error tag
		errorTags := make(map[string]string)
		for k, v := range tags {
			errorTags[k] = v
		}
		errorTags["error"] = "true"
		
		metricSamples[0].Tags = errorTags
		metricSamples[1].Tags = errorTags
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
	return err
}

// MeasureDurationWithDataSize is a helper function to measure operation duration and data size
func MeasureDurationWithDataSize(ctx context.Context, samples chan<- metrics.SampleContainer, registry *metrics.Registry, countMetric, durationMetric, dataSizeMetric *metrics.Metric, tags map[string]string, dataSize int, operation func() error) error {
	start := time.Now()
	err := operation()
	duration := time.Since(start)
	
	metricSamples := []MetricSample{
		{Metric: countMetric, Value: 1, Tags: tags},
		{Metric: durationMetric, Value: metrics.D(duration), Tags: tags},
		{Metric: dataSizeMetric, Value: float64(dataSize), Tags: tags},
	}
	
	if err != nil {
		// Add error tag
		errorTags := make(map[string]string)
		for k, v := range tags {
			errorTags[k] = v
		}
		errorTags["error"] = "true"
		
		for i := range metricSamples {
			metricSamples[i].Tags = errorTags
		}
	}
	
	SendMetrics(ctx, samples, registry, metricSamples)
	return err
}
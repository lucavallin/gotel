package gotel_test

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/lucavallin/gotel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	otelmetric "go.opentelemetry.io/otel/metric"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// telemetry is the method set shared by Telemetry and NoopTelemetry. gotel
// does not export it (callers declare the subset they use), but NoopTelemetry
// must remain a drop-in replacement for Telemetry.
type telemetry interface {
	GetServiceName() string
	LogInfo(args ...any)
	LogError(args ...any)
	LogFatal(args ...any)
	LogErrorln(args ...any)
	LogFatalln(args ...any)
	MeterInt64Histogram(metric gotel.Metric) (otelmetric.Int64Histogram, error)
	MeterInt64UpDownCounter(metric gotel.Metric) (otelmetric.Int64UpDownCounter, error)
	TraceStart(ctx context.Context, name string) (context.Context, oteltrace.Span)
	LogRequest() gin.HandlerFunc
	MeterRequestDuration() gin.HandlerFunc
	MeterRequestsInFlight() gin.HandlerFunc
	Shutdown(ctx context.Context)
}

var (
	_ telemetry = (*gotel.Telemetry)(nil)
	_ telemetry = (*gotel.NoopTelemetry)(nil)
)

func TestNewNoopTelemetry(t *testing.T) {
	cfg := gotel.Config{
		ServiceName:    "test-service",
		ServiceVersion: "1.0.0",
		Enabled:        false,
	}

	noop, err := gotel.NewNoopTelemetry(cfg)
	require.NoError(t, err)
	assert.NotNil(t, noop)

	// Test service name
	assert.Equal(t, cfg.ServiceName, noop.GetServiceName())

	// Test logging (should not panic)
	assert.NotPanics(t, func() {
		noop.LogInfo("test")
		noop.LogError("test")
		noop.LogErrorln("test")
	})

	// Test metrics
	histogram, err := noop.MeterInt64Histogram(gotel.Metric{})
	require.NoError(t, err)
	assert.Nil(t, histogram)

	counter, err := noop.MeterInt64UpDownCounter(gotel.Metric{})
	require.NoError(t, err)
	assert.Nil(t, counter)

	// Test tracing
	ctx := context.Background()
	newCtx, span := noop.TraceStart(ctx, "test")
	assert.Equal(t, ctx, newCtx)
	assert.NotNil(t, span)

	// Test middleware functions
	assert.NotNil(t, noop.LogRequest())
	assert.NotNil(t, noop.MeterRequestDuration())
	assert.NotNil(t, noop.MeterRequestsInFlight())

	// Test middleware execution
	c, _ := gin.CreateTestContext(nil)
	noop.LogRequest()(c)
	noop.MeterRequestDuration()(c)
	noop.MeterRequestsInFlight()(c)
}

func TestNoopTelemetry_LogFatal(t *testing.T) {
	tests := []struct {
		name string
		log  func(noop *gotel.NoopTelemetry)
	}{
		{
			name: "LogFatal",
			log:  func(noop *gotel.NoopTelemetry) { noop.LogFatal("msg") },
		},
		{
			name: "deprecated LogFatalln",
			log:  func(noop *gotel.NoopTelemetry) { noop.LogFatalln("msg") },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if inChild() {
				noop, err := gotel.NewNoopTelemetry(gotel.Config{})
				require.NoError(t, err)
				tt.log(noop)

				return
			}

			out, exitCode := runInChild(t)
			assert.Equal(t, 1, exitCode, "child output:\n%s", out)
			assert.Empty(t, logEntries(out))
		})
	}
}

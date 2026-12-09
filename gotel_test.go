package gotel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/lucavallin/gotel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTelemetry(t *testing.T) {
	tests := []struct {
		name    string
		cfg     gotel.Config
		wantErr bool
	}{
		{
			name: "success with telemetry enabled",
			cfg: gotel.Config{
				ServiceName:    "test-service",
				ServiceVersion: "1.0.0",
				Enabled:        true,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			telem, err := gotel.NewTelemetry(ctx, tt.cfg)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, telem)

				return
			}

			require.NoError(t, err)
			assert.NotNil(t, telem)

			// Basic functionality test
			assert.Equal(t, tt.cfg.ServiceName, telem.GetServiceName())

			// Test metrics creation
			histogram, err := telem.MeterInt64Histogram(gotel.MetricRequestDurationMillis)
			if tt.cfg.Enabled {
				require.NoError(t, err)
				assert.NotNil(t, histogram)
			} else {
				assert.Nil(t, histogram)
			}

			counter, err := telem.MeterInt64UpDownCounter(gotel.MetricRequestsInFlight)
			if tt.cfg.Enabled {
				require.NoError(t, err)
				assert.NotNil(t, counter)
			} else {
				assert.Nil(t, counter)
			}

			// Clean up
			telem.Shutdown(ctx)
		})
	}
}

func TestTelemetry_MeterInt64Histogram(t *testing.T) {
	ctx := context.Background()
	telem, err := gotel.NewTelemetry(ctx, gotel.Config{
		ServiceName:    "test-service",
		ServiceVersion: "1.0.0",
		Enabled:        true,
	})
	require.NoError(t, err)
	defer telem.Shutdown(ctx)

	tests := []struct {
		name    string
		metric  gotel.Metric
		wantErr bool
	}{
		{
			name: "success with valid metric",
			metric: gotel.Metric{
				Name:        "test_histogram",
				Unit:        "ms",
				Description: "Test histogram",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			histogram, err := telem.MeterInt64Histogram(tt.metric)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, histogram)

				return
			}

			require.NoError(t, err)
			assert.NotNil(t, histogram)
		})
	}
}

func TestTelemetry_MeterInt64UpDownCounter(t *testing.T) {
	ctx := context.Background()
	telem, err := gotel.NewTelemetry(ctx, gotel.Config{
		ServiceName:    "test-service",
		ServiceVersion: "1.0.0",
	})
	require.NoError(t, err)
	defer telem.Shutdown(ctx)

	tests := []struct {
		name    string
		metric  gotel.Metric
		wantErr bool
	}{
		{
			name: "success with valid metric",
			metric: gotel.Metric{
				Name:        "test_counter",
				Unit:        "1",
				Description: "Test counter",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			counter, err := telem.MeterInt64UpDownCounter(tt.metric)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, counter)

				return
			}

			require.NoError(t, err)
			assert.NotNil(t, counter)
		})
	}
}

func TestTelemetry_TraceStart(t *testing.T) {
	ctx := context.Background()
	telem, err := gotel.NewTelemetry(ctx, gotel.Config{
		ServiceName:    "test-service",
		ServiceVersion: "1.0.0",
		Enabled:        true,
	})
	require.NoError(t, err)
	defer telem.Shutdown(ctx)

	newCtx, span := telem.TraceStart(ctx, "test-span")
	assert.NotNil(t, newCtx)
	assert.NotNil(t, span)
	span.End()
}

// childEnv is set in the environment of the test binaries started by
// runInChild.
const childEnv = "GOTEL_TEST_CHILD"

// inChild reports whether this test binary was started by runInChild.
func inChild() bool {
	return os.Getenv(childEnv) == "1"
}

// runInChild runs the current test again in a child process, so that it can
// call code that exits, and returns the child's stdout and exit code. The test
// must check inChild to know which side it is on.
func runInChild(t *testing.T) ([]byte, int) {
	t.Helper()

	pattern := strings.Split(t.Name(), "/")
	for i, name := range pattern {
		pattern[i] = "^" + regexp.QuoteMeta(name) + "$"
	}

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run="+strings.Join(pattern, "/")) //nolint:gosec // os.Args[0] is this test binary
	cmd.Env = append(os.Environ(), childEnv+"=1")

	out, err := cmd.Output()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return out, exitErr.ExitCode()
	}

	require.NoError(t, err)

	return out, 0
}

// logEntry is the part of a JSON log line written by Telemetry that tests check.
type logEntry struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

// logEntries returns the JSON log lines in out, skipping any other output.
func logEntries(out []byte) []logEntry {
	var entries []logEntry

	for line := range bytes.Lines(out) {
		var entry logEntry
		if err := json.Unmarshal(line, &entry); err == nil {
			entries = append(entries, entry)
		}
	}

	return entries
}

func TestTelemetry_Log(t *testing.T) {
	tests := []struct {
		name     string
		log      func(telem *gotel.Telemetry)
		want     logEntry
		wantExit int
	}{
		{
			name: "LogInfo",
			log:  func(telem *gotel.Telemetry) { telem.LogInfo("msg", 1, 2) },
			want: logEntry{Level: "info", Msg: "msg1 2"},
		},
		{
			name: "LogError",
			log:  func(telem *gotel.Telemetry) { telem.LogError("msg", 1, 2) },
			want: logEntry{Level: "error", Msg: "msg1 2"},
		},
		{
			name:     "LogFatal",
			log:      func(telem *gotel.Telemetry) { telem.LogFatal("msg", 1, 2) },
			want:     logEntry{Level: "fatal", Msg: "msg1 2"},
			wantExit: 1,
		},
		{
			name: "deprecated LogErrorln",
			log:  func(telem *gotel.Telemetry) { telem.LogErrorln("msg", 1, 2) },
			want: logEntry{Level: "error", Msg: "msg 1 2"},
		},
		{
			name:     "deprecated LogFatalln",
			log:      func(telem *gotel.Telemetry) { telem.LogFatalln("msg", 1, 2) },
			want:     logEntry{Level: "fatal", Msg: "msg 1 2"},
			wantExit: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if inChild() {
				telem, err := gotel.NewTelemetry(t.Context(), gotel.Config{ServiceName: "test-service"})
				require.NoError(t, err)
				tt.log(telem)

				return
			}

			out, exitCode := runInChild(t)
			assert.Equal(t, tt.wantExit, exitCode, "child output:\n%s", out)
			assert.Equal(t, []logEntry{tt.want}, logEntries(out))
		})
	}
}

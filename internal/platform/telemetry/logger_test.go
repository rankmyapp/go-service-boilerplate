package telemetry

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

func TestNewLogger_AddsTraceAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	log, err := NewLogger(LogConfig{Level: "info", Format: "json"}, &buf)
	require.NoError(t, err)

	ctx := WithRequestID(t.Context(), "req-1")
	ctx = trace.ContextWithSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1},
		SpanID:     trace.SpanID{2},
		TraceFlags: trace.FlagsSampled,
	}))
	log.InfoContext(ctx, "hello")

	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	assert.Equal(t, "req-1", got["request_id"])
	assert.Equal(t, "01000000000000000000000000000000", got["trace_id"])
	assert.Equal(t, "0200000000000000", got["span_id"])
}

func TestNewLogger_NoTraceFieldsWithoutSpan(t *testing.T) {
	var buf bytes.Buffer
	log, err := NewLogger(LogConfig{Level: "info", Format: "json"}, &buf)
	require.NoError(t, err)

	log.InfoContext(t.Context(), "hello")

	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	assert.NotContains(t, got, "trace_id")
	assert.NotContains(t, got, "request_id")
}

func TestNewLogger_RespectsLevel(t *testing.T) {
	var buf bytes.Buffer
	log, err := NewLogger(LogConfig{Level: "warn", Format: "text"}, &buf)
	require.NoError(t, err)
	log.Info("hidden")
	assert.Empty(t, buf.String())
}

func TestLogConfig_Validate(t *testing.T) {
	assert.NoError(t, LogConfig{Level: "debug", Format: "text"}.Validate())
	assert.Error(t, LogConfig{Level: "verbose", Format: "json"}.Validate())
	assert.Error(t, LogConfig{Level: "info", Format: "xml"}.Validate())
}

package telemetry

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func contextWithShortTimeout(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	return context.WithTimeout(t.Context(), 500*time.Millisecond)
}

func TestSetup_DisabledIsNoop(t *testing.T) {
	shutdown, err := Setup(t.Context(), OTELConfig{Enabled: false}, "svc")
	require.NoError(t, err)
	require.NotNil(t, shutdown)
	assert.NoError(t, shutdown(t.Context()))
}

func TestSetup_EnabledWithoutCollectorStillStarts(t *testing.T) {
	// OTLP exporters connect lazily: startup must not depend on the collector.
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	shutdown, err := Setup(t.Context(), OTELConfig{Enabled: true}, "svc")
	require.NoError(t, err)
	ctx, cancel := contextWithShortTimeout(t)
	defer cancel()
	_ = shutdown(ctx) // flush may fail without a collector; it must return
}

package mongodb

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestParseReadPref(t *testing.T) {
	for _, mode := range []string{"primary", "primaryPreferred", "secondary", "secondaryPreferred", "nearest"} {
		rp, err := ParseReadPref(mode)
		require.NoError(t, err, mode)
		assert.NotNil(t, rp)
	}
	_, err := ParseReadPref("x")
	assert.Error(t, err)
}

func TestClientKey_SameURIDifferentDatabase(t *testing.T) {
	a := Conn{URI: "mongodb://h:27017", Database: "a"}
	b := Conn{URI: "mongodb://h:27017", Database: "b"}
	assert.Equal(t, clientKey(a), clientKey(b))
	assert.NotEqual(t, clientKey(a), clientKey(Conn{URI: "mongodb://other:27017"}))
}

func TestPoolSettingsDiffer(t *testing.T) {
	base := Conn{URI: "u", MaxPool: 10}
	assert.False(t, poolSettingsDiffer(base, Conn{URI: "u", Database: "x", MaxPool: 10}))
	assert.True(t, poolSettingsDiffer(base, Conn{URI: "u", MaxPool: 50}))
}

func TestMonitor_RecordsSpanPerCommand(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	m := newMonitor(tp)

	ctx := context.Background()
	m.Started(
		ctx,
		&event.CommandStartedEvent{CommandName: "find", DatabaseName: "appdb", ConnectionID: "c1", RequestID: 1},
	)
	m.Succeeded(
		ctx,
		&event.CommandSucceededEvent{
			ConnectionID: "c1", RequestID: 1,
		},
	)
	m.Started(ctx, &event.CommandStartedEvent{CommandName: "weirdCommand", ConnectionID: "c1", RequestID: 2})
	m.Failed(
		ctx,
		&event.CommandFailedEvent{ConnectionID: "c1", RequestID: 2},
	)

	spans := rec.Ended()
	require.Len(t, spans, 2)
	assert.Equal(t, "mongodb.find", spans[0].Name())
	assert.Equal(t, "mongodb.other", spans[1].Name())
	assert.Equal(t, codes.Error, spans[1].Status().Code)
}

// Read preference is applied per database, so it never counts as an ignored client setting.
func TestPoolSettingsDiffer_IgnoresReadPref(t *testing.T) {
	assert.False(t, poolSettingsDiffer(
		Conn{URI: "u", MaxPool: 10, ReadPref: "primary"},
		Conn{URI: "u", MaxPool: 10, ReadPref: "secondaryPreferred"},
	))
}

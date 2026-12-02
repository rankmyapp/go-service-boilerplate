package mongodb

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/v2/event"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type commandKey struct {
	connection string
	request    int64
}

// newMonitor creates one client span per MongoDB command. It records the
// operation and database only: never the command body (it may hold PII).
func newMonitor(tp trace.TracerProvider) *event.CommandMonitor {
	tracer := tp.Tracer("github.com/rankmyapp/go-service-boilerplate/internal/platform/mongodb")
	var pending sync.Map

	finish := func(connection string, request int64, failed bool) {
		v, ok := pending.LoadAndDelete(commandKey{connection, request})
		if !ok {
			return
		}
		span := v.(trace.Span)
		if failed {
			span.SetStatus(codes.Error, "mongodb command failed")
		}
		span.End()
	}

	return &event.CommandMonitor{
		Started: func(ctx context.Context, e *event.CommandStartedEvent) {
			op := operationName(e.CommandName)
			_, span := tracer.Start(ctx, "mongodb."+op,
				trace.WithSpanKind(trace.SpanKindClient),
				trace.WithAttributes(
					attribute.String("db.system.name", "mongodb"),
					attribute.String("db.namespace", e.DatabaseName),
					attribute.String("db.operation.name", op),
				))
			if old, loaded := pending.Swap(commandKey{e.ConnectionID, e.RequestID}, span); loaded {
				old.(trace.Span).End()
			}
		},
		Succeeded: func(_ context.Context, e *event.CommandSucceededEvent) {
			finish(e.ConnectionID, e.RequestID, false)
		},
		Failed: func(_ context.Context, e *event.CommandFailedEvent) {
			finish(e.ConnectionID, e.RequestID, true)
		},
	}
}

func operationName(command string) string {
	switch command {
	case "find", "insert", "update", "delete", "aggregate", "count", "distinct", "getMore",
		"killCursors", "findAndModify", "ping", "createIndexes", "listIndexes", "dropIndexes",
		"commitTransaction", "abortTransaction", "bulkWrite":
		return command
	}
	return "other"
}

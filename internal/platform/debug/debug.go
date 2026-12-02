// Package debug serves pprof and a runtime/trace flight recorder on an
// internal port (never exposed through Kong). Off when DEBUG_ADDR is empty.
//
//	go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
//	curl -o trace.out http://localhost:6060/debug/flight && go tool trace trace.out
package debug

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
	"runtime/trace"
	"time"
)

// Config configures the debug server.
type Config struct {
	Addr string `env:"DEBUG_ADDR"`
}

// Start runs the debug server in the background and returns its stop func.
func Start(ctx context.Context, cfg Config, logger *slog.Logger) (func(context.Context) error, error) {
	if cfg.Addr == "" {
		return func(context.Context) error { return nil }, nil
	}

	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{MinAge: 10 * time.Second, MaxBytes: 16 << 20})
	if err := fr.Start(); err != nil {
		return nil, fmt.Errorf("debug: flight recorder: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.HandleFunc("/debug/flight", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="flight.trace"`)
		if _, err := fr.WriteTo(w); err != nil {
			logger.WarnContext(r.Context(), "debug: flight recorder dump failed", "error", err)
		}
	})

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Addr)
	if err != nil {
		fr.Stop()
		return nil, fmt.Errorf("debug: listen %s: %w", cfg.Addr, err)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.ErrorContext(context.WithoutCancel(ctx), "debug server stopped", "error", err)
		}
	}()
	logger.InfoContext(ctx, "debug server started", "addr", ln.Addr().String())

	return func(ctx context.Context) error {
		fr.Stop()
		return srv.Shutdown(ctx)
	}, nil
}

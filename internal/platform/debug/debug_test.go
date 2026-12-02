package debug

import (
	"log/slog"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStart_DisabledReturnsNoop(t *testing.T) {
	stop, err := Start(t.Context(), Config{}, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	assert.NoError(t, stop(t.Context()))
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

func TestStart_ServesPprofAndFlightRecorder(t *testing.T) {
	addr := freeAddr(t)
	stop, err := Start(t.Context(), Config{Addr: addr}, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	t.Cleanup(func() { _ = stop(t.Context()) })

	for _, p := range []string{"/debug/pprof/", "/debug/flight"} {
		resp, err := http.Get("http://" + addr + p)
		require.NoError(t, err, p)
		_ = resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode, p)
	}
}

func TestStart_AddressInUseFails(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	_, err = Start(t.Context(), Config{Addr: ln.Addr().String()}, slog.New(slog.DiscardHandler))
	assert.Error(t, err)
}

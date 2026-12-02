package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
)

func testConfig() Config {
	return Config{
		Addr:               "127.0.0.1:0",
		ReadHeaderTimeout:  time.Second,
		ReadTimeout:        time.Second,
		WriteTimeout:       time.Second,
		IdleTimeout:        time.Second,
		ShutdownTimeout:    2 * time.Second,
		CORSAllowedOrigins: []string{"https://app.example.com"},
		DocsEnabled:        true,
		PageDefault:        20,
		PageMax:            100,
	}
}

func newTestServer(t *testing.T, checks ...Check) *Server {
	t.Helper()
	s, err := New(testConfig(), slog.New(slog.DiscardHandler), Info{Title: "test", Version: "1"}, checks...)
	require.NoError(t, err)
	return s
}

func do(s *Server, method, path string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	s.Engine.ServeHTTP(rec, req)
	return rec
}

func failing(context.Context) error { return errors.New("down") }

func TestReadyz_ReportsFailedCheck(t *testing.T) {
	s := newTestServer(t, Check{Name: "mongo", Fn: failing})
	rec := do(s, http.MethodGet, "/readyz")
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.JSONEq(t, `{"status":"unavailable","failed":["mongo"]}`, rec.Body.String())
}

func TestReadyz_OK(t *testing.T) {
	s := newTestServer(t, Check{Name: "mongo", Fn: func(context.Context) error { return nil }})
	rec := do(s, http.MethodGet, "/readyz")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
}

func TestHealthAliasesLivez(t *testing.T) {
	s := newTestServer(t, Check{Name: "mongo", Fn: failing})
	for _, p := range []string{"/livez", "/health", "/api/v1/health"} {
		rec := do(s, http.MethodGet, p)
		assert.Equal(t, http.StatusOK, rec.Code, p)
		assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String(), p)
	}
}

func TestRequestID_GeneratedAndEchoed(t *testing.T) {
	s := newTestServer(t)
	assert.NotEmpty(t, do(s, http.MethodGet, "/livez").Header().Get("X-Request-ID"))
	assert.Equal(t, "abc", do(s, http.MethodGet, "/livez", "X-Request-ID", "abc").Header().Get("X-Request-ID"))
}

func TestCORS(t *testing.T) {
	s := newTestServer(t)
	allowed := do(s, http.MethodGet, "/livez", "Origin", "https://app.example.com")
	assert.Equal(t, "https://app.example.com", allowed.Header().Get("Access-Control-Allow-Origin"))

	unknown := do(s, http.MethodGet, "/livez", "Origin", "https://evil.example.com")
	assert.Empty(t, unknown.Header().Get("Access-Control-Allow-Origin"))

	preflight := do(s, http.MethodOptions, "/api/v1/users", "Origin", "https://app.example.com",
		"Access-Control-Request-Method", "POST")
	assert.Equal(t, http.StatusNoContent, preflight.Code)
}

func TestValidateFor_WildcardOnlyLocal(t *testing.T) {
	c := testConfig()
	c.CORSAllowedOrigins = []string{"*"}
	assert.Error(t, c.ValidateFor(config.EnvPrd))
	assert.NoError(t, c.ValidateFor(config.EnvLocal))
}

func TestNoRoute_Problem(t *testing.T) {
	s := newTestServer(t)
	rec := do(s, http.MethodGet, "/nope")
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
}

func TestDocsServed(t *testing.T) {
	s := newTestServer(t)
	assert.Equal(t, http.StatusOK, do(s, http.MethodGet, "/openapi.json").Code)
}

func TestPanicRecovered(t *testing.T) {
	s := newTestServer(t)
	s.Engine.GET("/boom", func(*gin.Context) { panic("x") })
	rec := do(s, http.MethodGet, "/boom")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "x\"")
}

func TestServe_DrainsInFlightRequest(t *testing.T) {
	s := newTestServer(t)
	started := make(chan struct{})
	s.Engine.GET("/slow", func(c *gin.Context) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		c.String(http.StatusOK, "done")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- s.Serve(ctx, ln) }()

	type result struct {
		code int
		err  error
	}
	got := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			got <- result{err: err}
			return
		}
		_ = resp.Body.Close()
		got <- result{code: resp.StatusCode}
	}()

	<-started
	cancel()
	r := <-got
	require.NoError(t, r.err)
	assert.Equal(t, http.StatusOK, r.code)
	assert.NoError(t, <-served)
}

// A long-lived request (SSE, big download) that ignores shutdown must be cut
// when ShutdownTimeout expires, so closers never run under a live handler.
func TestServe_ForcesCloseAfterShutdownTimeout(t *testing.T) {
	cfg := testConfig()
	cfg.ShutdownTimeout = 100 * time.Millisecond
	s, err := New(cfg, slog.New(slog.DiscardHandler), Info{Title: "test", Version: "1"})
	require.NoError(t, err)

	started := make(chan struct{})
	handlerDone := make(chan struct{})
	s.Engine.GET("/stream", func(c *gin.Context) {
		close(started)
		<-c.Request.Context().Done() // only a forced close ends this request
		close(handlerDone)
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- s.Serve(ctx, ln) }()
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/stream")
		if err == nil {
			_ = resp.Body.Close()
		}
	}()

	<-started
	cancel()
	select {
	case <-handlerDone:
	case <-time.After(3 * time.Second):
		t.Fatal("handler was not cancelled after the shutdown timeout")
	}
	select {
	case err := <-served:
		assert.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("Serve did not return")
	}
}

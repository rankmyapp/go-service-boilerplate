// Package httpserver builds the Gin engine with Huma on top, the health
// endpoints and a server with timeouts and graceful shutdown.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// APIPrefix is the prefix of every business route.
const APIPrefix = "/api/v1"

// Info describes the API for the OpenAPI document.
type Info struct {
	Title   string
	Version string
}

// Server holds the engine and the Huma API (already scoped to APIPrefix).
type Server struct {
	Engine *gin.Engine
	API    huma.API

	cfg    Config
	logger *slog.Logger
}

// New builds the engine, middlewares, health routes and Huma API.
func New(cfg Config, logger *slog.Logger, info Info, checks ...Check) (*Server, error) {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("httpserver: trusted proxies: %w", err)
	}
	cop, err := crossOrigin(cfg.CORSAllowedOrigins)
	if err != nil {
		return nil, err
	}
	engine.Use(
		requestID(),
		recovery(logger),
		otelgin.Middleware(info.Title, otelgin.WithFilter(func(r *http.Request) bool { return !isUntraced(r) })),
		requestLogger(logger),
		cors(cfg.CORSAllowedOrigins),
		cop,
	)

	engine.GET("/livez", livez)
	engine.GET("/health", livez)
	engine.GET(APIPrefix+"/health", livez)
	engine.GET("/readyz", readyz(checks))
	engine.NoRoute(func(c *gin.Context) { writeProblem(c, http.StatusNotFound, "route not found") })
	engine.NoMethod(func(c *gin.Context) { writeProblem(c, http.StatusMethodNotAllowed, "method not allowed") })

	hc := huma.DefaultConfig(info.Title, info.Version)
	if !cfg.DocsEnabled {
		hc.DocsPath, hc.OpenAPIPath, hc.SchemasPath = "", "", ""
	}
	hc.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"BearerAuth": {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}
	api := humagin.New(engine, hc)

	return &Server{
		Engine: engine,
		API:    huma.NewGroup(api, APIPrefix),
		cfg:    cfg,
		logger: logger,
	}, nil
}

// Run listens on cfg.Addr until ctx is done, then shuts down gracefully.
func (s *Server) Run(ctx context.Context) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.cfg.Addr)
	if err != nil {
		return fmt.Errorf("httpserver: listen %s: %w", s.cfg.Addr, err)
	}
	return s.Serve(ctx, ln)
}

// Serve serves on ln until ctx is done, then waits up to ShutdownTimeout for
// in-flight requests.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	// Request contexts keep the values of ctx but are cancelled only by
	// cancelRequests: when the shutdown timeout expires, long-lived requests
	// (SSE, downloads) are told to stop instead of outliving the closers.
	baseCtx, cancelRequests := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelRequests()

	srv := &http.Server{
		Handler:           s.Engine,
		ReadHeaderTimeout: s.cfg.ReadHeaderTimeout,
		ReadTimeout:       s.cfg.ReadTimeout,
		WriteTimeout:      s.cfg.WriteTimeout,
		IdleTimeout:       s.cfg.IdleTimeout,
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	s.logger.InfoContext(ctx, "http server started", "addr", ln.Addr().String())

	select {
	case err := <-errc:
		return fmt.Errorf("httpserver: %w", err)
	case <-ctx.Done():
	}

	s.logger.InfoContext(ctx, "http server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		s.logger.WarnContext(ctx, "http shutdown timeout: closing remaining connections", "error", err)
		cancelRequests()
		if err := srv.Close(); err != nil {
			return fmt.Errorf("httpserver: close: %w", err)
		}
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("httpserver: %w", err)
	}
	s.logger.InfoContext(ctx, "http server stopped")
	return nil
}

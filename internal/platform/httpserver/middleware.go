package httpserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/telemetry"
)

const requestIDHeader = "X-Request-ID"

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := strings.TrimSpace(c.GetHeader(requestIDHeader))
		if id == "" || len(id) > 128 {
			id = uuid.NewString()
		}
		c.Header(requestIDHeader, id)
		c.Request = c.Request.WithContext(telemetry.WithRequestID(c.Request.Context(), id))
		c.Next()
	}
}

func recovery(logger *slog.Logger) gin.HandlerFunc {
	// nil writer: the panic is logged below with slog, not printed as a raw stack.
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		logger.ErrorContext(c.Request.Context(), "panic recovered",
			"method", c.Request.Method, "path", c.Request.URL.Path, "panic", fmt.Sprint(recovered))
		writeProblem(c, http.StatusInternalServerError, "internal server error")
	})
}

// requestLogger logs one line per request. The query string is left out:
// it may carry tokens or personal data.
func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if isProbe(c.Request.URL.Path) {
			return
		}
		status := c.Writer.Status()
		attrs := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"route", c.FullPath(),
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
		}
		ctx := c.Request.Context()
		switch {
		case status >= 500:
			logger.ErrorContext(ctx, "http request", attrs...)
		case status >= 400:
			logger.WarnContext(ctx, "http request", attrs...)
		default:
			logger.InfoContext(ctx, "http request", attrs...)
		}
	}
}

func cors(allowed []string) gin.HandlerFunc {
	const (
		methods = "GET,POST,PUT,PATCH,DELETE,OPTIONS"
		headers = "Origin,Content-Type,Accept,Authorization,X-Request-ID"
		expose  = "Content-Disposition,Content-Type,Content-Length,X-Request-ID"
		maxAge  = "43200"
	)
	set := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		set[strings.ToLower(strings.TrimSpace(o))] = struct{}{}
	}
	_, wildcard := set["*"]

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		_, ok := set[strings.ToLower(origin)]
		allowedOrigin := origin != "" && (wildcard || ok)
		if allowedOrigin {
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", methods)
			c.Header("Access-Control-Allow-Headers", headers)
			c.Header("Access-Control-Expose-Headers", expose)
			c.Header("Access-Control-Max-Age", maxAge)
			if !wildcard {
				c.Header("Access-Control-Allow-Credentials", "true")
			}
		}
		if c.Request.Method == http.MethodOptions && c.GetHeader("Access-Control-Request-Method") != "" {
			if allowedOrigin {
				c.AbortWithStatus(http.StatusNoContent)
			} else {
				c.AbortWithStatus(http.StatusForbidden)
			}
			return
		}
		c.Next()
	}
}

// crossOrigin rejects cross-site state-changing requests from browsers
// (Go 1.25 net/http.CrossOriginProtection). Allowed CORS origins are trusted.
func crossOrigin(allowed []string) (gin.HandlerFunc, error) {
	cop := http.NewCrossOriginProtection()
	for _, o := range allowed {
		if o == "*" {
			continue
		}
		if err := cop.AddTrustedOrigin(o); err != nil {
			return nil, fmt.Errorf("httpserver: trusted origin %q: %w", o, err)
		}
	}
	return func(c *gin.Context) {
		if err := cop.Check(c.Request); err != nil {
			writeProblem(c, http.StatusForbidden, "cross-origin request blocked")
			return
		}
		c.Next()
	}, nil
}

func writeProblem(c *gin.Context, status int, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, gin.H{
		"title":  http.StatusText(status),
		"status": status,
		"detail": detail,
	})
}

var probePaths = map[string]bool{"/livez": true, "/readyz": true, "/health": true, "/api/v1/health": true}

func isProbe(path string) bool { return probePaths[path] }

func isUntraced(r *http.Request) bool {
	p := r.URL.Path
	return isProbe(p) || strings.HasPrefix(p, "/docs") || strings.HasPrefix(p, "/openapi") ||
		strings.HasPrefix(p, "/schemas")
}

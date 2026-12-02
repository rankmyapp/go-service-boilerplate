package httpserver

import (
	"fmt"
	"slices"
	"time"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
)

// Config configures the HTTP server.
type Config struct {
	Addr               string        `env:"HTTP_ADDR"                 envDefault:":8080"`
	ReadHeaderTimeout  time.Duration `env:"HTTP_READ_HEADER_TIMEOUT"  envDefault:"5s"`
	ReadTimeout        time.Duration `env:"HTTP_READ_TIMEOUT"         envDefault:"15s"`
	WriteTimeout       time.Duration `env:"HTTP_WRITE_TIMEOUT"        envDefault:"30s"`
	IdleTimeout        time.Duration `env:"HTTP_IDLE_TIMEOUT"         envDefault:"60s"`
	ShutdownTimeout    time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT"     envDefault:"15s"`
	CORSAllowedOrigins []string      `env:"HTTP_CORS_ALLOWED_ORIGINS"`
	TrustedProxies     []string      `env:"HTTP_TRUSTED_PROXIES"`
	DocsEnabled        bool          `env:"HTTP_DOCS_ENABLED"         envDefault:"true"`
	PageDefault        int           `env:"HTTP_PAGE_DEFAULT"         envDefault:"20"`
	PageMax            int           `env:"HTTP_PAGE_MAX"             envDefault:"100"`
}

// ValidateFor checks rules that depend on the environment.
func (c Config) ValidateFor(env config.Env) error {
	if slices.Contains(c.CORSAllowedOrigins, "*") && env != config.EnvLocal {
		return fmt.Errorf("HTTP_CORS_ALLOWED_ORIGINS=* is only allowed with APP_ENV=local")
	}
	if c.PageDefault <= 0 || c.PageMax < c.PageDefault {
		return fmt.Errorf("invalid page limits: HTTP_PAGE_DEFAULT=%d HTTP_PAGE_MAX=%d", c.PageDefault, c.PageMax)
	}
	return nil
}

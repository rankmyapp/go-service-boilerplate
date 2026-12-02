// Package config loads typed configuration from environment variables.
//
// The service's root Config struct lives in cmd/api; this package only
// provides the loader and the shared App block, so platform code never
// depends on feature configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Env is the deployment environment.
type Env string

const (
	EnvLocal Env = "local"
	EnvDev   Env = "dev"
	EnvPrd   Env = "prd"
)

// Valid reports whether e is a known environment.
func (e Env) Valid() bool {
	switch e {
	case EnvLocal, EnvDev, EnvPrd:
		return true
	}
	return false
}

// App holds settings shared by every service.
type App struct {
	Env         Env    `env:"APP_ENV"      envDefault:"local"`
	ServiceName string `env:"SERVICE_NAME" envDefault:"go-service-boilerplate"`
}

// Validate checks the App block.
func (a App) Validate() error {
	if !a.Env.Valid() {
		return fmt.Errorf("invalid APP_ENV %q (valid: local, dev, prd)", a.Env)
	}
	return nil
}

// Validator is implemented by config structs that check themselves after parsing.
type Validator interface {
	Validate() error
}

// DotEnvFile is the local file loaded when APP_ENV is local or unset.
const DotEnvFile = ".env"

// Load parses T from environ (KEY=VALUE pairs, as returned by os.Environ).
//
// When APP_ENV is local or unset, values from DotEnvFile are added for keys
// not already present; real environment variables always win.
// If T implements Validator, Validate is called after parsing.
func Load[T any](environ []string) (T, error) {
	vars := toMap(environ)
	if e := vars["APP_ENV"]; e == "" || Env(e) == EnvLocal {
		if err := mergeDotEnv(vars, DotEnvFile); err != nil {
			var zero T
			return zero, err
		}
	}

	cfg, err := env.ParseAsWithOptions[T](env.Options{Environment: vars})
	if err != nil {
		var zero T
		return zero, fmt.Errorf("config: %w", err)
	}
	if v, ok := any(cfg).(Validator); ok {
		if err := v.Validate(); err != nil {
			var zero T
			return zero, fmt.Errorf("config: %w", err)
		}
	}
	return cfg, nil
}

func toMap(environ []string) map[string]string {
	vars := make(map[string]string, len(environ))
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			vars[k] = v
		}
	}
	return vars
}

func mergeDotEnv(vars map[string]string, path string) error {
	fileVars, err := godotenv.Read(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("config: reading %s: %w", path, err)
	}
	for k, v := range fileVars {
		if _, exists := vars[k]; !exists {
			vars[k] = v
		}
	}
	return nil
}

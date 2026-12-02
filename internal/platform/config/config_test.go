package config

import (
	"errors"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func environ(kv map[string]string) []string {
	out := make([]string, 0, len(kv))
	for k, v := range kv {
		out = append(out, k+"="+v)
	}
	return out
}

type loadCfg struct {
	App  App
	Port int    `env:"PORT"         envDefault:"8080"`
	URI  string `env:"URI,required"`
}

func TestLoad_DefaultsAndRequired(t *testing.T) {
	_, err := Load[loadCfg](environ(map[string]string{"APP_ENV": "local"}))
	require.ErrorContains(t, err, "URI")

	c, err := Load[loadCfg](environ(map[string]string{"APP_ENV": "local", "URI": "x"}))
	require.NoError(t, err)
	assert.Equal(t, EnvLocal, c.App.Env)
	assert.Equal(t, "go-service-boilerplate", c.App.ServiceName)
	assert.Equal(t, 8080, c.Port)
	assert.Equal(t, "x", c.URI)
}

var errInvalid = errors.New("invalid by validate")

type validatedCfg struct {
	Name string `env:"NAME"`
}

func (v validatedCfg) Validate() error {
	if v.Name == "bad" {
		return errInvalid
	}
	return nil
}

func TestLoad_CallsValidate(t *testing.T) {
	_, err := Load[validatedCfg](environ(map[string]string{"NAME": "bad"}))
	require.ErrorIs(t, err, errInvalid)

	_, err = Load[validatedCfg](environ(map[string]string{"NAME": "ok"}))
	require.NoError(t, err)
}

func TestEnv_Valid(t *testing.T) {
	for _, e := range []Env{EnvLocal, EnvDev, EnvPrd} {
		assert.True(t, e.Valid(), e)
	}
	assert.False(t, Env("staging").Valid())
}

// The example file must parse and inline comments must not leak into values.
func TestEnvExampleParses(t *testing.T) {
	vars, err := godotenv.Read("../../../" + DotEnvFile + ".example")
	require.NoError(t, err)
	assert.Equal(t, "local", vars["APP_ENV"])
	assert.Equal(t, ":8080", vars["HTTP_ADDR"])
	assert.Equal(t, "http://localhost:5173", vars["HTTP_CORS_ALLOWED_ORIGINS"])
	assert.Empty(t, vars["HTTP_TRUSTED_PROXIES"])
	assert.Empty(t, vars["DEBUG_ADDR"])
	assert.Empty(t, vars["AUTH_V1_JWT_SECRET"])
	assert.Equal(t, "primary", vars["MONGO_PRIMARY_READ_PREFERENCE"])
}

// A missing APP_ENV must fail instead of silently running with local defaults in production.
func TestLoad_AppEnvRequired(t *testing.T) {
	_, err := Load[loadCfg](environ(map[string]string{"URI": "x"}))
	require.ErrorContains(t, err, "APP_ENV")
}

package config

import (
	"errors"
	"testing"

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
	Port int    `env:"PORT" envDefault:"8080"`
	URI  string `env:"URI,required"`
}

func TestLoad_DefaultsAndRequired(t *testing.T) {
	_, err := Load[loadCfg](environ(nil))
	require.ErrorContains(t, err, "URI")

	c, err := Load[loadCfg](environ(map[string]string{"URI": "x"}))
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

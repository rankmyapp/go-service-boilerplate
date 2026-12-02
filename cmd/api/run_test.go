package main

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unreachableMongo makes any connection attempt fail fast.
var unreachableMongo = []string{
	"MONGO_PRIMARY_URI=mongodb://127.0.0.1:1/?serverSelectionTimeoutMS=200&connectTimeoutMS=200",
	"MONGO_PRIMARY_DATABASE=test",
	// setup:begin cache-redis
	"REDIS_ADDR=127.0.0.1:1",
	// setup:end cache-redis
}

func TestRun_FailsFastOnInvalidConfig(t *testing.T) {
	env := append([]string{"APP_ENV=staging"}, unreachableMongo...)
	err := run(t.Context(), env, io.Discard)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_ENV")
}

func TestRun_MissingMongoURI(t *testing.T) {
	err := run(t.Context(), []string{"APP_ENV=dev"}, io.Discard)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "MONGO_PRIMARY_URI")
}

func TestRun_AuthDisabledInPrdNeedsFlag(t *testing.T) {
	env := append([]string{"APP_ENV=prd", "AUTH_ENABLED=false"}, unreachableMongo...)
	err := run(t.Context(), env, io.Discard)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_ALLOW_ANONYMOUS")
}

// setup:begin auth-v1
func TestRun_V1WithoutSecretFails(t *testing.T) {
	env := append([]string{"APP_ENV=dev", "AUTH_RESOLVERS=v1"}, unreachableMongo...)
	err := run(t.Context(), env, io.Discard)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_V1_JWT_SECRET")
}

// setup:end auth-v1

//go:build integration

package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

// redisTestEnv starts Redis for the run integration test (module "cache-redis").
func redisTestEnv(t *testing.T) []string {
	t.Helper()
	rc, err := tcredis.Run(t.Context(), "redis:7-alpine")
	require.NoError(t, err)
	t.Cleanup(func() { _ = rc.Terminate(context.Background()) })
	addr, err := rc.Endpoint(t.Context(), "")
	require.NoError(t, err)
	return []string{"REDIS_ADDR=" + addr}
}

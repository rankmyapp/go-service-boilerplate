//go:build integration

package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcmongo "github.com/testcontainers/testcontainers-go/modules/mongodb"
	// setup:begin cache-redis
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	// setup:end cache-redis
)

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

func TestRun_ServesAndShutsDown(t *testing.T) {
	ctx := t.Context()
	mc, err := tcmongo.Run(ctx, "mongo:8")
	require.NoError(t, err)
	t.Cleanup(func() { _ = mc.Terminate(context.Background()) })
	uri, err := mc.ConnectionString(ctx)
	require.NoError(t, err)

	addr := freeAddr(t)
	env := []string{
		"APP_ENV=local",
		"AUTH_ENABLED=false",
		"HTTP_ADDR=" + addr,
		"MONGO_PRIMARY_URI=" + uri,
		"MONGO_PRIMARY_DATABASE=itest",
	}
	// setup:begin cache-redis
	rc, err := tcredis.Run(ctx, "redis:7-alpine")
	require.NoError(t, err)
	t.Cleanup(func() { _ = rc.Terminate(context.Background()) })
	redisAddr, err := rc.Endpoint(ctx, "")
	require.NoError(t, err)
	env = append(env, "REDIS_ADDR="+redisAddr)
	// setup:end cache-redis

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- run(runCtx, env, io.Discard) }()

	base := "http://" + addr
	require.Eventually(t, func() bool {
		resp, err := http.Get(base + "/readyz")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 15*time.Second, 100*time.Millisecond)

	// setup:begin example-user
	resp, err := http.Post(base+"/api/v1/users", "application/json",
		strings.NewReader(`{"name":"Ana","email":"ana@example.com"}`))
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	// setup:end example-user

	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(20 * time.Second):
		t.Fatal("run did not stop")
	}
}

//go:build integration

package rediscache

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

var addr string

func TestMain(m *testing.M) {
	ctx := context.Background()
	c, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		panic(err)
	}
	endpoint, err := c.Endpoint(ctx, "")
	if err != nil {
		panic(err)
	}
	addr = endpoint
	code := m.Run()
	_ = c.Terminate(ctx)
	os.Exit(code)
}

type item struct {
	Name string `json:"name"`
}

func TestGetOrLoad_SingleflightOnMiss(t *testing.T) {
	client, err := Connect(t.Context(), Config{Addr: addr})
	require.NoError(t, err)
	defer client.Close()

	c := NewCache[item](client, "test-sf", time.Minute)
	var loads atomic.Int32
	load := func(context.Context) (item, error) {
		loads.Add(1)
		time.Sleep(100 * time.Millisecond)
		return item{Name: "x"}, nil
	}

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			got, err := c.GetOrLoad(t.Context(), "k1", load)
			assert.NoError(t, err)
			assert.Equal(t, "x", got.Name)
		})
	}
	wg.Wait()
	assert.Equal(t, int32(1), loads.Load())
}

func TestGetOrLoad_HitSkipsLoad(t *testing.T) {
	client, err := Connect(t.Context(), Config{Addr: addr})
	require.NoError(t, err)
	defer client.Close()

	c := NewCache[item](client, "test-hit", time.Minute)
	_, err = c.GetOrLoad(t.Context(), "k", func(context.Context) (item, error) { return item{Name: "a"}, nil })
	require.NoError(t, err)

	got, err := c.GetOrLoad(t.Context(), "k", func(context.Context) (item, error) {
		t.Fatal("load must not run on hit")
		return item{}, nil
	})
	require.NoError(t, err)
	assert.Equal(t, "a", got.Name)
}

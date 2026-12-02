package rediscache

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// With Redis down, GetOrLoad must still answer from load (cache never breaks a request).
func TestGetOrLoad_RedisDownFallsBackToLoad(t *testing.T) {
	client := goredis.NewClient(
		&goredis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, MaxRetries: -1},
	)
	defer client.Close()

	c := NewCache[string](client, "p", time.Minute)
	got, err := c.GetOrLoad(t.Context(), "k", func(context.Context) (string, error) { return "v", nil })
	require.NoError(t, err)
	assert.Equal(t, "v", got)
}

// The first caller leaving (ctx cancelled) must not fail the callers waiting on the same key.
func TestGetOrLoad_FirstCallerCancelDoesNotFailOthers(t *testing.T) {
	client := goredis.NewClient(
		&goredis.Options{Addr: "127.0.0.1:1", DialTimeout: 50 * time.Millisecond, MaxRetries: -1},
	)
	defer client.Close()
	c := NewCache[string](client, "p", time.Minute)

	release := make(chan struct{})
	loading := make(chan struct{})
	load := func(ctx context.Context) (string, error) {
		close(loading)
		<-release
		return "v", ctx.Err()
	}

	firstCtx, cancelFirst := context.WithCancel(t.Context())
	firstErr := make(chan error, 1)
	go func() {
		_, err := c.GetOrLoad(firstCtx, "k", load)
		firstErr <- err
	}()
	<-loading

	second := make(chan error, 1)
	var got string
	go func() {
		v, err := c.GetOrLoad(t.Context(), "k", func(context.Context) (string, error) { return "other", nil })
		got = v
		second <- err
	}()
	time.Sleep(100 * time.Millisecond) // second caller joins the in-flight load

	cancelFirst()
	select {
	case err := <-firstErr:
		assert.ErrorIs(t, err, context.Canceled, "the caller that left gets its own ctx error")
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled caller stayed blocked on the shared load")
	}
	close(release)
	select {
	case err := <-second:
		require.NoError(t, err)
		assert.Equal(t, "v", got)
	case <-time.After(2 * time.Second):
		t.Fatal("second caller did not get the value")
	}
}

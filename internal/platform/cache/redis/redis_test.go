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

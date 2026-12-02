// Package rediscache connects to Redis and offers a typed read-through
// cache with singleflight (module "cache-redis").
//
// Usage:
//
//	client, _ := rediscache.Connect(ctx, cfg.Redis)
//	apps := rediscache.NewCache[App](client, "apps", 5*time.Minute)
//	app, err := apps.GetOrLoad(ctx, id, func(ctx context.Context) (App, error) {
//		return repo.Get(ctx, id)
//	})
package rediscache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// Config configures the Redis connection.
type Config struct {
	Addr     string `env:"REDIS_ADDR,required"`
	Password string `env:"REDIS_PASSWORD"`
	DB       int    `env:"REDIS_DB"            envDefault:"0"`
}

// Connect opens a client with OTEL traces and metrics and pings it.
func Connect(ctx context.Context, cfg Config) (*goredis.Client, error) {
	client := goredis.NewClient(&goredis.Options{Addr: cfg.Addr, Password: cfg.Password, DB: cfg.DB})
	if err := redisotel.InstrumentTracing(client); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis: tracing: %w", err)
	}
	if err := redisotel.InstrumentMetrics(client); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis: metrics: %w", err)
	}
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis: ping: %w", err)
	}
	return client, nil
}

// loadTimeout bounds a shared load, which no longer follows any caller's ctx.
const loadTimeout = 30 * time.Second

// Cache is a JSON read-through cache for values of type T.
type Cache[T any] struct {
	client *goredis.Client
	prefix string
	ttl    time.Duration
	group  singleflight.Group
}

// NewCache creates a cache whose keys are "<prefix>:<key>".
func NewCache[T any](client *goredis.Client, prefix string, ttl time.Duration) *Cache[T] {
	return &Cache[T]{client: client, prefix: prefix, ttl: ttl}
}

// GetOrLoad returns the cached value or calls load once per key (concurrent
// misses share the same call) and stores the result. Redis errors are logged
// and never fail the request.
func (c *Cache[T]) GetOrLoad(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	full := c.prefix + ":" + key

	raw, err := c.client.Get(ctx, full).Bytes()
	switch {
	case err == nil:
		var v T
		if jerr := json.Unmarshal(raw, &v); jerr == nil {
			return v, nil
		}
		slog.WarnContext(ctx, "cache: corrupt entry, reloading", "key", full)
	case !errors.Is(err, goredis.Nil):
		slog.WarnContext(ctx, "cache: read failed, loading from source", "key", full, "error", err)
	}

	// The shared load must not depend on the first caller's ctx: if that
	// caller leaves, the others still need the value. Each caller stops
	// waiting when its own ctx is done.
	ch := c.group.DoChan(full, func() (any, error) {
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		val, err := load(loadCtx)
		if err != nil {
			return val, err
		}
		if b, jerr := json.Marshal(val); jerr == nil {
			if serr := c.client.Set(loadCtx, full, b, c.ttl).Err(); serr != nil {
				slog.WarnContext(ctx, "cache: write failed", "key", full, "error", serr)
			}
		}
		return val, nil
	})
	select {
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	case res := <-ch:
		if res.Err != nil {
			var zero T
			return zero, res.Err
		}
		// The value is shared by every caller of this key: do not mutate it.
		return res.Val.(T), nil
	}
}

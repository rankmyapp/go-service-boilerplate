package main

import (
	"context"

	rediscache "github.com/rankmyapp/go-service-boilerplate/internal/platform/cache/redis"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/httpserver"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/lifecycle"
)

// Module "cache-redis". Pass the client (or caches built with
// rediscache.NewCache) to the features that need it via deps.

type redisConfig = rediscache.Config

func connectRedis(ctx context.Context, cfg Config, stack *lifecycle.Stack, checks *[]httpserver.Check) error {
	client, err := rediscache.Connect(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	stack.Push("redis", func(context.Context) error { return client.Close() })
	*checks = append(*checks, httpserver.Check{
		Name: "redis",
		Fn:   func(ctx context.Context) error { return client.Ping(ctx).Err() },
	})
	return nil
}

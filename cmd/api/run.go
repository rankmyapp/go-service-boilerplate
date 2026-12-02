package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/debug"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/httpserver"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/lifecycle"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/mongodb"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/telemetry"
	// setup:begin cache-redis
	rediscache "github.com/rankmyapp/go-service-boilerplate/internal/platform/cache/redis"
	// setup:end cache-redis
)

const closeTimeout = 10 * time.Second

// run wires the service explicitly and blocks until ctx is done.
// Order: config → logger → telemetry → auth → databases → HTTP → modules.
func run(ctx context.Context, environ []string, stdout io.Writer) (err error) {
	cfg, err := config.Load[Config](environ)
	if err != nil {
		return err
	}

	logger, err := telemetry.NewLogger(cfg.Log, stdout)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)

	var stack lifecycle.Stack
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTimeout)
		defer cancel()
		err = errors.Join(err, stack.Close(closeCtx))
	}()

	shutdownOTEL, err := telemetry.Setup(ctx, cfg.OTEL, cfg.App.ServiceName)
	if err != nil {
		return err
	}
	stack.Push("otel", shutdownOTEL)

	rs, err := resolvers(cfg)
	if err != nil {
		return err
	}
	az, err := auth.New(cfg.Auth, cfg.App.Env, logger, rs...)
	if err != nil {
		return err
	}

	clients := mongodb.NewClients(logger)
	stack.Push("mongo", clients.Close)
	primary, err := clients.Database(ctx, cfg.Mongo.Primary)
	if err != nil {
		return err
	}
	checks := []httpserver.Check{{Name: "mongo", Fn: clients.Ping}}

	// setup:begin cache-redis
	redisClient, err := rediscache.Connect(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	stack.Push("redis", func(context.Context) error { return redisClient.Close() })
	checks = append(checks, httpserver.Check{Name: "redis", Fn: func(ctx context.Context) error { return redisClient.Ping(ctx).Err() }})
	// setup:end cache-redis

	stopDebug, err := debug.Start(ctx, cfg.Debug, logger)
	if err != nil {
		return err
	}
	stack.Push("debug", stopDebug)

	srv, err := httpserver.New(cfg.HTTP, logger,
		httpserver.Info{Title: cfg.App.ServiceName, Version: telemetry.Version}, checks...)
	if err != nil {
		return err
	}
	srv.API.UseMiddleware(az.Middleware(srv.API))

	if err := registerModules(ctx, deps{API: srv.API, Auth: az, Primary: primary, Cfg: cfg, Logger: logger}); err != nil {
		return fmt.Errorf("register modules: %w", err)
	}

	logger.InfoContext(ctx, "service starting", "env", cfg.App.Env, "version", telemetry.Version)
	return srv.Run(ctx)
}

package main

import (
	"context"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/httpserver"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/lifecycle"
)

// Each optional module keeps its wiring in its own module_<name>.go file;
// the setup command deletes that file and the marked call below. Markers are
// never placed inside import blocks (formatters reorder imports).

// deps is what feature modules receive from run.
type deps struct {
	API     huma.API
	Auth    *auth.Authorizer
	Primary *mongo.Database
	Cfg     Config
	Logger  *slog.Logger
}

// resolvers builds the auth resolvers of the kept modules that are listed in
// AUTH_RESOLVERS, so their config is required only when they are in use.
func resolvers(cfg Config) ([]auth.Resolver, error) {
	var out []auth.Resolver
	// setup:begin auth-v1
	r1, err := authV1Resolver(cfg)
	if err != nil {
		return nil, err
	}
	if r1 != nil {
		out = append(out, r1)
	}
	// setup:end auth-v1
	// setup:begin auth-v2
	if r2 := authV2Resolver(cfg); r2 != nil {
		out = append(out, r2)
	}
	// setup:end auth-v2
	return out, nil
}

// connectInfra opens optional infrastructure (caches, brokers...), pushing
// closers on stack and readiness checks on checks.
func connectInfra(ctx context.Context, cfg Config, stack *lifecycle.Stack, checks *[]httpserver.Check) error {
	_, _, _, _ = ctx, cfg, stack, checks // keeps the signature valid when setup removes every module
	// setup:begin cache-redis
	if err := connectRedis(ctx, cfg, stack, checks); err != nil {
		return err
	}
	// setup:end cache-redis
	return nil
}

// registerModules registers the routes of every feature. Add new features here.
func registerModules(ctx context.Context, d deps) error {
	_, _ = ctx, d
	// setup:begin example-user
	if err := registerUsers(ctx, d); err != nil {
		return err
	}
	// setup:end example-user
	// setup:begin example-export
	if err := registerExports(d); err != nil {
		return err
	}
	// setup:end example-export
	return nil
}

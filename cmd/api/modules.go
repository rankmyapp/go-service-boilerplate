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

// Each module keeps its wiring in its own module_<name>.go file. To remove a
// module, delete its package, its module_<name>*.go files, its call below, its
// field in Config and its variables in .env.example (see README).

// deps is what feature modules receive from run.
type deps struct {
	API     huma.API
	Auth    *auth.Authorizer
	Primary *mongo.Database
	Cfg     Config
	Logger  *slog.Logger
}

// resolvers builds the auth resolvers that are listed in
// AUTH_RESOLVERS, so their config is required only when they are in use.
func resolvers(cfg Config) ([]auth.Resolver, error) {
	var out []auth.Resolver
	r1, err := authV1Resolver(cfg)
	if err != nil {
		return nil, err
	}
	if r1 != nil {
		out = append(out, r1)
	}
	if r2 := authV2Resolver(cfg); r2 != nil {
		out = append(out, r2)
	}
	return out, nil
}

// connectInfra opens optional infrastructure (caches, brokers...), pushing
// closers on stack and readiness checks on checks.
func connectInfra(ctx context.Context, cfg Config, stack *lifecycle.Stack, checks *[]httpserver.Check) error {
	if err := connectRedis(ctx, cfg, stack, checks); err != nil {
		return err
	}
	return nil
}

// registerModules registers the routes of every feature. Add new features here.
func registerModules(ctx context.Context, d deps) error {
	if err := registerUsers(ctx, d); err != nil {
		return err
	}
	if err := registerExports(d); err != nil {
		return err
	}
	return nil
}

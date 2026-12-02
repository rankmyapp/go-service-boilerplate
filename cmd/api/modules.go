package main

import (
	"context"
	"log/slog"
	"slices"
	// setup:begin example-user
	"time"
	// setup:end example-user

	"github.com/danielgtaylor/huma/v2"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	// setup:begin auth-v1
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth/authv1"
	// setup:end auth-v1
	// setup:begin auth-v2
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth/authv2"
	// setup:end auth-v2
	// setup:begin example-user
	"github.com/rankmyapp/go-service-boilerplate/internal/user"
	// setup:end example-user
	// setup:begin example-export
	"github.com/rankmyapp/go-service-boilerplate/internal/export"
	"github.com/rankmyapp/go-service-boilerplate/internal/export/csv"
	"github.com/rankmyapp/go-service-boilerplate/internal/export/jpeg"
	"github.com/rankmyapp/go-service-boilerplate/internal/export/pdf"
	// setup:end example-export
)

// deps is what modules receive from run.
type deps struct {
	API     huma.API
	Auth    *auth.Authorizer
	Primary *mongo.Database
	Cfg     Config
	Logger  *slog.Logger
}

// resolvers builds the auth resolvers of the modules kept by setup. Only the
// ones listed in AUTH_RESOLVERS are built, so their config is required only
// when they are in use.
func resolvers(cfg Config) ([]auth.Resolver, error) {
	var out []auth.Resolver
	wanted := func(name string) bool { return cfg.Auth.Enabled && slices.Contains(cfg.Auth.Resolvers, name) }
	_ = wanted // keeps the helper valid when setup removes every resolver
	// setup:begin auth-v1
	if wanted(auth.VersionV1) {
		r, err := authv1.New(cfg.AuthV1)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	// setup:end auth-v1
	// setup:begin auth-v2
	if wanted(auth.VersionV2) {
		out = append(out, authv2.New())
	}
	// setup:end auth-v2
	return out, nil
}

// registerModules registers the routes of every feature. Add new features here.
func registerModules(ctx context.Context, d deps) error {
	_ = ctx
	// setup:begin example-user
	users := user.NewMongoRepository(d.Primary)
	if err := users.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := user.Register(d.API, user.NewService(users, time.Now), d.Auth, d.Cfg.Users.Permissions,
		user.PageLimits{Default: d.Cfg.HTTP.PageDefault, Max: d.Cfg.HTTP.PageMax}); err != nil {
		return err
	}
	// setup:end example-user
	// setup:begin example-export
	exports := export.NewService(map[export.Key]export.Strategy{
		{Format: export.FormatCSV, Source: export.SourceTable}:  csv.NewTableStrategy(),
		{Format: export.FormatCSV, Source: export.SourceChart}:  csv.NewChartStrategy(),
		{Format: export.FormatPDF, Source: export.SourceTable}:  pdf.NewTableStrategy(),
		{Format: export.FormatJPEG, Source: export.SourceChart}: jpeg.NewChartStrategy(),
	})
	if err := export.Register(d.API, exports, d.Auth, d.Cfg.Exports.Permissions); err != nil {
		return err
	}
	// setup:end example-export
	return nil
}

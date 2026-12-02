package main

import (
	"errors"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/debug"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/httpserver"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/mongodb"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/telemetry"
	// setup:begin auth-v1
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth/authv1"
	// setup:end auth-v1
	// setup:begin cache-redis
	rediscache "github.com/rankmyapp/go-service-boilerplate/internal/platform/cache/redis"
	// setup:end cache-redis
	// setup:begin example-user
	"github.com/rankmyapp/go-service-boilerplate/internal/user"
	// setup:end example-user
	// setup:begin example-export
	"github.com/rankmyapp/go-service-boilerplate/internal/export"
	// setup:end example-export
)

// Config is the whole service configuration, read from the environment.
// See .env.example for every variable.
type Config struct {
	App   config.App
	Log   telemetry.LogConfig
	OTEL  telemetry.OTELConfig
	HTTP  httpserver.Config
	Debug debug.Config
	Mongo MongoConfig
	Auth  auth.Config
	// setup:begin auth-v1
	AuthV1 authv1.Config
	// setup:end auth-v1
	// setup:begin cache-redis
	Redis rediscache.Config
	// setup:end cache-redis
	// setup:begin example-user
	Users user.Config
	// setup:end example-user
	// setup:begin example-export
	Exports export.Config
	// setup:end example-export
}

// MongoConfig declares one field per database connection. Connections with
// the same URI share one client (one pool).
type MongoConfig struct {
	Primary mongodb.Conn `envPrefix:"MONGO_PRIMARY_"`
	// Analytics mongodb.Conn `envPrefix:"MONGO_ANALYTICS_"`
}

// Validate checks rules that span fields or depend on the environment.
func (c Config) Validate() error {
	return errors.Join(
		c.App.Validate(),
		c.Log.Validate(),
		c.HTTP.ValidateFor(c.App.Env),
	)
}

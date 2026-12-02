package main

import (
	"errors"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/debug"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/httpserver"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/mongodb"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/telemetry"
)

// Config is the whole service configuration, read from the environment.
// See .env.example for every variable. Optional modules declare their config
// type in their own module_*.go file.
type Config struct {
	App   config.App
	Log   telemetry.LogConfig
	OTEL  telemetry.OTELConfig
	HTTP  httpserver.Config
	Debug debug.Config
	Mongo MongoConfig
	Auth  auth.Config
	// setup:begin auth-v1
	AuthV1 authV1Config
	// setup:end auth-v1
	// setup:begin cache-redis
	Redis redisConfig
	// setup:end cache-redis
	// setup:begin example-user
	Users usersConfig
	// setup:end example-user
	// setup:begin example-export
	Exports exportsConfig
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

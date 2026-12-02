package main

import (
	"slices"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth/authv2"
)

// Module "auth-v2": Samurai identity from Kong gateway-access headers.

func authV2Resolver(cfg Config) auth.Resolver {
	if !cfg.Auth.Enabled || !slices.Contains(cfg.Auth.Resolvers, auth.VersionV2) {
		return nil
	}
	return authv2.New()
}

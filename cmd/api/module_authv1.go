package main

import (
	"slices"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth/authv1"
)

// Module "auth-v1": legacy auth-service JWT.

type authV1Config = authv1.Config

func authV1Resolver(cfg Config) (auth.Resolver, error) {
	if !cfg.Auth.Enabled || !slices.Contains(cfg.Auth.Resolvers, auth.VersionV1) {
		return nil, nil
	}
	return authv1.New(cfg.AuthV1)
}

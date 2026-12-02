package main

import (
	"context"
	"time"

	"github.com/rankmyapp/go-service-boilerplate/internal/user"
)

// Module "example-user".

type usersConfig = user.Config

func registerUsers(ctx context.Context, d deps) error {
	repo := user.NewMongoRepository(d.Primary)
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}
	return user.Register(d.API, user.NewService(repo, time.Now), d.Auth, d.Cfg.Users.Permissions,
		user.PageLimits{Default: d.Cfg.HTTP.PageDefault, Max: d.Cfg.HTTP.PageMax})
}

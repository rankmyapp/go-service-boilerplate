package user

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/pagination"
)

// Config holds the per-route legacy (v1) permission ids.
type Config struct {
	Permissions Permissions `envPrefix:"AUTH_V1_PERMISSIONS_USERS_"`
}

// Permissions lists the v1 permission ids accepted by each route.
type Permissions struct {
	Create []int `env:"CREATE"`
	List   []int `env:"LIST"`
	Get    []int `env:"GET"`
	Update []int `env:"UPDATE"`
	Delete []int `env:"DELETE"`
}

// PageLimits are the default and maximum page sizes.
type PageLimits struct{ Default, Max int }

type userBody struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toBody(u User) userBody {
	return userBody{ID: u.ID, Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}

type writeBody struct {
	Name  string `json:"name" minLength:"1" maxLength:"120"`
	Email string `json:"email" format:"email" maxLength:"254"`
}

type createInput struct{ Body writeBody }

type updateInput struct {
	ID   string `path:"id"`
	Body writeBody
}

type idInput struct {
	ID string `path:"id"`
}

type listInput struct {
	pagination.Request
}

type userOutput struct{ Body userBody }

type listOutput struct {
	Body pagination.Page[userBody]
}

// Register adds the user routes to api.
func Register(api huma.API, svc *Service, az *auth.Authorizer, p Permissions, page PageLimits) error {
	ops := []struct {
		op    huma.Operation
		perms []int
		reg   func(huma.Operation)
	}{
		{huma.Operation{OperationID: "create-user", Method: http.MethodPost, Path: "/users", Summary: "Create a user", Tags: []string{"users"}, DefaultStatus: http.StatusCreated},
			p.Create, func(op huma.Operation) {
				huma.Register(api, op, func(ctx context.Context, in *createInput) (*userOutput, error) {
					u, err := svc.Create(ctx, in.Body.Name, in.Body.Email)
					if err != nil {
						return nil, apperr.ToHuma(ctx, err)
					}
					return &userOutput{Body: toBody(*u)}, nil
				})
			}},
		{huma.Operation{OperationID: "list-users", Method: http.MethodGet, Path: "/users", Summary: "List users", Tags: []string{"users"}},
			p.List, func(op huma.Operation) {
				huma.Register(api, op, func(ctx context.Context, in *listInput) (*listOutput, error) {
					res, err := svc.List(ctx, in.Request.Normalize(page.Default, page.Max))
					if err != nil {
						return nil, apperr.ToHuma(ctx, err)
					}
					items := make([]userBody, 0, len(res.Items))
					for _, u := range res.Items {
						items = append(items, toBody(u))
					}
					return &listOutput{Body: pagination.Page[userBody]{Items: items, NextCursor: res.NextCursor}}, nil
				})
			}},
		{huma.Operation{OperationID: "get-user", Method: http.MethodGet, Path: "/users/{id}", Summary: "Get a user", Tags: []string{"users"}},
			p.Get, func(op huma.Operation) {
				huma.Register(api, op, func(ctx context.Context, in *idInput) (*userOutput, error) {
					u, err := svc.Get(ctx, in.ID)
					if err != nil {
						return nil, apperr.ToHuma(ctx, err)
					}
					return &userOutput{Body: toBody(*u)}, nil
				})
			}},
		{huma.Operation{OperationID: "update-user", Method: http.MethodPut, Path: "/users/{id}", Summary: "Update a user", Tags: []string{"users"}},
			p.Update, func(op huma.Operation) {
				huma.Register(api, op, func(ctx context.Context, in *updateInput) (*userOutput, error) {
					u, err := svc.Update(ctx, in.ID, in.Body.Name, in.Body.Email)
					if err != nil {
						return nil, apperr.ToHuma(ctx, err)
					}
					return &userOutput{Body: toBody(*u)}, nil
				})
			}},
		{huma.Operation{OperationID: "delete-user", Method: http.MethodDelete, Path: "/users/{id}", Summary: "Delete a user", Tags: []string{"users"}, DefaultStatus: http.StatusNoContent},
			p.Delete, func(op huma.Operation) {
				huma.Register(api, op, func(ctx context.Context, in *idInput) (*struct{}, error) {
					if err := svc.Delete(ctx, in.ID); err != nil {
						return nil, apperr.ToHuma(ctx, err)
					}
					return nil, nil
				})
			}},
	}

	for _, o := range ops {
		op := o.op
		if err := az.Protect(&op, o.perms); err != nil {
			return err
		}
		o.reg(op)
	}
	return nil
}

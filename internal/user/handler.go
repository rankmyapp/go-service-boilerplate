package user

import (
	"context"
	"errors"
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

type writeBody struct {
	Name  string `json:"name"  minLength:"1" maxLength:"120"`
	Email string `json:"email"               maxLength:"254" format:"email"`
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

// Register adds the user routes to api. Every route is protected; a
// missing v1 permission list is a startup error when v1 is active.
func Register(api huma.API, svc *Service, az *auth.Authorizer, p Permissions, page PageLimits) error {
	h := handlers{svc: svc, page: page}
	return errors.Join(
		protected(api, az, p.Create, op("create-user", http.MethodPost, "/users", "Create a user",
			http.StatusCreated), h.create),
		protected(api, az, p.List, op("list-users", http.MethodGet, "/users", "List users", 0), h.list),
		protected(api, az, p.Get, op("get-user", http.MethodGet, "/users/{id}", "Get a user", 0), h.get),
		protected(api, az, p.Update, op("update-user", http.MethodPut, "/users/{id}", "Update a user", 0), h.update),
		protected(api, az, p.Delete, op("delete-user", http.MethodDelete, "/users/{id}", "Delete a user",
			http.StatusNoContent), h.delete),
	)
}

func op(id, method, path, summary string, status int) huma.Operation {
	return huma.Operation{
		OperationID: id, Method: method, Path: path, Summary: summary,
		Tags: []string{"users"}, DefaultStatus: status,
	}
}

// protected applies the auth guard and registers the handler.
func protected[I, O any](
	api huma.API, az *auth.Authorizer, perms []int, o huma.Operation,
	handler func(context.Context, *I) (*O, error),
) error {
	if err := az.Protect(&o, perms); err != nil {
		return err
	}
	huma.Register(api, o, handler)
	return nil
}

type handlers struct {
	svc  *Service
	page PageLimits
}

func (h handlers) create(ctx context.Context, in *createInput) (*userOutput, error) {
	u, err := h.svc.Create(ctx, in.Body.Name, in.Body.Email)
	if err != nil {
		return nil, apperr.ToHuma(ctx, err)
	}
	return &userOutput{Body: userBody(*u)}, nil
}

func (h handlers) list(ctx context.Context, in *listInput) (*listOutput, error) {
	res, err := h.svc.List(ctx, in.Normalize(h.page.Default, h.page.Max))
	if err != nil {
		return nil, apperr.ToHuma(ctx, err)
	}
	items := make([]userBody, 0, len(res.Items))
	for _, u := range res.Items {
		items = append(items, userBody(u))
	}
	return &listOutput{Body: pagination.Page[userBody]{Items: items, NextCursor: res.NextCursor}}, nil
}

func (h handlers) get(ctx context.Context, in *idInput) (*userOutput, error) {
	u, err := h.svc.Get(ctx, in.ID)
	if err != nil {
		return nil, apperr.ToHuma(ctx, err)
	}
	return &userOutput{Body: userBody(*u)}, nil
}

func (h handlers) update(ctx context.Context, in *updateInput) (*userOutput, error) {
	u, err := h.svc.Update(ctx, in.ID, in.Body.Name, in.Body.Email)
	if err != nil {
		return nil, apperr.ToHuma(ctx, err)
	}
	return &userOutput{Body: userBody(*u)}, nil
}

func (h handlers) delete(ctx context.Context, in *idInput) (*struct{}, error) {
	if err := h.svc.Delete(ctx, in.ID); err != nil {
		return nil, apperr.ToHuma(ctx, err)
	}
	return nil, nil
}

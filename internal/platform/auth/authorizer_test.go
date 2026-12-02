package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
)

var discard = slog.New(slog.DiscardHandler)

type fakeResolver struct {
	name  string
	p     *Principal
	err   error
	calls int
}

func (f *fakeResolver) Name() string { return f.name }
func (f *fakeResolver) Resolve(Headers) (*Principal, error) {
	f.calls++
	return f.p, f.err
}

type codedErr struct{}

func (codedErr) Error() string { return "expired" }
func (codedErr) Code() string  { return "token_expired" }

type out struct {
	Body struct {
		Version string `json:"version"`
	}
}

// setup registers GET /x with the given operation tweaks and returns the test API.
func setup(t *testing.T, az *Authorizer, tweak func(*huma.Operation) error) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	api.UseMiddleware(az.Middleware(api))
	op := huma.Operation{OperationID: "get-x", Method: http.MethodGet, Path: "/x"}
	if tweak != nil {
		require.NoError(t, tweak(&op))
	}
	huma.Register(api, op, func(ctx context.Context, _ *struct{}) (*out, error) {
		p, ok := FromContext(ctx)
		require.True(t, ok)
		o := &out{}
		o.Body.Version = p.AuthVersion
		return o, nil
	})
	return api
}

func newAZ(t *testing.T, cfg Config, rs ...Resolver) *Authorizer {
	t.Helper()
	az, err := New(cfg, config.EnvPrd, discard, rs...)
	require.NoError(t, err)
	return az
}

var enabled = Config{Enabled: true, Resolvers: []string{"v2", "v1"}}

func TestMiddleware_FailClosedWithoutCredentials(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1", err: ErrNoCredentials})
	api := setup(t, az, func(op *huma.Operation) error { return az.Protect(op, []int{1}) })
	resp := api.Get("/x")
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestMiddleware_UnprotectedRouteIsStillAuthenticated(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v2", err: ErrNoCredentials})
	api := setup(t, az, nil)
	assert.Equal(t, http.StatusUnauthorized, api.Get("/x").Code)
}

func TestMiddleware_ResolverErrorCode(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1", err: codedErr{}})
	api := setup(t, az, nil)
	resp := api.Get("/x")
	assert.Equal(t, http.StatusUnauthorized, resp.Code)
	assert.Contains(t, resp.Body.String(), "token_expired")
}

func TestMiddleware_PublicSkipsAuth(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1", err: ErrNoCredentials})
	_, api := humatest.New(t)
	api.UseMiddleware(az.Middleware(api))
	op := huma.Operation{OperationID: "pub", Method: http.MethodGet, Path: "/pub"}
	Public(&op)
	huma.Register(api, op, func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
	assert.Equal(t, http.StatusNoContent, api.Get("/pub").Code)
}

func TestMiddleware_LegacyPermissionDenied(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1", p: &Principal{AuthVersion: "v1", LegacyPermissionIDs: []int{3}}})
	api := setup(t, az, func(op *huma.Operation) error { return az.Protect(op, []int{12, 15}) })
	resp := api.Get("/x")
	assert.Equal(t, http.StatusForbidden, resp.Code)
	assert.Contains(t, resp.Body.String(), "insufficient_permissions")
}

func TestMiddleware_LegacyPermissionAllowed(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1", p: &Principal{AuthVersion: "v1", LegacyPermissionIDs: []int{15}}})
	api := setup(t, az, func(op *huma.Operation) error { return az.Protect(op, []int{12, 15}) })
	assert.Equal(t, http.StatusOK, api.Get("/x").Code)
}

func TestMiddleware_V2PassesLegacyCheck(t *testing.T) {
	az := newAZ(t, enabled,
		&fakeResolver{name: "v2", p: &Principal{AuthVersion: "v2", OrganizationID: "org"}},
		&fakeResolver{name: "v1", err: ErrNoCredentials})
	api := setup(t, az, func(op *huma.Operation) error { return az.Protect(op, []int{12}) })
	assert.Equal(t, http.StatusOK, api.Get("/x").Code)
}

func TestMiddleware_AssetRequired(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v2", p: &Principal{AuthVersion: "v2", OrganizationID: "org"}})
	api := setup(t, az, func(op *huma.Operation) error { RequireAsset(op); return nil })
	resp := api.Get("/x")
	assert.Equal(t, http.StatusForbidden, resp.Code)
	assert.Contains(t, resp.Body.String(), "asset_required")
}

func TestMiddleware_ResolverOrder(t *testing.T) {
	v2 := &fakeResolver{name: "v2", p: &Principal{AuthVersion: "v2", OrganizationID: "org"}}
	v1 := &fakeResolver{name: "v1", p: &Principal{AuthVersion: "v1"}}
	az := newAZ(t, enabled, v1, v2)
	api := setup(t, az, nil)
	resp := api.Get("/x")
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), `"v2"`)
	assert.Equal(t, 0, v1.calls)
}

func TestProtect_EmptyLegacyFailsWhenV1Enabled(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1"})
	op := huma.Operation{OperationID: "create-user"}
	err := az.Protect(&op, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create-user")
}

func TestProtect_EmptyLegacyOKWithoutV1(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v2"})
	op := huma.Operation{OperationID: "create-user"}
	assert.NoError(t, az.Protect(&op, nil))
}

func TestNew_DisabledOutsideLocalNeedsAllowAnonymous(t *testing.T) {
	_, err := New(Config{Enabled: false}, config.EnvPrd, discard)
	require.ErrorContains(t, err, "AUTH_ALLOW_ANONYMOUS")

	_, err = New(Config{Enabled: false, AllowAnonymous: true}, config.EnvPrd, discard)
	require.NoError(t, err)

	_, err = New(Config{Enabled: false}, config.EnvLocal, discard)
	require.NoError(t, err)
}

func TestNew_NoMatchingResolverCountsAsDisabled(t *testing.T) {
	_, err := New(Config{Enabled: true, Resolvers: []string{"v1"}}, config.EnvDev, discard, &fakeResolver{name: "v2"})
	require.ErrorContains(t, err, "AUTH_ALLOW_ANONYMOUS")
}

func TestMiddleware_AnonymousModePassesProtectedRoutes(t *testing.T) {
	az, err := New(Config{Enabled: false}, config.EnvLocal, discard)
	require.NoError(t, err)
	api := setup(t, az, func(op *huma.Operation) error { return az.Protect(op, []int{12}) })
	resp := api.Get("/x")
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Contains(t, resp.Body.String(), "anonymous")
}

func TestNew_UnknownResolverNameFails(t *testing.T) {
	_, err := New(Config{Enabled: true, Resolvers: []string{"v3"}}, config.EnvDev, discard, &fakeResolver{name: "v1"})
	assert.Error(t, err)
	assert.False(t, errors.Is(err, ErrNoCredentials))
}

// Fail-closed: a v1 caller on a route registered without Protect has no permission to check, so it is denied.
func TestMiddleware_V1DeniedOnRouteWithoutProtect(t *testing.T) {
	az := newAZ(t, enabled, &fakeResolver{name: "v1", p: &Principal{AuthVersion: "v1", LegacyPermissionIDs: []int{1}}})
	api := setup(t, az, nil)
	resp := api.Get("/x")
	assert.Equal(t, http.StatusForbidden, resp.Code)
	assert.Contains(t, resp.Body.String(), "insufficient_permissions")
}

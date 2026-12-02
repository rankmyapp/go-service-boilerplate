package user

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
)

var limits = PageLimits{Default: 20, Max: 100}

func newAPI(t *testing.T, repo Repository) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	az, err := auth.New(auth.Config{Enabled: false}, config.EnvLocal, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	api.UseMiddleware(az.Middleware(api))
	require.NoError(t, Register(api, NewService(repo, clock), az, Permissions{}, limits))
	return api
}

func TestCreate_Returns201(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().
		Create(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, u *User) error { u.ID = "id-1"; return nil })
	resp := newAPI(t, repo).Post("/users", map[string]any{"name": "Ana", "email": "ana@example.com"})
	assert.Equal(t, http.StatusCreated, resp.Code)
	assert.Contains(t, resp.Body.String(), `"id":"id-1"`)
	assert.Contains(t, resp.Body.String(), `"created_at"`)
}

func TestCreate_ValidationIs422(t *testing.T) {
	resp := newAPI(t, NewMockRepository(t)).Post("/users", map[string]any{"name": "", "email": "nope"})
	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	assert.Contains(t, resp.Body.String(), "body.email")
}

func TestCreate_DuplicateJSONKeyIsClientError(t *testing.T) {
	resp := newAPI(t, NewMockRepository(t)).Post("/users",
		strings.NewReader(`{"name":"a","name":"b","email":"a@b.co"}`))
	assert.GreaterOrEqual(t, resp.Code, 400)
	assert.Less(t, resp.Code, 500)
}

func TestCreate_EmailTakenIs409(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().Create(mock.Anything, mock.Anything).Return(ErrEmailTaken)
	resp := newAPI(t, repo).Post("/users", map[string]any{"name": "Ana", "email": "ana@example.com"})
	assert.Equal(t, http.StatusConflict, resp.Code)
}

func TestGet_NotFoundIs404Problem(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().Get(mock.Anything, "x").Return(nil, ErrNotFound)
	resp := newAPI(t, repo).Get("/users/x")
	assert.Equal(t, http.StatusNotFound, resp.Code)
	assert.Contains(t, resp.Body.String(), "user not found")
}

func TestGet_RepoFailureHidesDetail(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().Get(mock.Anything, "x").Return(nil, errors.New("mongo boom"))
	resp := newAPI(t, repo).Get("/users/x")
	assert.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.NotContains(t, resp.Body.String(), "mongo")
}

func TestList_GarbageCursorIs422(t *testing.T) {
	resp := newAPI(t, NewMockRepository(t)).Get("/users?cursor=%25%25%25")
	assert.Equal(t, http.StatusUnprocessableEntity, resp.Code)
}

func TestList_EmptyIsEmptyArray(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().List(mock.Anything, "", 21).Return(nil, nil)
	resp := newAPI(t, repo).Get("/users")
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.JSONEq(t, `{"items":[]}`, strings.TrimSpace(resp.Body.String()))
}

func TestDelete_Returns204(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().Delete(mock.Anything, "x").Return(nil)
	assert.Equal(t, http.StatusNoContent, newAPI(t, repo).Delete("/users/x").Code)
}

type v1Only struct{}

func (v1Only) Name() string                                  { return auth.VersionV1 }
func (v1Only) Resolve(auth.Headers) (*auth.Principal, error) { return nil, auth.ErrNoCredentials }

func TestRegister_FailsWithoutPermsWhenV1(t *testing.T) {
	_, api := humatest.New(t)
	az, err := auth.New(
		auth.Config{Enabled: true, Resolvers: []string{"v1"}},
		config.EnvPrd,
		slog.New(slog.DiscardHandler),
		v1Only{},
	)
	require.NoError(t, err)
	err = Register(api, NewService(NewMockRepository(t), clock), az, Permissions{}, limits)
	assert.ErrorContains(t, err, "create-user")
}

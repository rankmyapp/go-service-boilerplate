package apperr

import (
	"errors"
	"fmt"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToHuma(t *testing.T) {
	notFound := New(KindNotFound, "user not found")
	cases := []struct {
		name   string
		err    error
		status int
		detail string
	}{
		{"sentinel", notFound, 404, "user not found"},
		{"wrapped sentinel", fmt.Errorf("repo: %w", notFound), 404, "user not found"},
		{"invalid", New(KindInvalid, "bad cursor"), 422, "bad cursor"},
		{"conflict", New(KindConflict, "taken"), 409, "taken"},
		{"forbidden", New(KindForbidden, "no"), 403, "no"},
		{"unauthorized", New(KindUnauthorized, "who"), 401, "who"},
		{"unknown error hides detail", errors.New("mongo: connection refused"), 500, "internal server error"},
		{"internal kind hides detail", Wrap(KindInternal, "db down", errors.New("x")), 500, "internal server error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			se := ToHuma(t.Context(), c.err)
			assert.Equal(t, c.status, se.GetStatus())
			model, ok := se.(*huma.ErrorModel)
			require.True(t, ok)
			assert.Equal(t, c.detail, model.Detail)
		})
	}
}

func TestError_IsThroughWrap(t *testing.T) {
	base := New(KindConflict, "email taken")
	wrapped := Wrap(KindConflict, "create user", base)
	assert.ErrorIs(t, wrapped, base)
	assert.NotErrorIs(t, New(KindConflict, "email taken"), base, "distinct sentinels must not match")
}

func TestStatus(t *testing.T) {
	assert.Equal(t, 500, Status(Kind(99)))
}

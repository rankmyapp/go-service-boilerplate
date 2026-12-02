package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
	"github.com/rankmyapp/go-service-boilerplate/internal/platform/pagination"
)

var fixedNow = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

func clock() time.Time { return fixedNow }

func TestService_CreateSetsTimestamps(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(u *User) bool {
		return u.Name == "Ana" && u.Email == "ana@example.com" && u.CreatedAt.Equal(fixedNow) &&
			u.UpdatedAt.Equal(fixedNow)
	})).RunAndReturn(func(_ context.Context, u *User) error { u.ID = "id-1"; return nil })

	u, err := NewService(repo, clock).Create(t.Context(), "Ana", "ana@example.com")
	require.NoError(t, err)
	assert.Equal(t, "id-1", u.ID)
}

func TestService_ListPaginates(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().List(mock.Anything, "", 3).Return([]User{{ID: "a"}, {ID: "b"}, {ID: "c"}}, nil)

	page, err := NewService(repo, clock).List(t.Context(), pagination.Request{Limit: 2})
	require.NoError(t, err)
	assert.Len(t, page.Items, 2)
	assert.NotEmpty(t, page.NextCursor)
}

func TestService_ListInvalidCursor(t *testing.T) {
	repo := NewMockRepository(t)
	_, err := NewService(repo, clock).List(t.Context(), pagination.Request{Limit: 2, Cursor: "%%%"})
	e, ok := errors.AsType[*apperr.Error](err)
	require.True(t, ok)
	assert.Equal(t, apperr.KindInvalid, e.Kind)
}

func TestService_UpdateNotFound(t *testing.T) {
	repo := NewMockRepository(t)
	repo.EXPECT().Update(mock.Anything, mock.Anything).Return(ErrNotFound)
	_, err := NewService(repo, clock).Update(t.Context(), "id", "n", "e@x.com")
	assert.ErrorIs(t, err, ErrNotFound)
}

func pageReq(limit int, cursor string) pagination.Request {
	return pagination.Request{Limit: limit, Cursor: cursor}
}

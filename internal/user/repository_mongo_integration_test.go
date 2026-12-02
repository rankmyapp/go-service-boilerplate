//go:build integration

package user

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcmongo "github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var testClient *mongo.Client

func TestMain(m *testing.M) {
	ctx := context.Background()
	c, err := tcmongo.Run(ctx, "mongo:8")
	if err != nil {
		panic(err)
	}
	uri, err := c.ConnectionString(ctx)
	if err != nil {
		panic(err)
	}
	testClient, err = mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		panic(err)
	}
	code := m.Run()
	_ = testClient.Disconnect(ctx)
	_ = c.Terminate(ctx)
	os.Exit(code)
}

func newRepo(t *testing.T) *MongoRepository {
	t.Helper()
	r := NewMongoRepository(testClient.Database(fmt.Sprintf("t_%d", time.Now().UnixNano())))
	require.NoError(t, r.EnsureIndexes(t.Context()))
	return r
}

func TestMongoRepository_CRUD(t *testing.T) {
	r := newRepo(t)
	ctx := t.Context()
	now := time.Now().UTC().Truncate(time.Millisecond)

	u := &User{Name: "Ana", Email: "ana@example.com", CreatedAt: now, UpdatedAt: now}
	require.NoError(t, r.Create(ctx, u))
	require.NotEmpty(t, u.ID)

	got, err := r.Get(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "Ana", got.Name)
	assert.True(t, got.CreatedAt.Equal(now))

	upd := &User{ID: u.ID, Name: "Ana B", Email: "anab@example.com", UpdatedAt: now.Add(time.Minute)}
	require.NoError(t, r.Update(ctx, upd))
	assert.Equal(t, "Ana B", upd.Name)
	assert.True(t, upd.CreatedAt.Equal(now), "update fills stored fields")

	require.NoError(t, r.Delete(ctx, u.ID))
	_, err = r.Get(ctx, u.ID)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.ErrorIs(t, r.Delete(ctx, u.ID), ErrNotFound)
	assert.ErrorIs(t, r.Update(ctx, &User{ID: u.ID, Name: "x", Email: "x@x.co"}), ErrNotFound)
}

func TestMongoRepository_InvalidID(t *testing.T) {
	r := newRepo(t)
	_, err := r.Get(t.Context(), "not-an-objectid")
	assert.ErrorIs(t, err, ErrInvalidID)
	_, err = r.List(t.Context(), "zzz", 10)
	assert.ErrorIs(t, err, ErrInvalidID)
}

func TestMongoRepository_DuplicateEmail(t *testing.T) {
	r := newRepo(t)
	require.NoError(t, r.Create(t.Context(), &User{Name: "a", Email: "dup@example.com"}))
	assert.ErrorIs(t, r.Create(t.Context(), &User{Name: "b", Email: "dup@example.com"}), ErrEmailTaken)
}

func TestMongoRepository_ListPagesWithoutRepeats(t *testing.T) {
	r := newRepo(t)
	svc := NewService(r, time.Now)
	for i := range 5 {
		_, err := svc.Create(t.Context(), fmt.Sprintf("u%d", i), fmt.Sprintf("u%d@example.com", i))
		require.NoError(t, err)
	}

	seen := map[string]bool{}
	cursor := ""
	for range 10 {
		page, err := svc.List(t.Context(), pageReq(2, cursor))
		require.NoError(t, err)
		for _, u := range page.Items {
			assert.False(t, seen[u.ID], "repeated %s", u.ID)
			seen[u.ID] = true
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	assert.Len(t, seen, 5)
}

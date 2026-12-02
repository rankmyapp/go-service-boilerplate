package pagination

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
)

func id(s string) string { return s }

func TestBuild_SetsNextCursorWhenMore(t *testing.T) {
	r := Request{Limit: 2}
	p := r.Build([]string{"a", "b", "c"}, id)
	assert.Equal(t, []string{"a", "b"}, p.Items)

	after, err := Request{Cursor: p.NextCursor}.AfterID()
	require.NoError(t, err)
	assert.Equal(t, "b", after)
}

func TestBuild_LastPageHasNoCursor(t *testing.T) {
	p := Request{Limit: 2}.Build([]string{"a", "b"}, id)
	assert.Equal(t, []string{"a", "b"}, p.Items)
	assert.Empty(t, p.NextCursor)
}

func TestBuild_EmptyIsEmptySlice(t *testing.T) {
	p := Request{Limit: 2}.Build[string](nil, id)
	b, err := json.Marshal(p)
	require.NoError(t, err)
	assert.JSONEq(t, `{"items":[]}`, string(b))
}

func TestAfterID_EmptyCursor(t *testing.T) {
	after, err := Request{}.AfterID()
	require.NoError(t, err)
	assert.Empty(t, after)
}

func TestAfterID_Garbage(t *testing.T) {
	_, err := Request{Cursor: "%%%"}.AfterID()
	e, ok := errors.AsType[*apperr.Error](err)
	require.True(t, ok)
	assert.Equal(t, apperr.KindInvalid, e.Kind)
}

func TestNormalize(t *testing.T) {
	assert.Equal(t, 20, Request{Limit: 0}.Normalize(20, 100).Limit)
	assert.Equal(t, 100, Request{Limit: 500}.Normalize(20, 100).Limit)
	assert.Equal(t, 10, Request{Limit: 10}.Normalize(20, 100).Limit)
}

func BenchmarkBuild(b *testing.B) {
	items := make([]string, 101)
	for i := range items {
		items[i] = "id"
	}
	r := Request{Limit: 100}
	for b.Loop() {
		_ = r.Build(items, id)
	}
}

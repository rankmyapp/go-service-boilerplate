// Package pagination implements opaque cursor pagination (keyset by id).
//
// The repository returns up to Limit+1 items ordered by id, starting after
// AfterID; Build trims the extra item and emits the next cursor. This avoids
// skip/offset, which gets slower as pages go deeper.
package pagination

import (
	"encoding/base64"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/apperr"
)

// ErrInvalidCursor is returned when the cursor cannot be decoded.
var ErrInvalidCursor = apperr.New(apperr.KindInvalid, "invalid cursor")

// Request is embedded in Huma input structs.
type Request struct {
	Limit  int    `query:"limit"  minimum:"0" doc:"Items per page (server clamps to its maximum)"`
	Cursor string `query:"cursor"             doc:"Opaque cursor from next_cursor of the previous page"`
}

// Page is a page of items plus the cursor of the next page ("" on the last one).
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitzero"`
}

// Normalize applies defaultLimit when Limit is not set and clamps to maxLimit.
func (r Request) Normalize(defaultLimit, maxLimit int) Request {
	switch {
	case r.Limit <= 0:
		r.Limit = defaultLimit
	case r.Limit > maxLimit:
		r.Limit = maxLimit
	}
	return r
}

// AfterID decodes the cursor. An empty cursor means the first page.
func (r Request) AfterID() (string, error) {
	if r.Cursor == "" {
		return "", nil
	}
	b, err := base64.RawURLEncoding.DecodeString(r.Cursor)
	if err != nil || len(b) == 0 {
		return "", ErrInvalidCursor
	}
	return string(b), nil
}

// Build turns up to Limit+1 items into a page. idOf returns the keyset id
// of an item, which becomes the next cursor.
func (r Request) Build[T any](items []T, idOf func(T) string) Page[T] {
	page := Page[T]{Items: items}
	if page.Items == nil {
		page.Items = []T{}
	}
	if r.Limit > 0 && len(page.Items) > r.Limit {
		page.Items = page.Items[:r.Limit]
		last := page.Items[len(page.Items)-1]
		page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(idOf(last)))
	}
	return page
}

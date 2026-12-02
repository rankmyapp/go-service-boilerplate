// Package auth resolves who is calling (the Principal) and enforces route
// guards. Handlers and services only see the Principal, never the raw token
// or headers, so auth v1 (legacy JWT) and v2 (Samurai via Kong) can coexist.
//
// The model follows mi-insights-service/pkg/identity.
package auth

import (
	"context"
	"errors"
)

// Auth versions.
const (
	VersionV1        = "v1"
	VersionV2        = "v2"
	VersionAnonymous = "anonymous"
)

// Principal is the resolved identity of the caller.
type Principal struct {
	// AuthVersion is "v1", "v2" or "anonymous". For logs only: business code
	// must not branch on it.
	AuthVersion string
	// UserSub is the user id (v1: legacy numeric userId as a string).
	UserSub string
	// OrganizationID is the Samurai organization (v2, x-organization-id).
	OrganizationID string
	// AssetID is the asset Kong resolved for asset-scoped routes (v2, x-asset-id).
	AssetID string
	// CompanyIDs are the legacy company ids (v1 `companies` claim).
	CompanyIDs []int
	// LegacyPermissionIDs are the v1 `permissions` claim.
	LegacyPermissionIDs []int
}

// ErrNoCredentials means a resolver found no credentials of its kind; the
// next resolver is tried. It never produces an open Principal.
var ErrNoCredentials = errors.New("auth: no credentials")

// Headers is the read access a resolver needs (huma.Context satisfies it).
type Headers interface {
	Header(name string) string
}

// Resolver resolves a Principal for one auth model.
// Errors other than ErrNoCredentials answer 401; if the error has a
// Code() string method, the code is sent as the problem detail.
type Resolver interface {
	Name() string
	Resolve(h Headers) (*Principal, error)
}

type principalKey struct{}

// FromContext returns the Principal of the request.
func FromContext(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(*Principal)
	return p, ok
}

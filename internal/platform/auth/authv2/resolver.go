// Package authv2 resolves Samurai identities from the headers that Kong's
// gateway-access plugin writes (module "auth-v2").
//
// The service does not validate any JWT here: Kong authenticates the caller,
// enforces the route's required_features and injects x-organization-id (and
// x-asset-id on asset-scoped routes), stripping same-named headers sent by
// the client.
//
// PRE-CONDITION: this is only safe when Kong is the only way to reach the
// service. Apply the NetworkPolicy from the README so that only the Kong
// namespace can open connections to the pod.
package authv2

import (
	"strings"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
)

// Headers injected by Kong.
const (
	HeaderOrganizationID = "x-organization-id"
	HeaderAssetID        = "x-asset-id"
)

// Resolver implements auth.Resolver for v2.
type Resolver struct{}

// New returns the v2 resolver.
func New() *Resolver { return &Resolver{} }

// Name implements auth.Resolver.
func (*Resolver) Name() string { return auth.VersionV2 }

// Resolve implements auth.Resolver. Without x-organization-id there are no
// v2 credentials.
func (*Resolver) Resolve(h auth.Headers) (*auth.Principal, error) {
	org := strings.TrimSpace(h.Header(HeaderOrganizationID))
	if org == "" {
		return nil, auth.ErrNoCredentials
	}
	return &auth.Principal{
		AuthVersion:    auth.VersionV2,
		OrganizationID: org,
		AssetID:        strings.TrimSpace(h.Header(HeaderAssetID)),
	}, nil
}

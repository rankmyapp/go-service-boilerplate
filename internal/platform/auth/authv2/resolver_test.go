package authv2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
)

type headers map[string]string

func (h headers) Header(name string) string { return h[name] }

func TestResolve(t *testing.T) {
	r := New()
	assert.Equal(t, auth.VersionV2, r.Name())

	p, err := r.Resolve(headers{HeaderOrganizationID: "org-1", HeaderAssetID: "asset-9"})
	require.NoError(t, err)
	assert.Equal(t, &auth.Principal{AuthVersion: auth.VersionV2, OrganizationID: "org-1", AssetID: "asset-9"}, p)

	p, err = r.Resolve(headers{HeaderOrganizationID: "org-1"})
	require.NoError(t, err)
	assert.Empty(t, p.AssetID)
}

func TestResolve_NoOrganization(t *testing.T) {
	r := New()
	_, err := r.Resolve(headers{})
	assert.ErrorIs(t, err, auth.ErrNoCredentials)
	_, err = r.Resolve(headers{HeaderOrganizationID: "   ", HeaderAssetID: "a"})
	assert.ErrorIs(t, err, auth.ErrNoCredentials)
}

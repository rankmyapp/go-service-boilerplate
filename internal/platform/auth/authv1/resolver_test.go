package authv1

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
)

const secret = "test-secret"

type headers map[string]string

func (h headers) Header(name string) string { return h[name] }

func hs256(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return s
}

func valid() jwt.MapClaims {
	return jwt.MapClaims{
		"userId":      42,
		"permissions": []any{12, "15"},
		"companies":   []any{7},
		"exp":         time.Now().Add(time.Hour).Unix(),
	}
}

func bearer(tok string) headers { return headers{"Authorization": "Bearer " + tok} }

func newResolver(t *testing.T, cfg Config) *Resolver {
	t.Helper()
	r, err := New(cfg)
	require.NoError(t, err)
	return r
}

func TestResolve_HS256(t *testing.T) {
	r := newResolver(t, Config{JWTSecret: secret})
	p, err := r.Resolve(bearer(hs256(t, valid())))
	require.NoError(t, err)
	assert.Equal(t, auth.VersionV1, p.AuthVersion)
	assert.Equal(t, "42", p.UserSub)
	assert.Equal(t, []int{12, 15}, p.LegacyPermissionIDs)
	assert.Equal(t, []int{7}, p.CompanyIDs)
}

func TestResolve_RS256(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	pub := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))

	tok, err := jwt.NewWithClaims(jwt.SigningMethodRS256, valid()).SignedString(key)
	require.NoError(t, err)

	r := newResolver(t, Config{RSAPublicKey: pub})
	p, err := r.Resolve(bearer(tok))
	require.NoError(t, err)
	assert.Equal(t, "42", p.UserSub)
}

func TestResolve_Failures(t *testing.T) {
	expired := valid()
	expired["exp"] = time.Now().Add(-time.Minute).Unix()
	noExp := valid()
	delete(noExp, "exp")
	badUser := valid()
	badUser["userId"] = "abc"
	wrongIss := valid()
	wrongIss["iss"] = "someone-else"

	hs384, err := jwt.NewWithClaims(jwt.SigningMethodHS384, valid()).SignedString([]byte(secret))
	require.NoError(t, err)
	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, valid()).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	cases := []struct {
		name string
		cfg  Config
		tok  string
		want error
	}{
		{"expired", Config{JWTSecret: secret}, hs256(t, expired), ErrTokenExpired},
		{"missing exp", Config{JWTSecret: secret}, hs256(t, noExp), ErrInvalidToken},
		{"hs384 not accepted", Config{JWTSecret: secret}, hs384, ErrInvalidToken},
		{"alg none", Config{JWTSecret: secret}, none, ErrInvalidToken},
		{"wrong secret", Config{JWTSecret: "other"}, hs256(t, valid()), ErrInvalidToken},
		{"wrong issuer", Config{JWTSecret: secret, Issuer: "auth-service"}, hs256(t, wrongIss), ErrInvalidToken},
		{"bad userId", Config{JWTSecret: secret}, hs256(t, badUser), ErrInvalidClaims},
		{"garbage", Config{JWTSecret: secret}, "not-a-jwt", ErrInvalidToken},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := newResolver(t, c.cfg).Resolve(bearer(c.tok))
			assert.ErrorIs(t, err, c.want)
		})
	}
}

func TestResolve_IssuerIgnoredWhenNotConfigured(t *testing.T) {
	claims := valid()
	claims["iss"] = "anything"
	_, err := newResolver(t, Config{JWTSecret: secret}).Resolve(bearer(hs256(t, claims)))
	assert.NoError(t, err)
}

func TestResolve_ErrorsHaveCodes(t *testing.T) {
	assert.Equal(t, "token_expired", ErrTokenExpired.Code())
	assert.Equal(t, "invalid_token", ErrInvalidToken.Code())
	assert.Equal(t, "invalid_token_claims", ErrInvalidClaims.Code())
}

func TestResolve_Cookie(t *testing.T) {
	r := newResolver(t, Config{JWTSecret: secret, CookieName: "token"})
	p, err := r.Resolve(headers{"Cookie": "other=1; token=" + hs256(t, valid())})
	require.NoError(t, err)
	assert.Equal(t, "42", p.UserSub)
}

func TestResolve_NoCredentials(t *testing.T) {
	r := newResolver(t, Config{JWTSecret: secret, CookieName: "token"})
	_, err := r.Resolve(headers{})
	assert.ErrorIs(t, err, auth.ErrNoCredentials)
	_, err = r.Resolve(headers{"Authorization": "Basic abc"})
	assert.ErrorIs(t, err, auth.ErrNoCredentials)
}

func TestResolve_CompressedToken(t *testing.T) {
	raw, err := json.Marshal(hs256(t, valid()))
	require.NoError(t, err)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err = zw.Write(raw)
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	p, err := newResolver(t, Config{JWTSecret: secret}).Resolve(bearer(base64.StdEncoding.EncodeToString(buf.Bytes())))
	require.NoError(t, err)
	assert.Equal(t, "42", p.UserSub)
}

func TestResolve_PermissionsCSV(t *testing.T) {
	claims := valid()
	claims["permissions"] = "12, 15"
	p, err := newResolver(t, Config{JWTSecret: secret}).Resolve(bearer(hs256(t, claims)))
	require.NoError(t, err)
	assert.Equal(t, []int{12, 15}, p.LegacyPermissionIDs)
}

func TestConfig_Validate(t *testing.T) {
	assert.Error(t, Config{}.Validate())
	assert.NoError(t, Config{JWTSecret: "x"}.Validate())
	_, err := New(Config{RSAPublicKey: "not pem"})
	assert.Error(t, err)
}

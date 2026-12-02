// Package authv1 resolves the legacy auth-service JWT (module "auth-v1").
//
// The token comes from "Authorization: Bearer <jwt>" or from a cookie. It may
// be URL-encoded and/or wrapped as base64(gzip(json string)), as the legacy
// front-ends send it. HS256 (shared secret) and RS256 (public key) are
// accepted; exp is required; iss and aud are checked only when configured.
package authv1

import (
	"bytes"
	"compress/gzip"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/auth"
)

// Config configures the v1 resolver.
type Config struct {
	JWTSecret    string `env:"AUTH_V1_JWT_SECRET"`
	RSAPublicKey string `env:"AUTH_V1_RSA_PUBLIC_KEY"`
	Issuer       string `env:"AUTH_V1_ISSUER"`
	Audience     string `env:"AUTH_V1_AUDIENCE"`
	CookieName   string `env:"AUTH_V1_COOKIE_NAME"`
}

// Validate requires at least one verification key.
func (c Config) Validate() error {
	if strings.TrimSpace(c.JWTSecret) == "" && strings.TrimSpace(c.RSAPublicKey) == "" {
		return errors.New("auth v1: AUTH_V1_JWT_SECRET or AUTH_V1_RSA_PUBLIC_KEY is required")
	}
	return nil
}

// Error is a resolver error with a client-safe code.
type Error struct{ code string }

func (e *Error) Error() string { return "auth v1: " + e.code }

// Code is sent as the 401 problem detail.
func (e *Error) Code() string { return e.code }

var (
	ErrTokenExpired  = &Error{"token_expired"}
	ErrInvalidToken  = &Error{"invalid_token"}
	ErrInvalidClaims = &Error{"invalid_token_claims"}
)

// Resolver implements auth.Resolver for v1 tokens.
type Resolver struct {
	cfg     Config
	secret  []byte
	rsaKey  *rsa.PublicKey
	parser  *jwt.Parser
	methods []string
}

// New builds the resolver, parsing the RSA public key if given.
func New(cfg Config) (*Resolver, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	r := &Resolver{cfg: cfg}
	if s := strings.TrimSpace(cfg.JWTSecret); s != "" {
		r.secret = []byte(s)
		r.methods = append(r.methods, jwt.SigningMethodHS256.Alg())
	}
	if k := strings.TrimSpace(cfg.RSAPublicKey); k != "" {
		key, err := jwt.ParseRSAPublicKeyFromPEM([]byte(k))
		if err != nil {
			return nil, fmt.Errorf("auth v1: AUTH_V1_RSA_PUBLIC_KEY: %w", err)
		}
		r.rsaKey = key
		r.methods = append(r.methods, jwt.SigningMethodRS256.Alg())
	}
	opts := []jwt.ParserOption{jwt.WithValidMethods(r.methods), jwt.WithExpirationRequired()}
	if cfg.Issuer != "" {
		opts = append(opts, jwt.WithIssuer(cfg.Issuer))
	}
	if cfg.Audience != "" {
		opts = append(opts, jwt.WithAudience(cfg.Audience))
	}
	r.parser = jwt.NewParser(opts...)
	return r, nil
}

// Name implements auth.Resolver.
func (r *Resolver) Name() string { return auth.VersionV1 }

// Resolve implements auth.Resolver.
func (r *Resolver) Resolve(h auth.Headers) (*auth.Principal, error) {
	raw := r.token(h)
	if raw == "" {
		return nil, auth.ErrNoCredentials
	}
	raw = unwrapCompressed(unescape(raw))

	claims := jwt.MapClaims{}
	_, err := r.parser.ParseWithClaims(raw, claims, r.key)
	if errors.Is(err, jwt.ErrTokenExpired) {
		return nil, ErrTokenExpired
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	userID, ok := toInt(claims["userId"])
	if !ok || userID <= 0 {
		return nil, ErrInvalidClaims
	}
	return &auth.Principal{
		AuthVersion:         auth.VersionV1,
		UserSub:             strconv.Itoa(userID),
		CompanyIDs:          toInts(claims["companies"]),
		LegacyPermissionIDs: toInts(claims["permissions"]),
	}, nil
}

func (r *Resolver) key(t *jwt.Token) (any, error) {
	switch t.Method.Alg() {
	case jwt.SigningMethodHS256.Alg():
		if r.secret != nil {
			return r.secret, nil
		}
	case jwt.SigningMethodRS256.Alg():
		if r.rsaKey != nil {
			return r.rsaKey, nil
		}
	}
	return nil, errors.New("no key for algorithm")
}

func (r *Resolver) token(h auth.Headers) string {
	if scheme, tok, ok := strings.Cut(strings.TrimSpace(h.Header("Authorization")), " "); ok &&
		strings.EqualFold(scheme, "Bearer") && strings.TrimSpace(tok) != "" {
		return strings.TrimSpace(tok)
	}
	if r.cfg.CookieName == "" {
		return ""
	}
	cookies, err := http.ParseCookie(h.Header("Cookie"))
	if err != nil {
		return ""
	}
	for _, c := range cookies {
		if c.Name == r.cfg.CookieName {
			return c.Value
		}
	}
	return ""
}

func unescape(tok string) string {
	if d, err := url.PathUnescape(tok); err == nil && strings.TrimSpace(d) != "" {
		return strings.TrimSpace(d)
	}
	return tok
}

// unwrapCompressed decodes base64(gzip(json string)); on any failure the
// token is returned unchanged.
func unwrapCompressed(tok string) string {
	b, err := base64.StdEncoding.DecodeString(tok)
	if err != nil {
		return tok
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return tok
	}
	defer zr.Close()
	payload, err := io.ReadAll(io.LimitReader(zr, 64<<10))
	if err != nil {
		return tok
	}
	var s string
	if json.Unmarshal(payload, &s) != nil || strings.TrimSpace(s) == "" {
		return tok
	}
	return strings.TrimSpace(s)
}

func toInt(v any) (int, bool) {
	switch x := v.(type) {
	case float64:
		i := int(x)
		return i, float64(i) == x
	case json.Number:
		i, err := strconv.Atoi(x.String())
		return i, err == nil
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(x))
		return i, err == nil
	case int:
		return x, true
	case int64:
		return int(x), true
	}
	return 0, false
}

func toInts(v any) []int {
	var items []any
	switch x := v.(type) {
	case []any:
		items = x
	case string:
		for part := range strings.SplitSeq(x, ",") {
			items = append(items, part)
		}
	default:
		return nil
	}
	out := make([]int, 0, len(items))
	for _, it := range items {
		if i, ok := toInt(it); ok && i > 0 {
			out = append(out, i)
		}
	}
	return out
}

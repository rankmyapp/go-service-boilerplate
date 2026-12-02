package auth

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/rankmyapp/go-service-boilerplate/internal/platform/config"
)

// Config configures authentication.
type Config struct {
	Enabled        bool     `env:"AUTH_ENABLED"         envDefault:"true"`
	AllowAnonymous bool     `env:"AUTH_ALLOW_ANONYMOUS"`
	Resolvers      []string `env:"AUTH_RESOLVERS"       envDefault:"v2,v1"`
}

const (
	metaPublic = "auth.public"
	metaLegacy = "auth.legacy"
	metaAsset  = "auth.asset"
)

// Authorizer resolves Principals and enforces route guards. Every Huma
// operation is authenticated unless marked with Public.
type Authorizer struct {
	resolvers []Resolver
	anonymous bool
}

// New keeps the resolvers named in cfg.Resolvers (in that order) among the
// available ones. With auth disabled, or no resolver active, it runs in
// anonymous mode, which outside APP_ENV=local requires AUTH_ALLOW_ANONYMOUS.
func New(cfg Config, env config.Env, logger *slog.Logger, available ...Resolver) (*Authorizer, error) {
	az := &Authorizer{}
	if cfg.Enabled {
		for _, name := range cfg.Resolvers {
			i := slices.IndexFunc(available, func(r Resolver) bool { return r.Name() == name })
			if i < 0 {
				if name == VersionV1 || name == VersionV2 {
					continue // module removed by setup or not wired
				}
				return nil, fmt.Errorf("auth: unknown resolver %q in AUTH_RESOLVERS", name)
			}
			az.resolvers = append(az.resolvers, available[i])
		}
	}
	if len(az.resolvers) == 0 {
		if env != config.EnvLocal && !cfg.AllowAnonymous {
			return nil, errors.New("auth: auth disabled outside local requires AUTH_ALLOW_ANONYMOUS=true")
		}
		az.anonymous = true
		logger.Warn("auth disabled: all routes are anonymous")
	}
	return az, nil
}

// LegacyEnabled reports whether the v1 resolver is active.
func (a *Authorizer) LegacyEnabled() bool {
	return slices.ContainsFunc(a.resolvers, func(r Resolver) bool { return r.Name() == VersionV1 })
}

// Protect sets the legacy permission ids a route requires. When v1 is
// active an empty list is a startup error: routes are never open by mistake.
func (a *Authorizer) Protect(op *huma.Operation, legacyIDs []int) error {
	if a.LegacyEnabled() && len(legacyIDs) == 0 {
		return fmt.Errorf(
			"auth: route %s: legacy permissions required (set its AUTH_V1_PERMISSIONS_* variable)",
			op.OperationID,
		)
	}
	setMeta(op, metaLegacy, slices.Clone(legacyIDs))
	op.Security = append(op.Security, map[string][]string{"BearerAuth": {}})
	return nil
}

// Public marks an operation as reachable without credentials.
func Public(op *huma.Operation) { setMeta(op, metaPublic, true) }

// RequireAsset makes a v2 request without x-asset-id answer 403.
func RequireAsset(op *huma.Operation) { setMeta(op, metaAsset, true) }

func setMeta(op *huma.Operation, key string, v any) {
	if op.Metadata == nil {
		op.Metadata = map[string]any{}
	}
	op.Metadata[key] = v
}

// Middleware authenticates and authorizes every operation of api.
func (a *Authorizer) Middleware(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		op := ctx.Operation()
		if public, _ := op.Metadata[metaPublic].(bool); public {
			next(ctx)
			return
		}
		if a.anonymous {
			next(huma.WithValue(ctx, principalKey{}, &Principal{AuthVersion: VersionAnonymous}))
			return
		}

		p, err := a.resolve(ctx)
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, errorCode(err))
			return
		}
		if code := authorize(p, op); code != "" {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, code)
			return
		}
		next(huma.WithValue(ctx, principalKey{}, p))
	}
}

func (a *Authorizer) resolve(h Headers) (*Principal, error) {
	for _, r := range a.resolvers {
		p, err := r.Resolve(h)
		if errors.Is(err, ErrNoCredentials) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, errors.New("auth: resolver returned no principal")
		}
		return p, nil
	}
	return nil, ErrNoCredentials
}

// authorize returns a 403 code, or "" when allowed.
func authorize(p *Principal, op *huma.Operation) string {
	if required, _ := op.Metadata[metaAsset].(bool); required && p.AuthVersion == VersionV2 && p.AssetID == "" {
		return "asset_required"
	}
	// v2: Kong's gateway-access already enforced the route's features.
	if p.AuthVersion != VersionV1 {
		return ""
	}
	ids, protected := op.Metadata[metaLegacy].([]int)
	if !protected {
		// Fail-closed: a route registered without Protect has no permission list to check.
		return "insufficient_permissions"
	}
	if len(ids) == 0 {
		return "" // only possible when v1 is not active (Protect rejects it otherwise)
	}
	for _, have := range p.LegacyPermissionIDs {
		if slices.Contains(ids, have) {
			return ""
		}
	}
	return "insufficient_permissions"
}

// codedError is implemented by resolver errors that carry a client-safe code.
type codedError interface {
	error
	Code() string
}

func errorCode(err error) string {
	if errors.Is(err, ErrNoCredentials) {
		return "unauthenticated"
	}
	if c, ok := errors.AsType[codedError](err); ok {
		return c.Code()
	}
	return "invalid_credentials"
}

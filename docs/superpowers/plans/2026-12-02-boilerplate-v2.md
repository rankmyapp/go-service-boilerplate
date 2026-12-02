# go-service-boilerplate v2 — Plano de Implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reescrever o `go-service-boilerplate` como template novo (Go 1.27, pasta por feature, Huma sobre Gin, mongo-driver v2, OTEL, auth v1/v2, setup com módulos opcionais).

**Architecture:** Núcleo fixo em `internal/platform/` (nunca importa features); features em `internal/<feature>/` (`user` e `export` são exemplos); wiring explícito em `cmd/api/`. Cada módulo opcional fica entre marcadores `setup:begin/end`, que o `cmd/setup` remove.

**Tech Stack:** Go 1.27, Gin, Huma v2 (`humagin`), caarlos0/env v11, godotenv, mongo-driver v2, golang-jwt v5, OpenTelemetry, slog, x/sync, go-redis v9, testify, mockery v3, testcontainers-go, golangci-lint v2, lefthook, air, govulncheck.

**Spec:** `docs/superpowers/specs/2026-12-01-boilerplate-v2-design.md` (ler junto; as seções citadas como §N são de lá).

## Global Constraints

- Branch `feat/boilerplate-v2`. **Commits só com OK do usuário** (regra do `CLAUDE.md` do repo; ele pode autorizar todos de uma vez no início). Nunca `push`, tag ou PR sem pedido explícito.
- `go.mod`: `module github.com/rankmyapp/go-service-boilerplate`, `go 1.27`. Um único `go.mod`.
- Diretiva `tool`: mockery v3, lefthook, air, govulncheck. golangci-lint **não** entra no `go.mod` (binário via script oficial, versão fixa no Makefile).
- `internal/platform/**` nunca importa `internal/user`, `internal/export` nem `cmd/**`.
- Model de feature sem tags `json`/`bson`; DTOs no handler, documento bson no repositório.
- JSON snake_case. Prefixo de API `/api/v1`. Erros em RFC 9457 (`huma.ErrorModel`). 401 = não autenticado, 403 = sem permissão.
- Nunca devolver `err.Error()` de erro interno ao cliente. Nunca logar token, header `Authorization`, cookie ou URI de banco.
- `ctx` sempre primeiro parâmetro; sem `context.Background()` em caminho de request.
- Testes de integração com build tag `integration` (testcontainers); `go test ./...` roda só unidade e não precisa de Docker.
- Marcadores do setup: Go `// setup:begin <mod>` / `// setup:end <mod>`; YAML/.env/Makefile `# setup:begin <mod>` / `# setup:end <mod>`. Módulos: `auth-v1`, `auth-v2`, `cache-redis`, `example-user`, `example-export`.
- Versões exatas de libs/ferramentas: a mais recente estável no momento da implementação.
- Docs em pt-BR.

## Review Focus

1. **Cursor de paginação adulterado ou lixo** (`?cursor=%%%`) → 422 problem+json, nunca 500. Teste em Task 6 e Task 13.
2. **Duas conexões Mongo com o mesmo URI e pool diferente** → um client só; log `warn` dizendo que a config de pool da segunda foi ignorada. Teste em Task 7.
3. **Cliente desconecta no meio do download/SSE** → handler para (ctx cancelado), sem goroutine presa. Teste em Task 14.
4. **SIGTERM com request em andamento** → request termina (dentro do timeout de shutdown) antes dos closers rodarem. Teste em Task 8.
5. **Setup rodado de novo após falha parcial / arquivo sem marcadores / marcador sem par** → sem marcador = no-op; `begin` sem `end` = erro com arquivo e linha, sem alterar nada. Teste em Task 16.

---

### Task 1: Limpar a árvore e criar o esqueleto do módulo

**Files:**
- Delete: `config/`, `models/`, `pkg/`, `internal/handlers/`, `internal/usecase/`, `internal/repository/`, `internal/middleware/`, `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`, `docs/export-strategy.md`, `export-flow.http`, `.claude/settings.local.json` (local, não versionado — conferir com `git ls-files` antes)
- Referência para portar na Task 14: o código antigo fica acessível por `git show 2737304:pkg/export/<...>` (último commit da v1); não copiar nada.
- Create: `go.mod`, `cmd/api/main.go`
- Modify: `.gitignore` (adicionar `tmp/`, `bin/`, `coverage.*`)

**Interfaces:**
- Produces: módulo `github.com/rankmyapp/go-service-boilerplate`; `cmd/api/main.go` com `func main()` que chama `run(ctx, os.Getenv, os.Stdout) error` (stub retornando nil nesta task).

- [ ] **Step 1:** Remover os caminhos listados (`git rm -r`); manter `ai/`, `README.md`, `CLAUDE.md`, `docs/superpowers/`.
- [ ] **Step 2:** Recriar `go.mod` (`go mod init github.com/rankmyapp/go-service-boilerplate`, `go 1.27`) e adicionar ferramentas: `go get -tool github.com/vektra/mockery/v3@latest github.com/evilmartians/lefthook@latest github.com/air-verse/air@latest golang.org/x/vuln/cmd/govulncheck@latest`.
- [ ] **Step 3:** `cmd/api/main.go`: `signal.NotifyContext(ctx, SIGINT, SIGTERM)`, chama `run`, `os.Exit(1)` em erro.
- [ ] **Step 4:** Verificar: `go build ./... && go tool mockery version && go tool air -v` → sem erro.
- [ ] **Step 5:** Commit `chore!: reset tree for boilerplate v2`.

---

### Task 2: `platform/config` — carregamento tipado

**Files:**
- Create: `internal/platform/config/config.go`, `internal/platform/config/config_test.go`

**Interfaces:**
- Produces:
  - `type Env string` com `EnvLocal="local"`, `EnvDev="dev"`, `EnvPrd="prd"`; `func (e Env) Valid() bool`
  - `type App struct { Env Env \`env:"APP_ENV" envDefault:"local"\`; ServiceName string \`env:"SERVICE_NAME" envDefault:"go-service-boilerplate"\` }`
  - `func Load[T any](getenv func(string) string) (T, error)` — usa `env.ParseAsWithOptions[T]` com `Environment` montado a partir de `getenv` (testável sem `os.Setenv`); antes, se `APP_ENV` for `local` ou vazio, carrega `.env` com godotenv **sem sobrescrever** variáveis já definidas.
  - `type Validator interface { Validate() error }`; `Load` chama `Validate()` em `T` se implementar.

- [ ] **Step 1: Testes**

```go
func TestLoad_DefaultsAndRequired(t *testing.T) {
    type cfg struct {
        App  App
        Port int    `env:"PORT" envDefault:"8080"`
        URI  string `env:"URI,required"`
    }
    _, err := Load[cfg](mapEnv(nil))
    require.ErrorContains(t, err, "URI")

    c, err := Load[cfg](mapEnv(map[string]string{"URI": "x"}))
    require.NoError(t, err)
    assert.Equal(t, EnvLocal, c.App.Env)
    assert.Equal(t, 8080, c.Port)
}

func TestLoad_CallsValidate(t *testing.T) { /* tipo com Validate() que retorna erro → Load retorna esse erro */ }
func TestEnv_Valid(t *testing.T)         { /* local/dev/prd true; "staging" false */ }
```

- [ ] **Step 2:** `go test ./internal/platform/config/...` → FAIL (não compila).
- [ ] **Step 3:** Implementar.
- [ ] **Step 4:** `go test ./internal/platform/config/...` → PASS.
- [ ] **Step 5:** Commit `feat(config): typed env loading`.

---

### Task 3: `platform/telemetry` — logger e OpenTelemetry

**Files:**
- Create: `internal/platform/telemetry/{logger.go,otel.go,version.go,logger_test.go,otel_test.go}`

**Interfaces:**
- Produces:
  - `var Version = "dev"` (preenchido por `-ldflags -X .../telemetry.Version=...`)
  - `type LogConfig struct { Level string \`env:"LOG_LEVEL" envDefault:"info"\`; Format string \`env:"LOG_FORMAT" envDefault:"json"\`; AddSource bool \`env:"LOG_ADD_SOURCE"\` }` + `Validate() error` (level ∈ debug|info|warn|error; format ∈ json|text)
  - `func NewLogger(cfg LogConfig, w io.Writer) (*slog.Logger, error)` — handler que, a partir do `ctx`, adiciona `trace_id`, `span_id` (OTEL) e `request_id` (via `WithRequestID`)
  - `func WithRequestID(ctx context.Context, id string) context.Context`; `func RequestID(ctx context.Context) string`
  - `type OTELConfig struct { Enabled bool \`env:"OTEL_ENABLED" envDefault:"false"\` }` — endpoint, sampler e headers vêm das variáveis padrão `OTEL_*` lidas pelo SDK
  - `func Setup(ctx context.Context, cfg OTELConfig, serviceName string) (shutdown func(context.Context) error, err error)` — desligado: providers no-op e `shutdown` que retorna nil. Ligado: traces e métricas OTLP gRPC, propagador W3C tracecontext+baggage, resource com `service.name` e `service.version=Version`, instrumentação de runtime. Sampler padrão se `OTEL_TRACES_SAMPLER` ausente: `parentbased_traceidratio` 0.1.

- [ ] **Step 1: Testes**

```go
func TestNewLogger_AddsTraceAndRequestID(t *testing.T) {
    var buf bytes.Buffer
    log, err := NewLogger(LogConfig{Level: "info", Format: "json"}, &buf)
    require.NoError(t, err)
    ctx := WithRequestID(t.Context(), "req-1")
    ctx = trace.ContextWithSpanContext(ctx, trace.NewSpanContext(trace.SpanContextConfig{
        TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled}))
    log.InfoContext(ctx, "hello")
    var got map[string]any
    require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
    assert.Equal(t, "req-1", got["request_id"])
    assert.Equal(t, "01000000000000000000000000000000", got["trace_id"])
}
func TestLogConfig_Validate(t *testing.T)   { /* "verbose" e "xml" → erro */ }
func TestSetup_DisabledIsNoop(t *testing.T) { /* Enabled=false → err nil, shutdown(ctx) == nil */ }
```

- [ ] **Step 2:** rodar → FAIL. **Step 3:** implementar. **Step 4:** `go test ./internal/platform/telemetry/...` → PASS.
- [ ] **Step 5:** Commit `feat(telemetry): slog with trace ids and otel setup`.

---

### Task 4: `platform/lifecycle` — fechamento em ordem inversa

**Files:**
- Create: `internal/platform/lifecycle/{lifecycle.go,lifecycle_test.go}`

**Interfaces:**
- Produces: `type Stack struct`; `func (s *Stack) Push(name string, fn func(context.Context) error)`; `func (s *Stack) Close(ctx context.Context) error` — roda em ordem inversa, continua após erro, retorna `errors.Join` com o nome de cada falha; segunda chamada é no-op.

- [ ] **Step 1: Testes** — `TestStack_ClosesInReverseOrder` (ordem registrada `c,b,a`), `TestStack_JoinsErrorsAndContinues` (erro em `b` não impede `a`; erro contém `"b"`), `TestStack_CloseTwiceIsNoop`.
- [ ] **Step 2–4:** FAIL → implementar → `go test ./internal/platform/lifecycle/...` PASS.
- [ ] **Step 5:** Commit `feat(lifecycle): reverse-order closer stack`.

---

### Task 5: `platform/apperr` — erros de domínio → RFC 9457

**Files:**
- Create: `internal/platform/apperr/{apperr.go,huma.go,apperr_test.go}`

**Interfaces:**
- Produces:
  - `type Kind int` com `KindInvalid, KindUnauthorized, KindForbidden, KindNotFound, KindConflict, KindInternal`
  - `type Error struct { Kind Kind; Msg string; Err error }`; `func New(k Kind, msg string) *Error`; `func Wrap(k Kind, msg string, err error) *Error`; métodos `Error() string`, `Unwrap() error`, `Is(target error) bool` (mesmo `*Error` sentinela compara por ponteiro; `Wrap(ErrX...)` continua `errors.Is(…, ErrX)`)
  - `func Status(k Kind) int` → 422, 401, 403, 404, 409, 500
  - `func ToHuma(ctx context.Context, err error) huma.StatusError` — usa `errors.AsType[*Error]` (Go 1.26). Achou: `huma.NewError(Status(k), e.Msg)`. Não achou ou `KindInternal`: loga `slog.ErrorContext(ctx, "internal error", "error", err)` e retorna 500 com detalhe fixo `"internal server error"`.

- [ ] **Step 1: Testes**

```go
func TestToHuma(t *testing.T) {
    notFound := New(KindNotFound, "user not found")
    cases := []struct{ name string; err error; status int; detail string }{
        {"sentinel", notFound, 404, "user not found"},
        {"wrapped sentinel", fmt.Errorf("repo: %w", notFound), 404, "user not found"},
        {"unknown error hides detail", errors.New("mongo: connection refused"), 500, "internal server error"},
        {"internal kind hides detail", Wrap(KindInternal, "db down", errors.New("x")), 500, "internal server error"},
    }
    // para cada caso: se := ToHuma(t.Context(), c.err); assert status e (se.(*huma.ErrorModel)).Detail
}
func TestError_IsThroughWrap(t *testing.T) { /* errors.Is(Wrap(KindConflict,"x",ErrBase), ErrBase) */ }
```

- [ ] **Step 2–4:** FAIL → implementar → PASS.
- [ ] **Step 5:** Commit `feat(apperr): domain errors mapped to problem+json`.

---

### Task 6: `platform/pagination` — cursor genérico

**Files:**
- Create: `internal/platform/pagination/{pagination.go,pagination_test.go}`

**Interfaces:**
- Produces:
  - `type Request struct { Limit int \`query:"limit" minimum:"1" doc:"Itens por página"\`; Cursor string \`query:"cursor"\` }` (struct embutível em inputs Huma)
  - `type Page[T any] struct { Items []T \`json:"items"\`; NextCursor string \`json:"next_cursor,omitzero"\` }`
  - `func (r Request) Normalize(defaultLimit, maxLimit int) Request` — `Limit<=0` → default; `>max` → max
  - `func (r Request) AfterID() (string, error)` — decodifica base64url; inválido → `apperr.New(KindInvalid, "invalid cursor")`
  - `func Build[T any]` **como método genérico** (Go 1.27): `func (r Request) Build[T any](items []T, idOf func(T) string) Page[T]` — recebe até `Limit+1` itens; se vier `Limit+1`, corta e define `NextCursor` = base64url do id do último item mantido; `Items` nunca `nil` (lista vazia serializa `[]`).

- [ ] **Step 1: Testes**

```go
func TestBuild_SetsNextCursorWhenMore(t *testing.T) {
    r := Request{Limit: 2}
    p := r.Build([]string{"a", "b", "c"}, func(s string) string { return s })
    assert.Equal(t, []string{"a", "b"}, p.Items)
    after, err := Request{Cursor: p.NextCursor}.AfterID()
    require.NoError(t, err)
    assert.Equal(t, "b", after)
}
func TestBuild_LastPageHasNoCursor(t *testing.T) { /* 2 itens, Limit 2 → NextCursor "" */ }
func TestBuild_EmptyIsEmptySlice(t *testing.T)   { /* json.Marshal → {"items":[]} */ }
func TestAfterID_Garbage(t *testing.T)           { /* Cursor "%%%" → errors.AsType[*apperr.Error] com KindInvalid */ }
func TestNormalize(t *testing.T)                 { /* 0→20, 500→100, 10→10 com (20,100) */ }
```

- [ ] **Step 2–4:** FAIL → implementar → PASS.
- [ ] **Step 5:** Commit `feat(pagination): generic cursor pagination`.

---

### Task 7: `platform/mongo` — conexões tipadas

**Files:**
- Create: `internal/platform/mongo/{mongo.go,mongo_test.go,mongo_integration_test.go}`

**Interfaces:**
- Consumes: `lifecycle.Stack` (Task 4).
- Produces:
  - `type Conn struct` exatamente como §10 (campos `URI, Database, MaxPool, MinPool, MaxIdle, Timeout, ReadPref` com as tags e defaults de lá).
  - `type Clients struct`; `func NewClients(logger *slog.Logger) *Clients`
  - `func (c *Clients) Database(ctx context.Context, conn Conn) (*mongo.Database, error)` — reaproveita o client se o URI já foi conectado (se pool/timeout/readpref diferirem do primeiro, loga `warn` "mongo pool settings ignored for shared client" sem o URI); senão conecta com OTEL (instrumentação do contrib para mongo-driver v2), `compressors=zstd,snappy`, `timeoutMS` = `Timeout`, read preference, e faz `Ping`.
  - `func (c *Clients) Ping(ctx context.Context) error` — pinga todos; erro nomeia o database, nunca o URI.
  - `func (c *Clients) Close(ctx context.Context) error` — `Disconnect` de todos com `errors.Join`.
  - `func ParseReadPref(s string) (*readpref.ReadPref, error)` — `primary|primaryPreferred|secondary|secondaryPreferred|nearest`.

- [ ] **Step 1: Testes de unidade** — `TestParseReadPref` (válidos + `"x"` erro); `TestClientKey` (dois `Conn` com mesmo URI e databases diferentes → mesma chave).
- [ ] **Step 2: Teste de integração** (`//go:build integration`, testcontainers `mongodb`, um container por pacote via `TestMain`):

```go
func TestDatabase_SharesClientForSameURI(t *testing.T) {
    c := NewClients(slog.New(slog.NewTextHandler(&logBuf, nil)))
    a, err := c.Database(t.Context(), Conn{URI: uri, Database: "a", MaxPool: 10, Timeout: 5 * time.Second})
    require.NoError(t, err)
    b, err := c.Database(t.Context(), Conn{URI: uri, Database: "b", MaxPool: 50, Timeout: 5 * time.Second})
    require.NoError(t, err)
    assert.Same(t, a.Client(), b.Client())
    assert.Contains(t, logBuf.String(), "pool settings ignored")
    assert.NotContains(t, logBuf.String(), uri)
    require.NoError(t, c.Ping(t.Context()))
    require.NoError(t, c.Close(t.Context()))
}
```

- [ ] **Step 3:** FAIL → implementar.
- [ ] **Step 4:** `go test ./internal/platform/mongo/...` PASS e `go test -tags=integration ./internal/platform/mongo/...` PASS.
- [ ] **Step 5:** Commit `feat(mongo): typed connections with shared clients`.

---

### Task 8: `platform/httpserver` — Gin + Huma, health, shutdown

**Files:**
- Create: `internal/platform/httpserver/{config.go,server.go,middleware.go,health.go,server_test.go}`

**Interfaces:**
- Consumes: `telemetry.WithRequestID`, `config.Env`.
- Produces:
  - `type Config struct` com env: `HTTP_ADDR` (`:8080`), `HTTP_READ_HEADER_TIMEOUT` (5s), `HTTP_READ_TIMEOUT` (15s), `HTTP_WRITE_TIMEOUT` (30s), `HTTP_IDLE_TIMEOUT` (60s), `HTTP_SHUTDOWN_TIMEOUT` (15s), `HTTP_CORS_ALLOWED_ORIGINS` (slice), `HTTP_TRUSTED_PROXIES` (slice), `HTTP_DOCS_ENABLED` (true), `HTTP_PAGE_DEFAULT` (20), `HTTP_PAGE_MAX` (100); `func (c Config) ValidateFor(env config.Env) error` — `"*"` em CORS só com `EnvLocal`.
  - `type Check struct { Name string; Fn func(context.Context) error }`
  - `type Info struct { Title, Version string }`
  - `type Server struct { Engine *gin.Engine; API huma.API /* grupo /api/v1 */ }`
  - `func New(cfg Config, logger *slog.Logger, info Info, checks ...Check) (*Server, error)`
  - `func (s *Server) Run(ctx context.Context) error` — escuta; quando `ctx` termina, `Shutdown` com `ShutdownTimeout`; retorna nil em parada normal.
- Comportamento (§11): `gin.New()`; middlewares na ordem request ID (`X-Request-ID` ou UUID, ecoado na resposta) → recovery com log → `otelgin` (filtro ignora `/livez`, `/readyz`, `/health`, `/api/v1/health`, `/docs`, `/openapi*`) → log de request (slog, nível por status) → CORS por lista → `http.CrossOriginProtection`. `SetTrustedProxies(cfg.TrustedProxies)` (vazio = nenhum). Huma via `humagin.New` com docs em `/docs` e spec em `/openapi.json` (desligados se `DocsEnabled=false`); `API` = `huma.NewGroup(api, "/api/v1")`. Health como rotas Gin: `/livez` 200 `{"status":"ok"}`; `/readyz` roda checks com timeout 2s → 200 ou 503 `{"status":"unavailable","failed":["mongo"]}`; `/health` e `/api/v1/health` = `/livez`. `NoRoute` → 404 problem+json.

- [ ] **Step 1: Testes** (`httptest` sobre `s.Engine`):

```go
func TestReadyz_ReportsFailedCheck(t *testing.T) {
    s := newTestServer(t, Check{Name: "mongo", Fn: func(context.Context) error { return errors.New("down") }})
    rec := do(s, "GET", "/readyz")
    assert.Equal(t, 503, rec.Code)
    assert.JSONEq(t, `{"status":"unavailable","failed":["mongo"]}`, rec.Body.String())
}
func TestHealthAliasesLivez(t *testing.T)          { /* /health e /api/v1/health → 200 mesmo com check falhando */ }
func TestRequestID_GeneratedAndEchoed(t *testing.T) { /* sem header → X-Request-ID não vazio; com "abc" → "abc" */ }
func TestCORS_UnknownOriginNotAllowed(t *testing.T) { /* origin fora da lista → sem Access-Control-Allow-Origin */ }
func TestValidateFor_WildcardOnlyLocal(t *testing.T){ /* "*" + EnvPrd → erro; + EnvLocal → nil */ }
func TestNoRoute_Problem(t *testing.T)              { /* 404, Content-Type application/problem+json */ }
func TestRun_DrainsInFlightRequest(t *testing.T) {
    // rota Gin de teste que dorme 200ms; inicia Run em goroutine (Addr ":0" via listener de teste),
    // dispara request, cancela ctx 50ms depois; request recebe 200 e Run retorna nil.
}
```

- [ ] **Step 2–4:** FAIL → implementar → `go test ./internal/platform/httpserver/...` PASS.
- [ ] **Step 5:** Commit `feat(httpserver): gin+huma server with health and graceful shutdown`.

---

### Task 9: `platform/auth` — Principal, Authorizer e guards

**Files:**
- Create: `internal/platform/auth/{principal.go,authorizer.go,config.go,authorizer_test.go}`

**Interfaces:**
- Consumes: `apperr`, `config.Env`.
- Produces:
  - `type Principal struct { AuthVersion string; UserSub string; OrganizationID string; AssetID string; CompanyIDs []int; LegacyPermissionIDs []int }`; `AuthVersion` ∈ `"v1"|"v2"|"anonymous"`.
  - `var ErrNoCredentials = errors.New("auth: no credentials")`
  - `type Resolver interface { Name() string; Resolve(r *http.Request) (*Principal, error) }` — `ErrNoCredentials` = tentar o próximo; outro erro = 401 com o código do erro (ver Task 10).
  - `type Config struct { Enabled bool \`env:"AUTH_ENABLED" envDefault:"true"\`; AllowAnonymous bool \`env:"AUTH_ALLOW_ANONYMOUS"\`; Resolvers []string \`env:"AUTH_RESOLVERS" envDefault:"v2,v1"\` }`
  - `func New(cfg Config, env config.Env, logger *slog.Logger, available ...Resolver) (*Authorizer, error)` — mantém só os resolvers listados em `cfg.Resolvers` que existem em `available`, na ordem da config. Se `!Enabled` ou nenhum resolver ativo: com `env==EnvLocal` ou `AllowAnonymous` → modo anônimo + `logger.Warn("auth disabled: all routes are anonymous")`; senão erro `"auth disabled outside local requires AUTH_ALLOW_ANONYMOUS=true"`.
  - `func (a *Authorizer) LegacyEnabled() bool` (resolver `"v1"` ativo)
  - `func (a *Authorizer) Middleware() func(huma.Context, func(huma.Context))` — registrado com `api.UseMiddleware`. Pula operações com `Metadata["auth.public"]==true`. Resolve o Principal (`humagin.Unwrap(ctx).Request`); nenhum → 401 `"unauthenticated"`; aplica `auth.legacy` (v1 sem nenhuma permissão da lista → 403 `"insufficient_permissions"`; v2 passa — o Kong já checou features) e `auth.asset` (v2 sem `AssetID` → 403 `"asset_required"`). Guarda o Principal no contexto.
  - `func (a *Authorizer) Protect(op *huma.Operation, legacyIDs []int) error` — com `LegacyEnabled()` e `len(legacyIDs)==0` → erro `"route <OperationID>: legacy permissions required"` (fail-closed no startup); grava `Metadata["auth.legacy"]` e adiciona `BearerAuth` em `op.Security`.
  - `func Public(op *huma.Operation)`; `func RequireAsset(op *huma.Operation)`
  - `func FromContext(ctx context.Context) (*Principal, bool)`

- [ ] **Step 1: Testes** (com `humatest.New(t)` e resolvers fake):

```go
func TestMiddleware_FailClosedWithoutCredentials(t *testing.T)   { /* fake resolver → ErrNoCredentials; rota protegida → 401 */ }
func TestMiddleware_PublicSkipsAuth(t *testing.T)                { /* Public(&op) → 200 sem credencial */ }
func TestMiddleware_LegacyPermissionDenied(t *testing.T)         { /* v1 com [3], rota exige [12,15] → 403 insufficient_permissions */ }
func TestMiddleware_V2PassesLegacyCheck(t *testing.T)            { /* v2, rota com legacy [12] → 200 */ }
func TestMiddleware_AssetRequired(t *testing.T)                  { /* RequireAsset; v2 sem AssetID → 403 asset_required */ }
func TestMiddleware_ResolverOrder(t *testing.T)                  { /* Resolvers ["v2","v1"]; v2 retorna principal → v1 não é chamado */ }
func TestProtect_EmptyLegacyFailsWhenV1Enabled(t *testing.T)     { /* erro contém OperationID */ }
func TestNew_DisabledOutsideLocalNeedsAllowAnonymous(t *testing.T) {
    _, err := New(Config{Enabled: false}, config.EnvPrd, discardLogger)
    require.ErrorContains(t, err, "AUTH_ALLOW_ANONYMOUS")
    _, err = New(Config{Enabled: false, AllowAnonymous: true}, config.EnvPrd, discardLogger)
    require.NoError(t, err)
}
```

- [ ] **Step 2–4:** FAIL → implementar → PASS.
- [ ] **Step 5:** Commit `feat(auth): principal, fail-closed authorizer and guards`.

---

### Task 10: `platform/auth/v1` — JWT legado (módulo `auth-v1`)

**Files:**
- Create: `internal/platform/auth/v1/{resolver.go,config.go,resolver_test.go}`

**Interfaces:**
- Consumes: `auth.Resolver`, `auth.Principal`, `auth.ErrNoCredentials` (Task 9).
- Produces:
  - `type Config struct` env: `AUTH_V1_JWT_SECRET`, `AUTH_V1_RSA_PUBLIC_KEY` (PEM), `AUTH_V1_ISSUER`, `AUTH_V1_AUDIENCE`, `AUTH_V1_COOKIE_NAME`; `Validate()` exige secret **ou** chave RSA.
  - `func New(cfg Config) (*Resolver, error)`; `Name()` = `"v1"`.
  - `Resolve`: token de `Authorization: Bearer` ou do cookie configurado; sem token → `ErrNoCredentials`. `url.PathUnescape` + desempacotamento base64→gzip→string JSON (comportamento atual de `unwrapCompressedToken`). Algoritmos aceitos: HS256 (se secret) e RS256 (se chave). Exige `exp`; valida `iss`/`aud` só se configurados. Claims: `userId` (número ou string) → `UserSub` decimal; `permissions` (array de número/string ou CSV) → `LegacyPermissionIDs`; `companies` → `CompanyIDs`.
  - Erros exportados com o código usado no 401: `ErrTokenExpired` (`"token_expired"`), `ErrInvalidToken` (`"invalid_token"`), `ErrInvalidClaims` (`"invalid_token_claims"`).

- [ ] **Step 1: Testes** (tabela; tokens assinados no teste):
  `HS256 válido` → UserSub "42", perms [12,15]; `RS256 válido`; `expirado` → ErrTokenExpired; `sem exp` → ErrInvalidToken; `alg none`/HS384 → ErrInvalidToken; `iss errado com Issuer configurado` → ErrInvalidToken; `iss qualquer sem Issuer configurado` → ok; `userId "abc"` → ErrInvalidClaims; `cookie` → ok; `sem header nem cookie` → ErrNoCredentials; `token gzip+base64` → ok; `permissions "12, 15"` → [12,15].
- [ ] **Step 2–4:** FAIL → implementar → PASS.
- [ ] **Step 5:** Commit `feat(auth/v1): legacy jwt resolver`.

---

### Task 11: `platform/auth/v2` — headers do Kong (módulo `auth-v2`)

**Files:**
- Create: `internal/platform/auth/v2/{resolver.go,resolver_test.go,doc.go}`

**Interfaces:**
- Produces: `func New() *Resolver`; `Name()` = `"v2"`; `Resolve` lê `x-organization-id` (ausente/vazio → `ErrNoCredentials`) e `x-asset-id` (opcional) → `Principal{AuthVersion:"v2", OrganizationID, AssetID}`. `doc.go` documenta a pré-condição (Kong é o único caminho; NetworkPolicy no README).

- [ ] **Step 1: Testes** — org+asset → ambos preenchidos; só org → AssetID ""; sem org → ErrNoCredentials; header só com espaços → ErrNoCredentials.
- [ ] **Step 2–4:** FAIL → implementar → PASS.
- [ ] **Step 5:** Commit `feat(auth/v2): kong gateway-access resolver`.

---

### Task 12: `platform/cache/redis` e `platform/debug`

**Files:**
- Create: `internal/platform/cache/redis/{redis.go,redis_integration_test.go}`, `internal/platform/debug/{debug.go,debug_test.go}`

**Interfaces:**
- Produces:
  - `redis.Config` env `REDIS_ADDR` (required), `REDIS_PASSWORD`, `REDIS_DB` (0); `func Connect(ctx context.Context, cfg Config) (*goredis.Client, error)` com `redisotel` (traces+métricas) e `Ping`.
  - `type Cache[T any] struct`; `func NewCache[T any](c *goredis.Client, prefix string, ttl time.Duration) *Cache[T]`; `func (c *Cache[T]) GetOrLoad(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error)` — JSON no Redis; miss → `singleflight` por chave → `load` → grava com TTL; erro do Redis na leitura → loga `warn` e chama `load` (cache não derruba request).
  - `debug.Config` env `DEBUG_ADDR` (vazio = desligado); `func Start(ctx context.Context, cfg Config, logger *slog.Logger) (stop func(context.Context) error, err error)` — servidor separado com `/debug/pprof/*` e `/debug/flight` (dump do `runtime/trace.FlightRecorder`).
- [ ] **Step 1: Testes** — integração Redis (testcontainers `redis`): `TestGetOrLoad_SingleflightOnMiss` (20 goroutines com `wg.Go`, `load` conta chamadas → 1); `TestGetOrLoad_HitSkipsLoad`. Unidade debug: `TestStart_DisabledReturnsNoop`; `TestStart_ServesPprof` (`DEBUG_ADDR=127.0.0.1:0` → GET `/debug/pprof/` 200).
- [ ] **Step 2–4:** FAIL → implementar → `go test ./internal/platform/...` e `-tags=integration` PASS.
- [ ] **Step 5:** Commit `feat(platform): optional redis cache and debug server`.

---

### Task 13: Exemplo `internal/user` (módulo `example-user`)

**Files:**
- Create: `internal/user/{model.go,errors.go,service.go,repository_mongo.go,handler.go,config.go,service_test.go,handler_test.go,repository_mongo_integration_test.go,doc.go}`, `.mockery.yml` (raiz; gera `internal/user/mocks/`)

**Interfaces:**
- Consumes: `apperr` (5), `pagination` (6), `auth.Authorizer` (9), `huma.API` de `httpserver` (8).
- Produces:
  - `type User struct { ID, Name, Email string; CreatedAt, UpdatedAt time.Time }`
  - Erros: `ErrNotFound` (NotFound, "user not found"), `ErrEmailTaken` (Conflict, "email already in use"), `ErrInvalidID` (Invalid, "invalid user id").
  - `type Repository interface { Create(ctx, *User) error; Get(ctx, id string) (*User, error); List(ctx, afterID string, limit int) ([]User, error); Update(ctx, *User) error; Delete(ctx, id string) error }`
  - `func NewService(repo Repository, now func() time.Time) *Service`; métodos `Create(ctx, name, email string) (*User, error)`, `Get(ctx, id)`, `List(ctx, pagination.Request) (pagination.Page[User], error)` (pede `Limit+1` ao repo e usa `Build`), `Update(ctx, id, name, email string) (*User, error)`, `Delete(ctx, id) error`.
  - `func NewMongoRepository(db *mongo.Database) *MongoRepository` (coleção `users`; documento bson próprio com `_id` ObjectID; id inválido → `ErrInvalidID`; `ErrNoDocuments` → `ErrNotFound`; duplicate key → `ErrEmailTaken`; `List` ordena por `_id` asc com `_id > afterID`); `func (r *MongoRepository) EnsureIndexes(ctx) error` (único em `email`).
  - `type Config struct { Permissions Permissions \`envPrefix:"AUTH_V1_PERMISSIONS_USERS_"\` }`; `type Permissions struct { Create, List, Get, Update, Delete []int }` (env `CREATE`, `LIST`, …).
  - `func Register(api huma.API, svc *Service, az *auth.Authorizer, p Permissions, page PageLimits) error` com `type PageLimits struct{ Default, Max int }`. Operações: `create-user` POST `/users` (201), `list-users` GET `/users`, `get-user` GET `/users/{id}`, `update-user` PUT `/users/{id}`, `delete-user` DELETE `/users/{id}` (204). Cada uma passa por `az.Protect(&op, p.X)`; erro do Protect sobe. Inputs: `name` `minLength:"1" maxLength:"120"`, `email` `format:"email" maxLength:"254"`. Erros via `apperr.ToHuma`.

- [ ] **Step 1: Testes de service** (mock do mockery): Create preenche timestamps com `now`; List com 3 itens do repo e Limit 2 → 2 itens + cursor; List com cursor inválido → `KindInvalid`; Update de inexistente → `ErrNotFound` propagado.
- [ ] **Step 2: Testes de handler** (`humatest`, service com repo mock, Authorizer em modo anônimo local):

```go
func TestCreate_ValidationIs422(t *testing.T) {
    resp := api.Post("/users", map[string]any{"name": "", "email": "nope"})
    assert.Equal(t, 422, resp.Code)
    assert.Contains(t, resp.Body.String(), "body.email")
}
func TestGet_NotFoundIs404Problem(t *testing.T)       { /* repo → ErrNotFound; 404; detail "user not found" */ }
func TestGet_RepoFailureHidesDetail(t *testing.T)     { /* repo → errors.New("mongo boom"); 500; corpo não contém "mongo" */ }
func TestList_GarbageCursorIs422(t *testing.T)        { /* ?cursor=%25%25%25 → 422 */ }
func TestCreate_DuplicateJSONKeyIs422(t *testing.T)   { /* corpo `{"name":"a","name":"b","email":"a@b.c"}` → 4xx, não 500 (json v2) */ }
func TestRegister_FailsWithoutPermsWhenV1(t *testing.T){ /* Authorizer com v1 ativo e Permissions vazio → erro */ }
```

- [ ] **Step 3: Teste de integração do repositório** (testcontainers): CRUD completo; email duplicado → `ErrEmailTaken`; `List` paginando 5 docs de 2 em 2 devolve todos sem repetir.
- [ ] **Step 4:** `go tool mockery` → FAIL nos testes → implementar → `go test ./internal/user/...` e `-tags=integration` PASS.
- [ ] **Step 5:** Commit `feat(user): example feature with huma, pagination and mongo`.

---

### Task 14: Exemplo `internal/export` (módulo `example-export`)

**Files:**
- Create: `internal/export/{model.go,errors.go,service.go,handler.go,events.go,csv_table.go,csv_chart.go,pdf_table.go,jpeg_chart.go,*_test.go,doc.go}` — portar lógica de `git show 2737304:pkg/export/{csv,pdf,jpeg}/<arquivo>.go` (último commit da v1).

**Interfaces:**
- Consumes: `apperr`, `auth.Authorizer`, `huma.API`.
- Produces:
  - `type Format string` (`csv|pdf|jpeg`), `type Source string` (`chart|table`); `type Request struct { Format; Source; FileName, Locale, Timezone, Delimiter string; Payload json.RawMessage }` (sem modo assíncrono).
  - `type Strategy interface { ContentType() string; Extension() string; Write(ctx context.Context, req Request, w io.Writer) error }` — escreve direto no `w`; checa `ctx.Err()` entre linhas/blocos.
  - `type Key struct{ Format Format; Source Source }`; `func NewService(strategies map[Key]Strategy) *Service`; `func (s *Service) Strategy(req Request) (Strategy, error)` — combinação inexistente → `ErrUnsupported` (Invalid, "unsupported format/source combination").
  - `func DefaultStrategies() map[Key]Strategy` — csv/table, csv/chart, pdf/table, jpeg/chart.
  - `type Config struct { Permissions Permissions \`envPrefix:"AUTH_V1_PERMISSIONS_EXPORTS_"\` }`; `type Permissions struct{ Create, Events []int }` (env `CREATE`, `EVENTS`).
  - `func Register(api huma.API, svc *Service, az *auth.Authorizer, p Permissions) error`. Operações: `create-export` POST `/exports` → `huma.StreamResponse` com `Content-Type`, `Content-Disposition: attachment; filename="<nome>.<ext>"` (nome sanitizado); `export-demo-events` GET `/exports/demo-events` via `sse.Register` com eventos `progress{percent int}` e `done{}` (10 passos, 200ms cada), desligando o write deadline com `http.NewResponseController(...).SetWriteDeadline(time.Time{})`.

- [ ] **Step 1: Testes** — portar os testes existentes das estratégias para a nova assinatura (comparando o que foi escrito no `bytes.Buffer`); `TestStrategy_UnsupportedIs422` via handler; `TestCreate_StreamsCSVWithHeaders` (`Content-Disposition` com extensão `.csv`); `TestFileName_Sanitized` (`../../etc/passwd` → sem `/`); `TestWrite_StopsOnCanceledContext` (ctx cancelado antes → retorna `context.Canceled` e escreve no máximo o cabeçalho); `TestDemoEvents_StopsWhenClientLeaves` com `testing/synctest`: cancela o ctx após 2 eventos → handler retorna e `synctest.Wait()` não fica bloqueado.
- [ ] **Step 2–4:** FAIL → implementar → `go test ./internal/export/...` PASS.
- [ ] **Step 5:** Commit `feat(export): streaming export example and sse demo`.

---

### Task 15: Wiring em `cmd/api`

**Files:**
- Create: `cmd/api/{config.go,run.go,modules.go,run_test.go}`

**Interfaces:**
- Consumes: tudo das Tasks 2–14.
- Produces:
  - `type Config struct { App config.App; Log telemetry.LogConfig; OTEL telemetry.OTELConfig; HTTP httpserver.Config; Debug debug.Config; Mongo MongoConfig; Auth auth.Config; /* setup:begin auth-v1 */ AuthV1 authv1.Config; /* setup:end */ /* setup:begin cache-redis */ Redis redis.Config; /* setup:end */ /* setup:begin example-user */ Users user.Config; /* setup:end */ /* setup:begin example-export */ Exports export.Config; /* setup:end */ }` — cada bloco em linhas próprias com os marcadores Go; `Validate()` chama `HTTP.ValidateFor(App.Env)` e `App.Env.Valid()`.
  - `type MongoConfig struct { Primary mongo.Conn \`envPrefix:"MONGO_PRIMARY_"\` }` + exemplo comentado `Analytics`.
  - `func run(ctx context.Context, getenv func(string) string, stdout io.Writer) error` — ordem: `config.Load[Config]` → logger → `telemetry.Setup` → `lifecycle.Stack` → `mongo.NewClients` + `Database(cfg.Mongo.Primary)` → `debug.Start` → resolvers disponíveis (blocos marcados) → `auth.New` → `httpserver.New(..., Check{"mongo", clients.Ping})` → `api.UseMiddleware(az.Middleware())` → `registerModules` → `srv.Run(ctx)` → `stack.Close` com timeout de 10s. Cada recurso empurrado no `stack` logo após criado.
  - `func registerModules(ctx context.Context, d deps) error` em `modules.go`, `type deps struct { API huma.API; Auth *auth.Authorizer; Primary *mongo.Database; Cfg Config; Logger *slog.Logger }`; um bloco marcado por módulo (`example-user`: repo + `EnsureIndexes` + `user.Register`; `example-export`: `export.Register`).
- [ ] **Step 1: Testes** — `TestRun_FailsFastOnInvalidConfig` (`APP_ENV=staging` → erro antes de conectar qualquer coisa); `TestRun_AuthDisabledInPrdNeedsFlag` (`APP_ENV=prd`, `AUTH_ENABLED=false`, sem flag → erro com `AUTH_ALLOW_ANONYMOUS`); integração `TestRun_ServesReadyz` (`//go:build integration`: Mongo do testcontainers, `HTTP_ADDR=127.0.0.1:<livre>`, `AUTH_ENABLED=false`, `APP_ENV=local`; espera `/readyz` 200; cancela ctx; `run` retorna nil).
- [ ] **Step 2–4:** FAIL → implementar → `go test ./cmd/... && go test -tags=integration ./cmd/...` PASS; `go vet ./...` limpo.
- [ ] **Step 5:** Commit `feat(api): explicit wiring with optional modules`.

---

### Task 16: `cmd/setup` — escolha de módulos

**Files:**
- Create: `cmd/setup/{main.go,markers.go,module.go,markers_test.go,module_test.go}`

**Interfaces:**
- Produces:
  - `func stripMarkers(src []byte, drop map[string]bool, prefix string) ([]byte, error)` — `prefix` é `"//"` ou `"#"`; remove o bloco inteiro (marcadores incluídos) dos módulos em `drop`; para módulos mantidos remove só as linhas de marcador; sem marcadores → igual à entrada; `begin` sem `end`, `end` sem `begin` ou aninhado → erro `"<linha>: unbalanced setup marker <mod>"`.
  - `var modules = []moduleSpec{{"auth-v1", []string{"internal/platform/auth/v1"}}, {"auth-v2", []string{"internal/platform/auth/v2"}}, {"cache-redis", []string{"internal/platform/cache"}}, {"example-user", []string{"internal/user"}}, {"example-export", []string{"internal/export"}}}`
  - `func rewriteModulePath(root, oldPath, newPath string) error` — `go.mod` + imports em `.go` (via `go/parser`/`go/ast`, não regex) + textos em `Dockerfile`, workflows, `sonar-project.properties`, `docker-compose.yaml`, `Makefile`.
  - Flags: `-module`, `-service`, `-keep` (CSV; vazio = nenhum), `-yes` (não interativo). Sem flags: pergunta no terminal.
  - Fluxo (§15): valida **todos** os arquivos (`stripMarkers` em memória) antes de gravar qualquer um; grava; remove pastas; `go mod tidy`; `go build ./...`; `go test ./...`; sucesso → apaga `cmd/setup/` e o bloco `# setup:begin setup` do Makefile; falha → imprime saída e mantém `cmd/setup/`.
- [ ] **Step 1: Testes**

```go
func TestStripMarkers(t *testing.T) {
    src := "a\n// setup:begin x\nb\n// setup:end x\nc\n"
    got, err := stripMarkers([]byte(src), map[string]bool{"x": true}, "//")
    require.NoError(t, err); assert.Equal(t, "a\nc\n", string(got))
    got, _ = stripMarkers([]byte(src), map[string]bool{}, "//")
    assert.Equal(t, "a\nb\nc\n", string(got))
}
func TestStripMarkers_NoMarkersIsNoop(t *testing.T) {}
func TestStripMarkers_Unbalanced(t *testing.T)      { /* begin sem end → erro com número da linha */ }
func TestStripMarkers_HashPrefix(t *testing.T)      { /* .env.example com "#" */ }
func TestRewriteModulePath(t *testing.T)            { /* t.TempDir com go.mod + 2 arquivos importando o path antigo → novo path em todos */ }
```

- [ ] **Step 2–4:** FAIL → implementar → `go test ./cmd/setup/...` PASS.
- [ ] **Step 5: Verificação manual** — copiar o repo para um diretório temporário e rodar `go run ./cmd/setup -module github.com/acme/x -service x -keep "" -yes`; esperado: build e testes passam, `cmd/setup/` sumiu, `grep -r rankmyapp/go-service-boilerplate .` vazio.
- [ ] **Step 6:** Commit `feat(setup): interactive module selection`.

---

### Task 17: Ferramentas, Docker e ambiente local

**Files:**
- Create/replace: `Makefile`, `.golangci.yml`, `lefthook.yml`, `.air.toml`, `Dockerfile`, `.dockerignore`, `docker-compose.yaml`, `.env.example`, `renovate.json`, `sonar-project.properties`

**Interfaces:**
- Produces alvos do Makefile (§14): `dev` (`docker compose up -d mongo lgtm` + `go tool air`), `run`, `build`, `test`, `test-integration`, `lint` (`./bin/golangci-lint run`), `fmt` (`./bin/golangci-lint fmt`), `lint-install` (script oficial, `GOLANGCI_VERSION` fixo, `-b ./bin`), `mocks` (`go tool mockery`), `vuln` (`go tool govulncheck ./...`), `bench`, `fix` (`go fix ./...`), `hooks` (`go tool lefthook install`), `docker-build`, `docker-up`, `docker-down`, `setup` (bloco `# setup:begin setup`).
- Conteúdo pinado pelo spec: linters/formatadores do `.golangci.yml` (§14); hooks do lefthook (pre-commit fmt+lint em `{staged_files}` `.go`; commit-msg valida `^(feat|fix|chore|docs|refactor|test|perf|ci|build|style|revert)(\(.+\))?!?: .+` como em `ai/rules/git-conventions.md`; pre-push `go test ./...`); `.air.toml` (build `./cmd/api` em `tmp/api`, exclui `_test.go`, `mocks`, `bin`, `tmp`); Dockerfile multi-stage `golang:1.27-alpine` → `gcr.io/distroless/static-debian12:nonroot`, `--mount=type=cache` para módulos/build, `ARG SERVICE_VERSION`, `-trimpath -ldflags="-s -w -X github.com/rankmyapp/go-service-boilerplate/internal/platform/telemetry.Version=${SERVICE_VERSION}"`, copia só `cmd/` e `internal/`; compose com `mongo:8` (healthcheck) e `grafana/otel-lgtm` (portas 3000, 4317); `.env.example` com todas as variáveis das Tasks 2–15, blocos de módulo marcados com `#`, sem valores secretos reais; `renovate.json` com gomod, dockerfile, github-actions e regex manager para `GOLANGCI_VERSION`.
- [ ] **Step 1:** Criar os arquivos.
- [ ] **Step 2: Verificar** — `make lint-install && make lint` → 0 issues (corrigir o código se houver); `make test` PASS; `docker build --build-arg SERVICE_VERSION=test -t bp:test .` OK e `docker run --rm bp:test` falha rápido com erro de config (sem Mongo) sem stack trace; `go tool lefthook run pre-commit` OK; `make dev` sobe e `curl localhost:8080/readyz` → 200.
- [ ] **Step 3:** Commit `build: tooling, docker and local dev environment`.

---

### Task 18: CI e CD

**Files:**
- Create: `.github/workflows/ci.yaml`, `.github/workflows/cd-dev.yaml`, `.github/workflows/cd-prd.yaml`

**Interfaces:**
- `ci.yaml` (PR e push em `develop`/`master`/`main`): jobs `lint` (action oficial golangci-lint, versão = `GOLANGCI_VERSION`), `test` (`go test -race -coverprofile=coverage.out ./...`), `integration` (`go test -tags=integration ./...`), `vuln` (`go tool govulncheck ./...`), `sonar` (usa `coverage.out`; mesmo padrão do `top-apps-service/.github/workflows/sonarqube.yaml`), `setup-matrix` (só no repo do boilerplate: para `keep` ∈ {`auth-v1,auth-v2,cache-redis,example-user,example-export`, ``, `auth-v1`} roda `go run ./cmd/setup -module github.com/acme/x -service x -keep "$keep" -yes` numa cópia — o próprio setup já builda e testa). O job `setup-matrix` fica entre marcadores `# setup:begin setup`.
- `cd-dev.yaml`/`cd-prd.yaml`: copiar a estrutura do `top-apps-service` (`cd-dev.yaml`, `cd-prd.yaml`), trocando `ECR_REPOSITORY` por `${{ vars.SERVICE_NAME }}` (o setup troca pelo nome do serviço), passando `SERVICE_VERSION` = SHA7 no build.
- [ ] **Step 1:** Criar os workflows.
- [ ] **Step 2: Verificar** — `go run github.com/rhysd/actionlint/cmd/actionlint@latest` sem erros (rodar com `go run`, não adicionar ao `go.mod`); rodar localmente os comandos do `setup-matrix` para as 3 combinações → todas passam.
- [ ] **Step 3:** Commit `ci: lint, tests, vuln, sonar, setup matrix and cd`.

---

### Task 19: Documentação

**Files:**
- Create: `AGENTS.md`; Replace: `CLAUDE.md` (conteúdo exato: `@AGENTS.md`), `README.md`
- Modify: arquivos de `ai/` conforme a tabela da §16

**Interfaces:**
- `AGENTS.md`: projeto (3 linhas), tabela de comandos do Makefile, mapa de pastas (§8), regras de ouro (Global Constraints resumidas), links para `ai/`, seção "Estado da Tarefa" e "Princípios de Governança" mantidas do `CLAUDE.md` atual.
- `README.md` (§16): o que é; pré-requisitos (Go 1.27, Docker, make, curl, git); `go run ./cmd/setup`; `make lint-install hooks dev`; módulos e o que cada um faz; como adicionar uma feature (copiar a anatomia de `internal/user`); como adicionar outro banco/conexão (§10); auth v1/v2 e a pré-condição do Kong com **exemplo de NetworkPolicy** (ingress só do namespace do Kong); probes `livenessProbe: /livez` e `readinessProbe: /readyz`; `GOMEMLIMIT` a partir do limite do pod; PGO (como coletar `default.pgo`); debug server.
- `ai/`: aplicar a tabela da §16. Regra: nada de listas de dependências, structs ou variáveis copiadas — apontar para `go.mod`, `cmd/api/config.go`, `.env.example`. Remover o passo "Regenerar Swagger" de `workflows/feature-flow.md`; trocar `make swagger`/`mockgen` pelos alvos novos.
- [ ] **Step 1:** Escrever/atualizar.
- [ ] **Step 2: Verificar** — `grep -rnE 'swag|ConnectionManager|internal/usecase|internal/handlers|models/|mockgen|uber.org/mock|pkg/db' ai AGENTS.md README.md` → nenhuma ocorrência (exceto se citado como "removido"); todo caminho citado em `AGENTS.md`/`ai/` existe (`grep -oE '\`[a-z_./-]+/\`' … | xargs ls`).
- [ ] **Step 3:** Commit `docs: agents.md, readme and ai/ for v2`.

---

### Task 20: Verificação final

- [ ] **Step 1:** `go build ./... && go vet ./... && make lint && make test && make test-integration && make vuln` → tudo verde.
- [ ] **Step 2:** `go fix -diff ./...` sem sugestões pendentes (modernizers do Go 1.26+).
- [ ] **Step 3:** Rodar o setup nas 3 combinações da matriz (Task 18) → todas passam.
- [ ] **Step 4:** `make dev`; em outro terminal: `POST /api/v1/users` 201, `GET /api/v1/users?limit=1` com `next_cursor`, `GET /docs` abre, trace aparece no Grafana local (`localhost:3000`) com `OTEL_ENABLED=true`.
- [ ] **Step 5:** Conferir a checklist de falhas da §4 do spec, item por item, apontando o teste ou arquivo que cobre cada uma; registrar no resumo para o usuário. Tag `v1-final` e PR **só com autorização do usuário** (§18).

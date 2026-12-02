# Design — go-service-boilerplate v2

Data: 2026-12-01 · Branch: `feat/boilerplate-v2` · Status: revisado (builder check), aguardando aprovação final

## 1. Intenção e motivo

O `go-service-boilerplate` é o ponto de partida dos serviços Go da RankMyApp. A versão atual tem falhas
de segurança e de lógica, está atrás dos serviços derivados (OTEL, CI, Go 1.26, mongo-driver v2, auth
Samurai) e usa um gerenciador de conexões genérico (`interface{}` + `map[string]string`) que não agrada.

A v2 é praticamente um projeto novo, no mesmo repositório. Objetivos de quem pediu:

- estrutura, lógica e arquivos com boas práticas;
- libs atuais que simplifiquem o projeto (sem ficar preso às libs de hoje);
- um jeito melhor de lidar com vários bancos e conexões;
- usar os recursos do Go 1.24 até o atual (1.27);
- sugestões de performance.

## 2. Metas, não-metas e anti-metas

**Metas**
- Template com núcleo fixo (`internal/platform`) e **módulos opcionais** que quem cria o serviço escolhe
  manter, por um comando de setup.
- `user` e `export` existem **só como exemplos** do padrão; o setup permite removê-los.
- Corrigir todas as falhas listadas na seção 4.
- CI, lint, hooks de git e hot reload prontos desde o primeiro commit do serviço novo.

**Não-metas**
- Migrar os ~10 serviços que já nasceram do boilerplate antigo. Eles ficam como estão.
- Criar um módulo Go compartilhado (`go-kit`). O `platform/` é escrito sem depender das features para
  que isso seja possível no futuro, mas não faz parte deste trabalho.
- Mensageria (RabbitMQ), MySQL ou outros bancos no template.

**Anti-metas (seria um fracasso mesmo funcionando)**
- Um serviço novo herdar rota aberta sem verificação de permissão quando a auth está ligada.
- Segredo dentro da imagem Docker.
- Remover um módulo pelo setup e o projeto não compilar ou os testes quebrarem.
- Docs em `ai/` descrevendo uma estrutura que não existe.

## 3. Restrições

- Go **1.27** (`go 1.27` no `go.mod`; imagem `golang:1.27-alpine` no build).
- **Gin continua** como router (está no catálogo aprovado; middlewares Gin seguem valendo).
- MongoDB é o banco do template.
- Um único `go.mod`, na raiz.
- Deploy segue o padrão dos filhos: imagem no ECR, chart no `helm-rank`, ArgoCD. Probes atuais dos charts
  usam `/health` e `/api/v1/health`.
- Idioma das docs: pt-BR.

## 4. Falhas da versão atual que a v2 resolve

| # | Falha | Onde |
|---|---|---|
| 1 | `Auth.Permissions` nunca é carregado do ambiente: com auth ligada, qualquer JWT válido acessa todas as rotas | `config/config.go` |
| 2 | `TokenCookieName`, `JWTIssuer` e `JWTAudience` lidos/declarados mas não usados na validação | `config`, `middleware/jwt_auth.go` |
| 3 | Falta de permissão responde 401 (deveria ser 403) | `middleware/permissions_guard.go` |
| 4 | Dockerfile copia `.env` para a imagem; roda como root; build falha sem `.env` | `Dockerfile` |
| 5 | Rate limit em memória: map por IP nunca limpo; Gin confia em qualquer `X-Forwarded-For`; não vale entre réplicas | `pkg/web/server.go` |
| 6 | Handlers devolvem `err.Error()` cru; qualquer erro de busca vira 404; listagem sem paginação; sem validação de entrada | `internal/handlers` |
| 7 | `http.Server` sem timeouts; `/health` não verifica o banco | `cmd/api/main.go`, `pkg/web` |
| 8 | Módulo `github.com/user/gin-microservice-boilerplate` | `go.mod` |
| 9 | Um client Mongo por conexão nomeada, mesmo no mesmo cluster | `pkg/db` |
| 10 | Export gera o arquivo inteiro em memória (`ExportFile.Data []byte`) | `models/export.go` |
| 11 | Sem OTEL, sem CI, sem lint | raiz |

## 5. Abordagens consideradas

| Abordagem | Resumo | Prós | Contras |
|---|---|---|---|
| **A — Template novo, pasta por feature** ✅ | `internal/platform` (núcleo) + `internal/<feature>` | coesão por feature; remover feature = remover pasta; um repo | serviços antigos não recebem melhorias |
| B — Template fino + módulo `rankmyapp/go-kit` | `platform` vira módulo versionado | elimina divergência entre serviços | custo de versionamento/releases; não é necessário, já que os antigos ficam como estão |
| C — Manter camadas `handlers/usecase/repository` | só modernizar | menor mudança | lógica de uma feature espalhada em 4 pastas; pedido era "praticamente novo" |

**Escolhida: A**, com `platform/` sem importar nenhuma feature (permite extrair para B depois).

## 6. Decisões tomadas com o usuário

1. Abordagem A (pasta por feature).
2. **testcontainers fica**, para testes de integração.
3. **Huma v2** (`danielgtaylor/huma/v2`, adapter `humagin`) para validação, OpenAPI 3.1, erros RFC 9457,
   SSE e streaming. Swaggo sai.
4. **golangci-lint v2** e **lefthook** entram.
5. Módulos vêm prontos; **quem cria o serviço escolhe quais manter** (setup).
6. `user` e `export` são exemplos.
7. `CLAUDE.md` passa a ser `AGENTS.md`.
8. Docs em `ai/`: atualizar só o necessário e parar de copiar o que já existe no código.
9. **Um único `go.mod`**. Ferramentas: mockery, lefthook, air e govulncheck pela diretiva `tool`
   (`go tool <nome>`); **golangci-lint fora**, pelo script oficial (local) e action oficial (CI).
   Medido em 2026-12-01: as 4 ferramentas via `tool` somam 89 módulos no `go.mod`; o golangci-lint
   sozinho somaria 209, e a doc dele desaconselha `tool`.
10. **air** para desenvolvimento local.

## 7. Stack

| Área | Lib | Observação |
|---|---|---|
| Linguagem | Go 1.27 | |
| HTTP | `gin-gonic/gin` + `danielgtaylor/huma/v2` (`adapters/humagin`) | v2.41 na data |
| Config | `caarlos0/env/v11` + `joho/godotenv` | godotenv só carrega `.env` local, se existir |
| Banco | `go.mongodb.org/mongo-driver/v2` | |
| Auth | `golang-jwt/jwt/v5` | ver seção 9 |
| Logs | `log/slog` | handler que injeta `trace_id`/`span_id`/`request_id` |
| Telemetria | OpenTelemetry SDK, `otelgin`, instrumentação do mongo-driver v2, exportadores OTLP gRPC, `contrib/instrumentation/runtime` | |
| Concorrência | `golang.org/x/sync` (`errgroup`, `singleflight`) | |
| Cache (opcional) | `redis/go-redis/v9` + `redisotel` | |
| Testes | `stretchr/testify`, mockery v3 (mocks testify), `testcontainers-go` + módulo `mongodb` | |
| Só no exemplo export | `go-pdf/fpdf`, `golang.org/x/image` | |
| Ferramentas (`tool`) | mockery v3, lefthook, air, govulncheck | |
| Ferramenta (binário) | golangci-lint v2 | |
| **Saem** | swaggo (`swag`, `gin-swagger`, `files`), `go.uber.org/mock`, `golang.org/x/time/rate`, `pkg/db.ConnectionManager` | |

Fora de escopo de propósito: `samber/lo` (stdlib `slices`/`maps`/`iter` cobre), Taskfile (Makefile
continua — os CDs dos filhos usam), frameworks de DI (seguem proibidos).

## 8. Estrutura

```
.
├── cmd/
│   ├── api/
│   │   ├── main.go          # chama run(ctx, os.Getenv, os.Stdout) e trata exit code
│   │   ├── run.go           # wiring explícito: config → telemetry → mongo → módulos → http
│   │   └── modules.go       # um bloco por módulo opcional, delimitado por marcadores do setup
│   └── setup/main.go        # setup interativo; apaga a si mesmo no fim
├── internal/
│   ├── platform/            # núcleo; nunca importa features
│   │   ├── config/          # struct tipada (caarlos0/env), validação, fail fast
│   │   ├── httpserver/      # Gin + Huma, middlewares, timeouts, health, CORS
│   │   ├── mongo/           # Connect, pool, OTEL, um client por cluster, ping, índices
│   │   ├── telemetry/       # traces, métricas, handler slog com trace_id, Version (ldflags)
│   │   ├── apperr/          # tipos de erro → status HTTP / problem+json
│   │   ├── pagination/      # cursor genérico
│   │   ├── lifecycle/       # pilha de closers, fechamento em ordem inversa com errors.Join
│   │   ├── auth/            # Principal + middleware; v1/ e v2/ opcionais
│   │   ├── cache/redis/     # opcional
│   │   └── debug/           # pprof + FlightRecorder em porta interna
│   ├── user/                # EXEMPLO: CRUD, validação, paginação por cursor
│   └── export/              # EXEMPLO: estratégias CSV/PDF/JPEG, streaming, SSE de demonstração
├── .github/workflows/       # ci.yaml, cd-dev.yaml, cd-prd.yaml
├── Dockerfile  docker-compose.yaml  Makefile  .air.toml
├── .golangci.yml  .mockery.yml  lefthook.yml  renovate.json  sonar-project.properties
├── .env.example  .gitignore  .dockerignore
├── AGENTS.md  CLAUDE.md     # CLAUDE.md contém só "@AGENTS.md"
├── ai/                      # docs para agentes, atualizadas (seção 14)
└── docs/                    # specs e ADRs
```

Saem: `config/`, `models/`, `pkg/`, `internal/handlers|usecase|repository|middleware/`, `docs/docs.go`,
`docs/swagger.*`, `export-flow.http` (substituído por um `.http` atualizado em `docs/` ou removido —
decisão do builder).

### 8.1 Anatomia de uma feature (`internal/user/`)

| Arquivo | Conteúdo |
|---|---|
| `model.go` | entidade de domínio, sem tags `bson` |
| `service.go` | regra de negócio; declara a interface `Repository` que consome |
| `repository_mongo.go` | implementação Mongo; struct de documento `bson` própria, convertida para o model |
| `handler.go` | `Register(api huma.API, svc *Service, guards ...)`; inputs/outputs com tags de validação |
| `errors.go` | erros sentinela da feature, cada um ligado a um tipo do `apperr` |
| `mocks/` | gerado pelo mockery |
| `service_test.go`, `handler_test.go` | unidade, com mocks; handler testado via `humatest` |
| `repository_mongo_integration_test.go` | build tag `integration`, testcontainers |

Regras: dependências apontam para dentro (handler → service → interface); interface fica em quem usa;
model não conhece JSON nem BSON (DTOs no handler, documento no repositório); sem pastas `utils/`/`helpers/`.

### 8.2 Wiring (`run.go` / `modules.go`)

`run.go` monta o núcleo e chama `registerModules(ctx, deps)` de `modules.go`. Cada módulo opcional ocupa
um bloco entre marcadores, por exemplo:

```go
// setup:begin user
user.Register(api, user.NewService(user.NewMongoRepository(dbs.Primary)), authGuard)
// setup:end user
```

O setup remove o bloco, a pasta do módulo, as variáveis do `.env.example`, os campos de config
correspondentes (também delimitados por marcadores) e roda `go mod tidy` + `go build ./...` +
`go test ./...` para provar que o projeto continua íntegro.

## 9. Autenticação (módulo opcional, v1 e v2)

Modelo copiado do `mi-insights-service/pkg/identity` (prior art em produção):

- **`Principal`** (`internal/platform/auth`): `AuthVersion`, `UserSub`, `OrganizationID`, `AssetID`,
  `CompanyIDs`, `LegacyPermissionIDs`. Handlers e services só conhecem o `Principal`.
- **Resolver por modelo de auth**, interface `Resolve(*http.Request) (*Principal, error)`;
  `ErrNoCredentials` quando o request não traz credencial daquele tipo; **fail-closed** (sem credencial
  válida = 401, nunca um Principal aberto).
- **v1 (legado, `auth/v1`)**: JWT do auth-service via `Authorization: Bearer` ou cookie (nome configurável).
  HS256 com segredo compartilhado; RS256 com chave pública opcional, como o mi-insights. Mantém o
  desempacotamento gzip/base64 do token legado. Valida `exp` e, **se configurados**, `iss` e `aud`.
  Claims: `userId` → `UserSub`; `permissions` → `LegacyPermissionIDs`; `companies` → `CompanyIDs`.
- **v2 (Samurai via Kong, `auth/v2`)**: o serviço **não valida JWT**. O plugin `gateway-access` do Kong
  autentica, exige `required_features` e injeta `x-organization-id` e, em rotas de asset, `x-asset-id`.
  O resolver lê esses headers. Pré-condição documentada: só é seguro quando o Kong é o único caminho até
  o serviço. *(Decidido com o usuário)*: mesmo modelo dos serviços v2 atuais, sem segredo compartilhado
  com o Kong; o resolver recusa (401) quando falta `x-organization-id`, e rotas de asset declaram que
  exigem `x-asset-id` (sem ele, 403). O README traz uma **NetworkPolicy** de exemplo para o chart,
  liberando ingress só do namespace do Kong.
- **Guards**: `RequireLegacyPermission(ids...)` para rotas v1 (403 quando falta);
  rotas v2 dependem do Kong para features. Permissões por rota vêm da config, por módulo
  (ex.: `AUTH_V1_PERMISSIONS_USERS_CREATE=12,15`) e **são de fato carregadas** (corrige falha #1).
- Ordem dos resolvers configurável; com os dois ativos, tenta v2 (headers do Kong) e depois v1.
- **Fail-closed por rota** *(decisão do Claude)*: com `auth-v1` ligado, toda rota registrada com guard
  exige a variável de permissão correspondente (`required` na config; startup falha se faltar). Rota
  pública só existe quando registrada explicitamente com `auth.Public()`. Lista vazia nunca significa
  "aberta".
- Sem auth *(decidido com o usuário)*: com `AUTH_ENABLED=false` ou sem nenhum módulo de auth, o serviço
  só sobe fora de `APP_ENV=local` se `AUTH_ALLOW_ANONYMOUS=true` estiver explícito; nesse caso loga um
  aviso (`warn`) no startup. Sem a variável, o startup falha. Vale para APIs internas e workers.

## 10. Vários bancos

- Config tipada, uma entrada por conexão, declarada na struct (não em mapa dinâmico):

```go
type MongoConfig struct {
    Primary   mongo.Conn `envPrefix:"MONGO_PRIMARY_"`
    // Analytics mongo.Conn `envPrefix:"MONGO_ANALYTICS_"`  // exemplo comentado
}
type Conn struct {
    URI         string        `env:"URI,required"`
    Database    string        `env:"DATABASE,required"`
    MaxPool     uint64        `env:"MAX_POOL" envDefault:"100"`
    MinPool     uint64        `env:"MIN_POOL" envDefault:"0"`
    MaxIdle     time.Duration `env:"MAX_IDLE" envDefault:"5m"`
    Timeout     time.Duration `env:"TIMEOUT" envDefault:"10s"`
    ReadPref    string        `env:"READ_PREFERENCE" envDefault:"primary"`
}
```

- `platform/mongo.Connect(ctx, conn) (*mongo.Client, error)`: instrumentação OTEL, pool, compressão
  (`zstd,snappy`), timeout por operação (`timeoutMS` do driver v2), ping no startup.
- **Mesmo URI = mesmo client** (pool compartilhado); cada `*mongo.Database` sai do client.
- Wiring explícito no `run.go`: `dbs.Primary := clients.Database(cfg.Mongo.Primary)`.
- Cada client registra seu `Disconnect` no `lifecycle` e seu ping no `/readyz`.
- Para MySQL/Redis/etc. no futuro: pacote irmão em `platform/`, mesma forma (Connect + closer + ping).
- Índices: cada repositório expõe `EnsureIndexes(ctx)`, chamado no startup.

## 11. HTTP

- Gin `gin.New()` + `humagin.New(engine, config)`; rotas de negócio via `huma.Register`; SSE via
  `sse.Register`; downloads grandes via `huma.StreamResponse`; o que o Huma não cobre (WebSocket) vira
  rota Gin comum no mesmo engine.
- Middlewares: request ID, recovery com log, OTEL (`otelgin`, sem traçar health/docs), log de request
  (slog), CORS por lista (sem `*` fora de `APP_ENV=local`), `http.CrossOriginProtection` (Go 1.25).
- `engine.SetTrustedProxies(cfg.TrustedProxies)` explícito.
- **Rate limit sai** do serviço (fica no Kong).
- `http.Server` com `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` configuráveis;
  rota SSE desliga o write deadline via `http.ResponseController`.
- Erros: `apperr` com tipos `NotFound`, `Conflict`, `Invalid`, `Unauthorized`, `Forbidden`, `Internal`;
  conversão para RFC 9457 (`huma.ErrorModel`) com `errors.AsType` (Go 1.26); erro desconhecido = 500
  com detalhe genérico e log com `trace_id`.
- API: prefixo `/api/v1`; JSON snake_case; paginação `?limit=&cursor=` com limite máximo configurável;
  OpenAPI em `/docs` e `/openapi.json` (desligável por config em produção).
- Health: `/livez` (processo), `/readyz` (pings), `/health` e `/api/v1/health` como alias de `/livez`
  *(decisão do Claude)*: os charts atuais costumam usar o mesmo caminho para liveness e readiness, e um
  liveness que pinga o banco reinicia pods quando o Mongo oscila. O README orienta os charts dos serviços
  novos a usar `livenessProbe: /livez` e `readinessProbe: /readyz`.
- Shutdown gracioso: `signal.NotifyContext`, `srv.Shutdown`, depois `lifecycle.Close` em ordem inversa.

## 12. Performance

- Mongo: pool configurável, compressão, timeout por operação, paginação por cursor (`_id > último`),
  projeção, índices no startup, `secondaryPreferred` opcional.
- Export de exemplo escreve direto na resposta (`StreamResponse`) em vez de `[]byte` em memória.
  *(Decisão do Claude)*: o modo assíncrono (job no Mongo) **sai** do exemplo — sem mensageria, ele exigiria
  worker no pod e estado entre réplicas. O SSE vira um endpoint de demonstração isolado no export
  (eventos de progresso de uma geração simulada na mesma conexão), só para mostrar `sse.Register`.
- Cache opcional (Redis) sempre combinado com `singleflight`. *(Decisão do Claude)*: nenhum exemplo usa o
  cache; o módulo é `platform/cache/redis` + testes + exemplo de uso no README. Assim os módulos do setup
  não dependem uns dos outros.
- `errgroup.SetLimit` para consultas paralelas.
- Runtime: GOMAXPROCS por cgroup (1.25) e Green Tea GC (1.26) já são padrão; `GOMEMLIMIT` vindo do
  limite do pod (documentado para o chart).
- PGO: `cmd/api/default.pgo` opcional, com procedimento no README para coletar profile de produção.
- Diagnóstico: `platform/debug` com `net/http/pprof` e `runtime/trace.FlightRecorder` em porta interna
  (`DEBUG_ADDR`, desligado por padrão).
- Traces com 10% de amostragem por padrão (`OTEL_TRACES_SAMPLER=parentbased_traceidratio`, arg `0.1`).
- Benchmarks com `b.Loop()`; `make bench`.
- Build: `-trimpath -ldflags="-s -w -X .../telemetry.Version=$SERVICE_VERSION"`.

## 13. Recursos do Go usados

| Versão | Recurso | Onde |
|---|---|---|
| 1.24 | diretiva `tool` | ferramentas no `go.mod` |
| 1.24 | `omitzero` | DTOs |
| 1.24 | `t.Context()`, `b.Loop()` | testes e benchmarks |
| 1.24 | iteradores (`strings.SplitSeq` etc.) | parse de config/CSV |
| 1.25 | `sync.WaitGroup.Go` | goroutines de servidor/debug |
| 1.25 | `testing/synctest` | testes de timeout/shutdown |
| 1.25 | `http.CrossOriginProtection`, `runtime/trace.FlightRecorder` | httpserver, debug |
| 1.26 | `errors.AsType[T]`, `new(expr)` | apperr, DTOs com ponteiro |
| 1.26 | `go fix` (modernizers) | `make fix` |
| 1.27 | métodos genéricos | helper de paginação |
| 1.27 | `encoding/json` sobre a v2 | automático (atenção: rejeita UTF-8 inválido e chaves duplicadas) |

## 14. Qualidade, ferramentas e CI

- `Makefile`: `dev` (compose + `go tool air`), `run`, `build`, `test`, `test-integration`, `lint`, `fmt`,
  `mocks`, `vuln`, `bench`, `fix`, `lint-install` (script oficial do golangci-lint, versão fixa no
  Makefile, binário em `./bin`), `docker-build`, `docker-up`, `docker-down`, `setup`.
- `.golangci.yml` (v2): `govet`, `staticcheck`, `errcheck`, `gosec`, `errorlint`, `bodyclose`, `noctx`,
  `sloglint`, `contextcheck`, `revive`; formatadores `gofumpt` + `gci`.
- `lefthook.yml`: pre-commit (fmt + lint nos arquivos alterados), commit-msg (Conventional Commits de
  `ai/rules/git-conventions.md`), pre-push (`go test ./...`).
- `.air.toml`: build de `./cmd/api`, ignora `_test.go`, `mocks/`, `bin/`, `tmp/`; carrega `.env`.
- `docker-compose.yaml`: `mongo` + `grafana/otel-lgtm` (traces/logs/métricas locais). A API roda no host
  com air.
- `Dockerfile`: multi-stage, `golang:1.27-alpine` → `gcr.io/distroless/static-debian12:nonroot`, cache
  de módulos, `ARG SERVICE_VERSION`, sem `.env`.
- CI (`ci.yaml`, em PR e push): lint (action oficial), `go test ./...`, `go test -tags=integration ./...`
  (Docker do runner), `go tool govulncheck ./...`, Sonar.
- CD: `cd-dev.yaml`/`cd-prd.yaml` no padrão do `top-apps-service` (ECR, tag = SHA), com nome do serviço
  e registry parametrizados por variáveis que o setup preenche.
- `renovate.json`: gomod (inclui ferramentas `tool`), Dockerfile, GitHub Actions e a versão do
  golangci-lint no Makefile (regex manager).

## 15. Setup (`go run ./cmd/setup`)

1. Pergunta: caminho do módulo Go (ex.: `github.com/rankmyapp/meu-servico`), nome do serviço (ECR/Sonar).
2. Pergunta quais módulos manter: `auth-v1`, `auth-v2`, `cache-redis`, `example-user`, `example-export`.
3. Reescreve o módulo em `go.mod` e em todos os imports; preenche nomes em workflows, Sonar, compose.
4. Remove blocos marcados, pastas e variáveis dos módulos descartados.
5. Roda `go mod tidy`, `go build ./...`, `go test ./...`; em falha, mostra o erro e não apaga a si mesmo.
6. Em sucesso, apaga `cmd/setup/` e o alvo `setup` do Makefile.
7. Também aceita flags (`-module`, `-keep auth-v1,example-user`) para uso não interativo.

O próprio CI do boilerplate roda o setup em modo não interativo com algumas combinações (todos os
módulos, nenhum módulo, só auth-v1) e verifica build + testes — garante a anti-meta "remover módulo não
quebra o projeto".

## 16. Documentação para agentes

- `AGENTS.md`: projeto em 3 linhas, comandos do Makefile, mapa das pastas, links para `ai/`.
- `CLAUDE.md`: apenas `@AGENTS.md`.
- `ai/` — princípio: **não copiar o que existe no código** (lista de deps, structs, lista de env);
  apontar para o arquivo.

| Ação | Arquivos |
|---|---|
| Reescrever | `context/architecture.md`, `standards/architecture-policy.md` (um descreve, o outro só regras, sem repetição), `context/tech-stack.md`, `standards/allowed-technologies.md`, `context/domains.md` (curto: exemplos + modelo vazio), `rules/code-style.md` |
| Ajuste pontual | `standards/api-policy.md`, `standards/database-policy.md`, `standards/logging-observability.md`, `rules/security.md`, `rules/forbidden-patterns.md`, `standards/restricted-technologies.md`, `standards/libraries-policy.md` (remover "Dependências Diretas Atuais"), `prompts/implement.md`, `workflows/feature-flow.md`, `workflows/bugfix-flow.md` |
| Manter | `rules/git-conventions.md` (citar lefthook), `standards/security-iso27001.md`, `prompts/review-code.md`, `prompts/plan-from-ticket.md`, `state/STATE.template.md` |

`README.md` reescrito: o que é, pré-requisitos (Go 1.27, Docker, make, curl, git), setup, `make dev`,
módulos, como adicionar uma feature, como adicionar outro banco.

## 17. Testes

- Unidade: mocks do mockery, tabela, `t.Context()`; handlers via `humatest`; `synctest` para tempo.
- Integração: build tag `integration`; um container Mongo por pacote via `TestMain`
  (testcontainers `mongodb`).
- Cobertura: o núcleo `platform/` e os exemplos têm testes; o CI publica cobertura no Sonar.

## 18. Entrega

- Tudo na branch `feat/boilerplate-v2` do próprio repositório; o conteúdo antigo sai da árvore.
- Antes do merge na `master`, criar a tag `v1-final` no último commit da v1 (os serviços antigos
  continuam podendo consultar a versão antiga). Push, tag e PR só com autorização do usuário.

## 19. Deixado para o builder

- Versões exatas de cada lib e ferramenta (a mais recente estável na implementação).
- Nomes finais de variáveis de ambiente além dos exemplos acima, mantendo prefixo por módulo.
- Texto e layout do prompt interativo do setup.
- Mensagens de erro e títulos do problem+json.
- Se o `.http` de exemplo continua existindo.

# Arquitetura do Projeto

Este arquivo **descreve** como o projeto está organizado hoje. As regras que precisam ser seguidas
estão em `/ai/standards/architecture-policy.md`.

## Visão Geral

API REST em Go organizada **por feature**: um núcleo fixo (`internal/platform/`) e uma pasta por
feature (`internal/<feature>/`). O wiring é explícito em `cmd/api/`, sem framework de DI.
Módulos opcionais (auth v1, auth v2, cache Redis e as features de exemplo) podem ser removidos pelo
comando de setup (`go run ./cmd/setup`).

```
Request HTTP
    │
    ▼
Gin (middlewares) ──► Huma (validação, OpenAPI, auth) ──► handler.go ──► service.go ──► Repository (interface)
                                                                                              │
                                                                                              ▼
                                                                                   repository_mongo.go ──► MongoDB
```

## Pastas

| Pasta | Papel |
|---|---|
| `cmd/api/` | Entrypoint e wiring. `main.go` trata sinais e exit code; `run.go` monta tudo em ordem; `config.go` tem a `Config` raiz e a `MongoConfig`; `modules.go` chama os módulos; `module_<nome>.go` tem o wiring de cada módulo opcional |
| `cmd/setup/` | Setup interativo (ou por flags) que transforma o template em um serviço novo e se apaga no fim |
| `internal/platform/` | Núcleo reutilizável. **Nunca importa features** |
| `internal/user/` | Feature de **exemplo** e referência do padrão (CRUD + paginação) |
| `internal/export/` | Feature de **exemplo** (streaming de arquivo + SSE) |

### Pacotes de `internal/platform/`

| Pacote | O que faz |
|---|---|
| `config` | `Load[T]` lê a config tipada do ambiente (`caarlos0/env`); carrega `.env` só com `APP_ENV=local`; bloco `App` comum |
| `httpserver` | Gin + Huma, middlewares, health (`/livez`, `/readyz`, `/health`, `/api/v1/health`), timeouts e shutdown gracioso |
| `mongodb` | `Clients`: um client por URI, ping no startup, OTEL, compressão, redação de URI nos erros |
| `telemetry` | Setup do OpenTelemetry, logger `slog` com `trace_id`/`span_id`/`request_id`, `Version` (ldflags) |
| `apperr` | Tipos de erro de domínio (`Kind`) e conversão para problem+json (`ToHuma`) |
| `pagination` | Paginação por cursor opaco (keyset por id) |
| `lifecycle` | Pilha de closers, fechados em ordem inversa |
| `auth` | `Principal`, `Authorizer` (middleware Huma, `Protect`, `Public`, `RequireAsset`) |
| `auth/authv1` | Resolver do JWT legado do auth-service (módulo `auth-v1`) |
| `auth/authv2` | Resolver dos headers do Kong (Samurai) (módulo `auth-v2`) |
| `cache/redis` | Pacote `rediscache`: client Redis com OTEL e cache tipado com `singleflight` (módulo `cache-redis`) |
| `debug` | pprof e `runtime/trace.FlightRecorder` numa porta interna (`DEBUG_ADDR`) |

## Anatomia de uma Feature

Referência: `internal/user/`.

| Arquivo | Conteúdo |
|---|---|
| `model.go` | Entidade de domínio, sem tags `json`/`bson`; comentário do pacote |
| `errors.go` | Erros sentinela criados com `apperr.New` |
| `service.go` | Regra de negócio; declara a interface `Repository` que consome |
| `repository_mongo.go` | Implementação Mongo com struct de documento própria (`bson`) e `EnsureIndexes` |
| `handler.go` | `Register(...)`, DTOs com tags de validação Huma, config de permissões v1 da feature |
| `mocks_test.go` | Mocks gerados pelo mockery (`make mocks`) |
| `*_test.go` | Unidade (mocks + `humatest`) |
| `*_integration_test.go` | Integração (build tag `integration`, testcontainers) |

## Startup (`cmd/api/run.go`)

Ordem: config → logger → telemetria → auth → Mongo → infra opcional (Redis) → debug → servidor HTTP →
middleware de auth → módulos → `srv.Run`.

- Cada recurso aberto registra seu closer na `lifecycle.Stack`; no fim, tudo fecha em ordem inversa
  com timeout.
- A auth é montada antes do Mongo para que erro de config de auth falhe rápido.
- `registerModules` (em `modules.go`) chama `register<Feature>` de cada `module_<nome>.go`, que cria
  repositório, chama `EnsureIndexes`, cria o service e registra as rotas.

## Módulos Opcionais e Setup

O setup conhece os módulos `auth-v1`, `auth-v2`, `cache-redis`, `example-user` e `example-export`.
Cada um ocupa:

- um arquivo `cmd/api/module_<nome>.go` (e, se houver, `module_<nome>_integration_test.go`);
- blocos entre `// setup:begin <módulo>` e `// setup:end <módulo>` em `config.go`, `modules.go`,
  `.mockery.yml`, `docker-compose.yaml`, `.env.example` e workflows;
- a pasta do pacote.

Ao remover um módulo, o setup apaga essas partes e roda `go mod tidy`, `go fmt`, `go vet`,
`go build` e `go test`. O CI do template roda o setup com várias combinações para garantir que
remover módulo não quebra o projeto.

## Vários Bancos

Cada conexão é um campo tipado em `MongoConfig` (`cmd/api/config.go`), com prefixo próprio de
variáveis. `mongodb.Clients.Database` devolve o `*mongo.Database`; conexões com o mesmo URI
compartilham o mesmo client (um pool por cluster). O ping de todos os clients entra no `/readyz`.

## HTTP

- Huma montado sobre o Gin (`humagin`); rotas de negócio em `huma.Register` sob `/api/v1`.
- Middlewares Gin: request ID, recovery com log, OTEL (`otelgin`, sem health/docs), log de request,
  CORS por lista, `http.CrossOriginProtection`.
- OpenAPI 3.1 em `/docs` e `/openapi.json` (desligável com `HTTP_DOCS_ENABLED=false`).
- Rate limit não existe no serviço: fica no Kong.

## Autenticação

`auth.Authorizer` roda como middleware Huma em toda operação. Resolvers ativos (v2 e/ou v1, na ordem
de `AUTH_RESOLVERS`) produzem um `Principal`; handlers e services usam `auth.FromContext`.
Detalhes e regras em `/ai/rules/security.md`.

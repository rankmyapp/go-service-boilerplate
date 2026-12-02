# Tech Stack

Fonte da verdade das versões: `go.mod` (libs e ferramentas da diretiva `tool`), `Makefile`
(versão do golangci-lint) e `Dockerfile` (imagens). Este arquivo não repete versões.

## Linguagem

- Go na versão do `go.mod` (linha `go`). Recursos de Go usados: ver `/ai/rules/code-style.md`.

## Bibliotecas por Área

| Área | Lib | Onde é usada |
|---|---|---|
| HTTP | Gin + Huma v2 (adapter `humagin`) | `internal/platform/httpserver`, handlers |
| Config | `caarlos0/env` + `joho/godotenv` (só `.env` local) | `internal/platform/config` |
| Banco | `go.mongodb.org/mongo-driver/v2` | `internal/platform/mongodb`, `repository_mongo.go` |
| Auth v1 | `golang-jwt/jwt/v5` | `internal/platform/auth/authv1` |
| Logs | `log/slog` (stdlib) | `internal/platform/telemetry/logger.go` |
| Telemetria | OpenTelemetry SDK, exportadores OTLP gRPC, `otelgin`, métricas de runtime | `internal/platform/telemetry`, `httpserver` |
| Concorrência | `golang.org/x/sync` (`singleflight`, `errgroup`) | `cache/redis` |
| Cache (opcional) | `redis/go-redis/v9` + `redisotel` | `internal/platform/cache/redis` |
| Testes | `testify`, mockery v3 (template testify), `testcontainers-go` (Mongo e Redis), `humatest` | `*_test.go` |
| Só no exemplo export | `go-pdf/fpdf`, `golang.org/x/image` | `internal/export/pdf`, `internal/export/jpeg` |

## Ferramentas

| Ferramenta | Como roda | Config |
|---|---|---|
| mockery v3 | `go tool mockery` (`make mocks`) | `.mockery.yml` |
| lefthook | `go tool lefthook` (`make hooks`) | `lefthook.yml` |
| air | `go tool air` (`make dev`) | `.air.toml` |
| govulncheck | `go tool govulncheck` (`make vuln`) | — |
| golangci-lint v2 | binário fixo em `./bin` (`make lint-install`) | `.golangci.yml` |

## Infraestrutura

| Item | Arquivo |
|---|---|
| Imagem (multi-stage, distroless nonroot, sem `.env`) | `Dockerfile` |
| Infra local (Mongo, Redis opcional, Grafana LGTM) | `docker-compose.yaml` |
| CI (lint, testes, integração, govulncheck, matriz do setup) | `.github/workflows/ci.yaml` |
| CD (ECR, tag = SHA) | `.github/workflows/cd-dev.yaml`, `.github/workflows/cd-prd.yaml` |
| Sonar | `.github/workflows/sonarqube.yaml`, `sonar-project.properties` |
| Atualização de dependências | `renovate.json` |

Deploy: imagem no ECR, chart no `helm-rank`, ArgoCD.

## Comandos

Lista completa: `make help` (ou `Makefile`). Os principais:

```bash
make dev              # compose + API com hot reload (air)
make test             # unidade, sem Docker
make test-integration # unidade + integração (testcontainers, precisa de Docker)
make lint / make fmt  # golangci-lint
make mocks            # gera mocks_test.go
make vuln             # govulncheck
make docker-build     # imagem local
```

## Variáveis de Ambiente

Não são listadas aqui. Fontes:

- `cmd/api/config.go` — `Config` raiz; cada bloco aponta para a struct do pacote dono
  (`httpserver.Config`, `mongodb.Conn`, `auth.Config`, `authv1.Config` etc.), com nomes e defaults
  nas tags `env`/`envDefault`.
- `.env.example` — exemplo comentado de todas as variáveis.

## Build Tags

- Sem tag: só testes de unidade (`make test`).
- `-tags=integration`: inclui testes com testcontainers (`make test-integration`).

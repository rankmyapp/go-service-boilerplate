# Tecnologias Permitidas

Catálogo do que é aprovado neste repositório. Versões ficam no `go.mod`, `Makefile` e `Dockerfile`.

## Linguagem

| Tecnologia | Status | Uso |
|---|---|---|
| Go (versão do `go.mod`) | **Aprovado** | Linguagem do serviço |

Não sugerir troca de linguagem sem justificativa técnica e aprovação humana.

## HTTP

| Tecnologia | Status | Uso |
|---|---|---|
| Gin (`gin-gonic/gin`) | **Aprovado** | Router e middlewares |
| Huma v2 (`danielgtaylor/huma/v2`, `adapters/humagin`) | **Aprovado** | Rotas, validação, OpenAPI 3.1, RFC 9457, SSE, streaming |

Não introduzir outro framework HTTP (Echo, Fiber, Chi) nem outro gerador de OpenAPI.

## Banco de Dados e Cache

| Tecnologia | Status | Uso |
|---|---|---|
| MongoDB (`go.mongodb.org/mongo-driver/v2`) | **Aprovado** | Banco do template |
| Redis (`redis/go-redis/v9` + `redisotel`) | **Aprovado como módulo opcional** | Cache, sempre com `singleflight` |

Outro banco (PostgreSQL, MySQL etc.) exige aprovação — ver `/ai/standards/database-policy.md`.

## Configuração

| Tecnologia | Status | Uso |
|---|---|---|
| `caarlos0/env` | **Aprovado** | Config tipada a partir do ambiente |
| `joho/godotenv` | **Aprovado** | Só para carregar `.env` em `APP_ENV=local` |

## Autenticação

| Tecnologia | Status | Uso |
|---|---|---|
| `golang-jwt/jwt/v5` | **Aprovado** | JWT legado (auth v1) |
| Headers do Kong `gateway-access` | **Aprovado** | Auth v2 (Samurai) |

## Observabilidade

| Tecnologia | Status | Uso |
|---|---|---|
| `log/slog` (stdlib) | **Aprovado** | Logs estruturados |
| OpenTelemetry (SDK, OTLP gRPC, `otelgin`, runtime, `redisotel`) | **Aprovado** | Traces e métricas |
| `net/http/pprof`, `runtime/trace` | **Aprovado** | Diagnóstico em porta interna |

## Concorrência

| Tecnologia | Status | Uso |
|---|---|---|
| `golang.org/x/sync` (`errgroup`, `singleflight`) | **Aprovado** | Consultas paralelas com limite, deduplicação |

## Testes

| Tecnologia | Status | Uso |
|---|---|---|
| `stretchr/testify` | **Aprovado** | Asserts e mocks |
| mockery v3 | **Aprovado** | Geração de mocks testify (`mocks_test.go`) |
| `testcontainers-go` (Mongo, Redis) | **Aprovado** | Testes de integração |
| `humatest` | **Aprovado** | Testes de handler |
| `testing/synctest` | **Aprovado** | Testes com tempo |

## Ferramentas

| Tecnologia | Status | Uso |
|---|---|---|
| golangci-lint v2 | **Aprovado** | Lint e formatação (binário em `./bin`) |
| lefthook | **Aprovado** | Git hooks |
| air | **Aprovado** | Hot reload local |
| govulncheck | **Aprovado** | Vulnerabilidades |
| Renovate | **Aprovado** | Atualização de dependências |

## Só no Exemplo Export

| Tecnologia | Status | Uso |
|---|---|---|
| `go-pdf/fpdf` | **Aprovado** | PDF |
| `golang.org/x/image` | **Aprovado** | JPEG |

## Infraestrutura

| Tecnologia | Status | Uso |
|---|---|---|
| Docker (distroless nonroot) | **Aprovado** | Imagem |
| Docker Compose | **Aprovado** | Infra local |
| Grafana `otel-lgtm` | **Aprovado** | Telemetria local |
| GitHub Actions, ECR, `helm-rank`, ArgoCD | **Aprovado** | CI/CD |

## Regra para Tecnologias Não Listadas

Se uma tecnologia não está neste catálogo, o agente deve:

1. Justificar a necessidade
2. Apresentar alternativas já existentes no catálogo (ou na stdlib)
3. Descrever trade-offs
4. Avaliar riscos de segurança e licença
5. Avaliar impacto operacional e em manutenção
6. **Solicitar aprovação humana antes de prosseguir**

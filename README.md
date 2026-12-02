# go-service-boilerplate

Template para novos serviços Go da RankMyApp.

- **HTTP:** Gin + [Huma](https://huma.rocks). Validação por tags, OpenAPI 3.1 gerado do código, erros RFC 9457, SSE e streaming.
- **Banco:** MongoDB com driver v2 e conexões tipadas (um client por cluster).
- **Observabilidade:** OpenTelemetry (traces, métricas, `trace_id` nos logs slog).
- **Auth:** v1 (JWT legado do auth-service) e v2 (Samurai via Kong), com rotas fail-closed.
- **Qualidade:** golangci-lint, lefthook, testcontainers, govulncheck, Sonar, CI/CD.
- **Go 1.27**, organizado por feature.

> `internal/user` e `internal/export` são **exemplos** do padrão. O setup remove o que você não quiser.

## Pré-requisitos

Go 1.27, Docker, `make`, `curl` e `git`. As outras ferramentas vêm com o projeto: mockery, lefthook,
air e govulncheck pela diretiva `tool` do `go.mod`, e o golangci-lint por `make lint-install`.

<!-- setup:begin setup -->
## Criar um serviço novo

```bash
git clone git@github.com:rankmyapp/go-service-boilerplate.git meu-servico
cd meu-servico && rm -rf .git && git init
go run ./cmd/setup        # pergunta o módulo Go, o nome e quais módulos manter
make lint-install hooks
cp .env.example .env
make dev                  # Mongo/Redis/Grafana no compose + API com hot reload
```

Modo não interativo:

```bash
go run ./cmd/setup -module github.com/rankmyapp/meu-servico -keep auth-v1,auth-v2,example-user -yes
```

O setup troca o caminho do módulo e o nome do serviço em todos os arquivos (Dockerfile, workflows,
Sonar). Também remove o código, a configuração, as variáveis e os passos de CI dos módulos que você
não manteve. Depois roda `go mod tidy`, `go fmt`, `go build`, `go vet` e `go test`. Se tudo passar,
ele apaga a si mesmo. Se algo falhar, ele se mantém para você corrigir e rodar de novo.

| Módulo | O que traz |
|---|---|
| `auth-v1` | Resolver do JWT legado (HS256/RS256, cookie, token gzip/base64) |
| `auth-v2` | Resolver dos headers do Kong `gateway-access` (`x-organization-id`, `x-asset-id`) |
| `cache-redis` | Cliente Redis com OTEL e `Cache[T]` read-through com singleflight |
| `example-user` | Exemplo de CRUD com validação, paginação por cursor e repositório Mongo |
| `example-export` | Exemplo de export CSV/PDF/JPEG com streaming e uma demo de SSE |

<!-- setup:end setup -->
## Desenvolvimento

```bash
make dev                # infra + API com hot reload (http://localhost:8080/docs)
make test               # unidade
make test-integration   # unidade + integração (Docker)
make lint               # golangci-lint
make mocks              # gera mocks (.mockery.yml)
make vuln               # govulncheck
make help               # todos os alvos
```

Endpoints úteis: `/docs` (UI do OpenAPI), `/openapi.json`, `/livez`, `/readyz`.
Com `OTEL_ENABLED=true`, os traces aparecem no Grafana local em http://localhost:3000.

## Estrutura

```
cmd/api/            wiring explícito (run.go), Config raiz (config.go), um arquivo por módulo opcional
internal/platform/  núcleo reutilizável; nunca importa features
internal/<feature>/ model.go · errors.go · service.go · repository_mongo.go · handler.go · testes
```

### Adicionar uma feature

1. Copie a anatomia de `internal/user`:
   - **model** sem tags;
   - **erros** com `apperr`;
   - **service** declarando a interface `Repository` que usa;
   - **repositório Mongo** com documento bson próprio e `EnsureIndexes`;
   - **handler** com `huma.Register` passando por `az.Protect`.
2. Adicione a interface ao `.mockery.yml` e rode `make mocks`.
3. Crie `cmd/api/module_<feature>.go` com a função de registro e chame-a em `registerModules`.
4. Se a feature tem permissões v1, adicione o bloco de config e as variáveis no `.env.example`.

### Adicionar outro banco ou conexão

Declare um campo novo em `MongoConfig` (`cmd/api/config.go`):

```go
Analytics mongodb.Conn `envPrefix:"MONGO_ANALYTICS_"`
```

Abra com `clients.Database(ctx, cfg.Mongo.Analytics)` no `run.go`. Conexões com o mesmo URI
compartilham o client e o pool. Para outro tipo de banco, crie um pacote irmão em `internal/platform/`
com a mesma forma: connect, closer no `lifecycle` e check no `/readyz`.

## Autenticação

- **Toda rota Huma é autenticada.** Uma rota pública precisa de `auth.Public(&op)`.
- **v1:** `az.Protect(&op, ids)` exige a lista de permissões quando o v1 está ativo. Sem a variável
  `AUTH_V1_PERMISSIONS_*`, o serviço não sobe. Sem permissão a resposta é 403; sem credencial, 401.
- **v2:** o Kong autentica e checa as features. O serviço só lê os headers. Use
  `auth.RequireAsset(&op)` em rotas de asset.
- **Sem auth fora do ambiente local:** exige `AUTH_ALLOW_ANONYMOUS=true` de forma explícita. Use só
  para APIs internas e workers.

> **Pré-condição do v2:** o Kong precisa ser o único caminho até o pod. Aplique uma NetworkPolicy no
> chart (`helm-rank`):

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: meu-servico-only-kong
spec:
  podSelector:
    matchLabels:
      app: meu-servico
  policyTypes: [Ingress]
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: kong   # namespace do Kong no cluster
      ports:
        - port: 8080
```

## Deploy e operação

- **Probes do chart:** `livenessProbe` em `/livez` e `readinessProbe` em `/readyz`. O `/health` é
  um alias de `/livez`, mantido para os charts antigos.
- **Memória:** defina `GOMEMLIMIT` com cerca de 90% do limite do pod (via env no chart). O
  GOMAXPROCS já respeita o limite de CPU do container (Go 1.25+).
- **Imagem:** distroless, roda como non-root e não contém `.env`. A versão vem de
  `--build-arg SERVICE_VERSION=<sha>` e aparece como `service.version` nos traces.
- **Debug:** com `DEBUG_ADDR=127.0.0.1:6060`, ficam disponíveis `pprof` (`/debug/pprof/`) e o
  flight recorder (`/debug/flight`) numa porta interna. Nunca exponha essa porta no Kong.
- **PGO:** colete um profile de produção e salve como `cmd/api/default.pgo`. O `go build` passa a
  usar o profile sozinho, o que costuma economizar alguns % de CPU.

  ```bash
  curl -o cmd/api/default.pgo "http://localhost:6060/debug/pprof/profile?seconds=30"
  ```

## Documentação para agentes

`AGENTS.md` (o `CLAUDE.md` aponta para ele) e a pasta `ai/`.

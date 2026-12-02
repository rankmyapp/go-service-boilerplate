# go-service-boilerplate

Template para novos serviços Go da RankMyApp.

- **HTTP:** Gin + [Huma](https://huma.rocks). Validação por tags, OpenAPI 3.1 gerado do código, erros RFC 9457, SSE e streaming.
- **Banco:** MongoDB com driver v2 e conexões tipadas (um client por cluster).
- **Observabilidade:** OpenTelemetry (traces, métricas, `trace_id` nos logs slog).
- **Auth:** v1 (JWT legado do auth-service) e v2 (Samurai via Kong), com rotas fail-closed.
- **Qualidade:** golangci-lint, lefthook, testcontainers, govulncheck, Sonar, CI/CD.
- **Go 1.27**, organizado por feature.

> `internal/user` e `internal/export` são **exemplos** do padrão. Remova o que não for usar (veja "Remover um módulo").

## Pré-requisitos

Go 1.27, Docker, `make`, `curl` e `git`. As outras ferramentas vêm com o projeto: mockery, lefthook,
air e govulncheck pela diretiva `tool` do `go.mod`, e o golangci-lint por `make lint-install`.

## Criar um serviço novo

```bash
git clone git@github.com:rankmyapp/go-service-boilerplate.git meu-servico
cd meu-servico && rm -rf .git && git init

# 1. Troque o caminho do módulo e o nome do serviço em todos os arquivos
#    (go.mod, imports, Dockerfile, workflows, sonar-project.properties, Makefile)
grep -rl 'go-service-boilerplate' --exclude-dir=.git . | \
  xargs sed -i 's#rankmyapp/go-service-boilerplate#rankmyapp/meu-servico#g; s#go-service-boilerplate#meu-servico#g'

# 2. Remova os módulos que não vai usar (tabela abaixo) e confira
go mod tidy && go build ./... && make test

make lint-install hooks
cp .env.example .env
make dev
```

### Remover um módulo

| Módulo | Apague | Ajuste |
|---|---|---|
| auth v1 | `internal/platform/auth/authv1/`, `cmd/api/module_authv1.go` | campo `AuthV1` em `cmd/api/config.go`; chamada `authV1Resolver` em `cmd/api/modules.go`; bloco `AUTH_V1_*` do `.env.example`; `v1` de `AUTH_RESOLVERS`; teste `TestRun_V1WithoutSecretFails` |
| auth v2 | `internal/platform/auth/authv2/`, `cmd/api/module_authv2.go` | chamada `authV2Resolver` em `modules.go`; `v2` de `AUTH_RESOLVERS` |
| cache Redis | `internal/platform/cache/`, `cmd/api/module_redis.go`, `cmd/api/module_redis_integration_test.go` | campo `Redis` em `config.go`; chamada `connectRedis` em `modules.go`; `REDIS_*` no `.env.example` e nos testes de `cmd/api`; serviço `redis` do `docker-compose.yaml` |
| exemplo `user` | `internal/user/`, `cmd/api/module_user.go`, `cmd/api/module_user_integration_test.go` | campo `Users` em `config.go`; chamada `registerUsers` em `modules.go` e `checkUsersRoute` no teste de integração; `AUTH_V1_PERMISSIONS_USERS_*`; pacote no `.mockery.yml` |
| exemplo `export` | `internal/export/`, `cmd/api/module_export.go` | campo `Exports` em `config.go`; chamada `registerExports` em `modules.go`; `AUTH_V1_PERMISSIONS_EXPORTS_*` |

Depois de remover: `go mod tidy && make lint test`.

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

> **Pré-condições do v2** (o serviço confia nos headers `x-organization-id` e `x-asset-id`):
>
> 1. **Toda rota do Kong que chega ao serviço precisa remover esses headers vindos do cliente**,
>    inclusive as rotas do host legado (v1). Hoje só o plugin do host SSO faz isso. Numa rota legada
>    sem `request-transformer` com `remove.headers: [x-organization-id, x-asset-id]`, qualquer
>    cliente consegue se passar por um usuário v2 de qualquer organização. Se o serviço não for
>    exposto no host legado, use `AUTH_RESOLVERS=v2`.
> 2. **O Kong precisa ser o único caminho até o pod.** Aplique uma NetworkPolicy no chart (`helm-rank`):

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

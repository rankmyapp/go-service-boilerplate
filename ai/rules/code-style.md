# Estilo de Código

Referência viva: `internal/user/`. Quando este arquivo e o código divergirem, o código da
feature de exemplo e o `.golangci.yml` vencem — e este arquivo deve ser corrigido.

## Go — Convenções Gerais

### Nomenclatura
- Nomes em **inglês**.
- Exportado `PascalCase`, privado `camelCase`; acrônimos em maiúsculas (`userID`, `HTTPAddr`).
- Pacote com nome curto, minúsculo, sem `_`; não repetir o pacote no nome (`user.Service`, não
  `user.UserService`).
- Arquivos em `snake_case.go`; testes `*_test.go` no mesmo pacote.

### Erros
- Sempre tratar erros; nunca ignorar com `_` sem motivo comentado.
- Contexto com `fmt.Errorf("op: %w", err)`; comparar com `errors.Is` / `errors.AsType`.
- Não logar e retornar o mesmo erro: quem converte (handler via `apperr.ToHuma`) decide.
- Mensagens em minúsculo, sem ponto final.

### Contexto
- `ctx context.Context` é o primeiro parâmetro de toda função que faz I/O.
- Em request, use o `ctx` recebido do Huma; nunca `context.Background()`.

### Comentários
- Comentar o **porquê**, não o **o quê**.
- Doc comment em tipos e funções exportados é recomendado (o lint não exige).
- Sem código comentado; sem TODO sem ticket.

### Formatação e Lint
- `make fmt` (gofumpt, gci, golines a 120 colunas) e `make lint` antes de pedir revisão.
- Imports em três grupos: stdlib → externos → módulo local (o `gci` garante).
- Limites do lint: linha 120, função 80 linhas/50 instruções, complexidade cognitiva 20
  (ver `.golangci.yml`). Se estourar, extraia funções — não desligue o linter.
- `slog` sempre com pares chave-valor e variante `*Context` quando houver `ctx` (`sloglint`).
- Use `any`, nunca `interface{}`.

## Arquivos de uma Feature

### `model.go`
- Entidade de domínio sem tags `json`/`bson`.
- Comentário do pacote fica aqui.
- Sem dependência de Gin, Huma ou driver.

### `errors.go`
- Só erros sentinela: `var ErrNotFound = apperr.New(apperr.KindNotFound, "user not found")`.
- A mensagem é **segura para o cliente**: ela vai no `detail` do problem+json.
- Para anexar causa interna: `apperr.Wrap(kind, msgSegura, err)`.

### `service.go`
- Declara a interface `Repository` que consome, com doc de cada método (inclusive quais erros
  sentinela retorna).
- `Service` struct concreta; `NewService(repo, ...)` retorna `*Service`.
- Dependências de tempo injetáveis (`now func() time.Time`) para teste.
- Não importa Gin, Huma, `net/http` nem o driver Mongo.

### `repository_mongo.go`
- `MongoRepository` com `NewMongoRepository(db *mongo.Database)`.
- Struct `document` privada com tags `bson`, convertida para o model (`toUser()`); nunca sai do
  arquivo.
- `EnsureIndexes(ctx)` cria os índices que o repositório usa.
- Traduz erros do driver para sentinelas (`mongo.ErrNoDocuments` → `ErrNotFound`, chave duplicada →
  sentinela de conflito como `ErrEmailTaken`, id inválido → `ErrInvalidID`).
- Listagens recebem `afterID` e `limit` (keyset) — ver `/ai/standards/database-policy.md`.

### `handler.go`
- `Register(api huma.API, svc *Service, az *auth.Authorizer, perms Permissions, ...) error`.
- Struct `Config`/`Permissions` da feature com `envPrefix:"AUTH_V1_PERMISSIONS_<FEATURE>_"`.
- DTOs privados com `json` em snake_case e tags de validação Huma (`minLength`, `maxLength`,
  `format`, `enum`, `minimum`...).
- Toda rota passa por `az.Protect(&op, perms.X)` antes do `huma.Register` (ou é marcada com
  `auth.Public`). O helper genérico `protected[I, O]` de `internal/user/handler.go` é o modelo.
- Todo erro volta como `apperr.ToHuma(ctx, err)`.
- `OperationID` em kebab-case e `Tags` com o nome da feature.

## Testes

- **Unidade**: tabela quando houver vários casos; `t.Context()` em vez de
  `context.Background()`; mocks do mockery (`NewMockRepository(t)` + `EXPECT()`), que verificam
  as expectativas sozinhos no fim do teste.
- **Handler**: `humatest.New(t)` + `az.Middleware` + `Register`; verifica status e corpo.
- **Tempo**: `testing/synctest` em vez de `time.Sleep` (ver `internal/export/handler_test.go`).
- **Integração**: primeira linha `//go:build integration`; um container por pacote via `TestMain`
  (testcontainers). Nunca conectar em banco real de ambiente.
- **Mocks**: adicione a interface em `.mockery.yml` e rode `make mocks`; o arquivo gerado é
  `mocks_test.go` ao lado da interface (nunca entra no binário). Não edite à mão.
- **Benchmarks**: `for b.Loop() { ... }` e `make bench`.

## Recursos de Go 1.24–1.27

Use os recursos novos em vez dos padrões antigos. Onde já aparecem no código:

| Versão | Recurso | Onde | Regra |
|---|---|---|---|
| 1.24 | diretiva `tool` | `go.mod` | Ferramenta Go entra por `tool` e roda com `go tool <nome>` (exceto golangci-lint) |
| 1.24 | `omitzero` | DTOs (`internal/user/handler.go`, `internal/platform/pagination`) | Preferir a `omitempty` para `time.Time` e structs |
| 1.24 | `t.Context()` | testes | Contexto de teste, cancelado no fim |
| 1.24 | `b.Loop()` | benchmarks | Laço de benchmark (não usar `b.N`) |
| 1.23/1.24 | iteradores, `strings.SplitSeq` | `internal/export/csv`, `authv1`, `cmd/setup` | Preferir a `strings.Split` quando só itera; `iter.Seq` para produzir linhas |
| 1.25 | `sync.WaitGroup.Go` | — | Para disparar goroutines com espera, em vez de `Add`/`Done` |
| 1.25 | `testing/synctest` | `internal/export/handler_test.go` | Testes que dependem de tempo |
| 1.25 | `http.CrossOriginProtection` | `internal/platform/httpserver/middleware.go` | Proteção CSRF; já ativo, não duplicar |
| 1.25 | `runtime/trace.FlightRecorder` | `internal/platform/debug` | Diagnóstico sob demanda |
| 1.26 | `errors.AsType[T]` | `apperr`, `auth` | Preferir a `errors.As` com variável |
| 1.26 | `go fix` (modernizers) | `make fix` | Rodar ao atualizar o Go |
| 1.27 | métodos genéricos | `pagination.Request.Build[T]` | Permitido quando evita duplicação |
| 1.27 | `encoding/json` sobre a v2 | automático | Rejeita UTF-8 inválido e chaves duplicadas: considere isso ao ler payloads externos |

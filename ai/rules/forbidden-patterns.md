# Padrões Proibidos

Estes padrões nunca devem ser introduzidos sem aprovação humana explícita.

## Código

### Erros ignorados
```go
// PROIBIDO
result, _ := someFunction()

// CORRETO
result, err := someFunction()
if err != nil {
    return fmt.Errorf("context: %w", err)
}
```

### Contexto ignorado
```go
// PROIBIDO — perde cancelamento, timeout e trace
repo.Create(context.Background(), u)

// CORRETO — ctx recebido do handler Huma
repo.Create(ctx, u)
```

### Devolver `err.Error()` ao cliente
```go
// PROIBIDO — vaza detalhes internos (driver, URI, coleção...)
return nil, huma.Error500InternalServerError(err.Error())
return nil, huma.Error400BadRequest("falha: " + err.Error())

// CORRETO
return nil, apperr.ToHuma(ctx, err)
```

### Stack trace em resposta HTTP
Nunca. O recovery do `httpserver` já loga o panic e responde `500` genérico.

### Lógica de negócio no handler
```go
// PROIBIDO — regra de negócio pertence ao service
func (h handlers) create(ctx context.Context, in *createInput) (*userOutput, error) {
    if in.Body.Email == "" {
        in.Body.Email = "default@example.com" // REGRA DE NEGÓCIO AQUI = ERRADO
    }
    // ...
}
```

### Gin, Huma ou `net/http` no service
```go
// PROIBIDO — service.go não conhece transporte
package user

import "github.com/danielgtaylor/huma/v2" // NUNCA em service.go
```

### Credenciais hardcoded
```go
// PROIBIDO
const jwtSecret = "minha-senha-super-secreta"

// CORRETO — campo tipado com tag env, lido por config.Load
type Config struct {
    JWTSecret string `env:"AUTH_V1_JWT_SECRET"`
}
```

### `os.Getenv` espalhado
Configuração só pela `Config` tipada (`cmd/api/config.go` + structs dos pacotes). Não ler variáveis
de ambiente direto em feature ou service.

### `interface{}`
Use `any`.

## Banco

### `Find` sem limite
```go
// PROIBIDO — cresce sem controle
cur, err := r.coll.Find(ctx, bson.D{})

// CORRETO — keyset + limite (ver internal/user/repository_mongo.go)
cur, err := r.coll.Find(ctx, filter, options.Find().
    SetSort(bson.D{{Key: "_id", Value: 1}}).
    SetLimit(int64(limit)))
```

### Paginação com `skip`/offset
Usar `internal/platform/pagination` (cursor).

### Acesso ao banco fora do repositório
```go
// PROIBIDO — service acessando MongoDB diretamente
func (s *Service) Create(ctx context.Context, name, email string) (*User, error) {
    _, err := s.db.Collection("users").InsertOne(ctx, ...) // ERRADO
```

### Mapa dinâmico de conexões
Nada de gerenciador genérico com `map[string]...` de conexões. Cada conexão é um campo tipado em
`MongoConfig` (`cmd/api/config.go`).

## Arquitetura

### Inversão de dependência violada
- Service importando a implementação concreta do repositório.
- `internal/platform/` importando `internal/<feature>/`.
- Uma feature importando outra.

### Organização por camadas
Não criar `handlers/`, `usecase/`, `repository/`, `models/`, `utils/` ou `helpers/`. Tudo da feature
fica em `internal/<feature>/`.

### Rota sem guard
```go
// PROIBIDO — rota registrada sem Protect (com v1 ativo, o middleware responde 403 para todo usuário v1)
huma.Register(api, op, handler)

// CORRETO
if err := az.Protect(&op, perms.Create); err != nil {
    return err
}
huma.Register(api, op, handler)
```

<!-- setup:begin setup -->
### Marcadores do setup dentro de bloco de import
```go
// PROIBIDO — gci/goimports reordenam e quebram os marcadores
import (
    // setup:begin cache-redis
    rediscache "github.com/rankmyapp/go-service-boilerplate/internal/platform/cache/redis"
    // setup:end cache-redis
)
```
O código de módulo opcional fica em `cmd/api/module_<nome>.go`; marcadores só em campos e chamadas.

<!-- setup:end setup -->
## Testes

### Teste de integração sem build tag
```go
// PROIBIDO — vai rodar em make test sem Docker
package user

import tcmongo "github.com/testcontainers/testcontainers-go/modules/mongodb"

// CORRETO
//go:build integration

package user
```

### Teste conectado a banco real de ambiente
Usar testcontainers ou mocks; nunca DEV/PRD.

### Mock escrito ou editado à mão
Mocks vêm de `make mocks` (`.mockery.yml`). Não editar `mocks_test.go`.

### `time.Sleep` para esperar
Usar `testing/synctest` ou sincronização explícita.

## Dependências e Infraestrutura

### Nova dependência sem justificativa
Adicionar entrada em `go.mod` sem consultar `/ai/standards/libraries-policy.md` e sem aprovação humana.

### Novo banco de dados sem aprovação
Banco não catalogado em `/ai/standards/database-policy.md`.

### `.env` na imagem ou `.env.example` com valores reais
```bash
# PROIBIDO — nunca valores reais no .env.example
AUTH_V1_JWT_SECRET=minha-senha-real-aqui

# CORRETO
AUTH_V1_JWT_SECRET=change-me
```

## Git e Processo

### Push direto em `main`/`master`
O agente não realiza push em branches protegidas.

### Commit sem revisão humana
O agente não commita código sem que o humano tenha revisado o diff.

### Pular hooks
Não usar `--no-verify` para fugir do lefthook.

### Modificar CI/CD sem aprovação
Alterações em `Dockerfile`, `docker-compose.yaml`, `Makefile`, `.golangci.yml`, `lefthook.yml` ou
`.github/workflows/` exigem aprovação humana.

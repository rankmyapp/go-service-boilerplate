# Política de Banco de Dados

## Bancos em Uso

| Banco | Uso Recomendado | Cuidados |
|---|---|---|
| MongoDB | Banco do template: documentos, dados semi-estruturados | Evitar uso como banco relacional disfarçado; controlar tamanho de documentos e arrays |
| Redis (módulo opcional `cache-redis`) | Cache read-through com `singleflight` | Nunca como fonte da verdade; sempre com TTL |

Introduzir outro banco (PostgreSQL, MySQL, SQLite, banco vetorial, storage externo etc.) exige
justificativa técnica e aprovação humana — ver `/ai/standards/restricted-technologies.md`.

## MongoDB — Padrões Obrigatórios

### Driver
- Somente o driver oficial v2: `go.mongodb.org/mongo-driver/v2`.
- Filtros com `bson.D`/`bson.M`; nunca montar query a partir de string ou de JSON do cliente sem
  validação (risco de injeção de operadores).

### Conexões
- Cada conexão é um **campo tipado** em `MongoConfig` (`cmd/api/config.go`), do tipo
  `mongodb.Conn`, com `envPrefix` próprio (ex.: `MONGO_PRIMARY_`). Sem mapa dinâmico de conexões.
- Abrir com `mongodb.Clients.Database(ctx, conn)` no `run.go`; o client é fechado pela
  `lifecycle.Stack` e pingado no `/readyz`.
- **Um client por URI**: conexões com o mesmo URI compartilham o client (e o pool); as opções de pool
  da segunda conexão são ignoradas, com aviso no log.
- Pool, timeout por operação (`timeoutMS` do driver), read preference e compressão vêm do
  `mongodb.Conn` — ver os defaults nas tags em `internal/platform/mongodb/mongodb.go`.

### Contexto
- Toda operação recebe o `ctx` do request. O timeout padrão por operação já vem do client
  (`MONGO_<NOME>_TIMEOUT`); só crie `context.WithTimeout` quando a operação precisa de prazo
  diferente.

### Estrutura do Repositório
- Implementação em `internal/<feature>/repository_mongo.go`, satisfazendo a interface declarada no
  `service.go`. Referência: `internal/user/repository_mongo.go`.
- Documento `bson` privado ao arquivo, convertido para o model.

### Índices
- Cada repositório expõe `EnsureIndexes(ctx)`, chamado no wiring durante o startup.
- Índice nomeado (`SetName`) para todo campo de busca frequente e índice único para unicidade
  (ex.: email).
- Toda consulta nova deve ter índice que a suporte; verifique com `explain` em DEV.

### Consultas
- **Nunca `Find` sem limite**: listagens usam `SetLimit` e paginação.
- **Paginação keyset**: `_id > último` (ou outro campo indexado e único) + ordenação pelo mesmo
  campo, pedindo `limit+1` para saber se há próxima página (`pagination.Request.Build`). Sem
  `skip`/offset.
- Projeção quando o documento é grande e só parte dos campos é usada.
- Consultas paralelas com `errgroup` e `SetLimit`.

### IDs
- `bson:"_id,omitempty"` com `bson.ObjectID`; o repositório devolve o id como string.
- Id inválido vira erro de domínio (`ErrInvalidID` → 422), não erro interno.

## Regras de Segurança para Bancos

- URIs somente via variável de ambiente; nunca hardcoded.
- URIs nunca aparecem em log ou erro: `internal/platform/mongodb` remove URI e senha das mensagens.
- Usuário de banco com o mínimo de privilégios (não usar root/admin em produção).
- Em produção: TLS nas conexões.
- Produção deve ter proteção contra drop e deleções em massa.

## Testes

- Integração com testcontainers (`//go:build integration`), um container por pacote via `TestMain`.
- Nunca conectar teste a banco real de ambiente nem usar banco em memória como substituto.

## Proibido sem Aprovação

- Introduzir novo banco não listado acima
- Usar banco vetorial sem análise de privacidade dos dados indexados
- Conectar a banco de produção a partir de ambiente de desenvolvimento

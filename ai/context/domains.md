# Domínios e Entidades

## Features de Exemplo

`internal/user/` e `internal/export/` são **exemplos** do padrão do template. O setup
(`go run ./cmd/setup`) remove os que não forem mantidos (módulos `example-user` e
`example-export`). Não trate essas features como domínio real do serviço.

### `internal/user/` — referência do padrão

Mostra:
- CRUD completo com os cinco arquivos de uma feature (`model.go`, `errors.go`, `service.go`,
  `repository_mongo.go`, `handler.go`);
- interface `Repository` declarada no service e mock gerado em `mocks_test.go`;
- validação de entrada por tags Huma e erros de domínio com `apperr`;
- paginação por cursor (`pagination.Request` / `pagination.Page`);
- índice único criado por `EnsureIndexes` e erro de chave duplicada virando `409`;
- permissões v1 por rota (`AUTH_V1_PERMISSIONS_USERS_*`) com o helper `protected`;
- testes de handler com `humatest` e de repositório com testcontainers.

### `internal/export/` — streaming e SSE

Mostra:
- Strategy Pattern: `Strategy.Prepare` valida antes do primeiro byte (erro vira `422`) e
  `File.Write` escreve na resposta; estratégias em `internal/export/{csv,pdf,jpeg}`, ligadas em
  `cmd/api/module_export.go`;
- `huma.StreamResponse` para download (CSV é streaming real linha a linha; PDF/JPEG geram em
  memória e copiam);
- nome de arquivo seguro para `Content-Disposition`;
- endpoint de demonstração SSE (`sse.Register`) com testes usando `testing/synctest`.

## Domínio do Serviço

> Preencha esta seção ao criar o serviço a partir do template. Mantenha curta e aponte para o
> código em vez de copiar structs.

### Visão geral

<!-- O que o serviço faz, para quem, e com quais outros serviços conversa. -->

### Entidades

| Entidade | Pasta | Descrição |
|---|---|---|
| <!-- Nome --> | <!-- `internal/<feature>/` --> | <!-- uma linha --> |

### Regras de negócio importantes

1. <!-- regra -->

### Integrações

| Serviço/recurso | Tipo (HTTP, Mongo, Redis…) | Observação |
|---|---|---|
| <!-- --> | <!-- --> | <!-- --> |

### Permissões

| Rota | Auth (v1/v2) | Variável de permissão v1 / feature no Kong |
|---|---|---|
| <!-- --> | <!-- --> | <!-- --> |

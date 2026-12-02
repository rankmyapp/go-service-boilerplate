# Política de API e Integração

## Padrões Obrigatórios para Novos Endpoints

Toda API ou integração proposta deve contemplar:

- [ ] Rota registrada com `huma.Register` (ou `sse.Register`) sob `/api/v1`
- [ ] Autenticação: toda rota é autenticada, salvo `auth.Public` explícito
- [ ] Autorização: `az.Protect(&op, perms)` com a lista de permissões v1 da rota (ver `/ai/rules/security.md`)
- [ ] Validação de entrada por tags Huma nos DTOs (`minLength`, `maxLength`, `format`, `enum`, `minimum`...)
- [ ] Erros via `apperr.ToHuma` (problem+json, RFC 9457)
- [ ] Paginação por cursor quando retorna lista
- [ ] Logs seguros (sem dados sensíveis)
- [ ] `ctx` do request propagado até o banco

## Contratos HTTP

### Prefixo de rota
Todos os endpoints de negócio ficam sob `/api/v1` (`httpserver.APIPrefix`; o `huma.API` recebido em
`Register` já está nesse grupo).

### Verbos HTTP
| Ação | Verbo | Exemplo |
|---|---|---|
| Criar | POST | `POST /api/v1/users` |
| Listar | GET | `GET /api/v1/users?limit=20&cursor=...` |
| Buscar por ID | GET | `GET /api/v1/users/{id}` |
| Atualizar | PUT | `PUT /api/v1/users/{id}` |
| Deletar | DELETE | `DELETE /api/v1/users/{id}` |
| Exportar | POST | `POST /api/v1/exports` |

### JSON
- Campos em **snake_case** (`created_at`, `next_cursor`).
- `omitzero` para campos opcionais (`time.Time`, structs).

### Status Codes Padrão
| Situação | Status | Origem |
|---|---|---|
| Criação | `201 Created` | `DefaultStatus` da operação |
| Leitura / update | `200 OK` | |
| Deleção | `204 No Content` | |
| Corpo/parâmetro inválido | `422 Unprocessable Entity` | validação Huma ou `apperr.KindInvalid` |
| Sem credencial ou credencial inválida | `401 Unauthorized` | middleware de auth |
| Autenticado mas sem permissão | `403 Forbidden` | middleware de auth ou `apperr.KindForbidden` |
| Não encontrado | `404 Not Found` | `apperr.KindNotFound` |
| Conflito (ex.: unicidade) | `409 Conflict` | `apperr.KindConflict` |
| Erro interno | `500 Internal Server Error` | qualquer erro sem `Kind` conhecido |

**401 vs 403**: 401 quando não se sabe quem chama; 403 quando se sabe, mas falta permissão
(`insufficient_permissions`) ou o `x-asset-id` exigido (`asset_required`).

### Formato de Resposta de Erro
Problem Details (RFC 9457), `Content-Type: application/problem+json`, gerado pelo Huma a partir de
`apperr.ToHuma`:

```json
{
  "title": "Not Found",
  "status": 404,
  "detail": "user not found"
}
```

- O `detail` é a mensagem do sentinela (`errors.go`), escrita para o cliente.
- Erro desconhecido vira `500` com `detail` genérico; o erro real vai para o log com `trace_id`.
- Nunca expor: `err.Error()` de infraestrutura, stack traces, queries, paths internos, versões de
  libs, URIs ou detalhes de infraestrutura.

## OpenAPI

- Gerado pelo Huma a partir das structs de input/output (OpenAPI 3.1). Não há anotações nem passo
  de geração.
- Servido em `/docs` (UI) e `/openapi.json`; desligável com `HTTP_DOCS_ENABLED=false`.
- Cada operação tem `OperationID` (kebab-case), `Summary` e `Tags`; `doc:"..."` nos campos quando
  o nome não basta.

## Paginação

Por cursor opaco (keyset), com `internal/platform/pagination`:

- Entrada: `?limit=&cursor=` — embutir `pagination.Request` no input.
- Saída: `pagination.Page[T]` → `{"items": [...], "next_cursor": "..."}`; sem `next_cursor` na
  última página.
- `limit` ausente usa `HTTP_PAGE_DEFAULT`; acima de `HTTP_PAGE_MAX` é reduzido ao máximo
  (`Request.Normalize`).
- Sem `page`/`offset`/`total`. Exemplo completo: `list` em `internal/user/handler.go`.

## Streaming e SSE

- Downloads grandes com `huma.StreamResponse`, validando tudo **antes** do primeiro byte
  (exemplo em `internal/export/handler.go`).
- Eventos com `sse.Register`.
- WebSocket ou o que o Huma não cobre: rota Gin no mesmo engine, com a mesma auth.

## Rate Limiting

Não existe no serviço: fica no Kong. Não implementar rate limit em memória.

## Versionamento de API

- Versão atual: `/api/v1`.
- Nova versão major: `/api/v2`, mantendo v1 durante a migração.
- Não quebrar contratos existentes sem período de deprecação.

## Integração com Serviços Externos

O template **não consome APIs externas**. Quando o serviço precisar:

- [ ] Client em `internal/platform/<nome>` (genérico) ou na feature (específico), com interface em quem usa
- [ ] `http.Client` com timeout configurável via env; `ctx` do request propagado
- [ ] Instrumentação OTEL (`otelhttp` exige aprovação de dependência)
- [ ] Retry com backoff só para erros transientes e operações idempotentes
- [ ] Fallback definido
- [ ] Logs de chamadas externas sem dados sensíveis
- [ ] Check no `/readyz` só se a dependência for obrigatória para atender
- [ ] Aprovação humana para nova dependência (`/ai/standards/restricted-technologies.md`)

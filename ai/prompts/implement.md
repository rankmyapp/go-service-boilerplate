# Prompt: Implementar Feature

## Pré-condições

Antes de implementar, confirme:
- [ ] Plano aprovado pelo humano (ver `/ai/prompts/plan-from-ticket.md`)
- [ ] Branch criada com convenção `feat/PROJ-123-nome-da-task`
- [ ] Padrões consultados em `/ai/standards/`
- [ ] `internal/user/` lido como referência do padrão

## Instruções de Implementação

### Ordem (por feature, de dentro para fora)

Tudo da feature fica em `internal/<feature>/`. Implemente uma feature completa por vez:

1. **`model.go`** — entidade de domínio, sem tags `json`/`bson`; comentário do pacote
2. **`errors.go`** — erros sentinela com `apperr.New(kind, "mensagem segura")`
3. **`service.go`** — interface `Repository` (o que o service precisa) + regra de negócio
4. **`service_test.go`** — adicionar a interface em `.mockery.yml`, rodar `make mocks`, testar o service com o mock
5. **`repository_mongo.go`** — documento `bson` privado, `EnsureIndexes`, tradução de erros do driver
6. **`repository_mongo_integration_test.go`** — `//go:build integration`, testcontainers
7. **`handler.go`** — `Config`/`Permissions` v1, DTOs com validação Huma, `Register` com `az.Protect`
8. **`handler_test.go`** — `humatest`
9. **Wiring** — campo de config na `Config` (`cmd/api/config.go`) e `register<Feature>` chamado em `registerModules` (`cmd/api/modules.go`)
10. **`.env.example`** — variáveis novas com valores fictícios

Para mexer em uma feature existente, siga a mesma ordem só nos arquivos tocados.

### Padrões de Código

Consulte `/ai/rules/code-style.md` (seções por arquivo, testes, recursos de Go) e
`/ai/standards/api-policy.md` (contratos, erros, paginação).

### Checklist de Segurança por Arquivo

**`handler.go`:**
- [ ] Toda rota com `az.Protect(&op, perms)` (ou `auth.Public` aprovado)
- [ ] Validação por tags Huma em todo campo de entrada (tamanhos, formatos, enums)
- [ ] Erros sempre via `apperr.ToHuma(ctx, err)`; nunca `err.Error()` ao cliente
- [ ] Listas com `pagination.Request` / `pagination.Page`

**`service.go`:**
- [ ] Regras de negócio validadas antes de chamar o repositório
- [ ] Retorna sentinelas de `errors.go` (ou erros com contexto), sem logar
- [ ] Não importa Gin, Huma, `net/http` nem o driver

**`repository_mongo.go`:**
- [ ] `ctx` em toda operação
- [ ] Nenhum `Find` sem limite; paginação keyset
- [ ] Índices em `EnsureIndexes`
- [ ] Sem log de dados sensíveis

**`model.go`:**
- [ ] Sem tags e sem dependências de transporte ou banco

### Estrutura de Testes

Copie a forma dos testes de `internal/user/`:

- Service: `internal/user/service_test.go` (`NewMockRepository(t)`, `EXPECT()`, `t.Context()`).
- Handler: `internal/user/handler_test.go` (`humatest.New`, `auth.New` em modo local, `Register`).
- Repositório: `internal/user/repository_mongo_integration_test.go` (`TestMain` com um container
  Mongo por pacote).

## Verificação

```bash
make test             # obrigatório
make test-integration # se tocou repository_mongo.go ou wiring
make lint             # obrigatório
```

## Restrições

- Não introduzir nova dependência sem consultar `/ai/standards/libraries-policy.md`
- Não alterar arquitetura sem aprovação humana (`/ai/standards/architecture-policy.md`)
- Não editar `mocks_test.go` à mão
- Não commitar — o commit é feito após revisão humana

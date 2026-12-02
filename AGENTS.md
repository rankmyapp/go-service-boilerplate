# AGENTS.md

Template de serviços Go da RankMyApp: API REST com Gin + Huma (OpenAPI 3.1), MongoDB (driver v2),
OpenTelemetry e auth v1 (JWT legado) / v2 (Samurai via Kong). Organizado por feature.
`internal/user` e `internal/export` são **exemplos**; o setup remove o que não for usado.

<!-- setup:begin setup -->
> **Template:** `go run ./cmd/setup` transforma este repositório em um serviço novo (renomeia o módulo,
> remove os módulos não escolhidos e apaga a si mesmo). `cmd/setup/` e os marcadores
> `setup:begin/end` só existem no template.
<!-- setup:end setup -->

## Comandos

| Comando | O que faz |
|---|---|
| `make dev` | Sobe Mongo/Redis/LGTM (compose) e roda a API com hot reload (air) |
| `make test` | Testes de unidade (sem Docker) |
| `make test-integration` | Unidade + integração (testcontainers, precisa de Docker) |
| `make lint` / `make fmt` | golangci-lint (binário fixo em `./bin`, instalado com `make lint-install`) |
| `make mocks` | Gera mocks (`.mockery.yml` → `mocks_test.go` ao lado da interface) |
| `make vuln` | govulncheck |
| `make hooks` | Instala os git hooks (lefthook) |

Um teste: `go test ./internal/user/ -run TestCreate_Returns201`.

## Mapa

```
cmd/api/            main.go, run.go (wiring explícito), config.go (Config raiz),
                    modules.go + module_<nome>.go (um arquivo por módulo opcional)
internal/platform/  núcleo: config, httpserver, mongodb, telemetry, apperr, pagination,
                    lifecycle, auth (+ authv1, authv2), cache/redis, debug — nunca importa features
internal/user/      EXEMPLO: model, errors, service (+ interface Repository), repository_mongo, handler
internal/export/    EXEMPLO: estratégias csv/pdf/jpeg com streaming + SSE
```

## Regras de ouro

- Pasta por feature; dependências apontam para dentro (handler → service → interface do repositório).
- Erros de domínio com `apperr` e resposta via `apperr.ToHuma`; nunca devolver `err.Error()` interno.
- Toda rota Huma é autenticada, salvo `auth.Public`; com v1 ativo, `Protect` exige lista de permissões.
- Listagens sempre paginadas (`pagination`); nunca `find` sem limite.
- `ctx` é o primeiro parâmetro; nada de `context.Background()` em request.
- Testes de integração com build tag `integration`.
<!-- setup:begin setup -->
- Marcadores `setup:begin/end` nunca dentro de blocos de import.
<!-- setup:end setup -->
- Configuração só por variáveis de ambiente: fonte da verdade em `cmd/api/config.go` e `.env.example`.

## Contexto e regras detalhadas

Leia antes de mudanças relevantes:

- Contexto: `ai/context/architecture.md`, `ai/context/domains.md`, `ai/context/tech-stack.md`
- Regras: `ai/rules/code-style.md`, `ai/rules/security.md`, `ai/rules/forbidden-patterns.md`, `ai/rules/git-conventions.md`
- Padrões: `ai/standards/*.md` (tecnologias permitidas/restritas, libs, banco, arquitetura, API, segurança, observabilidade)
- Prompts e fluxos: `ai/prompts/`, `ai/workflows/`

Não introduza tecnologia nova sem justificar e pedir aprovação humana.

## Estado da tarefa

Para tarefas longas, copie `ai/state/STATE.template.md` para `ai/state/STATE.md` (não versionado) e
mantenha-o atualizado. Nunca registre segredos.

## Governança

1. Planos aprovados antes de implementar.
2. Menor privilégio.
3. Nunca ler, copiar ou expor `.env`, tokens ou credenciais.
4. Sem commit/push sem revisão humana.

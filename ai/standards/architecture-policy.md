# Política de Arquitetura

Somente regras. A descrição de como o projeto está organizado fica em `/ai/context/architecture.md`.

## Regras de Dependência

1. **Dependências apontam para dentro**: `handler.go` → `service.go` → interface `Repository`.
   O service nunca importa `repository_mongo.go`, Gin, Huma ou `net/http`.
2. **`internal/platform/` nunca importa uma feature** (`internal/<feature>/`). Isso mantém o núcleo
   extraível para um módulo compartilhado no futuro.
3. **Uma feature não importa outra feature.** Se duas precisam conversar, a dependência é declarada
   como interface em quem consome e ligada no `cmd/api/`.
4. **Interface fica em quem usa** (ex.: `Repository` em `service.go`), não ao lado da implementação.
5. **Model não conhece JSON nem BSON**: DTOs ficam no `handler.go`; documento `bson` fica no
   `repository_mongo.go`, privado ao arquivo.

## Regras de Organização

- Pasta por feature: `internal/<feature>/` com os arquivos `model.go`, `errors.go`, `service.go`,
  `repository_mongo.go`, `handler.go` (ver `/ai/rules/code-style.md`).
- Sem pastas genéricas `utils/`, `helpers/`, `common/`, `models/`.
- Subpacotes dentro de uma feature só quando há várias implementações de uma mesma interface
  (ex.: estratégias de export em `internal/export/{csv,pdf,jpeg}`).
- Infraestrutura nova (outro banco, broker, client externo) vira pacote irmão em `internal/platform/`,
  com a mesma forma: `Connect`/construtor + closer na `lifecycle.Stack` + check no `/readyz`.

## Regras de Wiring

- Wiring explícito em `cmd/api/`; **sem framework de DI**.
- Feature nova: um `register<Feature>` chamado em `registerModules` (`cmd/api/modules.go`). Para
  features fixas do serviço, o wiring pode ficar direto em `modules.go` ou em um arquivo próprio
  em `cmd/api/`.
- Config da feature é um campo da `Config` raiz (`cmd/api/config.go`) com `envPrefix` próprio.
- Repositórios com índices chamam `EnsureIndexes(ctx)` no wiring, antes de registrar as rotas.
- Recurso aberto no startup registra closer na `lifecycle.Stack`.
<!-- setup:begin setup -->
- Marcadores `// setup:begin/end` **nunca dentro de blocos de import** (formatadores reordenam imports).
<!-- setup:end setup -->

## Erros

- Erros de domínio são sentinelas de `apperr` declarados em `errors.go` da feature.
- O handler converte qualquer erro com `apperr.ToHuma(ctx, err)`; nenhuma outra camada monta
  resposta HTTP.

## Workers e Processos Assíncronos

O template não tem mensageria. Se um serviço precisar de worker, ele deve ter: handler de mensagem,
validação do payload, regra de negócio reutilizando os services existentes, retry configurável,
idempotência, dead-letter, logs e traces. Introduzir broker exige aprovação
(`/ai/standards/restricted-technologies.md`).

## O que Exige Aprovação Antes de Implementar

- Introduzir framework de DI ou mudar o padrão de wiring.
- Mudar o padrão de erros (`apperr`) ou de paginação (`pagination`).
- Fazer `internal/platform/` depender de feature.
- Voltar a organizar por camadas (`handlers/`, `usecase/`, `repository/`).
- Mover regra de negócio para o handler ou para o repositório.
- Remover o fail-closed da auth (ver `/ai/rules/security.md`).

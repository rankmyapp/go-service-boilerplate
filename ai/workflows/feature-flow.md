# Workflow: Desenvolvimento de Feature

Fluxo completo end-to-end para implementação de uma nova feature com agente de IA.

## Pré-requisitos

- Ticket criado e detalhado no sistema de gestão (Jira/Linear)
- Aceitação do ticket revisada e aprovada pelo time
- Branch `master` atualizada localmente

## Etapas

### 1. Carregar Contexto
```
Leia antes de iniciar qualquer tarefa:
- AGENTS.md (entrypoint)
- /ai/context/architecture.md
- /ai/context/domains.md
- /ai/context/tech-stack.md
- /ai/state/STATE.template.md
```

Se a tarefa for longa, copie `/ai/state/STATE.template.md` para `/ai/state/STATE.md` e mantenha o estado atualizado durante o fluxo.

### 2. Carregar Padrões Downstream
```
Consulte antes de propor qualquer decisão técnica:
- /ai/standards/allowed-technologies.md
- /ai/standards/restricted-technologies.md
- /ai/standards/libraries-policy.md
- /ai/standards/database-policy.md
- /ai/standards/architecture-policy.md
- /ai/standards/api-policy.md
- /ai/standards/security-iso27001.md
```

### 3. Criar Branch
```bash
git checkout master && git pull
git checkout -b feat/PROJ-123-nome-da-feature
```
Convenção: `feat/PROJ-NNN-descricao-curta`

### 4. Planejar Implementação
Usar o prompt `/ai/prompts/plan-from-ticket.md`.

Entregar ao humano:
- Lista de arquivos afetados (criar/modificar/ler)
- Ordem de implementação
- Riscos e dependências identificados
- Testes planejados
- Dúvidas que bloqueiam implementação

**Aguardar aprovação humana antes de continuar.**

Após aprovação, registrar em `/ai/state/STATE.md`:
- plano aprovado
- arquivos previstos
- riscos aceitos
- dúvidas resolvidas ou pendentes

### 5. Validar Aderência Técnica
Antes de implementar, verificar se o plano respeita:
- [ ] Catálogo de tecnologias (`/ai/standards/allowed-technologies.md`)
- [ ] Padrões de arquitetura (`/ai/standards/architecture-policy.md`)
- [ ] Política de dependências (`/ai/standards/libraries-policy.md`)
- [ ] Política de banco (`/ai/standards/database-policy.md`)
- [ ] Segurança (`/ai/standards/security-iso27001.md`)

### 6. Implementar
Usar o prompt `/ai/prompts/implement.md`.

Seguir a ordem por feature, dentro de `internal/<feature>/` (detalhes no prompt):
1. `model.go` e `errors.go`
2. `service.go` (com a interface `Repository`)
3. `repository_mongo.go`
4. `handler.go`
5. Wiring em `cmd/api/` (`config.go` e `modules.go`)
6. `.env.example`

Atualizar `/ai/state/STATE.md` após blocos relevantes de alteração, registrando arquivos alterados, decisões tomadas e próximo passo.

### 7. Escrever Testes
- Mocks: adicionar a interface em `.mockery.yml` e rodar `make mocks`
- Unidade do service (mock do `Repository`)
- Handler com `humatest`
- Integração do repositório (`//go:build integration`, testcontainers)

Rodar e confirmar:
```bash
make test
make test-integration  # se tocou repositório ou wiring
make lint
```

Registrar em `/ai/state/STATE.md` os comandos executados e o resultado resumido.

### 8. Revisão de Código
- Agente faz auto-revisão usando `/ai/prompts/review-code.md`
- Humano revisa o diff completo

**Nenhum commit sem revisão humana.**

### 9. Validar Segurança
Checar antes do PR:
- [ ] Nenhum secret no código ou testes
- [ ] Logs sem dados sensíveis
- [ ] Respostas de erro via `apperr.ToHuma`, sem `err.Error()` interno
- [ ] Toda rota nova com `az.Protect` (ou `auth.Public` aprovado)
- [ ] `make vuln` sem vulnerabilidades
- [ ] Novas dependências aprovadas

### 10. Commit e PR
Após aprovação humana:
```bash
git add <arquivos específicos>
git commit -m "feat(<feature>): descrição do que foi implementado"  # lefthook valida a mensagem
git push -u origin feat/PROJ-123-nome-da-feature
```

Descrição do PR deve incluir:
- Link para o ticket
- O que foi implementado
- Como testar
- Checklist de segurança

## Critérios de Conclusão

- [ ] `make test` passa
- [ ] `make test-integration` passa (se aplicável)
- [ ] `make lint` sem problemas
- [ ] OpenAPI conferido em `/docs` (gerado pelo Huma)
- [ ] Revisão humana aprovada
- [ ] Nenhum secret exposto
- [ ] PR criado com descrição completa
- [ ] `/ai/state/STATE.md` atualizado com resumo de handoff

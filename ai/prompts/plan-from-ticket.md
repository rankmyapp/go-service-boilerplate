# Prompt: Planejar Implementação a partir de Ticket

## Instruções

Antes de escrever qualquer código, produza um plano de implementação estruturado seguindo os passos abaixo.

### 1. Entender o Escopo
- Qual é o objetivo da task?
- Quais entidades de domínio são afetadas?
- Há impacto em outras features existentes?

### 2. Listar Arquivos Afetados
Para cada arquivo, indique se será **criado**, **modificado** ou **lido**:

```
CRIAR:
- internal/produto/model.go
- internal/produto/errors.go
- internal/produto/service.go (+ interface Repository)
- internal/produto/repository_mongo.go
- internal/produto/handler.go
- internal/produto/*_test.go

MODIFICAR:
- cmd/api/config.go (config da feature)
- cmd/api/modules.go (wiring)
- .mockery.yml (interface nova)
- .env.example (variáveis novas)

LER:
- internal/user/ (referência de padrão)
```

### 3. Descrever Mudanças por Arquivo
Para cada arquivo, descreva o que será implementado (não como, apenas o quê).

### 4. Identificar Riscos e Dependências
- Há dependências entre os arquivos? (ex: interface antes da implementação)
- Há risco de breaking change em código existente?
- Há necessidade de migration ou mudança de schema?

### 5. Propor Ordem de Implementação
Por feature, de dentro para fora (ver `/ai/prompts/implement.md`):
1. `model.go` e `errors.go`
2. `service.go` (com a interface `Repository`) e seus testes
3. `repository_mongo.go` e teste de integração
4. `handler.go` e teste com `humatest`
5. Wiring em `cmd/api/`

### 6. Sugerir Testes Necessários
- Unidade do service (mock do `Repository` gerado por `make mocks`)
- Handler com `humatest` (status, validação, auth)
- Integração do repositório (Testcontainers, `//go:build integration`)

## Restrições

- Siga os padrões em `/ai/rules/code-style.md`
- Considere a arquitetura em `/ai/context/architecture.md`
- Não proponha mudanças fora do escopo do ticket
- Consulte `/ai/standards/` antes de sugerir nova tecnologia, biblioteca ou banco
- Submeta o plano para aprovação humana antes de implementar

## Output Esperado

```
## Plano de Implementação: [Nome do Ticket]

### Escopo
[descrição do que será feito]

### Arquivos
[lista com ação para cada arquivo]

### Ordem de Implementação
[lista numerada]

### Riscos
[lista de riscos identificados]

### Testes
[lista de testes a criar]

### Dúvidas / Pontos de Atenção
[qualquer questão que precisa de decisão humana antes de implementar]
```

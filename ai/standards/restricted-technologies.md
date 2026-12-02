# Tecnologias Restritas ou Proibidas

## Ações que Exigem Aprovação Humana Explícita

O agente **não pode** realizar as seguintes ações de forma autônoma:

| Ação | Motivo |
|---|---|
| Introduzir novo banco de dados | Impacto em infraestrutura e operação |
| Introduzir novo broker/mensageria | Impacto arquitetural significativo |
| Trocar linguagem do serviço | Impacto total no repositório |
| Trocar o framework HTTP (Gin + Huma) | Impacto em todos os handlers e no contrato OpenAPI |
| Adicionar dependência sem manutenção ativa | Risco de segurança e abandono |
| Usar biblioteca sem licença clara | Risco jurídico |
| Usar pacote com vulnerabilidade crítica conhecida | Risco de segurança |
| Usar serviço externo sem avaliação | Risco de privacidade e compliance |
| Enviar dados para fornecedor externo | Risco de vazamento de dados |
| Remover autenticação ou autorização existente | Risco de segurança crítico |
| Reduzir cobertura de testes | Redução de qualidade |
| Desabilitar lint, hooks, CI ou verificações de segurança | Risco de qualidade e segurança |
| Alterar Dockerfile, docker-compose, Makefile, CI/CD, `.golangci.yml`, `lefthook.yml` | Impacto em infraestrutura |

## Tecnologias Proibidas (sem exceção)

| Tecnologia | Motivo |
|---|---|
| Frameworks de DI automático (wire, dig, fx) | Contradiz o wiring explícito em `cmd/api/` |
| ORM/ODM completo (gorm, mgm etc.) | Contradiz o uso direto do driver MongoDB |
| Outro router HTTP (chi, echo, fiber etc.) | Gin + Huma já adotados |
| Geradores de OpenAPI por anotação (swaggo) | Removidos na v2: o Huma gera o OpenAPI a partir dos tipos |
| `go.uber.org/mock` (mockgen) | Removido na v2: substituído pelo mockery (mocks testify) |
| Rate limit em memória no serviço | Não vale entre réplicas; rate limit fica no Kong |
| Qualquer lib que acesse `.env` além do godotenv | Duplicidade e inconsistência |
| `samber/lo` e similares | `slices`, `maps` e `iter` da stdlib cobrem |

## Padrões Proibidos (independente de tecnologia)

- Wildcard CORS (`*`) fora de `APP_ENV=local`
- Secrets hardcoded em qualquer arquivo Go ou de configuração
- Logs com tokens, passwords ou dados sensíveis
- `context.TODO()` ou `context.Background()` em código de request (usar o `ctx` recebido)
- Goroutines sem controle de ciclo de vida (sem `ctx`, `WaitGroup` ou closer na `lifecycle.Stack`)
- `panic()` fora de `main` e de `TestMain`

## Processo para Solicitar Exceção

Quando uma exceção for necessária, o agente deve apresentar:

1. **Justificativa**: por que é necessário neste caso
2. **Alternativas avaliadas**: o que foi considerado antes
3. **Riscos**: o que pode dar errado
4. **Impacto em segurança**: vulnerabilidades potenciais
5. **Impacto operacional**: o que muda na operação
6. **Impacto em manutenção**: o que fica mais difícil
7. **Plano de rollback**: como desfazer se der errado
8. **Aprovação necessária**: de quem (Tech Lead, Security, etc.)

O agente não pode tratar exceções como decisão aprovada sem confirmação humana explícita.

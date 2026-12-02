# Política de Bibliotecas e Dependências

## Antes de Sugerir uma Nova Biblioteca

O agente deve verificar **todos** os itens abaixo antes de recomendar qualquer nova dependência:

- [ ] O projeto já possui solução equivalente?
- [ ] A stdlib do Go já oferece este recurso nativamente (`slices`, `maps`, `iter`, `log/slog`...)?
- [ ] A biblioteca possui manutenção ativa (commits recentes, issues respondidas)?
- [ ] A licença é compatível com uso comercial? (MIT, Apache 2.0, BSD são aceitas)
- [ ] Há vulnerabilidades críticas conhecidas (CVE)?
- [ ] O ganho real compensa o aumento de complexidade?
- [ ] A biblioteca processa ou envia dados para terceiros?
- [ ] A inclusão exige aprovação humana?

Se qualquer item resultar em dúvida, **não adicionar** e apresentar para aprovação humana.

## Checklist de Avaliação de Licença

| Licença | Status |
|---|---|
| MIT | Aprovada |
| Apache 2.0 | Aprovada |
| BSD (2-clause, 3-clause) | Aprovada |
| ISC | Aprovada |
| GPL (qualquer versão) | **Requer análise jurídica** |
| AGPL | **Requer análise jurídica** |
| LGPL | **Requer análise jurídica** |
| Sem licença | **Proibida** |
| Licença proprietária | **Requer aprovação** |

## O que Evitar

| Padrão | Motivo |
|---|---|
| Biblioteca abandonada (último commit > 2 anos) | Risco de CVEs sem patch |
| Pacote sem licença clara | Risco jurídico |
| Dependência desnecessária (stdlib resolve) | Aumenta superfície de ataque |
| Pacote com CVE crítico não patcheado | Risco direto de segurança |
| Lib que dificulta testes (singletons globais, init()) | Compromete testabilidade |
| Dependências com muitas dependências transitivas | Aumenta risco de supply chain |

## Onde Ver as Dependências Atuais

O `go.mod` é a fonte da verdade (diretiva `require` para libs, diretiva `tool` para ferramentas).
O catálogo do que é aprovado, sem versões, está em `/ai/standards/allowed-technologies.md`.

## Processo para Adicionar Nova Dependência

1. Verificar o checklist acima
2. Verificar se não existe solução já no projeto
3. Documentar justificativa no PR
4. Obter aprovação do Tech Lead antes de adicionar ao `go.mod`
5. Verificar vulnerabilidades: `make vuln` (govulncheck)
6. Rodar `go mod tidy` e conferir que `make test` e `make lint` passam

## Atualização de Dependências

- O Renovate (`renovate.json`) abre PRs de atualização de módulos, ferramentas `tool`, imagens do Dockerfile, actions e da versão do golangci-lint no `Makefile`
- Atualizações de patch (ex: `v1.2.3` → `v1.2.4`): podem ser feitas com análise de changelog
- Atualizações de minor (ex: `v1.2.x` → `v1.3.x`): verificar breaking changes, testar
- Atualizações de major (ex: `v1.x` → `v2.x`): exigem aprovação humana e plano de migração

## Ferramentas de Desenvolvimento

- Ferramenta escrita em Go entra pela diretiva `tool` do `go.mod` (`go get -tool <módulo>`) e roda com `go tool <nome>`.
- Exceção: golangci-lint, instalado como binário fixo em `./bin` pelo `Makefile` (a documentação dele desaconselha `tool`).
- Não usar `go install` global para ferramentas do projeto.

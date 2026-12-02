# Regras de Segurança

## Princípios Fundamentais

1. **Nunca expor detalhes internos em respostas HTTP de erro**
2. **Nunca logar dados sensíveis**
3. **Nunca acessar ou copiar arquivos `.env`, credentials ou secrets**
4. **Menor privilégio**: solicitar apenas o mínimo necessário
5. **Fail-closed**: na dúvida, negar

## Autenticação e Autorização

Código: `internal/platform/auth` (núcleo), `auth/authv1` e `auth/authv2` (resolvers, módulos
opcionais). Config: `auth.Config`, `authv1.Config` e `.env.example`.

### Modelo
- Handlers e services só conhecem o `auth.Principal` (`auth.FromContext(ctx)`), nunca token ou
  headers crus.
- Cada modelo de auth é um `Resolver`. Os ativos são os listados em `AUTH_RESOLVERS` (padrão:
  `v2,v1`, tentados nessa ordem). Um resolver devolve `ErrNoCredentials` quando o request não traz
  credencial do seu tipo; qualquer outro erro vira **401**.
- Não ramificar regra de negócio por `Principal.AuthVersion` (é só para log).

### v1 — JWT legado do auth-service
- Token em `Authorization: Bearer` ou no cookie de `AUTH_V1_COOKIE_NAME`.
- HS256 (segredo) e/ou RS256 (chave pública); `exp` obrigatório; `iss`/`aud` validados quando
  configurados. Pelo menos uma chave é obrigatória no startup.
- Claims: `userId` → `UserSub`, `permissions` → `LegacyPermissionIDs`, `companies` → `CompanyIDs`.

### v2 — Samurai via Kong
- O serviço **não valida JWT**: o plugin `gateway-access` do Kong autentica, exige as features da
  rota e injeta `x-organization-id` (e `x-asset-id` em rotas de asset).
- Sem `x-organization-id` não há credencial v2. Rota que exige asset usa `auth.RequireAsset(&op)`:
  sem `x-asset-id` → **403** `asset_required`.
- **Pré-condição**: só é seguro quando o Kong é o único caminho até o pod. O chart precisa da
  NetworkPolicy do `README.md`, liberando ingress só do namespace do Kong. Sem ela, qualquer pod do
  cluster pode forjar os headers.

### Fail-closed por rota
- O middleware do `Authorizer` roda em **toda operação Huma**: toda rota exige autenticação, salvo
  quando marcada com `auth.Public(&op)`.
- Toda rota de negócio passa por `az.Protect(&op, perms)`. Com v1 ativo, lista de permissões vazia é
  **erro de startup**: rota nunca fica aberta por esquecimento de variável. Rota registrada sem
  `Protect` responde **403** para qualquer usuário v1 (não há lista de permissões para checar).
- Permissões v1 vêm da config da feature (`AUTH_V1_PERMISSIONS_<FEATURE>_<ROTA>`), nunca hardcoded.
- Usuário v1 sem nenhuma das permissões da rota → **403** `insufficient_permissions`, sem listar quais
  permissões seriam necessárias.
- Rotas v2: as features são exigidas pelo Kong (`required_features`), não pelo serviço.
- Rota Gin fora do Huma (ex.: WebSocket) não passa pelo middleware: precisa aplicar a mesma auth e
  exige aprovação.

### Sem auth
- Com `AUTH_ENABLED=false` ou sem resolver ativo, o serviço roda em modo anônimo. Fora de
  `APP_ENV=local`, isso só sobe com `AUTH_ALLOW_ANONYMOUS=true` explícito (e loga `warn`).
  Uso aceito: APIs internas e workers sem acesso externo, com aprovação.

### Respostas de auth
- 401 sem credencial ou credencial inválida, com código curto no `detail` (`unauthenticated`,
  `token_expired`, `invalid_token`...). Nunca a mensagem do erro interno.
- 403 quando autenticado sem permissão.

## Respostas de Erro HTTP

- Sempre `apperr.ToHuma(ctx, err)` no handler. Erro sem `Kind` conhecido vira `500` com detalhe
  genérico, e o erro real vai para o log com `trace_id`.
- **Nunca** devolver `err.Error()` ao cliente, nem montar `huma.NewError` com mensagem de erro
  interno.
- Nunca expor: stack traces, queries, paths internos, versões de libs, nomes de coleções, URIs,
  detalhes de infraestrutura.

```go
// CORRETO
if err != nil {
    return nil, apperr.ToHuma(ctx, err)
}

// ERRADO — expõe detalhes internos
return nil, huma.Error500InternalServerError(err.Error())
```

## Validação de Input

- Toda entrada validada por tags Huma nos DTOs (`minLength`, `maxLength`, `format`, `enum`,
  `minimum`, `maximum`); limite tamanho de strings e de listas.
- Ids validados antes do banco (id inválido → erro de domínio `422`).
- Nome de arquivo vindo do cliente passa por sanitização (ver `export.SafeFileName`).
- `encoding/json` (Go 1.27) já rejeita UTF-8 inválido e chaves duplicadas.

## HTTP

- CORS por lista (`HTTP_CORS_ALLOWED_ORIGINS`); `*` só com `APP_ENV=local` (startup falha fora).
- `http.CrossOriginProtection` ativo para requests que mudam estado vindos de navegador.
- `HTTP_TRUSTED_PROXIES` explícito; nunca confiar em `X-Forwarded-For` de qualquer origem.
- Timeouts do `http.Server` sempre configurados.
- Porta de debug (`DEBUG_ADDR`) nunca exposta pelo Kong/Ingress.
- Rate limit fica no Kong.

## Logs Seguros

Ver `/ai/standards/logging-observability.md`. Em resumo: nada de tokens, `Authorization`, cookies,
senhas, chaves, dados pessoais, payloads completos, query strings ou URIs de banco.

## Secrets e Variáveis de Ambiente

- Secrets **somente** via variáveis de ambiente (em produção: AWS Secrets Manager → chart do
  `helm-rank`).
- `.env` só existe local, está no `.gitignore` e **nunca** entra na imagem (`Dockerfile` não copia).
- `.env.example` só com valores fictícios.
- Nunca imprimir valor de variável secreta em log.

## Container

- Imagem distroless, usuário `nonroot`, sem shell; não mudar sem aprovação.

## MongoDB

- Driver oficial com tipos BSON; nunca montar filtro a partir de string ou JSON do cliente.
- URI nunca em log ou erro (`internal/platform/mongodb` já redige).

## Dados Sensíveis em Trânsito

- HTTPS obrigatório em produção (no load balancer/ingress).
- Tokens no header ou cookie, nunca na query string.

## Ações que Exigem Aprovação Humana

O agente **não pode** realizar sem aprovação explícita:
- Remover ou desabilitar autenticação/autorização, ou marcar rota com `auth.Public`
- Ligar `AUTH_ALLOW_ANONYMOUS` em ambiente não local
- Alterar a validação JWT (algoritmo, claims obrigatórias) ou os resolvers
- Usar auth v2 sem a NetworkPolicy no chart
- Modificar CORS, trusted proxies ou `CrossOriginProtection`
- Criar rota Gin fora do Huma (sem o middleware de auth)
- Logar qualquer dado pessoal ou sensível

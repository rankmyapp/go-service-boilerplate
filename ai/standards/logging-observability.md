# Logging e Observabilidade

## Stack

- Logs: `log/slog` (stdlib), montado em `internal/platform/telemetry/logger.go` e instalado como
  logger padrão no `run.go`.
- Traces e métricas: OpenTelemetry, em `internal/platform/telemetry/otel.go`.
- Local: Grafana `otel-lgtm` no `docker-compose.yaml` (UI em `http://localhost:3000`).

Variáveis de log e OTEL: ver `telemetry.LogConfig` / `telemetry.OTELConfig` e `.env.example`.

## OpenTelemetry

- Ligado por `OTEL_ENABLED=true`; desligado, os providers globais ficam no-op.
- Endpoint, headers, protocolo e sampler vêm das **variáveis padrão `OTEL_*`** lidas pelo SDK
  (`OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_TRACES_SAMPLER` etc.). Não criar variáveis próprias para isso.
- Amostragem padrão de **10%** (`parentbased_traceidratio`, 0.1) quando `OTEL_TRACES_SAMPLER` não
  está definido.
- `service.name` vem de `SERVICE_NAME`; `service.version` de `telemetry.Version` (ldflags no build).
- Instrumentação já pronta: HTTP (`otelgin`), MongoDB (monitor de comandos em
  `internal/platform/mongodb/otel.go`), Redis (`redisotel`), métricas de runtime.
- **Health e docs não são traçados** (`/livez`, `/readyz`, `/health`, `/api/v1/health`, `/docs`,
  `/openapi*`, `/schemas`).
- Spans manuais: `otel.Tracer(...)` só em trechos de negócio relevantes; nunca dados sensíveis em
  atributos.

## Padrões de Log

### Nível Correto para Cada Situação

| Nível | Quando usar |
|---|---|
| `Debug` | Diagnóstico em desenvolvimento |
| `Info` | Ciclo de vida (startup, shutdown) e requests 2xx/3xx |
| `Warn` | Situação inesperada mas recuperável; requests 4xx |
| `Error` | Falha que impede a operação; requests 5xx e erros internos |

### Campos Automáticos
- O handler de `slog` adiciona `trace_id`, `span_id` (quando há span) e `request_id` a partir do
  `ctx`. Por isso, **sempre** use as variantes com contexto: `slog.InfoContext(ctx, ...)`,
  `logger.ErrorContext(ctx, ...)` (o `sloglint` cobra).
- Não adicione `request_id` à mão.

### Log de Request
- Uma linha por request no middleware (`httpserver/middleware.go`): `method`, `path`, `route`,
  `status`, `duration_ms`, `client_ip`.
- **Sem query string** (pode ter token ou dado pessoal) e sem headers/corpo.
- Probes de health não são logados.

### Erros
- Erros internos são logados **uma vez**, por `apperr.ToHuma`, com `trace_id`; o cliente recebe só
  um `500` genérico.
- Services e repositórios retornam o erro com contexto (`fmt.Errorf("op: %w", err)`), sem logar.

### Campos Proibidos nos Logs

Nunca incluir:
- Senhas ou hashes de senha
- Tokens JWT (nem parcialmente), header `Authorization`, cookies de sessão
- Chaves privadas ou certificados
- CPF, dados financeiros ou pessoais sem mascaramento
- Payloads completos de request/response
- Query strings
- URIs de conexão de banco
- Valores de variáveis de ambiente secretas

```go
// PROIBIDO
logger.InfoContext(ctx, "request headers", "headers", r.Header) // expõe Authorization

// CORRETO
logger.InfoContext(ctx, "user created", "user_id", u.ID)
```

## Structured Logging — Regras

1. Sempre pares chave-valor (`kv-only`), nunca `fmt.Sprintf` na mensagem.
2. Chaves em snake_case: `user_id`, `request_id`, `error`, `duration_ms`.
3. Sem log de sucesso em hot paths (cada operação de banco, cada item de loop).
4. Mensagem curta e estável (facilita busca); o que varia vai nos atributos.

## Diagnóstico

- `internal/platform/debug`: pprof e flight recorder numa porta interna (`DEBUG_ADDR`, desligado por
  padrão). Nunca expor essa porta pelo Kong/Ingress.
- Health: `/livez` (processo vivo) para liveness; `/readyz` (pings de Mongo/Redis) para readiness.
  `/health` e `/api/v1/health` são aliases de `/livez` para charts antigos.

Nova biblioteca de observabilidade passa por `/ai/standards/libraries-policy.md`.

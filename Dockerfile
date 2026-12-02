# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS builder
ARG SERVICE_VERSION

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    test -n "$SERVICE_VERSION" && \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X github.com/rankmyapp/go-service-boilerplate/internal/platform/telemetry.Version=${SERVICE_VERSION}" \
      -o /out/api ./cmd/api

# No shell, no package manager, runs as non-root. Configuration comes only
# from environment variables (never bake a .env into the image).
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/api /api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]

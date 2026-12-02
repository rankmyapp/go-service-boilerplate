# Tool versions. golangci-lint is a pinned binary in ./bin (its docs advise
# against go install / go tool); mockery, lefthook, air and govulncheck are
# pinned in go.mod (tool directive) and run with `go tool <name>`.
GOLANGCI_VERSION := v2.15.0

BIN := $(CURDIR)/bin
GOLANGCI := $(BIN)/golangci-lint

.DEFAULT_GOAL := help
.PHONY: help dev run build test test-integration cover lint fmt lint-install hooks mocks vuln bench fix \
	docker-build docker-up docker-down

help: ## Show targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'

dev: ## Start infra (compose) and run the API with hot reload (air)
	docker compose up -d --wait
	go tool air

run: ## Run the API once
	go run ./cmd/api

build: ## Build the API binary into ./bin/api
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN)/api ./cmd/api

test: ## Unit tests (no Docker needed)
	go test -race ./...

test-integration: ## Unit + integration tests (testcontainers, needs Docker)
	go test -race -tags=integration ./...

cover: ## Unit tests with coverage report (coverage.out)
	go test -race -coverprofile=coverage.out ./...

lint: $(GOLANGCI) ## Lint (golangci-lint)
	$(GOLANGCI) run ./...

fmt: $(GOLANGCI) ## Format (gofumpt + gci)
	$(GOLANGCI) fmt ./...

lint-install: $(GOLANGCI) ## Install the pinned golangci-lint into ./bin

$(GOLANGCI):
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(BIN) $(GOLANGCI_VERSION)

hooks: ## Install git hooks (lefthook)
	go tool lefthook install

mocks: ## Generate mocks (.mockery.yml)
	go tool mockery

vuln: ## Check dependencies for known vulnerabilities
	go tool govulncheck ./...

bench: ## Run benchmarks
	go test -run='^$$' -bench=. -benchmem ./...

fix: ## Apply go fix modernizers
	go fix ./...

docker-build: ## Build the image (SERVICE_VERSION=dev by default)
	docker build --build-arg SERVICE_VERSION=$${SERVICE_VERSION:-dev} -t go-service-boilerplate:local .

docker-up: ## Start infra containers
	docker compose up -d --wait

docker-down: ## Stop infra containers
	docker compose down

# setup:begin setup
.PHONY: setup
setup: ## Turn the boilerplate into a new service (runs once, then removes itself)
	go run ./cmd/setup
# setup:end setup

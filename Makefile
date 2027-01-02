.PHONY: help build env-up env-down urls dev migrate migration generate lint fmt test test-unit test-integration test-e2e web-install web-dev web-lint web-test web-build

GOLANGCI_LINT_VERSION = v2.15.0
GOLANGCI_LINT = bin/golangci-lint-$(GOLANGCI_LINT_VERSION)/golangci-lint

MOCKERY_VERSION = v3.9.1
MOCKERY = bin/mockery-$(MOCKERY_VERSION)/mockery
MOCKERY_ARCHIVE = mockery_$(MOCKERY_VERSION:v%=%)_$(shell uname -s)_$(subst aarch64,arm64,$(shell uname -m)).tar.gz

IMAGE = $(shell awk '$$1 == "module" { n = split($$2, part, "/"); print part[n]; exit }' go.mod)-api
WEB_IMAGE = $(patsubst %-api,%-web,$(IMAGE))
API_ORIGIN ?= http://api:8080
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

MIGRATIONS_DIR = internal/adapters/database/migrations
DSN = postgres://$$DB_USER:$$DB_PASSWORD@$$DB_HOST:$$DB_PORT/$$DB_NAME?sslmode=$$DB_SSL_MODE
INTEGRATION_PACKAGES = $(sort $(patsubst %/,./%,$(dir $(shell grep -rl --include='*_test.go' '^//go:build integration' internal test))))

help: ## Show the targets and what they do
	@awk 'BEGIN {FS = ":.*## "} /^[a-z0-9-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

env-up: ## Start this checkout's environment and print its URLs
	scripts/env.sh up

env-down: ## Stop this checkout's environment and remove its data
	scripts/env.sh down

urls: ## Print this checkout's URLs
	scripts/env.sh urls

dev: ## Run the API with hot reload, starting the environment if needed
	scripts/env.sh run go tool air

migrate: ## Apply the migrations, starting the environment if needed
	scripts/env.sh run sh -c 'go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DSN)" up'

migration: ## Create a migration, for example make migration name=create_todos
	go tool goose -dir $(MIGRATIONS_DIR) create $(name) sql

generate: $(MOCKERY) web-install ## Generate the OpenAPI spec, the Wire code, the mocks and the web's API types
	go tool swag init --v3.1 -d internal/adapters/http -g server.go -o api
	go tool wire gen ./cmd/...
	$(MOCKERY)
	pnpm --dir web generate

build: ## Build the production images
	docker build -f build/package/api/Dockerfile --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) .
	docker build -f build/package/web/Dockerfile --build-arg API_ORIGIN=$(API_ORIGIN) -t $(WEB_IMAGE):$(VERSION) .

lint: $(GOLANGCI_LINT) ## Check Wire and run the linters
	go tool wire diff ./cmd/...
	$(GOLANGCI_LINT) run

fmt: $(GOLANGCI_LINT) ## Format the code
	$(GOLANGCI_LINT) fmt

test: test-unit test-integration ## Run the unit and the integration tests

test-unit: ## Run the unit tests
	go test -race ./...

test-integration: export DOCKER_HOST ?= $(shell docker context inspect --format '{{.Endpoints.docker.Host}}')
test-integration: ## Run the integration tests in throwaway PostgreSQL containers
	go test -race -tags integration $(INTEGRATION_PACKAGES)

test-e2e: ## Run the e2e tests against the production images
	scripts/env.sh e2e

web-install: ## Install the web and e2e dependencies from the lockfiles
	pnpm --dir web install --frozen-lockfile
	pnpm --dir test/e2e install --frozen-lockfile

web-dev: ## Run the web app with hot reload on this checkout's web port
	scripts/env.sh run sh -c 'API_ORIGIN="http://localhost:$$API_PORT" pnpm --dir web dev --port "$$WEB_PORT"'

web-lint: ## Lint, check the formatting and type-check the web app and the e2e project
	pnpm --dir web lint
	pnpm --dir web format:check
	pnpm --dir web typecheck
	pnpm --dir test/e2e format:check
	pnpm --dir test/e2e typecheck

web-test: ## Run the web app's tests
	pnpm --dir web test

web-build: ## Build the web app
	pnpm --dir web build

$(GOLANGCI_LINT):
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(@D) $(GOLANGCI_LINT_VERSION)

$(MOCKERY):
	mkdir -p $(@D)
	curl -sSfL https://github.com/vektra/mockery/releases/download/$(MOCKERY_VERSION)/$(MOCKERY_ARCHIVE) | tar -xz -C $(@D) mockery

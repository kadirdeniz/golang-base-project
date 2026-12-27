include .env.development
-include .env
export

.PHONY: help db-up db-down migrate migration run generate lint fmt test test-unit test-integration

GOLANGCI_LINT_VERSION = v2.15.0
GOLANGCI_LINT = bin/golangci-lint-$(GOLANGCI_LINT_VERSION)/golangci-lint

MOCKERY_VERSION = v3.9.1
MOCKERY = bin/mockery-$(MOCKERY_VERSION)/mockery
MOCKERY_ARCHIVE = mockery_$(MOCKERY_VERSION:v%=%)_$(shell uname -s)_$(subst aarch64,arm64,$(shell uname -m)).tar.gz

COMPOSE = docker compose --env-file .env.development -f deployments/docker-compose.yaml
MIGRATIONS_DIR = internal/adapters/database/migrations
DSN = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)
DSN_QUERY = sslmode=$(DB_SSL_MODE)
GINKGO = go tool ginkgo -r --randomize-all --race --fail-on-pending --keep-going

help: ## Show the targets and what they do
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

db-up: ## Start PostgreSQL and wait until it is healthy
	$(COMPOSE) up -d --wait

db-down: ## Stop PostgreSQL
	$(COMPOSE) down

migrate: ## Apply the migrations to the development and test databases
	go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DSN)/$(DB_NAME)?$(DSN_QUERY)" up
	go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DSN)/$(DB_NAME)_test?$(DSN_QUERY)" up

migration: ## Create a migration, for example make migration name=create_todos
	go tool goose -dir $(MIGRATIONS_DIR) create $(name) sql

run: ## Run the API
	go run ./cmd/api

generate: $(MOCKERY) ## Generate the OpenAPI spec, the Wire code and the mocks
	go tool swag init --v3.1 -d internal/adapters/http -g server.go -o api
	go tool wire gen ./cmd/...
	$(MOCKERY)

lint: $(GOLANGCI_LINT) ## Check Wire and run the linters
	go tool wire diff ./cmd/...
	$(GOLANGCI_LINT) run

fmt: $(GOLANGCI_LINT) ## Format the code
	$(GOLANGCI_LINT) fmt

test: test-unit test-integration ## Run the unit and the integration tests

test-unit: ## Run the unit tests
	$(GINKGO) -p ./...

test-integration: export DOCKER_HOST ?= $(shell docker context inspect --format '{{.Endpoints.docker.Host}}')
test-integration: ## Run the integration tests in throwaway PostgreSQL containers
	$(GINKGO) --tags integration --label-filter integration ./...

$(GOLANGCI_LINT):
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(@D) $(GOLANGCI_LINT_VERSION)

$(MOCKERY):
	mkdir -p $(@D)
	curl -sSfL https://github.com/vektra/mockery/releases/download/$(MOCKERY_VERSION)/$(MOCKERY_ARCHIVE) | tar -xz -C $(@D) mockery

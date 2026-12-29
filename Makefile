SHELL := /bin/bash
BACKEND_DIR := backend
FRONTEND_DIR := frontend

.PHONY: help backend-build backend-test backend-test-integration backend-vet backend-run worker-run migrate-up migrate-down migrate-version seed-validate seed-load seed-quotes-validate seed-quotes-load sqlc-generate frontend-install frontend-dev frontend-lint frontend-typecheck frontend-test frontend-build compose-up compose-down compose-logs test

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "%-26s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

backend-build: ## Build all Go packages
	cd $(BACKEND_DIR) && go build ./...

backend-test: ## Run Go unit tests; DB integration tests run when TEST_DATABASE_URL is set
	cd $(BACKEND_DIR) && go test ./...

backend-test-integration: ## Run Go tests against PostgreSQL (requires TEST_DATABASE_URL)
	@test -n "$(TEST_DATABASE_URL)" || (echo "TEST_DATABASE_URL is required" && exit 1)
	cd $(BACKEND_DIR) && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -count=1 ./...

backend-vet: ## Run go vet
	cd $(BACKEND_DIR) && go vet ./...

backend-run: ## Run the API locally (requires DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/api

worker-run: ## Run the reminder worker locally (requires DATABASE_URL, RESEND_API_KEY, RESEND_FROM_EMAIL)
	cd $(BACKEND_DIR) && go run ./cmd/worker

migrate-up: ## Apply migrations (requires DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/migrate up

migrate-down: ## Revert one migration (requires DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/migrate down -steps 1

migrate-version: ## Show the current migration version (requires DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/migrate version

seed-validate: ## Validate the full seed set (curriculum + quotes) without a database
	cd $(BACKEND_DIR) && go run ./cmd/seed -validate-only

seed-load: ## Validate and load the full seed set (requires DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/seed

seed-quotes-validate: ## Validate only quotes.yaml (no curriculum needed)
	cd $(BACKEND_DIR) && go run ./cmd/seed -quotes-only -validate-only

seed-quotes-load: ## Load only quotes.yaml (requires DATABASE_URL)
	cd $(BACKEND_DIR) && go run ./cmd/seed -quotes-only

sqlc-generate: ## Regenerate sqlc Go code from migrations and queries
	cd $(BACKEND_DIR) && sqlc generate

frontend-install: ## Install frontend dependencies
	cd $(FRONTEND_DIR) && pnpm install --frozen-lockfile

frontend-dev: ## Run Next.js dev server
	cd $(FRONTEND_DIR) && pnpm dev

frontend-lint: ## Lint frontend
	cd $(FRONTEND_DIR) && pnpm lint

frontend-typecheck: ## Type-check frontend
	cd $(FRONTEND_DIR) && pnpm typecheck

frontend-test: ## Run frontend unit tests
	cd $(FRONTEND_DIR) && pnpm test

frontend-build: ## Build frontend for production
	cd $(FRONTEND_DIR) && pnpm build

compose-up: ## Build and start db, migrate, api, web with Docker Compose
	docker compose up --build -d

compose-down: ## Stop Compose services
	docker compose down

compose-logs: ## Follow Compose logs
	docker compose logs -f --tail=100

test: backend-vet backend-test seed-validate frontend-lint frontend-typecheck frontend-test frontend-build ## Run local verification suite

resources-validate: ## Validate the embedded checked learning-resource catalogue
	cd $(BACKEND_DIR) && go run ./cmd/resources

resources-load: ## Load checked learning resources (requires DATABASE_URL; preserves existing edits)
	cd $(BACKEND_DIR) && go run ./cmd/resources -apply

resources-check: ## Recheck public candidate link metadata; does not publish or write to the database
	python3 resource-collector/verify.py

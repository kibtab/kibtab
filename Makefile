# Kibtab Makefile
# The default goal prints the help text.

BINARY := bin/kibtab
GO ?= go
GORELEASER ?= goreleaser
# The module aims for 100% coverage. docs/testing.md states the rule.
COVERAGE_FLOOR := 100
CHANGELOG_URL_BASE := https://github.com/kibtab/kibtab/blob/main/docs/changelogs

.DEFAULT_GOAL := help

.PHONY: help build install run test cover cover-test cover-html cover-verify coverage-svg \
        vet lint fmt tidy watch release-test release-check snapshot \
        bench bench-all bench-save bench-compare \
        profile-cpu profile-trace \
        docs-check notice-check licence-check docs-deps docs-serve check \
        tag clean tools \
        postgres-start postgres-stop postgres-status

help: ## Show this help
	@printf "kibtab (spreadsheet as client, database as server)\n\n"
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-14s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "PostgreSQL testing targets:"
	@echo "  postgres-start  Start a dedicated PostgreSQL instance for testing"
	@echo "  postgres-stop   Stop the testing PostgreSQL instance"
	@echo "  postgres-status Check if the testing PostgreSQL instance is running"

build: client-build kibtab-build ## Build Kibtab and the client

client-build: ## Build the Office.js taskpane bundle
	cd client/excel && pnpm build

kibtab-build: ## Build the kibtab binary into bin/
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w" -o $(BINARY) ./cmd/kibtab

install: ## Install the CLI into $GOPATH/bin (go install)
	CGO_ENABLED=0 $(GO) install -trimpath -ldflags "-s -w" ./cmd/kibtab

run: ## Run the CLI (extra args after --)
	CGO_ENABLED=0 $(GO) run ./cmd/kibtab -- $(filter-out $@,$(MAKECMDGOALS))

test: postgres-start ## Run all tests with a coverage summary
	CGO_ENABLED=0 KIBTAB_TEST_DATABASE_URL="$(PG_TEST_URL_BASE)" $(GO) test -cover ./... -count=1; \
	status=$$?; \
	$(MAKE) postgres-stop; \
	exit $$status

cover-test: postgres-start ## Run every test with the module instrumented into coverage.out
	CGO_ENABLED=0 KIBTAB_TEST_DATABASE_URL="$(PG_TEST_URL_BASE)" $(GO) test -coverpkg=./... -coverprofile=coverage.out ./... -count=1; \
	status=$$?; \
	$(MAKE) postgres-stop; \
	exit $$status

cover: cover-test ## Run the tests and print the per-function coverage breakdown
	@$(GO) tool cover -func=coverage.out

coverage-svg: cover-test ## Regenerate the coverage badge from the test run
	@go-test-coverage -p coverage.out -b coverage.svg 2>/dev/null || \
		echo "install go-test-coverage to regenerate the badge (make tools)"

cover-html: cover-test ## Run the tests and open the HTML coverage report in a browser
	$(GO) tool cover -html=coverage.out

PG_TEST_PORT ?= 5432
PG_TEST_USER ?= kibtab_test
PG_TEST_DB ?= kibtab_test
PG_TEST_URL_BASE := postgres://$(PG_TEST_USER):test@localhost:$(PG_TEST_PORT)/postgres?sslmode=disable

cover-verify: cover-test ## Fail when module coverage sits below the floor
	@total=$$($(GO) tool cover -func=coverage.out | awk '/^total:/ {gsub("%",""); print $$3}'); \
	echo "total coverage: $$total% (floor $(COVERAGE_FLOOR)%)"; \
	rm -f coverage.out; \
	if awk "BEGIN {exit !($$total < $(COVERAGE_FLOOR))}"; then \
		echo "coverage below the $(COVERAGE_FLOOR)% floor" >&2; exit 1; \
	fi

postgres-start: ## Start a dedicated PostgreSQL instance for testing
	@if command -v pg_isready >/dev/null 2>&1 && \
		pg_isready -h localhost -p $(PG_TEST_PORT) -q 2>/dev/null; then \
		echo "PostgreSQL already answers on port $(PG_TEST_PORT). It stays up."; \
	elif command -v pg_ctl >/dev/null 2>&1; then \
		mkdir -p /tmp/kibtab_pg_data /tmp/kibtab_pg_socket; \
		if [ ! -f /tmp/kibtab_pg_data/PG_VERSION ]; then \
			echo "Initializing the PostgreSQL data directory..."; \
			initdb -D /tmp/kibtab_pg_data --auth-local=trust \
				--auth-host=trust --no-locale >/dev/null || \
				{ echo "initdb failed" >&2; exit 1; }; \
		fi; \
		if ! pg_ctl -D /tmp/kibtab_pg_data -l /tmp/kibtab_pg.log \
			-o "-k /tmp/kibtab_pg_socket -p $(PG_TEST_PORT)" status \
			>/dev/null 2>&1; then \
			echo "Starting PostgreSQL on port $(PG_TEST_PORT)..."; \
			pg_ctl -D /tmp/kibtab_pg_data -l /tmp/kibtab_pg.log \
				-o "-k /tmp/kibtab_pg_socket -p $(PG_TEST_PORT)" start >/dev/null || \
				{ echo "pg_ctl could not start the server. Read /tmp/kibtab_pg.log" >&2; exit 1; }; \
		else \
			echo "PostgreSQL already runs from /tmp/kibtab_pg_data"; \
		fi; \
		ready=0; \
		for i in $$(seq 1 30); do \
			if pg_isready -h /tmp/kibtab_pg_socket -p $(PG_TEST_PORT) -q 2>/dev/null; then \
				ready=1; break; \
			fi; \
			sleep 1; \
		done; \
		if [ "$$ready" -eq 0 ]; then \
			echo "PostgreSQL did not become ready on port $(PG_TEST_PORT)" >&2; \
			exit 1; \
		fi; \
		echo "PostgreSQL ready on port $(PG_TEST_PORT)"; \
		createuser -h /tmp/kibtab_pg_socket -p $(PG_TEST_PORT) --superuser $(PG_TEST_USER) 2>/dev/null || true; \
		createdb -h /tmp/kibtab_pg_socket -p $(PG_TEST_PORT) -O $(PG_TEST_USER) $(PG_TEST_DB) 2>/dev/null || true; \
	elif command -v docker >/dev/null 2>&1; then \
		echo "Starting PostgreSQL container on port $(PG_TEST_PORT)..."; \
		docker run -d --rm --name kibtab-pg-test -p $(PG_TEST_PORT):5432 \
			-e POSTGRES_USER=$(PG_TEST_USER) -e POSTGRES_PASSWORD=test \
			-e POSTGRES_DB=$(PG_TEST_DB) postgres:16-alpine; \
		ready=0; \
		for i in $$(seq 1 30); do \
			if docker exec kibtab-pg-test pg_isready -U $(PG_TEST_USER) -q 2>/dev/null; then \
				ready=1; break; \
			fi; \
			sleep 1; \
		done; \
		if [ "$$ready" -eq 0 ]; then \
			echo "The PostgreSQL container did not become ready on port $(PG_TEST_PORT)" >&2; \
			exit 1; \
		fi; \
		echo "PostgreSQL container ready on port $(PG_TEST_PORT)"; \
	else \
		echo "WARNING: No PostgreSQL installation found (pg_ctl or docker)." >&2; \
		echo "The integration tests will skip." >&2; \
		echo "Install PostgreSQL or Docker to run the coverage." >&2; \
	fi

postgres-stop: ## Stop the testing PostgreSQL instance
	@stopped=0; \
	if command -v pg_ctl >/dev/null 2>&1 && \
		[ -f /tmp/kibtab_pg_data/PG_VERSION ]; then \
		pg_ctl -D /tmp/kibtab_pg_data stop -m fast >/dev/null 2>&1 || true; \
		rm -rf /tmp/kibtab_pg_data /tmp/kibtab_pg_socket /tmp/kibtab_pg.log; \
		echo "PostgreSQL test instance stopped."; \
		stopped=1; \
	fi; \
	if command -v docker >/dev/null 2>&1 && \
		[ -n "$$(docker ps -q -f name=^kibtab-pg-test$$)" ]; then \
		docker stop kibtab-pg-test >/dev/null 2>&1 || true; \
		echo "PostgreSQL container stopped."; \
		stopped=1; \
	fi; \
	if [ "$$stopped" -eq 0 ]; then \
		echo "No PostgreSQL test instance to stop."; \
	fi

postgres-status: ## Check if the testing PostgreSQL instance is running
	@if pg_isready -h /tmp/kibtab_pg_socket -p $(PG_TEST_PORT) -q 2>/dev/null; then \
		echo "PostgreSQL test instance is running on port $(PG_TEST_PORT)"; \
	elif pg_isready -h localhost -p $(PG_TEST_PORT) -q 2>/dev/null; then \
		echo "PostgreSQL container is running on port $(PG_TEST_PORT)"; \
	else \
		echo "No PostgreSQL test instance running."; \
	fi

vet: ## Run go vet over all packages
	CGO_ENABLED=0 $(GO) vet ./...

lint: ## Run the Go linter over all packages
	CGO_ENABLED=0 golangci-lint run ./...

fmt: ## Format all Go source with gofmt and golangci-lint
	CGO_ENABLED=0 gofmt -w .
	CGO_ENABLED=0 golangci-lint fmt

tidy: ## Tidy the Go module files
	CGO_ENABLED=0 $(GO) mod tidy

watch: ## Hot-reload cmd/kibtab on save (needs air)
	air -c air.toml

docs-check: ## Check the documentation for sentence length and banned words
	python3 scripts/docs-check.py plan.md AGENTS.md README.md docs CONTRIBUTING.md SECURITY.md

docs-deps: ## Install the documentation dependencies into .venv with uv
	uv venv .venv
	uv pip install -r requirements.txt

docs-serve: docs-deps ## Build the docs and serve them at localhost:8000
	.venv/bin/python -m sphinx -b html docs docs/_build/html
	.venv/bin/python -m http.server 8000 --directory docs/_build/html

notice-check: ## Compare go.mod with the dependency table in the notices
	python3 scripts/notice-check.py

licence-check: ## Check that the licence covers each file that Kibtab wrote
	python3 scripts/licence-check.py

.PHONY: client-build kibtab-build client-zip client-clean build-client

client-zip: ## Zip the client build output as kibtab-taskpane.zip
	cd client/excel && rm -f kibtab-taskpane.zip && zip -r ../../kibtab-taskpane.zip dist manifest.xml

client-clean: ## Remove client build artefacts
	cd client/excel && rm -rf dist node_modules pnpm-lock.yaml && rm -f ../../kibtab-taskpane.zip

check: build vet cover-verify docs-check notice-check licence-check ## Run every gate before a commit

release-test: ## Dry-run the release: build every target into dist/ (no upload)
	$(MAKE) build
	$(MAKE) snapshot

release-check: ## Validate the GoReleaser configuration
	CGO_ENABLED=0 $(GORELEASER) check

snapshot: ## Test GoReleaser locally in snapshot mode
	CGO_ENABLED=0 $(GORELEASER) release --snapshot --clean

bench: ## Run the benchmarks of the core services
	CGO_ENABLED=0 $(GO) test -run=^$$ -bench=. -benchmem ./internal/core/...

bench-all: ## Run the benchmarks of every package that carries one
	CGO_ENABLED=0 $(GO) test -run=^$$ -bench=. -benchmem ./... -count=1

bench-save: ## Save a benchmark run as the comparison baseline (bench.txt)
	CGO_ENABLED=0 $(GO) test -run=^$$ -bench=. -benchmem ./internal/core/... -count=1 | tee bench.txt

bench-compare: ## Compare a fresh benchmark run with bench.txt (needs benchstat)
	CGO_ENABLED=0 $(GO) test -run=^$$ -bench=. -benchmem ./internal/core/... -count=6 > new-bench.txt
	@benchstat bench.txt new-bench.txt 2>/dev/null || \
		echo "install benchstat to read the comparison (make tools)"

profile-cpu: ## Write a CPU profile of the benchmark run into cpu.prof
	CGO_ENABLED=0 $(GO) test -run=^$$ -bench=. -benchmem ./internal/core/... -cpuprofile=cpu.prof

profile-trace: ## Write an execution trace of the benchmark run into trace.out
	CGO_ENABLED=0 $(GO) test -run=^$$ -bench=. ./internal/core/... -trace=trace.out

tag: ## Tag the suggested version (the highest changelog) and push the tag
	@HIGHEST=$$(ls docs/changelogs/v*.md 2>/dev/null | sed -E 's|.*/v([0-9]+\.[0-9]+\.[0-9]+)\.md|\1|' | sort -V | tail -1); \
	if [ -z "$$HIGHEST" ]; then \
		CURRENT=$$(git describe --tags --abbrev=0 2>/dev/null || echo "v0.0.0"); \
		MAJOR=$$(echo "$$CURRENT" | sed 's/^v//' | cut -d. -f1); \
		MINOR=$$(echo "$$CURRENT" | sed 's/^v//' | cut -d. -f2); \
		HIGHEST="$$MAJOR.$$(($$MINOR + 1)).0"; \
	fi; \
	SUGGEST="v$$HIGHEST"; \
	if git rev-parse "$$SUGGEST" >/dev/null 2>&1; then \
		MAJOR=$$(echo "$$HIGHEST" | cut -d. -f1); \
		MINOR=$$(echo "$$HIGHEST" | cut -d. -f2); \
		SUGGEST="v$$MAJOR.$$(($$MINOR + 1)).0"; \
	fi; \
	read -p "Enter version [$$SUGGEST]: " TAG; \
	TAG=$${TAG:-$$SUGGEST}; \
	NOTES="$(CHANGELOG_URL_BASE)/$$TAG.md"; \
	if [ ! -f "docs/changelogs/$$TAG.md" ]; then \
		echo "Warning: docs/changelogs/$$TAG.md is missing. Write the release notes before the release."; \
	fi; \
	if git rev-parse "$$TAG" >/dev/null 2>&1; then \
		echo "Tag $$TAG already exists, pushing..."; \
	else \
		git tag -a "$$TAG" -m "Release $$TAG. Notes: $$NOTES" && echo "Created tag $$TAG with the notes link."; \
	fi; \
	git push origin "$$TAG"

clean: ## Remove the build artefacts
	CGO_ENABLED=0 $(GO) clean -cache -test-cache 2>/dev/null || true
	rm -rf bin dist coverage.out build-errors.log bench.txt new-bench.txt \
		cpu.prof trace.out *.test

tools: ## Install the development tools (air, goreleaser, golangci-lint)
	CGO_ENABLED=0 $(GO) install github.com/air-verse/air@latest
	CGO_ENABLED=0 $(GO) install github.com/goreleaser/goreleaser/v2@latest
	CGO_ENABLED=0 $(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	CGO_ENABLED=0 $(GO) install github.com/vladopajic/go-test-coverage/v2@latest
	CGO_ENABLED=0 $(GO) install golang.org/x/perf/cmd/benchstat@latest
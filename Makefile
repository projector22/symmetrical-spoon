# SPDX-License-Identifier: GPL-3.0-or-later
#
# Developer entry points. Run `make help` for a list of targets.

SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help
MAKEFLAGS += --no-print-directory

# Build metadata. Nothing here calls git: the version comes from the VERSION
# file and CI passes COMMIT (the GitHub SHA) explicitly.
VERSION ?= $(shell cat VERSION)
COMMIT  ?= unknown
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

MODULE       := github.com/projector22/symmetrical-spoon/backend
LDFLAGS      := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)
BIN          := backend/bin/mastermind
WEB_DIST     := backend/internal/web/dist
COVERAGE_MIN := 95
IMAGE        ?= ghcr.io/projector22/symmetrical-spoon

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\n"} \
		/^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Setup

.PHONY: install install-backend install-frontend
install: install-backend install-frontend ## Install all dependencies (Go modules, npm packages, Playwright browser)

install-backend: ## Download Go modules
	cd backend && go mod download

install-frontend: ## Install npm packages and the Chromium browser used by tests
	cd frontend && npm ci && npx playwright install chromium

##@ Development

.PHONY: dev-backend dev-frontend
dev-backend: ## Run the API on :8080 with a local database in ./data
	mkdir -p data
	cd backend && DB_PATH=../data/dev.db go run ./cmd/server

dev-frontend: ## Run the Vite dev server (proxies /api to :8080)
	cd frontend && npm run dev

##@ Quality

.PHONY: fmt lint lint-backend lint-frontend typecheck
fmt: ## Format all code
	cd backend && golangci-lint fmt
	cd frontend && npm run format

lint: lint-backend lint-frontend ## Run all linters

lint-backend: ## go vet + golangci-lint
	cd backend && go vet ./... && golangci-lint run

lint-frontend: ## Prettier + ESLint
	cd frontend && npm run lint

typecheck: ## svelte-check (TypeScript + Svelte diagnostics)
	cd frontend && npm run check

##@ Tests

.PHONY: test test-backend test-frontend coverage coverage-backend coverage-frontend e2e
test: test-backend test-frontend ## Run unit tests

test-backend: ## Go tests with the race detector
	cd backend && go test -race ./...

test-frontend: ## Vitest (unit + browser component tests)
	cd frontend && npm test

coverage: coverage-backend coverage-frontend ## Run tests and enforce the coverage minimum

# -count=1 bypasses the test cache: with -coverpkg, cached results from
# packages that do not import a changed package replay its old coverage
# blocks, so the merged profile under-reports (and CI restores that cache).
coverage-backend: ## Go coverage, fails below the 95% minimum
	cd backend && go test -count=1 -race -covermode=atomic -coverpkg=./internal/... -coverprofile=coverage.out ./...
	cd backend && ../scripts/check-coverage.sh coverage.out $(COVERAGE_MIN)

coverage-frontend: ## Vitest coverage, fails below the thresholds in vite.config.ts
	cd frontend && npm run coverage

e2e: build ## Playwright end-to-end tests against the built binary
	cd frontend && npm run test:e2e

##@ Build

.PHONY: build build-frontend build-backend
build: build-frontend build-backend ## Build the single binary with the frontend embedded

build-frontend: ## Build the SPA and stage it for embedding
	cd frontend && npm run build
	find $(WEB_DIST) -mindepth 1 ! -name .gitkeep -delete
	cp -R frontend/build/. $(WEB_DIST)/

ICON_SRC := frontend/icons
ICON_OUT := frontend/static/icons

.PHONY: icons
icons: ## Regenerate PWA icons from frontend/icons/*.svg (needs rsvg-convert)
	rsvg-convert -w 192 -h 192 $(ICON_SRC)/icon.svg -o $(ICON_OUT)/icon-192.png
	rsvg-convert -w 512 -h 512 $(ICON_SRC)/icon.svg -o $(ICON_OUT)/icon-512.png
	rsvg-convert -w 512 -h 512 $(ICON_SRC)/icon-maskable.svg -o $(ICON_OUT)/icon-maskable-512.png
	rsvg-convert -w 180 -h 180 $(ICON_SRC)/icon-maskable.svg -o $(ICON_OUT)/apple-touch-icon.png
	cp $(ICON_SRC)/icon.svg frontend/static/favicon.svg

build-backend: ## Compile the Go binary to backend/bin/mastermind
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/mastermind ./cmd/server

.PHONY: check
check: lint typecheck coverage build ## Everything CI runs (except e2e)

##@ Docker

.PHONY: docker-build docker-run up down
docker-build: ## Build the container image
	docker build \
		--build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg DATE=$(DATE) \
		-t $(IMAGE):$(VERSION) -t $(IMAGE):latest .

docker-run: ## Run the image on :8080 with a named volume
	docker run --rm -p 8080:8080 -v mastermind-data:/data $(IMAGE):$(VERSION)

up: ## docker compose up (build locally)
	docker compose up -d --build

down: ## docker compose down
	docker compose down

##@ Release

.PHONY: release
release: ## Cut a release: make release VERSION=x.y.z (runs checks, tags, pushes)
	@if [[ "$(origin VERSION)" != "command line" ]]; then \
		echo "usage: make release VERSION=x.y.z" >&2; exit 1; fi
	scripts/release.sh "$(VERSION)"

##@ Housekeeping

.PHONY: clean
clean: ## Remove build and test output
	rm -rf backend/bin backend/coverage.out frontend/build frontend/coverage frontend/.svelte-kit \
		frontend/test-results frontend/playwright-report
	find $(WEB_DIST) -mindepth 1 ! -name .gitkeep -delete

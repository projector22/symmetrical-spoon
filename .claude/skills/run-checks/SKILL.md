---
name: run-checks
description: Run the project's full quality gate (lint, typecheck, tests with 95% coverage gates, build) and fix what fails. Use after any code change, before saying work is done, or when asked to "check", "verify" or "make CI pass".
---

# Run checks

The single source of truth is `make check`, which CI also runs (plus `make e2e`).

## Steps

1. Run the narrowest target first while iterating, then the full gate:
   - Backend: `make lint-backend`, `make test-backend`, `make coverage-backend`
   - Frontend: `make lint-frontend`, `make typecheck`, `make test-frontend`, `make coverage-frontend`
   - Everything: `make check`
2. Read failures carefully and fix the cause rather than suppressing it:
   - Do **not** add `//nolint`, `eslint-disable`, `@ts-ignore` or `any` to silence errors. If a suppression is truly justified, add a comment explaining why.
   - Do **not** lower coverage thresholds (`COVERAGE_MIN` in the Makefile, `thresholds` in `frontend/vite.config.ts`). Add tests instead.
3. For formatting failures, run `make fmt`, then re-run the check.
4. If `make e2e` is relevant (UI flows, routing, API contract changes), run it too. It builds the binary first.

## Coverage tips

- Backend: `cd backend && go tool cover -func=coverage.out | sort -k3 -n | head -30` lists the least-covered functions. Error branches that hit the database are covered via `faultStore` in `internal/api/fault_test.go` and closed-store tests in `internal/store/store_test.go`.
- Frontend: open `frontend/coverage/index.html` after `make coverage-frontend`. Component tests live next to components as `*.svelte.spec.ts` and run in real Chromium. Pure TypeScript tests are `*.spec.ts` and run in Node.

## Constraints

- Never run git, and never install packages (`npm i`, `go get`, `go mod tidy`, `make install`). If a dependency is missing, stop and ask the user to install it, giving the exact command.

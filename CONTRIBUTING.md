# Contributing

Thanks for helping out! This is a small project with a high bar for tidiness.

## Ground rules

- Every change must pass `make check`: linters, type checks, tests and builds. CI runs the same targets plus `make e2e`.
- Coverage must stay at **95% or higher** for both backend and frontend. New code comes with tests.
- Frontend code is TypeScript everywhere. The `any` type is not allowed; validate untrusted data with zod and let types be inferred.
- Prefer well-known libraries over hand-rolled tooling.
- Note user-visible changes under `## [Unreleased]` in `CHANGELOG.md`.

## Workflow

1. Run `make install` once.
2. Develop with `make dev-backend` and `make dev-frontend` in two terminals.
3. Run `make fmt` and `make check` before opening a pull request.

## Changing the API

The JSON contract lives in two places that must agree:

- `backend/internal/api/dto.go` (Go response and request types)
- `frontend/src/lib/api/schemas.ts` (zod schemas and inferred TypeScript types)

Update both, add handler tests in `backend/internal/api/*_test.go`, and add client tests in `frontend/src/lib/api/client.spec.ts`.

## Database changes

Add a new goose migration in `backend/internal/store/migrations/` named `NNNNN_description.sql`, with both `-- +goose Up` and `-- +goose Down` sections. Never edit a migration that has been released.

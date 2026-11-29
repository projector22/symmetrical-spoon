---
name: add-api-endpoint
description: Add or change a backend JSON endpoint and keep the Go DTOs, zod schemas, typed client and tests in sync. Use whenever a request touches backend/internal/api or frontend/src/lib/api.
---

# Add or change an API endpoint

The API contract is defined twice and must agree:

| Side     | File                                   | What lives there                             |
| -------- | -------------------------------------- | -------------------------------------------- |
| Backend  | `backend/internal/api/dto.go`          | Request and response structs with JSON tags   |
| Frontend | `frontend/src/lib/api/schemas.ts`      | zod schemas; TS types are `z.infer`'d         |

## Checklist

1. **Domain first.** If the change involves game rules, implement them in `backend/internal/game` (pure, no I/O) with table tests. Keep 100% coverage there.
2. **Storage.** Add repository methods in `backend/internal/store`. Use a new migration if the schema changes (see the `add-migration` skill). Add tests against a real temp-file database (`newStore(t)`).
3. **Handler.**
   - Add the method to the `Store` interface in `internal/api/server.go`.
   - Write the handler in the matching `*_handlers.go` file.
   - Register the route in `routes()` using a Go 1.22+ pattern such as `"POST /api/games/{id}/x"`.
   - Wrap authenticated routes with `s.requireUser`.
   - Mutations of a game go through `s.mutateGame` so they are serialised and saved atomically.
4. **Errors.**
   - Respond with `writeError(w, status, msg)` for client errors.
   - Use `s.serverError` for anything unexpected (it logs and hides details).
   - Map domain errors in `gameError`.
5. **Backend tests.**
   - Add happy-path and error tests in `internal/api/*_test.go` using `newEnv(t)` and `client.call/errorOf`.
   - Add an override to `faultStore` in `fault_test.go` for any new store method, plus a row in `TestStoreFailuresReturnServerErrors`.
6. **Frontend schema and client.**
   - Add the zod schema to `schemas.ts` and export the inferred type.
   - Add a method to the `api` object in `client.ts` that uses `request(method, path, schema, body?)`.
   - Never use `any`. Unknown data is `unknown` until it has passed through a schema.
7. **Frontend tests.** Add a case to `client.spec.ts`, plus component or page tests that use `vi.spyOn(api, 'method')`.
8. **Docs.** Update `CHANGELOG.md` under `[Unreleased]`. If an environment variable or behaviour changed, update the README.
9. Run the `run-checks` skill.

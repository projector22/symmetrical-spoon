## Instructions

You are building a reproduction of the board game Mastermind for user personal enjoyment and brain exercise.

You are builidng it out of Svelte on the frontend and Go on the backend. The application should be dockerized and easily selfhostable. It should have a mobile first design and work well on both mobile and bigger screen devices. We only need to represent the player who is guessing the colours, the app represents the player who sets the puzzel and responds to each guess. Use an Sqlite db for storage. At a minimum, I want the ability to sign up for multiple users, each user's game history including wins / losses, number guesses per game and time take to finish each game. Perhaps a leaderboard across users.

If the first run through, include dependabot and CI for pull requests and tags.

Please set the licence to GPL v3.

Set up skills and other relevant instructions as needed in the project's .claude directory.

## Rules

1. You should build the code with well designed, well tested, properly modularized, lint and static tools passing code.
2. For the frontend, use typescript wherever possible with Svelte. You may not use the type "any", always set the correct type.
3. You should aim for a minimum of 95% code coverage on tests.
4. Build out a make file with all relevant assisting tools, including a release which performs the various steps to tagging and releasing.
5. We're going to deploy to github. You are strictly forbidden from using git in any way, but you will need to work around the this, especially for the backend. The current repo for the project is https://github.com/projector22/symmetrical-spoon.
6. Please set up the backend and frontend packages and then give me the instructions to install them (npm i for example), you may not install packages yourself.
7. As far as possible, reuse well respected tools and packages, don't reinvent tooling unless there is a compelling reason to do it.
8. Keep a README, TODO and CHANGELOG, and other relevant documents.

## Project conventions

- **Entry point for every task is the Makefile.** `make help` lists targets; `make check` is the full gate (lint, typecheck, tests with ≥95% coverage, build) and must pass before work is called done. `make e2e` runs Playwright against the real binary.
- **Layout.** `backend/` is the Go module: `internal/game` holds the pure rules, `internal/store` holds SQLite and goose migrations, `internal/api` holds the HTTP handlers, `internal/app` does the wiring, and `cmd/server` is a thin entry point. `frontend/` is SvelteKit 3 (Svelte 5 runes, TS strict, Tailwind v4) built as a static SPA and embedded into the Go binary via `internal/web`.
- **API contract** is mirrored in `backend/internal/api/dto.go` and `frontend/src/lib/api/schemas.ts` (zod, types inferred). Change both together.
- **Frontend imports** use the `#lib/...` subpath alias with explicit `.ts`/`.svelte` extensions. Internal links and `goto` use `resolve()` from `$app/paths`. Route files in `src/routes` only render components from `src/lib/pages`.
- **Tests.** Go uses testify and real temp-file SQLite. Frontend `*.spec.ts` files run in Node; `*.svelte.spec.ts` files run in Chromium via Vitest browser mode, with SvelteKit modules faked in `src/test/setup.ts`.
- **PWA.** The service worker lives in `frontend/src/service-worker/` with its own tsconfig (SvelteKit 3 uses `$app/service-worker`, `$app/manifest` and `$app/env`, not `$service-worker`). Its caching rules live in `src/lib/pwa/strategy.ts` and are unit tested. `/api/` is never cached. Regenerate icons with `make icons`.
- **Version metadata** comes from the `VERSION` file and `-ldflags`, never from git at runtime.
- **Skills** in `.claude/skills`: `run-checks`, `add-api-endpoint`, `add-migration`, `prepare-release`.


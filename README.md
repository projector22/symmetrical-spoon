# Mastermind

A self-hosted take on the classic code-breaking game. The server picks a secret code; you have ten guesses to crack it, with black pegs for each right colour in the right place and white pegs for each right colour in the wrong place.

- **Three difficulties.** Easy is 4 pegs, 6 colours, no repeats. Classic is 4 pegs, 6 colours, repeats allowed. Hard is 5 pegs, 8 colours, repeats allowed.
- **Multiple players.** Each player has their own account, game history, statistics and a place on a shared leaderboard.
- **Save and resume.** Leave a game at any time and pick it up later. Only active play time is counted: the clock stops when you save, close the tab or switch apps.
- **Mobile first.** Big tap targets and a thumb-reachable layout, plus keyboard play on desktop (keys `1`–`8` pick colours, `Backspace` clears, `Enter` submits).
- **Accessible.** Every peg is numbered, so the game never relies on colour alone.
- **Installable.** Add it to your home screen or desktop as an app (PWA).
- **Easy to self-host.** One small container holds one static binary and one SQLite file.

## Installing

Each release publishes a ready-made image to the GitHub Container Registry (GHCR). It is public, so you don't need a GitHub account or `docker login`, and you don't need to clone this repository.

```
ghcr.io/projector22/symmetrical-spoon
```

| Tag                   | Points to                                            |
| --------------------- | ---------------------------------------------------- |
| `latest`              | The newest release.                                  |
| `1.2` (major.minor)   | The newest patch release in that line (gets fixes).  |
| `1.2.3` (exact)       | One specific release. Never changes.                 |

Images are built for `linux/amd64` and `linux/arm64` (e.g. Raspberry Pi 4/5, Apple Silicon); Docker picks the right one automatically. See the [releases page](https://github.com/projector22/symmetrical-spoon/releases) for what changed in each version.

### Option 1: Docker Compose (recommended)

Create a folder for the app, and in it a file called `compose.yaml`:

```yaml
services:
  mastermind:
    image: ghcr.io/projector22/symmetrical-spoon:latest   # or pin e.g. :0.1.0
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      ALLOW_SIGNUP: "true"     # set to "false" once your players have accounts
      COOKIE_SECURE: "false"   # set to "true" when served over HTTPS
    volumes:
      - mastermind-data:/data

volumes:
  mastermind-data:
```

Then, from that folder:

```sh
docker compose pull     # download the image from GHCR
docker compose up -d    # start it in the background
```

Open <http://localhost:8080> (or `http://<server-ip>:8080`) and create an account. Your data lives in the `mastermind-data` volume, which survives upgrades and restarts.

### Option 2: plain `docker run`

```sh
docker pull ghcr.io/projector22/symmetrical-spoon:latest
docker run -d --name mastermind --restart unless-stopped \
  -p 8080:8080 -v mastermind-data:/data \
  ghcr.io/projector22/symmetrical-spoon:latest
```

### Upgrading

Back up your database first (see [Backups](#backups)), then:

```sh
# Compose
docker compose pull && docker compose up -d

# Plain docker
docker pull ghcr.io/projector22/symmetrical-spoon:latest
docker rm -f mastermind
docker run -d --name mastermind --restart unless-stopped \
  -p 8080:8080 -v mastermind-data:/data \
  ghcr.io/projector22/symmetrical-spoon:latest
```

The database schema is migrated automatically on start-up. To roll back, pin the previous exact tag (e.g. `:0.1.0`) and restore your backup; migrations only move forward.

To upgrade automatically, a tool such as [Watchtower](https://containrrr.dev/watchtower/) can watch the `latest` or `major.minor` tag.

### Checking the running version

```sh
docker image inspect ghcr.io/projector22/symmetrical-spoon:latest \
  --format '{{ index .Config.Labels "org.opencontainers.image.version" }}'
```

### Building from source instead

If you have cloned the repository, the bundled [docker-compose.yml](docker-compose.yml) can also build the image locally:

```sh
docker compose up -d --build
```

### Configuration

All settings are environment variables:

| Variable           | Default               | Description                                                                 |
| ------------------ | --------------------- | --------------------------------------------------------------------------- |
| `PORT`             | `8080`                | HTTP listen port.                                                           |
| `DB_PATH`          | `/data/mastermind.db` | SQLite database file.                                                       |
| `ALLOW_SIGNUP`     | `true`                | Set to `false` to stop new registrations once your players have accounts.   |
| `COOKIE_SECURE`    | `false`               | Set to `true` when served over HTTPS so session cookies are HTTPS-only.     |
| `SESSION_TTL`      | `720h`                | How long a sign-in lasts.                                                   |
| `AUTH_RATE_LIMIT`  | `10`                  | Sign-in and sign-up attempts allowed per minute per IP address.             |
| `LOG_LEVEL`        | `info`                | `debug`, `info`, `warn` or `error`. Logs are JSON on stdout.                |
| `SHUTDOWN_TIMEOUT` | `10s`                 | Grace period for in-flight requests on shutdown.                            |

### Running behind a reverse proxy

Terminate TLS at your proxy (Caddy, Traefik, nginx), forward to port 8080 and set `COOKIE_SECURE=true`. The rate limiter keys on the connecting IP address, so if the proxy runs on the same host every client shares one limit. In that case raise `AUTH_RATE_LIMIT` to suit.

### Installing as an app (PWA)

Mastermind is a Progressive Web App, so it can be installed and launched like a native app, full screen and without browser chrome.

- **Android (Chrome):** open the site, then tap **⋮ → Install app** (or accept the install prompt).
- **iPhone / iPad (Safari):** tap **Share → Add to Home Screen**.
- **Desktop (Chrome, Edge):** click the install icon at the right of the address bar.

Browsers only offer installation over **HTTPS** (or on `localhost`), so put the app behind a TLS-terminating reverse proxy (see above) before installing it on your phone. The service worker caches the app shell so it opens instantly, but games are stored on the server, so you need a connection to play.

### Backups

The database is a single SQLite file in WAL mode. Copy `mastermind.db` (plus its `-wal` file, if present) while the container is stopped, or use `sqlite3 mastermind.db ".backup backup.db"` while it runs.

## Development

You will need:
- Go 1.26+
- Node 24+
- GNU Make
- [golangci-lint](https://golangci-lint.run/) v2
- Docker (optional, for images)

```sh
make install       # Go modules, npm packages, Playwright's Chromium
make dev-backend   # API on :8080 (database in ./data)
make dev-frontend  # Vite on :5173, proxying /api to :8080
```

Common tasks:

```sh
make check         # lint + typecheck + tests with coverage gates + build (what CI runs)
make test          # unit and component tests
make e2e           # Playwright journey against the real binary
make build         # single binary at backend/bin/mastermind with the UI embedded
make docker-build  # container image
make icons         # regenerate PWA icons from frontend/icons/*.svg (needs rsvg-convert)
make help          # everything else
```

### Project layout

```
backend/            Go module: HTTP API, SQLite storage, embedded SPA
  cmd/server/       process entry point (thin)
  internal/game/    pure game rules: presets, scoring, timing, state machine
  internal/store/   SQLite repository and goose migrations
  internal/api/     JSON handlers, auth middleware, DTOs
  internal/web/     serves the embedded frontend with SPA fallback
  internal/app/     wiring, startup and graceful shutdown
frontend/           SvelteKit (Svelte 5, TypeScript, Tailwind) static SPA
  src/lib/api/      typed API client with zod-validated responses
  src/lib/game/     client-side game state and helpers
  src/lib/pages/    page components; src/routes only wires them to URLs
  src/lib/pwa/      service-worker caching rules (pure, unit tested)
  src/service-worker/  service worker wiring, with its own WebWorker tsconfig
  icons/            SVG sources for the PWA icons in static/icons
scripts/            coverage gate and release automation
```

### How timing works

The server is the source of truth for play time. Each game stores the play time accumulated so far, plus the start of the current segment while the clock runs. Saving, or the page becoming hidden, pauses the clock. The browser also sends a heartbeat every 30 seconds. If the server misses heartbeats for more than 90 seconds (a crashed browser, a sleeping laptop), the clock stops counting from the last heartbeat, so idle time is never added to your score.

### Releasing

Add your changes under `## [Unreleased]` in `CHANGELOG.md`, then run:

```sh
make release VERSION=1.2.3
```

The release script then:
1. Checks that you are on a clean, up-to-date `master`.
2. Runs `make check`.
3. Bumps `VERSION`, `frontend/package.json` and the changelog.
4. Commits, tags `v1.2.3` and pushes.

The pushed tag triggers the release workflow, which publishes a multi-arch image to GHCR and creates a GitHub Release.

## Licence

Copyright © the contributors. Released under the [GNU General Public License v3.0 or later](LICENSE).

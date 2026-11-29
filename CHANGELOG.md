# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-11-29

### Fixed

- CI no longer fails the backend coverage check spuriously. Coverage runs now bypass Go's test cache, which could replay out-of-date results after a file changed and under-report coverage.

## [0.2.0] - 2026-11-29

### Added

- Installable as a Progressive Web App: web manifest, home-screen icons (including maskable and Apple touch icons) and a service worker that caches the app shell. API requests are never cached.
- `make icons` regenerates the PNG icons from their SVG sources.

### Changed

- Feedback pegs are laid out in two rows (2×2 for four pegs, 3 + 2 for five), like the physical board.
- The end of a game is shown in a panel below the board instead of a modal, and the secret code is revealed as a final row lined up under your guesses so you can compare them.
- README: full instructions for installing, upgrading and pinning the prebuilt image from the GitHub Container Registry.

## [0.1.0] - 2026-11-29

### Added

- Mastermind gameplay with Easy, Classic and Hard presets; the server sets and scores the secret code.
- Multiple user accounts with username/password sign-up (can be disabled with `ALLOW_SIGNUP=false`).
- Save and resume: unfinished games are kept per difficulty, and only active play time counts (automatic pause when the page is hidden, idle cap after missed heartbeats).
- Game history with results, guesses and play time; per-difficulty statistics; leaderboards per difficulty.
- Mobile-first SvelteKit interface with keyboard support and numbered pegs for colour-blind players.
- Single static Go binary with the frontend embedded; SQLite storage with migrations.
- Docker image (distroless, non-root, multi-arch) and docker-compose example.
- CI for pull requests, tag-driven releases to GHCR, Dependabot, and a Makefile with lint, test, coverage, build and release targets.

[Unreleased]: https://github.com/projector22/symmetrical-spoon/compare/v0.2.1...HEAD
[0.2.1]: https://github.com/projector22/symmetrical-spoon/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/projector22/symmetrical-spoon/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/projector22/symmetrical-spoon/releases/tag/v0.1.0

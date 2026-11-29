# TODO

Ideas and follow-ups, roughly in priority order. Move items into `CHANGELOG.md` under `[Unreleased]` as they land.

## Next

- [ ] Change password and delete account from a profile page.
- [ ] Admin role (first user) to manage accounts and reset passwords, since there is no email recovery.
- [ ] Optional trusted-proxy setting so rate limiting can use `X-Forwarded-For` behind a reverse proxy.
- [ ] Show a "how to play" explainer on first visit.

## Later

- [ ] Daily challenge: the same secret for every player each day, with its own leaderboard.
- [ ] Installable PWA (manifest, icons) with offline shell.
- [ ] Optional hint mode (reveal one peg, recorded against the score).
- [ ] Custom game settings (pegs, colours, guesses) outside the leaderboard.
- [ ] Solver-assisted post-game review ("the minimum number of guesses was N").
- [ ] Prometheus metrics endpoint.
- [ ] Localisation.

## Housekeeping

- [ ] Generate the TypeScript API schemas from an OpenAPI description instead of mirroring the Go DTOs by hand.
- [ ] Add visual regression snapshots for the main screens.

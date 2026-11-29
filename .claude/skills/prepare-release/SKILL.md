---
name: prepare-release
description: Prepare a release by curating CHANGELOG.md and choosing the next semantic version, then hand off to the user to run `make release`. Use when asked to release, tag, publish or bump the version.
---

# Prepare a release

Claude must not run git or `make release`. The user runs the release. Your job is to get everything ready.

## Steps

1. Read `VERSION` (current version) and the `## [Unreleased]` section of `CHANGELOG.md`.
2. Make sure the Unreleased entries are complete and grouped under Keep a Changelog headings (`Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`). Write entries for users, not as a commit log.
3. Propose the next version using SemVer:
   - **Major:** incompatible changes to the API, configuration or data (for example a migration that cannot be rolled back, or a removed environment variable).
   - **Minor:** new features.
   - **Patch:** fixes only.
   - While the version is `0.x`, breaking changes bump the minor version.
4. Run the `run-checks` skill. Everything must pass.
5. Tell the user to run:

   ```sh
   make release VERSION=X.Y.Z
   ```

   Explain what the release script will do:
   - Verify a clean, up-to-date `master`.
   - Run `make check`.
   - Bump `VERSION`, `frontend/package.json` and the changelog.
   - Commit, tag `vX.Y.Z` and push.

   The tag triggers `.github/workflows/release.yml`, which publishes `ghcr.io/projector22/symmetrical-spoon` and the GitHub Release.

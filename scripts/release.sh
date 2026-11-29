#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Cuts a release: validates the repository, runs the full check suite, bumps
# the version, finalises the changelog, commits, tags vX.Y.Z and pushes. The
# tag push triggers .github/workflows/release.yml, which publishes the
# container image and the GitHub Release.
#
# Usage: scripts/release.sh X.Y.Z   (normally via `make release VERSION=X.Y.Z`)
set -euo pipefail

version="${1:-}"
repo_url="https://github.com/projector22/symmetrical-spoon"
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

die() { echo "release: $*" >&2; exit 1; }

[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "version must look like 1.2.3 (got '$version')"
tag="v$version"

command -v git >/dev/null || die "git is required"
[[ "$(git rev-parse --abbrev-ref HEAD)" == "master" ]] || die "releases are cut from master"
[[ -z "$(git status --porcelain)" ]] || die "working tree is not clean"
git fetch --quiet --tags origin
[[ "$(git rev-parse HEAD)" == "$(git rev-parse origin/master)" ]] || die "master is not in sync with origin/master"
! git rev-parse -q --verify "refs/tags/$tag" >/dev/null || die "tag $tag already exists"

current="$(cat VERSION)"
[[ "$(printf '%s\n%s\n' "$current" "$version" | sort -V | tail -1)" == "$version" && "$current" != "$version" ]] \
	|| die "new version $version must be greater than current $current"

grep -q '^## \[Unreleased\]' CHANGELOG.md || die "CHANGELOG.md has no '## [Unreleased]' section"
unreleased="$(awk '/^## \[Unreleased\]/{f=1; next} /^## \[/{f=0} f' CHANGELOG.md | grep -c '^- ' || true)"
[[ "$unreleased" -gt 0 ]] || die "the [Unreleased] section of CHANGELOG.md is empty"

echo "==> Running checks"
make check

echo "==> Bumping version $current -> $version"
echo "$version" > VERSION
(cd frontend && npm version --no-git-tag-version --allow-same-version "$version" >/dev/null)

today="$(date -u +%Y-%m-%d)"
previous_tag="v$current"
tmp="$(mktemp)"
awk -v v="$version" -v d="$today" -v url="$repo_url" -v prev="$previous_tag" -v tag="$tag" '
	/^## \[Unreleased\]/ { print; print ""; print "## [" v "] - " d; next }
	/^\[Unreleased\]:/ {
		print "[Unreleased]: " url "/compare/" tag "...HEAD"
		if (prev_exists) print "[" v "]: " url "/compare/" prev "..." tag
		else print "[" v "]: " url "/releases/tag/" tag
		next
	}
	{ print }
' prev_exists="$(git rev-parse -q --verify "refs/tags/$previous_tag" >/dev/null && echo 1 || echo 0)" \
	CHANGELOG.md > "$tmp"
mv "$tmp" CHANGELOG.md

echo "==> Committing and tagging $tag"
git add VERSION CHANGELOG.md frontend/package.json frontend/package-lock.json
git commit -m "chore(release): $tag"
git tag -a "$tag" -m "Release $tag"

echo "==> Pushing"
git push origin master
git push origin "$tag"

echo "Released $tag. Follow the publish workflow at $repo_url/actions"

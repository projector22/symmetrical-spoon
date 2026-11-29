#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Fails if total Go statement coverage in a profile is below a threshold.
# Usage: scripts/check-coverage.sh <coverage.out> <min-percent>
set -euo pipefail

profile="${1:?usage: check-coverage.sh <profile> <min-percent>}"
min="${2:?usage: check-coverage.sh <profile> <min-percent>}"

total="$(go tool cover -func="$profile" | awk '/^total:/ { sub(/%/, "", $3); print $3 }')"
if [[ -z "$total" ]]; then
  echo "could not read total coverage from $profile" >&2
  exit 1
fi

if awk -v t="$total" -v m="$min" 'BEGIN { exit !(t + 0 < m + 0) }'; then
  echo "FAIL: backend coverage ${total}% is below the ${min}% minimum" >&2
  exit 1
fi
echo "OK: backend coverage ${total}% (minimum ${min}%)"

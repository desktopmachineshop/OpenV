#!/usr/bin/env bash
# Validates the user manual (manual/) with OpenD's own checks, as the help
# bundles' build will: broken links, unknown context keys, undeclared values.
# OpenD is pinned and built once by opend.sh. Needs git, Node 22.12+ and
# corepack (for pnpm). docs/docs-maintenance.md has the rules.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
dir="$("$root/scripts/manual/opend.sh")"

node "$dir/packages/cli/dist/bin.js" validate "$root/manual" --strict

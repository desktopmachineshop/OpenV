#!/usr/bin/env bash
# Writes the in-app help's bundles into OUT, one <line>.json.gz per docs line
# (internal/domain/help reads them from OPENV_HELP_DIR): this tree's manual/
# for the line it documents, and each older docs/<minor> branch Promote to
# release published, newest first, up to HELP_LINES (default 12) lines in all.
#
#   scripts/manual/help-bundle.sh OUT
#
# The docs/* branches come from this repository's git when it has them
# (refs/remotes/origin/docs/*, then refs/heads/docs/*), else from
# OPENV_REPO (default: GitHub), as in an image build with no .git.
# OpenD is built once by opend.sh. docs/docs-maintenance.md has the rules.
set -euo pipefail

out="${1:?usage: scripts/manual/help-bundle.sh OUT}"
root="$(cd "$(dirname "$0")/../.." && pwd)"
opend="$("$root/scripts/manual/opend.sh")"
max="${HELP_LINES:-12}"
bundle() { node "$root/scripts/manual/help-bundle.mjs" "$opend" "$@"; }

mkdir -p "$out"
rm -f "$out"/*.json.gz
own="$(sed -n "s/^release: *['\"]\{0,1\}\([0-9][0-9.]*\).*/\1/p" "$root/manual/opend.config.yaml")"
bundle "$root/manual" "$out/$own.json.gz"

# Where the docs/* branches are: this repository, or a fetch of them.
repo="$root"
refs=""
if git -C "$root" rev-parse --git-dir >/dev/null 2>&1; then
  refs="$(git -C "$root" for-each-ref --format='%(refname)' 'refs/remotes/origin/docs/*' 'refs/heads/docs/*')"
fi
if [ -z "$refs" ]; then
  repo="$(mktemp -d)"
  trap 'rm -rf "$repo"' EXIT
  git init -q "$repo"
  git -C "$repo" fetch -q --depth=1 "${OPENV_REPO:-https://github.com/desktopmachineshop/OpenV.git}" \
    '+refs/heads/docs/*:refs/heads/docs/*'
  mkdir -p "$repo/manual"
  refs="$(git -C "$repo" for-each-ref --format='%(refname)' 'refs/heads/docs/*')"
fi

# before A B: whether docs line A is older than line B.
before() {
  local am="${1%%.*}" an="${1#*.}" bm="${2%%.*}" bn="${2#*.}"
  [ "$am" -lt "$bm" ] || { [ "$am" -eq "$bm" ] && [ "$an" -lt "$bn" ]; }
}

# Lines older than this tree's, newest first, one ref each. (No `| head`
# here: under pipefail, a writer that head leaves behind dies of SIGPIPE.)
n=1
for line in $(printf '%s\n' $refs | sed 's#.*/docs/##' | grep -E '^[0-9]+\.[0-9]+$' | sort -u -t. -k1,1nr -k2,2nr); do
  [ "$n" -ge "$max" ] && break
  before "$line" "$own" || continue
  ref=""
  for r in $refs; do
    case "$r" in */docs/"$line") ref="$r"; break ;; esac
  done
  bundle "$repo/manual" "$out/$line.json.gz" "$ref"
  n=$((n + 1))
done

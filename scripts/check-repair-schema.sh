#!/usr/bin/env bash
set -euo pipefail

pin=65c3bed66133c67f694c3450042f2eb98c2fc37a
if [[ ${1:-} == --fixture-base && $# == 2 ]]; then
  pin=$2
elif [[ $# != 0 ]]; then
  echo 'Usage: check-repair-schema.sh [--fixture-base COMMIT]' >&2
  exit 2
fi

root=$(git rev-parse --show-toplevel)
cd "$root"
if ! git cat-file -e "$pin^{commit}" 2>/dev/null; then
  echo 'Repair schema guard: approved V6 commit is unavailable' >&2
  exit 1
fi

protected=(src/database/migrations src/database/embed.go docker/entrypoint.sh)
if ! git diff --quiet "$pin" HEAD -- "${protected[@]}"; then
  echo 'Repair schema guard: direct V6 comparison failed' >&2
  exit 1
fi
base=$(git merge-base "$pin" HEAD)
if ! git diff --quiet "$base" HEAD -- "${protected[@]}"; then
  echo 'Repair schema guard: merge-base comparison failed' >&2
  exit 1
fi
if ! git diff --quiet HEAD -- "${protected[@]}"; then
  echo 'Repair schema guard: staged or unstaged protected changes found' >&2
  exit 1
fi
if [[ -n $(git ls-files --others --exclude-standard -- "${protected[@]}") ]]; then
  echo 'Repair schema guard: untracked protected files found' >&2
  exit 1
fi
echo 'Repair schema guard: approved V6 source and worktree are clean'

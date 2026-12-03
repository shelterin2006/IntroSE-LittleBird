#!/usr/bin/env bash
set -euo pipefail

pin=b428d50516492f76ef8b82adf0050ee5fd7d5a4f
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
baseline_paths=("${protected[@]}")
# Approve only the exact additive FG08 migration pair. Fixture mode stays strict.
if [[ $# == 0 ]] && [[ -n $(git diff --name-only "$pin" HEAD -- src/database/migrations/0018_birdie_quota.up.sql src/database/migrations/0018_birdie_quota.down.sql) ]]; then
  if [[ $(git rev-parse --verify HEAD:src/database/migrations/0018_birdie_quota.up.sql 2>/dev/null) != 43a8610ff802f017a84e6c526cf22ded07a5e094 ]]; then
    echo 'Repair schema guard: FG08 up migration differs from the approved version' >&2
    exit 1
  fi
  baseline_paths+=(":(exclude)src/database/migrations/0018_birdie_quota.up.sql")
  if [[ $(git rev-parse --verify HEAD:src/database/migrations/0018_birdie_quota.down.sql 2>/dev/null) != 78641c94b582914eef640800c8ce56ab9ed3de97 ]]; then
    echo 'Repair schema guard: FG08 down migration differs from the approved version' >&2
    exit 1
  fi
  baseline_paths+=(":(exclude)src/database/migrations/0018_birdie_quota.down.sql")
fi
if ! git diff --quiet "$pin" HEAD -- "${baseline_paths[@]}"; then
  echo 'Repair schema guard: direct V6 comparison failed' >&2
  exit 1
fi
base=$(git merge-base "$pin" HEAD)
if ! git diff --quiet "$base" HEAD -- "${baseline_paths[@]}"; then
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

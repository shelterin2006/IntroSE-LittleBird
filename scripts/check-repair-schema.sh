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
# FG05 and practice-set migrations are owned by separate features, not the
# frozen V6 baseline. Accept only their reviewed content, never a path-only
# exemption that would silently allow edits to a published migration.
declare -A additions=(
  [src/database/migrations/0009_fg05_progress.down.sql]=c8212388b58916e75bcf2d2ec67b4db3bac261d4
  [src/database/migrations/0009_fg05_progress.up.sql]=b7ad0f4f67dc8d072ac2d9bac8e4c4259cc892f8
  [src/database/migrations/0018_practice_sets.down.sql]=1ae3e107b02f6cd03de609441caeddd8b81e0fa3
  [src/database/migrations/0018_practice_sets.up.sql]=1c4530d73e67849d807926e740788045f89977cd
  [src/database/migrations/0019_practice_listening_completeness.down.sql]=0eb3824c8724ebf4fe48028ce972de8c16a91fff
  [src/database/migrations/0019_practice_listening_completeness.up.sql]=85e244a6dcaee5b572f33e84fb63f371b03daf73
  [src/database/migrations/0020_practice_publication.down.sql]=99eba636836cbc341d8ac9013ea224b9a8205f2a
  [src/database/migrations/0020_practice_publication.up.sql]=4fb2773bcac0fdb82c38b83f146c5d0fb74c7d1c
)
comparison=("${protected[@]}")
for path in "${!additions[@]}"; do
  comparison+=(":(exclude)$path")
  if git cat-file -e "HEAD:$path" 2>/dev/null &&
    [[ $(git rev-parse "HEAD:$path") != "${additions[$path]}" ]]; then
    echo "Repair schema guard: approved migration changed: $path" >&2
    exit 1
  fi
done
if ! git diff --quiet "$pin" HEAD -- "${comparison[@]}"; then
  echo 'Repair schema guard: direct V6 comparison failed' >&2
  exit 1
fi
base=$(git merge-base "$pin" HEAD)
if ! git diff --quiet "$base" HEAD -- "${comparison[@]}"; then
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
echo 'Repair schema guard: frozen V6 source unchanged; approved additions pinned; worktree clean'

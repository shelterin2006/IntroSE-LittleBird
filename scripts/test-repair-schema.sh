#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
guard="$root/scripts/check-repair-schema.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q
git config user.name 'Repair Guard Test'
git config user.email 'repair-guard@example.invalid'
mkdir -p src/database/migrations docker
printf 'baseline\n' > src/database/migrations/0001.up.sql
printf 'inventory\n' > src/database/embed.go
printf 'startup\n' > docker/entrypoint.sh
git add .
git commit -qm baseline
pin=$(git rev-parse HEAD)

assert_rejected() {
  if bash "$guard" --fixture-base "$pin" >/dev/null 2>&1; then
    echo "Guard accepted $1 drift" >&2
    exit 1
  fi
}

bash "$guard" --fixture-base "$pin"
git -C "$root" show HEAD:src/database/migrations/0018_practice_sets.up.sql > src/database/migrations/0018_practice_sets.up.sql
git add src/database/migrations/0018_practice_sets.up.sql
git commit -qm 'approved practice migration'
bash "$guard" --fixture-base "$pin"
printf 'drift\n' >> src/database/migrations/0018_practice_sets.up.sql
git add src/database/migrations/0018_practice_sets.up.sql
git commit -qm 'changed practice migration'
assert_rejected 'changed approved migration'
git checkout -q "$pin"
printf 'drift\n' >> src/database/migrations/0001.up.sql
assert_rejected unstaged
git checkout -q -- src/database/migrations/0001.up.sql
printf 'drift\n' >> src/database/migrations/0001.up.sql
git add src/database/migrations/0001.up.sql
assert_rejected staged
git reset -q HEAD -- src/database/migrations/0001.up.sql
git checkout -q -- src/database/migrations/0001.up.sql
printf 'drift\n' > src/database/migrations/0002.up.sql
assert_rejected untracked
rm src/database/migrations/0002.up.sql
printf 'drift\n' >> src/database/embed.go
assert_rejected inventory
git checkout -q -- src/database/embed.go
printf 'drift\n' >> docker/entrypoint.sh
assert_rejected entrypoint
git checkout -q -- docker/entrypoint.sh
printf 'drift\n' >> src/database/migrations/0001.up.sql
git add .
git commit -qm drift
assert_rejected committed
echo 'Repair schema guard fixtures: clean and pinned addition accepted; seven drift cases rejected'

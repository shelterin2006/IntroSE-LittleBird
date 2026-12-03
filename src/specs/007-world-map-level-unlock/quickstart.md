# Quickstart: Validate TASK-47

1. Confirm TASK-47 owner/full acceptance. The FG05 and zone-practice branches are integrated locally for testing, but their PRs have not merged to `staging`; recheck their final schemas before opening TASK-47's PR.
2. From `src/`, run `TEST_DATABASE_URL=<isolated-test-postgres-url> go test -p 1 ./server/... ./database/... -count=1` for unit, schema-backed and HTTP integration tests. Each schema-backed Go test applies migrations to a disposable schema; `-p 1` avoids contention on the repository-wide PostgreSQL migration advisory lock when packages share one test instance. Do not use a production database.
3. In a test environment, authenticate two learner sessions. At 0 EXP, request `/api/v1/world/maps`: Night City open, seven zones listed. Enter Parts 1 and 7 and start their published lessons without a level gate.
4. Create a **test-only** second published map requiring Lv2 with a published zone/lesson. At 199 EXP, direct zone and lesson-start requests return `MAP_LOCKED` and create zero attempts; at exactly 200 committed EXP, both succeed. Verify content/owner scope for the second learner.
5. Simulate failed/replayed/concurrent award and a new session: zero unlocks after rollback and exactly one owner/map unlock after confirmed award. Seed a pre-feature learner with committed 500 EXP but no unlock rows and verify eligible maps initialize once.
6. Request an unknown/unpublished map and a missing zone; confirm `NOT_FOUND`, no Night City fallback and no private fields in errors. Record command, environment, expected/actual outcome and review evidence in [TASK-47 manual test cases](../../../docs/test/TASK-47-world-map-unlock.md) when executed.

## Validation performed on the local stacked branch

- `go test ./server/... ./database/... -count=1` with `TEST_DATABASE_URL` pointing at a new local PostgreSQL instance: **passed**. This ran the Night City Lv1/Part 7, locked map direct start and read, persisted award/replay, existing-learner backfill, practice-set map gate, HTTP route, and schema tests.
- `go test -race ./server/modules/world ./server/modules/lessons/persistence/postgres ./server/cmd/api -count=1` against the same isolated instance: **passed**.
- `go vet ./server/...`: **passed**.
- `npm ci --ignore-scripts --no-audit --no-fund`, `npm run build`, and `npm test -- --run` from `src/client/`: **passed** (14 test files, 51 tests). The machine ran Node v26.13.1 rather than the declared Node 24.22.x; npm emitted an `EBADENGINE` warning, so this is not verification on the pinned runtime.
- Following the first independent review, `TEST_DATABASE_URL=<local-disposable-postgres-url> go test -p 1 ./server/... ./database/... -count=1`: **passed** on the updated code. A judge saw the prior parallel command time out on migration-lock contention once and pass on retry. The serial command is the reproducible check for a shared PostgreSQL instance, not proof that the parallel command cannot time out.
- Authenticated route tests now cover 199/200 EXP, direct placed-lesson list/detail/start and another learner; PostgreSQL tests cover simultaneous awards, failed unlock write rollback, direct-first reads and a populated Night City migration. These are automated tests, not manual browser acceptance.
- After the first-round fixes, `npm run build`, `npm test` (**15 files, 52 tests**) and `go vet ./server/...` passed under Node v26.13.1/Go on this machine. These are not tests on the pinned Node runtime. An independent re-review and browser acceptance are still pending.
- Browser/manual scenarios in steps 3–6 have **not** been executed. No full release acceptance or independent human review is claimed.

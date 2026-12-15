# Quickstart & Verification Evidence: Production 10 World Maps (TASK-90)

## 1. Apply Database Migrations

```bash
cd src
DATABASE_URL="postgres://..." go run ./server/cmd/migrate
```

Migration `0023_world_ten_maps.up.sql` seeds maps 2–10 (`neon-docks` through `nexus-citadel`, `required_level` `2..10`) and 63 `kind='training'` `map_locations` rows idempotently alongside `night-city` (`0021`).

## 2. Backend Verification

```bash
cd src
go test -count=1 ./...
```

PostgreSQL-backed schema and integration verification (run with `TEST_DATABASE_URL` pointing to PostgreSQL 18):

```bash
cd src
TEST_DATABASE_URL="postgres://..." go test -count=1 ./database/... ./server/modules/world/... ./server/modules/lessons/persistence/postgres/... ./server/cmd/api/...
```

Verified outcomes:
- `TestMigration0023SeedsTenMapsAndSeventyTrainingZones` passed on PostgreSQL 18 (10 published maps Lv 1–10, 70 training zones, idempotent re-run, clean down-migration rollback).
- `TestStoreMapsOrdersAllTenSeededMapsAndUnlocksByLevel`, `TestStoreMapGigsCombinesRegularAndPracticeAndEnforcesLock`, `TestSectorActivitiesForLearnerEnforcesMapLocksAndLegacyUnplacedScope`, `http_test.go`, and `world_access_test.go` passed with `-race -p 1` against PostgreSQL 18.
- Full `cd src && go test -count=1 ./...` exits `0` across all 34 packages.

## 3. Frontend Verification & Build Hygiene

```bash
npm --prefix src/client run typecheck
npm --prefix src/client test -- --maxWorkers=2
npm --prefix src/client run build
! grep -rn "/prototype/" src/client/dist/index.html src/client/dist/assets/
```

Verified outcomes:
- `tsc --noEmit`: `0` errors.
- Vitest: `46/46` test files, `342/342` tests passing (including 10-map SQL parity + BFS reachability across all 70 doors & 10 NEXUS landmarks, 10-map procedural renderer, XSS-safe dialogue & Phaser boot failure rollback, 3D spinning World Atlas focus trap & drag cleanup, round-trip rapid-switch abort race, fail-closed locked/unknown routes, and Lv 2+ `SectorPage` → `LessonStudy` back-navigation).
- `vite build`: `191` modules transformed (`WorldGameEngine` code-split into its own lazy chunk).
- Production dist check: `0` `/prototype/` references in `src/client/dist/index.html` and `src/client/dist/assets/`.

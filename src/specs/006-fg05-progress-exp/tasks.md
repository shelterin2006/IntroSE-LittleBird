# Tasks: FG05 — Progress / EXP / Skills / Level

**Tech T04 · P0 · Branch:** `feat/fg05-progress-exp`. Paths are relative to the repository root. The three user stories below group acceptance scenarios from the [spec](spec.md); US1 is the priority in the [plan](plan.md). Use the [data model](data-model.md), [approved v1 reward policy](research.md), [API contract](contracts/progress.md) and [fixtures](quickstart.md) as references.

## Phase 1 — Setup

- [X] T001 Use `requirements.txt`, `src/go.mod` and `src/database/compose.yaml` to start a dedicated test PostgreSQL instance; from `src/`, run the baseline `go test -race -count=1 ./...` with `TEST_DATABASE_URL` set. Baseline: PostgreSQL 18, Go 1.27.4; 298 tests passed across 21 packages, including `littlebird/database` and `littlebird/server/modules/lessons/persistence/postgres`. Four packages had no tests.

## Phase 2 — Data foundation

- [X] T002 Write migration tests first in `src/database/schema_test.go`: empty DB; old DB with multiple owners, two attempts with the same timestamp, a diagnostic and an in-progress attempt; check constraints, amount, the attempt selected for backfill, a second migration run without changes, and down migration preserving attempts/results.
- [X] T003 Create `src/database/migrations/0009_fg05_progress.up.sql`: add `lessons.completion_exp` (10/20/30, default 10); create `lesson_exp_awards` with primary key `(owner_id, lesson_id)` and a unique foreign key to `attempt_results.attempt_id`. Backfill 10 EXP from the earliest **submitted lesson with a result** by `(submitted_at,id)` for each owner/lesson. Add a partial history index `(owner_id,submitted_at DESC,id DESC)` for submitted lessons.
- [X] T004 Create `src/database/migrations/0009_fg05_progress.down.sql` to remove the index, reward table and reward configuration; run T002 in both directions on a dedicated DB. Preserve FG04 results and attempts.

## Phase 3 — US1: View my completion and history (MVP)

**Independent acceptance:** use submitted and backfilled FG04 data. Replaying does not duplicate entries; a new attempt adds an entry. After archive, scores and versions remain readable. Other users cannot view this history.

- [X] T005 [P] [US1] Test the history HTTP contract across `src/server/modules/lessons/progress/history_test.go` and `src/server/modules/lessons/persistence/postgres/history_test.go`: envelope, empty list, invalid cursor, default limit 20 and boundaries 0/1/100/101/`abc`, 401/403, and foreign-owner cursors.
- [X] T006 [P] [US1] Test history with PostgreSQL in `src/server/modules/lessons/persistence/postgres/history_test.go`: owner isolation, archived results, versioned rows, replay, diagnostic/in-progress exclusion, 21 attempts across two pages, matching timestamps, and insertion between pages. Verify backfilled award attribution in `src/database/schema_test.go`.
- [X] T007 [US1] Define DTOs, the history reader port and pagination handling in `src/server/modules/lessons/progress/history.go`: cursor round-trip preserves timestamp and UUID precision, limit 1–100 with default 20; reject invalid input rather than returning the first page.
- [X] T008 [US1] Implement the query in `src/server/modules/lessons/persistence/postgres/history.go`: filter owner with parameters, join result and left join award by attempt; use the attempt snapshot without requiring the lesson to remain published. Sort `(submitted_at,id)` descending, query `limit+1`, and generate a cursor from the last returned item when another page exists.
- [X] T009 [US1] Align selection order for `lastSubmittedAttemptId` in `src/server/modules/lessons/persistence/postgres/progress.go` with history. Verify the tie-breaker in `src/server/modules/lessons/persistence/postgres/history_test.go` and the separate best/latest/active attempt fields in `src/server/modules/lessons/persistence/postgres/progress_test.go`.
- [X] T010 [US1] Register a learner-only handler in `src/server/modules/lessons/progress/progress.go` through the existing API composition. Test real sessions on `src/server/cmd/api/main_test.go` and reopen archived details as the owner in `src/server/modules/lessons/persistence/postgres/history_test.go`.

## Phase 4 — US2: Receive EXP once and know my level

**Independent acceptance:** a learner receives a lesson's captured 10/20/30 EXP only once. Each learner and lesson is independent. A failed submit does not change EXP; a successful retry awards it once. Level matches the FG04 catalog at every threshold.

- [X] T011 [P] [US2] Cover zero-score completion, rollback and replay in `src/server/modules/lessons/attempts/submit_test.go`. Retain owner and protected-field rejection in `src/server/modules/lessons/attempts/http_test.go`; verify diagnostic exclusion in `src/server/modules/lessons/persistence/postgres/results_test.go`.
- [X] T012 [P] [US2] Write PostgreSQL integration tests in `src/server/modules/lessons/persistence/postgres/awards_test.go`: concurrent replays and attempts on the same lesson, distinct lessons and owners, tier snapshots, legacy attempts, retry after failure, and visibility before and after commit.
- [X] T013 [P] [US2] Verify summary projection in `src/server/modules/lessons/progress/summary_http_test.go`: 0 EXP/Lv1, immediately below and at each threshold, at and above 7,500; retain `lessons` and `parts`.
- [X] T014 [US2] Extend the transaction port in `src/server/modules/lessons/attempts/ports.go` and test store in `src/server/modules/lessons/testsupport/memory.go` to write v1 awards by learner/lesson; include awards in the test store's commit/rollback mechanism.
- [X] T015 [US2] Capture the configured reward in `src/server/modules/lessons/attempts/service.go` and write it alongside the submitted result in `src/server/modules/lessons/attempts/submit.go`. Insert awards from the server-graded attempt in `src/server/modules/lessons/persistence/postgres/store.go` with `ON CONFLICT (owner_id, lesson_id) DO NOTHING`. Return other errors, preserve replay and diagnostics, and fall back to 10 EXP for legacy snapshots.
- [X] T016 [US2] Extend the reader in `src/server/modules/lessons/persistence/postgres/progress.go` and summary in `src/server/modules/lessons/progress/progress.go`: obtain `COALESCE(SUM(amount),0)` by owner, read lesson/Part/EXP in the same snapshot, and add `totalExp` and `level` using `attempts.LevelForExperience`. Verify that US1 history displays awards.

## Phase 5 — US3: View progress by skill and all 7 TOEIC Parts

**Independent acceptance:** two Parts in the same skill with 1/1 and 1/3 correct must yield 2/4 = 50%; a Part with no attempts has `null` accuracy, and a Part with attempts but no correct answers has accuracy 0.

- [X] T017 [P] [US3] Test grouping, weighting, 33.33% rounding and nullable accuracy in `src/server/modules/lessons/progress/summary_http_test.go`; verify diagnostic-only evidence in `src/server/modules/lessons/persistence/postgres/results_test.go`.
- [X] T018 [P] [US3] Test the summary contract in `src/server/modules/lessons/progress/summary_http_test.go`: `lessons`, seven `parts`, EXP/level and listening/reading with counts and nullable accuracy. Verify owner isolation in PostgreSQL tests.
- [X] T019 [US3] In `src/server/modules/lessons/progress/progress.go`, sum the numerators and denominators from Parts read in the summary snapshot to create `skills`; preserve FG04's lesson and diagnostic counting policy and do not recount replays. Run T017–T018 and the PostgreSQL regression in `src/server/modules/lessons/persistence/postgres/progress_test.go`.

## Phase 6 — Integrated verification and delivery

- [X] T020 Run the fixture behaviors in `src/specs/006-fg05-progress-exp/quickstart.md` in PostgreSQL tests and a local live API smoke check. Run gofmt, `go vet ./...`, `go build ./...` and `go test -race -count=1 ./...` from `src/`. Local result: 313 tests passed across 22 packages; three packages had no tests.
- [X] T021 Verify the history query plan at scale locally; rehearse migration and backup/restore on a disposable database. Record workload, timings and the staging rollout sequence in `docs/test/fg05-progress-manual-tests.md`. Staging rollout remains part of release verification.
- [X] T022 Prepare the Tech T04 PR into `staging` with the Jira link, local evidence, secret review, AI assistance disclosure and an independent reviewer. Staging results and review approval remain release gates.
- [X] T023 Create manual cases and record local evidence in `docs/test/fg05-progress-manual-tests.md` for completion, history, replay/retry and learner isolation.
- [X] T024 Record SCRUM-44, Huynh Thanh Phuc and the approved v1 reward policy in `src/specs/006-fg05-progress-exp/plan.md`.

## Dependencies, parallel work and MVP scope

T024 precedes implementation. The delivery order is `Setup → DB → US1 (completion/history) → US2 (award/level) → US3 (skills) → integrated verification`. Skill calculation can be prepared with independent fixtures. When integrating the summary, complete T016 before T019 because both modify `progress.go`.

| Story | Can be done in parallel after the foundation is ready | Checkpoint |
|---|---|---|
| US1 | T005 (HTTP/cursor) and T006 (PostgreSQL) | Demo history, pagination and reopening attempts on the test DB. |
| US2 | T011 (submit), T012 (PostgreSQL transaction), T013 (summary/level) | Compare the award ledger with submit results, history and total EXP. |
| US3 | T017 (calculation), T018 (HTTP contract) | Compare counts and accuracy from the same fixture. |

Write tests for new behavior first, then implement until they pass. **Demo MVP:** T001–T010, using stored history; the new award writer is not required to demonstrate completion. **Full T04 delivery:** complete all three stories and Phase 6 before releasing the migration and writer together.

# FG05 Progress: Manual Tests and Local Evidence

Performed by: OpenCode (AI-assisted, for Huynh Thanh Phuc) | Reviewed by: Pending peer review | Edited by: OpenCode

**Task:** [SCRUM-44](https://nguyendiepthan.atlassian.net/browse/SCRUM-44).

**Environment:** Local Go API, Go 1.27.4, and dedicated PostgreSQL 18. These results do not represent staging.

## Prerequisites

Performed by: OpenCode | Reviewed by: Pending peer review | Edited by: OpenCode

1. Apply migrations to a disposable database and run `go run ./server/cmd/seedfg04` from `src/` with `APP_ENV=development`.
2. Use a trusted database change to set `lessons.completion_exp` to 20 and 30 for two published fixtures, L1 and L2.
3. Start the API and register two new learners, A and B. Sign in with each learner and retain separate session cookies. Use the API's origin for mutations. Leave `DEV_PRINCIPAL` unset so requests use actual sessions.

## Core use cases

Performed by: OpenCode | Reviewed by: Pending peer review | Edited by: OpenCode

### M01 — Completion and tier snapshot

1. With learner A, call `GET /api/v1/progress/me`; verify `totalExp: 0`, `level: 1` and seven Parts with no evidence.
2. Start L1 via `POST /api/v1/lessons/{lessonID}/attempts`. Read `GET /api/v1/progress/me/history`; expect no entries.
3. Change L1's `completion_exp` from 20 to 30 in the test database. Submit the existing attempt via `POST /api/v1/attempts/{attemptID}/submit` without answering.
4. Verify history stores the attempt with `correctCount: 0` and `expAwarded: 20`.
5. Start and submit L2. Verify `totalExp: 50`; the newest history entry has `expAwarded: 30`.

### M02 — Replay and a new attempt

1. Replay the original L1 submit. Expect HTTP 200 and the same graded result; total EXP and the number of history entries are unchanged.
2. Start and submit a new L1 attempt. Expect a distinct entry with `expAwarded: 0`, L1's `submittedCount: 2`, and total EXP still 50.
3. Request `GET /api/v1/progress/me/history?limit=1`. Expect one newest entry and a cursor; using that cursor retrieves the older entries. An invalid cursor returns 400.

### M03 — Learner isolation and durable history

1. Request history as learner B. Expect an empty list. Request A's attempt detail as B; expect 404. Request history without a session; expect 401.
2. Archive L1 in the test database, restart the API, and sign in again as A.
3. Read `GET /api/v1/progress/me`, history, and `GET /api/v1/attempts/{attemptID}` for A's original L1 attempt. Expect 50 EXP, preserved history, and the original submitted result and content version.

## Execution evidence

Performed by: OpenCode | Reviewed by: Pending peer review | Edited by: OpenCode

- M01–M03 were exercised against a running local API with real FG01 sessions and PostgreSQL.
  Automated PostgreSQL and router tests additionally cover next-page cursors, part aggregates,
  expired sessions, role denials, transactional rollback, concurrent writes and migrations.
- Local loopback smoke measurement: 100 sequential requests per endpoint against the two-learner
  fixture, three submitted attempts, one client, no network shaping. Summary p50/p95:
  **1.08/2.11 ms**; history p50/p95: **0.68/1.15 ms**. No HTTP errors. This is not a load test.
- PostgreSQL `EXPLAIN (ANALYZE, BUFFERS)` with 50,000 generated submissions, 100 owners with
  500 each and a page size of 20 used `lesson_attempts_history_idx`, with no explicit sort.
  Execution took 0.128 ms and hit 90 shared buffers on the local warm database.
- The schema test migrated data from `0008`, verified deterministic 10 EXP backfill, and ran
  the down migration without losing attempts or results. A separate `pg_dump`/`pg_restore` rehearsal
  preserved the live fixture's two awards and 50 EXP.
- Staging rollout and independent review remain pending. Pause lesson starts and submissions,
  back up the database, migrate, deploy the new API, then resume and smoke-test. Preserve a
  recoverable backup of the award table and lesson settings before any destructive rollback.

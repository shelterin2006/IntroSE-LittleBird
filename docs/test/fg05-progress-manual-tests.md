# FG05 Progress: Manual Tests and Local Evidence

Performed by: OpenCode (AI-assisted, for Huynh Thanh Phuc) | Reviewed by: Pending peer review | Edited by: OpenCode

**Task:** [SCRUM-44](https://nguyendiepthan.atlassian.net/browse/SCRUM-44).

**Environment:** Local Go API, Go 1.27.4, and dedicated PostgreSQL 18. These results do not represent staging.

## Learner-facing extension: local verification

Performed by: OpenCode (AI-assisted, for Huynh Thanh Phuc) | Reviewed by: Pending peer review | Edited by: OpenCode

Use a disposable migrated PostgreSQL instance, `seedfg04`, the regular API with session
authentication, and the Vite client. Start from a fresh learner session and save a
30-minute daily goal.

| Case | Procedure | Expected outcome and local evidence |
| --- | --- | --- |
| E01: Save, reload and review | Start a multi-question Part 6 lesson. Open the profile and activate Resume with Enter. Save the first answer, reload, go to the last question, save and submit. | The count remains 1 after reload; no credited EXP before submit. The result shows answer review and +10 EXP. Passed in Chromium 159. Vitest also verified a pending or failed second save keeps the count at 1/2 until retry succeeds. |
| E02: Receipt and isolation | Replay submit, start and submit another attempt on the same lesson, then inspect both receipts. Repeat without a session and with another learner. | Receipts stay +10 and +0; anonymous requests return 401 and another learner receives 404. Passed with the live API and Go session/ownership tests. |
| E03: Profile after receipt | Open View profile, inspect the seven chips, change the viewport from 1024×800 to 1280×800, clear the session and sign in again. | At 10 EXP the profile is Lv1 and retains seven links and committed progress after sign-in; no horizontal overflow at 1024 px or uncaught page errors. Passed in Chromium 159. Component and API tests cover the transition at 200 EXP, maximum level, Listening/Reading and zero vs no data. |
| E04: Study rule and recovery | Run the placement and practice fixtures in the [quickstart](../../src/specs/006-fg05-progress-exp/quickstart.md); exercise failure and retry. | Go unit and PostgreSQL integration tests cover ordered reasons, exact thresholds, owner scope, archived evidence, latest placement, tied timestamps and data visibility before/after commit. Component tests verified retry and refresh after a confirmed goal change. |

With 10 published fixtures, two submitted lesson results and 20 sequential authenticated
requests through the Vite proxy on localhost, the recommendation read measured 6.9 ms p50
and 10.5 ms p95 with no failures. This is a smoke measurement, not a staging or concurrent-load
result. Full desktop browser coverage, staging verification and independent review remain pending.

Final local results: 327 Go test cases (including subtests and PostgreSQL integration;
none skipped), `go vet` and `go build` passed. With Node 24.22.3, 47 Vitest cases and the
TypeScript/Vite build passed.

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

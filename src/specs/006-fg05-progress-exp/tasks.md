# Tasks: FG05 — Progress / EXP / Skills / Level

**Current work:** [Learner-facing extension, T025 onward](#phase-7--extension-setup). T001–T024 below are the completed T04 baseline; their checkmarks and evidence do not apply to the extension.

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
| --- | --- | --- |
| US1 | T005 (HTTP/cursor) and T006 (PostgreSQL) | Demo history, pagination and reopening attempts on the test DB. |
| US2 | T011 (submit), T012 (PostgreSQL transaction), T013 (summary/level) | Compare the award ledger with submit results, history and total EXP. |
| US3 | T017 (calculation), T018 (HTTP contract) | Compare counts and accuracy from the same fixture. |

Write tests for new behavior first, then implement until they pass. **Demo MVP:** T001–T010, using stored history; the new award writer is not required to demonstrate completion. **Full T04 delivery:** complete all three stories and Phase 6 before releasing the migration and writer together.

## Phase 7 — Extension setup

- [X] T025 Record the confirmed SCRUM-44 scope (US4–US6), accountable owner Huynh Thanh Phuc, `study-v1` policy and existing Hero sheet design reference in `src/specs/006-fg05-progress-exp/plan.md`. Verify the Figma reference during delivery.

## Phase 8 — Shared verification prerequisites

- [X] T026 Prepare disposable PostgreSQL with `src/database/compose.yaml`, migrations through `src/database/migrations/0009_fg05_progress.up.sql` and the publishable fixtures from `src/server/cmd/seedfg04/main.go`. Verify Go and client baselines, real session fixtures and DB integration. No extension migration.

## Phase 9 — US4: See saved questions and my actual lesson reward (P1, extension MVP)

**Independent test:** Start a two-question lesson. Save one answer, reload and fail the next save: the count remains 1/2. Finish a first 10 EXP lesson, replay submit and then complete another attempt at the same lesson. The first receipt remains +10, the second is +0, and each result opens the existing profile.

- [X] T027 [P] [US4] Test pending, failure, retry, reload, skipped questions and replacement in `src/client/features/lessons/AttemptStudy.test.tsx` and the [local walkthrough](../../../docs/test/fg05-progress-manual-tests.md); count distinct confirmed question IDs only. Assert no correctness, key or credited EXP during an active attempt.
- [X] T028 [P] [US4] Test the receipt contract in `src/server/modules/lessons/attempts/reward_http_test.go` and real owner/attempt joins in `src/server/modules/lessons/persistence/postgres/reward_test.go`: first completion, archived lesson, replay, separate retry, active lesson 409, absent/foreign/diagnostic 404, unauthenticated 401, nonlearner 403 and unavailable store 503. Assert `Cache-Control: private, no-store` on success and errors and no storage details in the error envelope.
- [X] T029 [P] [US4] Test the submitted lesson view in `src/client/features/lessons/AttemptFeedback.test.tsx` and the [local walkthrough](../../../docs/test/fg05-progress-manual-tests.md): original question feedback, zero vs nonzero receipt, profile link, reload and failed receipt read followed by retry without resubmission. Do not request a receipt for diagnostic feedback.
- [X] T030 [US4] Render acknowledged answers over immutable membership in `src/client/features/lessons/AttemptStudy.tsx` using the confirmed choices in `src/client/features/lessons/useAttempt.ts`. Preserve saved progress on replacement/failure and restore it from the attempt on reload; leave save and submit DTOs unchanged.
- [X] T031 [US4] Implement the owner-scoped receipt read in `src/server/modules/lessons/persistence/postgres/reward.go` and wire it into the authenticated router in `src/server/modules/lessons/attempts/reward_http.go` and `src/server/cmd/api/main.go`. Join a submitted lesson result to its own ledger row by attempt ID; missing award means zero only for a committed result. Return `{attemptId,expAwarded}` (0, 10, 20 or 30), private cache controls and contract errors. Do not write on GET.
- [X] T032 [US4] Add the typed receipt read in `src/client/features/lessons/lesson-api.ts`; show the returned amount, stored feedback and `/learn/profile` link in `src/client/features/lessons/AttemptFeedback.tsx`. On a read failure keep feedback visible and retry only the receipt.

## Phase 10 — US5: See player level and skill progress on my profile (P2)

**Independent test:** Seed 190 EXP, then a distinct 10 EXP award and a Part 5 result of 0/2. Reopen the profile: Lv2 Street Kid, 0/300 towards Lv3, Reading 0/2, Listening unassessed and seven chip rows. The NEXUS panel still describes placement.

- [X] T033 [P] [US5] Extend `src/server/modules/lessons/progress/summary_http_test.go` to verify level name, minimum and next threshold just below/at every catalog boundary, including Lv1 at zero and Lv10 at and beyond 7500 with `nextLevelExp:null`. Assert existing summary fields and weighted skill counts survive.
- [X] T034 [P] [US5] Cover level meter, maximum-level state, seven chip links, Listening/Reading totals, zero vs null accuracy and separate diagnostic results in `src/client/features/profile/ProfilePage.test.tsx`. Verify reload in the local browser walkthrough.
- [X] T035 [US5] Extend the summary DTO and projection in `src/server/modules/lessons/progress/progress.go` using `LevelForExperience` and `DefinitionForLevel` from `src/server/modules/lessons/attempts/model.go`. Add `levelName` (string), `levelMinExp` (integer) and `nextLevelExp` (integer or null) without changing `level`, grants, roles or placement.
- [X] T036 [US5] Type the additive summary in `src/client/features/world/progress-api.ts` and render it in `src/client/features/profile/ProfilePage.tsx`. Use the difference from the current minimum for both meter numerator and denominator; label the cap instead of dividing at Lv10. Preserve `sectors.ts` chip order, existing NEXUS and editing; never PATCH derived progress or synthesize Writing/Speaking scores.

## Phase 11 — US6: Choose an explained next activity (P3)

**Independent test:** With unattempted candidates in P2, P5 and P7, 30 daily minutes and Reading weak on placement, expect P5/P7/P2. Submit practice on two other lessons with P2 = 2/5 and P5 = 3/5, then archive those two evidence lessons. Reopen the profile and expect P2/P7/P5 from the original three candidates, with distinct reasons. Open a returned activity through the normal learner route.

- [X] T037 [P] [US6] Encode the ranking matrix in `src/server/modules/lessons/progress/recommendations_test.go`: resume/start/review precedence, all four Part priorities, exact ratios below/at 60%, UUID tie-breaks, absent goals and budgets 14/15/29/30, missing placement, empty catalog and unchanged-input repeatability.
- [X] T038 [P] [US6] Test the read snapshot in `src/server/modules/lessons/persistence/postgres/recommendations_test.go`: two owners, latest submitted placement, 11 lesson results with timestamp ties, distinct retries, unanswered counts, resumed and archived targets, unstartable manifests and eligible lessons beyond the first catalog page. Exclude diagnostics from the practice window; verify visibility before and after commit in `src/server/modules/lessons/persistence/postgres/awards_test.go`.
- [X] T039 [P] [US6] Test the learner route in `src/server/modules/lessons/progress/recommendations_http_test.go` and the rendered panel in `src/client/features/profile/StudyRecommendations.test.tsx`. Assert item projections and action URLs, reason text, safe 400/401/403/503, `Cache-Control: private, no-store` on success and errors, and no raw evidence in errors. Verify empty success vs failure, refresh after a confirmed goal change and panel retry without blocking profile edits.
- [X] T040 [US6] Implement the pure `study-v1` policy in `src/server/modules/lessons/progress/recommendations.go`. Sort by action, then weak observed Part / unobserved placement-weak skill / other unobserved / observed at least 60%; compare exact ratios, then Part and lesson UUID ascending. Return 1 option for absent goals or <15 minutes, 2 for 15–29, 3 otherwise, limited by supply. Map each bucket to the reason enum in `src/specs/006-fg05-progress-exp/contracts/study.md`.
- [X] T041 [US6] Implement the recommendation reader in `src/server/modules/lessons/persistence/postgres/recommendations.go`: one read-only repeatable snapshot or statement for onboarding, latest submitted diagnostic, recent practice, owner lesson state and currently startable published candidates. For practice, take the last ten submitted lesson **attempts** with results ordered by `(submitted_at DESC,id DESC)`, including distinct retries and archived lessons; then sum correct/total by Part. Exclude diagnostics from that window. Separately select unique **candidates** by lesson ID and reuse delivery eligibility and active-attempt ordering.
- [X] T042 [US6] Register `GET /api/v1/progress/me/recommendations` through `src/server/modules/lessons/progress/recommendations.go` and `src/server/cmd/api/main.go`. Derive owner from principal; reject parameters including `ownerId`; return `{data:{policyVersion:"study-v1",items:[...]}}`, never shared-cache it and never start an attempt. Return `attemptId:null` except for resume; expose no keys or private raw evidence.
- [X] T043 [US6] Add typed reads and an independently loading recommendation panel in `src/client/features/profile/StudyRecommendations.tsx` and mount it in `src/client/features/profile/ProfilePage.tsx`. Show action and reason; route resume to the owned attempt and start/review to lesson detail. Fetch on profile entry/re-entry and after acknowledged goal changes while mounted. If a target is stale, show the unavailable state and fetch on return to profile. Preserve retry, empty state and normal editing.

## Phase 12 — Extension integration and delivery

- [ ] T044 Run all extension fixtures in `src/specs/006-fg05-progress-exp/quickstart.md` through the real API and learner UI; record results in `docs/test/fg05-progress-manual-tests.md`. Verify owner isolation, replay/concurrency, re-login, error recovery, keyboard focus, labelled meters, desktop browsers and 1024 px layout. Record workload and latency for a representative recommendation read; distinguish measured results from proposed targets.
- [ ] T045 Run `go vet ./...`, `go build ./...` and `go test -race -count=1 ./...` from `src/` with disposable `TEST_DATABASE_URL`; from the root run `npm --prefix src/client test` and `npm --prefix src/client run build`. Use `.github/PULL_REQUEST_TEMPLATE.md` for results, rule-to-test mapping, AI disclosure, Jira and independent review into `staging`. Update course test documentation/exports and record staging smoke results before release.

Local checks and the Chromium walkthrough are recorded in [the FG05 test report](../../../docs/test/fg05-progress-manual-tests.md). T044 still needs full desktop browser coverage. T045 still needs independent review, the course Figma reference and staging verification.

### Extension dependencies and incremental delivery

`T025 → T026 → {US4, US5, US6} → T044 → T045`. Priorities above follow the order of the three extension outcomes in [spec.md](spec.md). Each story can use persisted fixtures or contract mocks without waiting for another story's UI.

| Story | Parallel example after T026 | Integration order |
| --- | --- | --- |
| US4 | T027, T028 and T029 touch distinct tests. | After their tests, T030 and T031 touch separate layers; T032 consumes the receipt. Demo the question-to-reward loop first. |
| US5 | T033 and T034 exercise Go and React separately. | T035 supplies the contract used by T036. Demo the profile with seeded awards/results. |
| US6 | T037, T038 and T039 cover ranking, store and consumers in separate files. | T040 and T041 supply T042; T043 integrates the response. Demo against the fixed ordering fixture. |

Serialize edits to `src/server/cmd/api/main.go` (T031/T042), `progress.go` (T035/T042) and `ProfilePage.tsx` (T036/T043) if multiple stories are in flight. The smallest new demo is T025–T032; all three extension stories and Phase 12 are required for full acceptance.

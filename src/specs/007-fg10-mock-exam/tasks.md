# Tasks: FG10 Timed Mock Test

**Workstreams**: T10 Backend · U07 Frontend  
**Scope**: UC-MCK-01 and UC-MCK-02 (`SCR-MCK-01`–`SCR-MCK-05`).  
**Constraint**: No new migrations and no edits under `src/database/migrations/`. Add companion unit tests with business-rule changes. `[P]` marks work that can proceed in parallel after its prerequisites.

## Phase 1 — Contract and fixtures

- [x] F01 Freeze the mock HTTP contract, including the owner-only session read, one active mock per learner, exact deadline cutoff, zero answer-write grace, unanswered-warning conflict, estimate statuses and safe active/result DTOs. Reconcile the earlier per-Part storage wording: return Part accuracy from finalized item outcomes and pinned coverage with no new DB fields.
- [x] F02 [P] Prepare deterministic published 200-item and partial mock fixtures plus draft/archived/non-mock controls, two learner identities, static explanations and approved/missing conversion fixtures. Confirm the published manifest and persisted attempt result support pinned item/answer/explanation and Part mapping. Use tests/fixtures, not migration changes.
- [ ] F03 [P] Identify the actual Birdie request/action boundary and shared content paths that can serve mock items; record server guard and provider-spy test points. Do not treat the absence of a visible Birdie registration in `main.go` as an authorization check.

## Phase 2 — UC-MCK-01 Take Mock Test (P1)

### T10 Backend

- [x] T10-01 Implement published-only form lookup and `GET /api/v1/mock-exams` in `src/server/modules/lessons/attempts/`. Return scope, Parts, count, duration, and optional owner-scoped resume reference; unit-test invalid, full, partial and non-mock forms.
- [x] T10-02 Implement transactional `POST /api/v1/mock-exams/{formId}/attempts` and `GET /api/v1/mock-exams/attempts/{attemptId}`. Use the prepared-start handler conventions, serialize per learner, create the `test` attempt/detail pair, persist the policy snapshot and deadline, and resume without resetting time. Use an allowlisted active DTO (safe questions, server time, confirmed answers, resume position; no keys, static explanations or grade). Verify archive/resume and other-form conflict behavior.
- [x] T10-03 Implement `PATCH /api/v1/mock-exams/attempts/{attemptId}/answers` with owner, state, item and option validation. Persist editable responses and resume position before cutoff; at or beyond deadline ignore incoming changes and use the expiry finalizer. Test exact boundary and stale/invalid writes.
- [ ] T10-04 Implement `POST /api/v1/mock-exams/attempts/{attemptId}/submit` and the shared transactional finalizer. Recheck the saved unanswered set for manual confirmation, serialize finalization, grade server-side once with the pinned key, and atomically commit `submitted`, `attempt_results` and `assessment_score_summaries`. Test repeated/racing requests and failure rollback. Complete score mapping in T10-08 before integration sign-off.
- [x] T10-05 Wire the routes in the authenticated Chi `/api/v1` group in `src/server/cmd/api/main.go`. Run a cancellable server expiry worker with startup catch-up, bounded batches and the same idempotent finalizer; integration-test offline expiry and concurrent worker/request finalization.
- [ ] T10-06 Apply server-side Birdie gating from F03 while an owned mock is active, regardless of requesting tab or screen. Audit alternate attempt/content/cache paths for disclosure or bypass. Verify direct requests produce zero provider calls and no protected fields appear before submission.

### U07 Frontend

- [x] U07-01 [P] Create typed API integration and lobby in `src/client/features/mockexam/`. Add learner routes in `src/client/app.tsx` and a learner shell navigation link. Implement `SCR-MCK-01` loading/error/empty states, full or partial labels and coverage/count/limit, and Start/Resume.
- [x] U07-02 [P] Build `SCR-MCK-02` outside the shell, using safe question/resource rendering patterns from `AttemptStudy.tsx`. Add server-synchronized countdown, keyboard-accessible question grid, confirmed-answer progress, editable answers, session reload on refresh/reconnect, and pending/failed-save feedback. Hide Birdie, Save Word and reward popups. At zero disable input, trigger expiry submission and reconcile from server status even after a lost response.
- [x] U07-03 Build `SCR-MCK-03` with saved unanswered numbers, accessible focus management and Return/Confirm actions. Reconcile pending changes or clearly identify unsaved answers; show updated numbers on conflict. Keep the clock running and let auto-submit supersede the modal.
- [ ] U07-04 [P] Add companion Vitest tests for lobby metadata and routing, fake-timer countdown and auto-submit, navigator/progress, restored answers, unsaved/reconnect states, distraction suppression, unanswered numbers and expiry while confirmation is open.

## Phase 3 — UC-MCK-02 Review Mock Test Result (P2)

### T10 Backend

- [x] T10-07 Implement `GET /api/v1/mock-exams/attempts/{attemptId}/result`: owner-only, explicit `409` until `submitted`, non-owner/missing `404`. Assemble a read-only result from pinned items, finalized outcomes and score summary. Return covered-Part correct/incorrect/unanswered/total and accuracy, and stored explanations; no second grade or AI invocation.
- [x] T10-08 Wire the `grading.EstimatePracticeScore` policy adapter into T10-04. Store only complete approved Listening/Reading/total estimates, otherwise persist `unavailable` and null scaled values. Disable short-sample extrapolation and validate score ranges, sum and full-mock qualification. Add Go unit coverage for valid, missing, invalid and partial conversion and Part accuracy including blank submissions.
- [x] T10-09 Extend the Birdie guard to the explicit review action: owned submitted attempt, valid item, no current active mock, minimal data to provider. Test authorization failures, zero implicit calls, and one explicit permitted call with a provider spy.
- [ ] T10-10 Finish PostgreSQL integration tests through the protected router: published filtering, ownership on every attempt operation, refresh/resume, pre-submit anti-leak and result denial, idempotency, offline/exact expiry, estimate persistence and fallback, per-Part output, static explanations and Birdie gating. Run focused Go unit and DB integration suites.

### U07 Frontend

- [x] U07-05 [P] Build `SCR-MCK-04` and `SCR-MCK-05` in `src/client/features/mockexam/`: render raw totals, covered-Part accuracy and L&R/total under **Internal Practice Estimate** or unavailable. Add All/Mistakes/Unanswered filters and empty states, learner response, correct answer and DB-backed explanation. Only explicit post-submit **Ask Birdie AI to Explain** may invoke AI; display a blocked/unavailable state without losing static review.
- [x] U07-06 [P] Apply existing style vocabulary across all mock screens: `#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, and 10px cut corners. Verify responsive layout, visible focus, progress semantics and non-disruptive countdown announcements.
- [x] U07-07 Add companion Vitest tests for available/unavailable score display, Mistakes excluding unanswered, Unanswered excluding attempted items, no automatic Birdie calls, explicit permitted Birdie action and graceful denial. Run the focused Vitest suite and frontend type checks.

## Phase 4 — Sign-off

- [ ] V01 Exercise the joined flow: lobby → save → refresh/reconnect → manual or disconnected expiry → result → filtered review; separately verify regular lessons and onboarding Placement remain unchanged.
- [ ] V02 Confirm migration directory is unchanged, every business-rule change has a companion unit test, and unresolved Birdie or spec-contract dependencies are closed before release.

**Dependencies and parallel work**: F01 precedes API and UI implementation; F02 and F03 can proceed independently. Backend and frontend can work in parallel against the agreed contract and fixtures. T10-02 precedes T10-03–05; T10-04 and T10-08 ship together. T10-07 needs finalized data and score mapping; U07-05 can initially use submitted fixtures. T10-06 and T10-09 depend on F03; provider-backed Birdie is not complete until the server guard is verified. Run sign-off after both workstreams pass.

## Implementation Status

- The timer, grading and review paths are implemented; Go unit tests and the client type check, Vitest suite and production build pass. The PostgreSQL lifecycle test is present but requires `TEST_DATABASE_URL` to run. Leave database-dependent verification and the joined browser acceptance flow open.
- The guarded Birdie hook is covered with an injected provider spy, including denial while a mock is active. No production provider is configured; the learner sees an unavailable message and retains static review. Do not mark live Birdie integration or release sign-off complete.
- Migration files are unchanged.

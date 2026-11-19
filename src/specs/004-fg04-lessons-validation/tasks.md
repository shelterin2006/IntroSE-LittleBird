# Tasks: FG04 Lessons, Questions, and Answer Validation

**Input:** `spec.md`, `plan.md`, `data-model.md`, `contracts/http.md`, `research.md`, `quickstart.md`, and `.specify/memory/constitution.md`.
**Date:** 2026-11-16. **Status:** Proposed implementation backlog; no implementation or approval claimed.
**Requested order:** Backend business logic and HTTP contracts without a database, then database integration and data loading, then learner UI. Tests are required by the feature and Constitution; test-first sequencing is not mandatory.

## Review Findings and Planning Assumptions

**Revised:** 2026-11-16. This backlog follows FR-001-FR-036 and SC-001-SC-009 in the revised spec. Existing T001-T050 IDs and backend/database/UI milestones are retained; T051-T054 split local/test identity switching from real FG01 integration, and T055-T057 cover FR-031 practice-score estimation. Appended IDs execute in the phases where they are placed, not numeric order. No task is completed by this documentation update.

| ID | Review item | Resolution / remaining work |
| --- | --- | --- |
| R1 | Question-format versus answer-type confusion | Corrected: every TOEIC format uses SINGLE_CHOICE; completion/insertion uses predefined options. Multiple-select/free text excluded. Format support is all Parts, not just flat generic questions. |
| R2 | Database previously blocked logic development | Keep interfaces/fixtures/memory service tests first. SQL constraints, restart recovery and locking remain later acceptance gates. |
| R3 | Flat DTO/model cannot represent groups/resources or spoken-text protection | Revised FG04 model/contracts propose versioned manifests, groups, conditional projections and richer results; final schema/bounds/serializer validation remain T002. |
| R4 | Cross-feature ownership/integration | FG02 must review publication/groups/resource versions/rights; FG03 must review grouping/playback/skillResults and atomic placement. No upstream spec is silently amended. |
| R5 | Evidence and content quantities | Six-question FG03 baseline is separate from ten-group/22-question FG04 format/speaker fixtures plus variants. Jira, human content/technical review and actual tests remain pending. |

Reuse shared application scaffolding if introduced by others. Versions come from repository-root `requirements.txt`; do not invent database/driver pins. Resource/version data, keys and transcripts remain server-only unless the visibility matrix permits their release.

## Paths, Boundaries, and Completion Rules

All task paths are relative to the current `src/` workspace unless prefixed `../`. Thus `server/` means repository `src/server/`, not `src/src/server/`. Proposed layout follows plan.md and must be reconciled in T001.

- Keep grading pure and storage-independent. Application services depend on content, identity and transaction interfaces; PostgreSQL adapters implement those interfaces later.
- A transaction callback must expose all repositories needed for one start/save/submit operation. A collection of unrelated CRUD interfaces cannot guarantee atomic submission. FG02 start/archive operations must share the same physical database transaction and lock protocol.
- The memory adapter is for tests and explicit local development only: copy-on-write transaction rollback, serialized mutations and defensive copies. It may use one coarse lock. It loses data on process restart and cannot prove PostgreSQL locking, constraints or durability. Reload acceptance in this stage means another HTTP request against the same running process.
- Before FG01 is available, use the explicit local/test identity adapter in T051-T053: `switchTestIdentity(persona)` selects a fixed `learnerA`, `learnerB` or `admin` principal, rather than implementing login. Keep the same server-side role/ownership guards. Do not accept arbitrary user IDs/roles from ordinary request bodies. Real identity and CSRF enforcement remain the separate FG01 integration stage T039-T040/T054.
- Story phases below recur by delivery stage so all backend logic can precede all database work. A backend checkpoint is not full user-story or feature completion.
- `[P]` permits concurrent work only after stated dependencies complete. Tasks without `[P]` follow listed order within their phase. Checkboxes record implementation progress, not the Constitution's final Jira Done status.

## Phase 1: Setup and Contract Decisions — No Database

- [X] T001 Resolve R1-R5 and record Jira, all-Part SINGLE_CHOICE scope, shared layout, FG02 group/resource/rights/retention contract and FG03 diagnostic grouping/playback/placement decisions in `specs/004-fg04-lessons-validation/research.md` and `specs/004-fg04-lessons-validation/plan.md`; approvals remain pending until actually reviewed.
- [X] T002 Finalize grouped learner DTOs, active/submitted resource access, exact Part-specific options, nullable breakdowns, error semantics, text/media bounds and stored result schema in `specs/004-fg04-lessons-validation/contracts/http.md`, `contracts/fg04.openapi.yaml` and `contracts/fg04-result.schema.json`; enumerate examples/unknown-field rejection and avoid a conflicting duplicate FG03 skillResults.
- [X] T003 Initialize or reuse `server/go.mod` and `server/cmd/api/main.go` using `go 1.27` and `toolchain go1.27.3` from `../requirements.txt`; use Go standard-library routing/JSON/testing for the initial slice unless the reviewed shared scaffold chooses otherwise; establish build/test/format commands without any PostgreSQL startup dependency.
- [X] T004 Define local memory-adapter startup, test identities, backend commands and explicit process-restart data-loss limitations in `specs/004-fg04-lessons-validation/quickstart.md`; add only necessary non-secret configuration placeholders to `.env.example` and require real auth for a deployed service.

## Phase 2: Foundational Backend Interfaces and Test Data — No Database

- [X] T005 Define storage-independent groups/resources/classifications and attempt manifests in `server/modules/lessons/attempts/model.go`, plus structural validators in `server/modules/lessons/content/validate.go`: nine supported formats, SINGLE_CHOICE, the canonical Lv1-Lv10 Question Level taxonomy with contiguous cumulative EXP thresholds 0-199 through 7,500+, required topic/tags/rights/review records; exactly 3 A-C choices for Part 2 and 4 A-D otherwise; distinct nonempty choices, one same-question/version key, complete groups/declared subsets, versioned resources and valid blank/insertion mappings. Lv10 retains the 650 full-mock target metadata; EXP awarding/persistence and FG10 mock implementation remain separately owned. Human quality review stays FG02-owned.
- [X] T006 Define transaction-scoped attempt/content/resource/result interfaces in `server/modules/lessons/attempts/ports.go` and `server/modules/lessons/delivery/ports.go` for atomic manifest start, save/submit, retained original versions, privileged key/transcript access, owner guards, resource availability, deterministic lock order and FG03 persistence within the same transaction.
- [X] T007 [P] After T005-T006, define diagnostic grouping/playback and pure placement seams in `server/modules/lessons/attempts/diagnostic.go`; require both skills, approved policy and resource-complete groups/declared subsets; reject missing diagnostic extension without partial finalization; preserve FG03 threshold ownership.
- [X] T008 [P] After T005-T006, create server-only original/licensed fixtures in `server/modules/lessons/testsupport/fixtures.go`: separate FG03 two-lesson/six-question baseline and FG04 ten-group/22-question set covering nine formats/both Part 3 speaker counts, Part 3/4 graphics, Part 6 word/phrase/sentence choices and Part 7 insertion/cross-passage subsets. Add document/skill-tag variants and invalid counts/keys/groups/resources/markers/rights/review cases; never ship keys/transcripts in frontend assets.
- [X] T009 After T007–T008, implement a development/test memory adapter in `server/modules/lessons/testsupport/memory.go` with atomic callbacks, rollback on error, serialized save/submit, stable ordering, immutable snapshots and injected IDs/clock; keep its construction out of production startup wiring.
- [X] T010 Add adapter rollback/isolation tests in `server/modules/lessons/testsupport/memory_test.go` and table-driven structural validation tests in `server/modules/lessons/content/validate_test.go` for every format and negative fixture, protected spoken choice uniqueness, required resource readiness and explicit standard/subset distinction; keep reusable adapter behavior scenarios for PostgreSQL.

### Before FG01 — Local/Test User and Admin Switching

These appended IDs execute in Phase 2 after T006 and before guarded handler tests. FG01 unavailability does not block this stage; fake identity does not count as real authentication acceptance.

- [X] T051 Define `switchTestIdentity(persona)` in `server/modules/lessons/testsupport/identity.go`, returning a fixed trusted `{userId,role}` principal for `learnerA`, `learnerB` or `admin`; reject unknown personas. Provide request-scoped middleware injection so parallel tests/local clients cannot change each other's identity through global mutable state. The user/admin switch changes the active fixture account, not the stored role of a real account. Keep FG04 learner-only route rules: selecting admin demonstrates 403, not implicit learner access or new FG02 admin endpoints.
- [X] T052 Wire the adapter into a separate local/test harness in `server/cmd/fg04dev/main.go`; allow a local-only persona selector restricted to the fixed fixture allowlist and default to no identity until explicitly selected. Bind the harness to loopback and exclude it from deployed startup/build artifacts; production `server/cmd/api/main.go` must not read the selector. Document curl/test examples for switching learner/admin and the absence of real login/CSRF evidence in `specs/004-fg04-lessons-validation/quickstart.md`; any SQL-backed local run uses approved seeded fixture users, never arbitrary FK values. Add only non-secret configuration placeholders if needed.
- [X] T053 Test `switchTestIdentity` and its middleware in `server/modules/lessons/testsupport/identity_test.go`, then exercise guarded handlers: no principal gives 401, admin gives 403 on learner-only routes, learnerA can save/submit its own attempt, learnerB gets 404 on that private attempt, unknown persona is rejected, and concurrent requests remain isolated. Verify the deployed entrypoint has no test-selector support. Reuse these personas in T014/T019/T025; document that FG01 integration remains pending.

**Checkpoint:** Services and handlers can be exercised with deterministic trusted fixtures and no database or real FG01/FG02 service.

## Phase 3: US1 — Published Lesson Backend (P1), No Database

**Goal:** Browse and read learner-safe published material. **Independent check:** HTTP tests list/open the fixture lessons, filter by part, exclude drafts/archives and inspect complete payloads for private fields.

- [X] T011 [US1] Implement published-only list/detail in `server/modules/lessons/delivery/service.go` and group/resource public projection in `server/modules/lessons/delivery/projection.go`: Part 1-7 validation, page 1/pageSize 20/max 100, createdAt/id ordering, ordered groups/resources/markers and Part 1/2 id-label-only choices; omit spoken prompt/options, keys/transcripts/explanations/evidence from all active nested descriptors.
- [X] T012 [US1] Implement GET `/api/v1/lessons` and `/api/v1/lessons/{id}` in `server/modules/lessons/delivery/http.go` with learner identity guard, documented envelopes, list metadata, 422 invalid filters and 404 unavailable details; depend on the content interface.
- [X] T013 [P] [US1] After T011-T012, test all-format delivery in `server/modules/lessons/delivery/service_test.go`: valid group/resource links/order, Part-specific counts, Part 1/2 label-only choices, blanks/insertion/structured passages, empty pages/invalid filters and refused invalid content.
- [X] T014 [P] [US1] After T011-T012, test actual serializers and scoped resource access in `server/modules/lessons/delivery/http_test.go`: auth/status/envelopes, active nested/cache/media-metadata disclosure matrix and no protected spoken text/transcripts/evidence in public or another active attempt responses.

## Phase 4: US2 — Start, Save and Resume Backend (P1), No Database

**Goal:** Start an immutable attempt and resume confirmed selections. **Independent check:** Start/save/read against the same running memory-backed service; foreign IDs and submitted writes leave state unchanged.

- [X] T015 [US2] Implement start/read in `server/modules/lessons/attempts/service.go`: validate supported published descriptors inside the transaction; preserve complete group membership or declared subsets and original question/option/resource/marker/order/key/review versions atomically; reject empty/broken/known-unavailable content and keep archived attempts resumable.
- [X] T016 [US2] Implement save in `server/modules/lessons/attempts/save.go`: verify owner before exposing details, require in_progress, validate immutable item and option/question membership, and upsert one selection per item using the same transaction boundary as submission; reject protected input fields at the HTTP boundary.
- [X] T017 [US2] Implement POST `/lessons/{id}/attempts`, GET `/attempts/{id}` and PUT `/attempts/{id}/answers/{questionId}` under `/api/v1` in `server/modules/lessons/attempts/http.go`; strict JSON decoding accepts only selectedOptionId for save and empty start bodies, with 201/200 and documented errors.
- [X] T018 [P] [US2] After T015-T017, test original manifest/version retention in `server/modules/lessons/attempts/service_test.go`: group assembly, Part 6 independent blanks, repeated starts, all-format save/reload, replacement/archival and foreign owner/question/option; failures leave all membership/answers unchanged.
- [X] T019 [P] [US2] After T015–T017, add handler contract tests in `server/modules/lessons/attempts/http_test.go` for 401/403/404/409/400/422, rejected client grades/keys/extra fields, no foreign-ID disclosure, failed-save reporting and safe retry.

## Phase 5: US3 — Grading, Submission and Feedback Backend (P1), No Database

**Goal:** Grade authoritative saved selections and return one stable result. **Independent check:** Deterministic grader and service tests cover correct/incorrect/unanswered, repeats, rollback and diagnostic extension failures. Database race safety remains pending.

**FR-031 addition:** Execute T055-T056 after T020-T021 and before finalizing T022-T025. These are part of the no-database backend milestone; they require reviewed estimation configuration, not a running FG01 service.

- [X] T055 [US3] Finalize FR-031 estimated-practice-score DTOs and immutable storage shape in `contracts/http.md`, `data-model.md`, the OpenAPI/result schemas and related plan/quickstart within this feature directory. Implement a pure form-specific lookup estimator in `server/modules/lessons/grading/estimate.go`: correct counts, approved short-sample extrapolation with explicit coverage/minimum-sample policy, separate Listening/Reading tables with 101 monotonic 5–495 entries in steps of five, matching form/version, total only when both skills are available, and explicit unavailable reasons. Keep official-score conversion excluded; source/review of actual tables remains required, with synthetic test tables labelled as such. Never infer a scaled score from one question.
- [X] T056 [US3] Add `server/modules/lessons/grading/estimate_test.go` for raw 0/100 boundaries, unanswered denominators, half-up extrapolation, approved/unapproved sample coverage, single-question refusal, malformed/missing/wrong-form tables, missing skill/total omission and unchanged FG03 placement. Extend T022-T025/T036/T038 to store estimate/status and provenance with the final result, return identical snapshots after table/policy changes, reject client-supplied estimates and permit ordinary submission when estimation is unavailable.

- [X] T020 [US3] Implement pure grading/aggregation in `server/modules/lessons/grading/grade.go`: exactly one per-question outcome for all nine formats, no group scoring/negative marking, reject corrupt membership/keys/options; unanswered null selection/isCorrect=false; correct + incorrect answered + unanswered = total overall/per skill/Part; absent categories not_assessed with accuracy=null; accuracy=correct x 100/total and display at most 2 decimals while preserving exact ratios.
- [X] T021 [US3] Test all formats and all-correct/all-incorrect/mixed/unanswered inputs in `server/modules/lessons/grading/grade_test.go`; verify exact counts, outcome exclusivity, category reconciliation/not-assessed, rounding boundaries, corrupt inputs and lesson/diagnostic parity using identical versions/selections.
- [X] T022 [US3] Implement submission in `server/modules/lessons/attempts/submit.go`: inside one transaction lock/check owner/state, return an existing complete snapshot on replay, load authoritative saved answers/keys, grade, derive optional required diagnostic extension, persist results/counts/timestamps/submitted state together, and roll back everything on any failure.
- [X] T023 [US3] Implement empty-body POST submit in `server/modules/lessons/attempts/submit_http.go` and owner/version/state-scoped GET resource delivery in `server/modules/lessons/attempts/resource_http.go`; return original complete result on replay and release original transcripts/spoken choices/explanations/evidence only after submission, never via public metadata/cache/unguarded resource redirect.
- [X] T024 [P] [US3] After T020–T023, add service concurrency/failure tests in `server/modules/lessons/attempts/submit_test.go`: repeated/concurrent submit, save-before/after submit, post-submit rejection, failed result/placement writes, stored snapshot after scoring-rule changes and archive/start ordering; use controlled synchronization, not timing sleeps.
- [X] T025 [P] [US3] After T020-T023, test all-format result/resource serialization in `server/modules/lessons/attempts/submit_http_test.go`: exact breakdowns/ordered feedback, original owner-only transcripts/Part 1/2 spoken review text/Reading evidence, active resource denial, extra-field rejection, cross-owner/cache separation and identical replayed full results.

**Backend checkpoint:** T001–T025 plus T051–T053/T055–T056 are the first implementation batch; real FG01 integration remains a separate later gate. Run Go build/tests and race checks using the approved toolchain; demonstrate browse → start → save → read → submit → read in memory. This establishes backend behavior, not persisted restart recovery, SQL atomicity or production acceptance. US1 backend is the earliest demo; US1–US3 backend form the useful logic milestone.

## Phase 6: Database Foundation — After Backend Logic

**Entry:** Backend checkpoint complete; shared database decisions reviewed. Database setup/migrations and loading lesson data are separate deliverables.

- [X] T026 Record reviewed PostgreSQL version, driver/migration runner, ownership/order of FG01/FG02/FG03 migrations, local disposable database commands and common transaction/lock protocol in `specs/004-fg04-lessons-validation/research.md`; add approved driver dependencies to `server/go.mod`/`server/go.sum` only here.
- [X] T027 Add disposable local database configuration in `database/compose.yaml` and connection placeholders in `.env.example`; document migrate/reset/test commands and safeguards in `specs/004-fg04-lessons-validation/quickstart.md`, with isolated test databases and no destructive reset of shared environments.
- [X] T028 Create shared attempt migrations in `database/migrations/` after reviewed upstream schemas: UUID/UTC, exactly-one-target check, immutable original group/item/resource version manifests, unique membership/order, UNIQUE attempt + question answer, version-aware option/membership constraints, UNIQUE attempt FK result, reconciled counts/state, schema-validated immutable feedback and user/start index; reference FG02 content and coordinate FG03-owned placement rather than duplicating their tables.
- [X] T029 Add migration/constraint tests in `server/modules/lessons/persistence/postgres/schema_test.go` for clean database installation, invalid targets, duplicate membership/positions/answers/results, foreign option rejection and referenced-content deletion protection; verify agreed rollback/recovery procedure on disposable data.

## Phase 7: US1 — PostgreSQL Lesson Delivery and Lesson Seed

**Independent check:** Apply shared content schema, load fixtures, list/open both published lessons through the unchanged delivery service; public JSON remains key-free.

- [X] T030 [US1] Integrate FG02 approved grouped content/resource reader in `server/modules/lessons/delivery/content_adapter.go`; preserve immutable versions, protected spoken text/transcripts/keys/evidence, exact Part constraints, active projections, stable order and versioned scoped resource delivery without duplicating content ownership.
- [X] T031 [US1] Add explicit idempotent dev/test seed in `database/seeds/fg04_lessons.sql` through approved FG02 provisioning: keep FG03 baseline distinct, load reviewed ten-group/22-question format/speaker fixtures plus variants with licensed/original media and rights/review records, valid groups/blanks/insertion and retained version references; refuse production before writes and preserve unrelated learner data. Implemented as the safer environment-gated `server/cmd/seedfg04` runner so JSON manifests and normalized FG02 rows are written atomically.
- [X] T032 [US1] Test SQL content/seed in `server/modules/lessons/delivery/content_adapter_test.go`: rerun without duplicates, no production writes, all nine formats/group links/media/markers, retained versions, valid publication and nested/resource metadata disclosure protection; record actual human content/rights review separately.

## Phase 8: US2 — PostgreSQL Start, Save and Resume

**Independent check:** Start/save via SQL-backed service, restart it, then reload the same version and selections as the owner.

- [X] T033 [US2] Implement the shared SQL transaction adapter in `server/modules/lessons/persistence/postgres/store.go` and attempt start/read in `server/modules/lessons/persistence/postgres/attempts.go`; use parameterized queries, lock content availability in deterministic order inside the same transaction and create all membership atomically; support FG03 descriptors through the reviewed schema.
- [X] T034 [US2] Implement SQL answer upsert in `server/modules/lessons/persistence/postgres/answers.go`: lock the attempt row, enforce owner/in_progress and membership, then upsert one answer; map known constraints to domain errors and keep unexpected database details private.
- [X] T035 [US2] Add real independent-connection integration cases in `server/modules/lessons/persistence/postgres/attempts_test.go` for start/archive races, rollback/no partial groups/resources, ownership, distinct Part 6 saves, replacement/archival history and exact selections/order/resources after service close/reopen; reuse T010 adapter behavior cases.

## Phase 9: US3 — PostgreSQL Finalization and Real Module Integration

**Independent check:** Real concurrent requests yield one durable result; any result/placement failure leaves the whole attempt unsubmitted and retryable.

- [X] T036 [US3] Implement atomic complete versioned feedback/breakdown/review manifest and FR-031 estimate/status/provenance writes and reads in `server/modules/lessons/persistence/postgres/results.go`; save and submit share attempt-row lock; persist base/FG03 placement/counts/state together and return original result/resources/estimate on replay without recomputation.
- [X] T037 [US3] Connect the FG03 implementation through `server/modules/lessons/attempts/diagnostic_adapter.go`; pass exact counts/immutable skill membership and persist placement with the reviewed FG03 repository on the existing transaction; if FG03 is unavailable keep this integration explicitly pending and reject diagnostic submission without partial finalization. The `foundation-v1` adapter validates exact immutable per-skill membership, uses integer threshold comparisons, and is persisted atomically with the base result.
- [X] T038 [US3] Add real PostgreSQL concurrency/rollback tests in `server/modules/lessons/persistence/postgres/results_test.go` using multiple connections and controlled barriers: simultaneous submissions, save/submit race, injected result/placement failures, retry, process restart, changed scoring rules and changed estimate table/policy configuration; assert one complete result with identical grade/estimate snapshots and no post-submit writes.
- [X] T039 [US3] Wire production adapters and real FG01 identity/CSRF guards in `server/cmd/api/main.go`; ensure deployed startup cannot select test identities or memory storage and all delivery/attempt routes require the approved learner session.
- [X] T040 [US3] Add real FG01/FG02/FG03 SQL-backed journeys in `server/modules/lessons/attempts/journey_test.go` for every format and diagnostic parity: start/save/reload/submit/review, mode playback contract, CSRF/ownership, active/submitted disclosure/resource/cache matrix, original media after archival and restart recovery; missing upstreams remain blockers, not passing stubs. Evidence is split across the all-format PostgreSQL journey, atomic diagnostic placement test, production-router FG01 session matrix, and disclosure/resource HTTP tests; all ran against the disposable PostgreSQL 18 database.

### After FG01 — Replace Fixture Identity with Real Authentication

- [X] T054 After FG01 is available, complete T039-T040 with its verified-principal middleware and actual session/CSRF behavior; rerun the learnerA/learnerB/admin access matrix using real fixture accounts and add expired/revoked-session and disabled-account cases. Confirm request bodies/headers cannot switch deployed identities or roles. Preserve `switchTestIdentity` only in isolated test/local wiring; mark authentication integration complete only with real FG01 evidence. T051-T053 allow backend development before this gate but cannot satisfy it. `server/cmd/api/main_test.go` exercises this matrix through the production route composition and real database sessions.

**Database checkpoint:** Confirmed saves and finalized feedback survive service restart. Real database constraints, atomicity and races are verified. Seed loading is complete only when valid content and audio references are usable. UI acceptance is still pending.

## Phase 10: US1 — Learner Lesson UI

**Independent check:** Browse both lessons, filter by part, use keyboard choices and play/retry Listening audio.

- [X] T041 [US1] Reuse the reviewed React/Vite/TypeScript strict frontend in `client/package.json` and `client/tsconfig.json` with lockfile and repository-root baseline versions; use the established design and tokens already implemented in `client/` (the project does not use Figma), and record the frontend/router/query/test dependency choices in `specs/004-fg04-lessons-validation/plan.md`.
- [X] T042 [US1] Implement grouped format renderers in `client/features/lessons/LessonList.tsx`, `client/features/lessons/LessonStudy.tsx`, `client/features/lessons/Question.tsx` and `client/features/lessons/QuestionGroup.tsx`: Part 1 photo/audio labels, Part 2 audio labels, Parts 3/4 shared audio/graphics, Part 5 blank, Part 6 independent mapped blanks, Part 7 ordered multi-documents/insertion; navigation/status, play/pause/resume/replay under mode policy, resource loading/error/retry, keyboard/focus, 24px question text and 4.5:1 contrast. `AudioPlayer.tsx` consumes the protected resource API's URL so database/storage-backed audio can be attached without changing the UI.
- [X] T043 [US1] Add format UI tests in `client/features/lessons/LessonStudy.test.tsx` for all format renderers, graphic/audio retry, shared resources, passage/blank/insertion layout/order, keyboard playback/navigation, answered/unanswered indicators and no pre-submit spoken text/transcripts/evidence; verify stricter approved diagnostic playback is preserved.

## Phase 11: US2 — Save/Resume UI

**Independent check:** Confirm a save, reload and recover it; interrupt a save and verify no false saved confirmation.

- [X] T044 [US2] Implement start/resume and per-question save state in `client/features/lessons/useAttempt.ts` and `client/features/lessons/AttemptStudy.tsx`; distinguish selected/saving/confirmed/failed states, prevent stale responses from overwriting newer choices, support safe retry and render owner-denied/submitted states.
- [X] T045 [US2] Add save/resume browser tests in `client/features/lessons/AttemptStudy.test.tsx` for reload, failed-save retry, out-of-order responses, foreign attempt denial and post-submit refusal; only acknowledge a save after the server confirms it.

## Phase 12: US3 — Submit/Feedback UI

**Independent check:** Submit correct/incorrect/unanswered selections; feedback remains identical after retry/reload and choices cannot be edited.

- [X] T046 [US3] Implement feedback in `client/features/lessons/AttemptFeedback.tsx` and connect `client/features/lessons/AttemptStudy.tsx`: coordinate pending saves, block post-submit edits, support uncertain-network read/replay; render original selected/correct answers/explanation/transcript/Reading evidence, overall/skill/Part mutually exclusive counts and absent not-assessed categories, without official-score claims.
- [X] T057 [US3] After T046 and T055-T056, display the stored FR-031 per-skill/combined estimate or unavailable reason in `client/features/lessons/AttemptFeedback.tsx`; show the reference-only label and short-sample disclosure, never a fixed TOEIC point value for one question. Extend T047-T048 with approved full/short assessments, missing-table/single-question/absent-skill cases and identical estimated results after retry/reload or configuration updates. Use synthetic conversion tables only as clearly labelled test fixtures.
- [ ] T047 [US3] Add E2E in `tests/e2e/lessons.spec.ts` for all nine formats and baseline diagnostic: resources, navigation, save/reload/retry, submit/replay, complete original feedback/skill-Part counts, Part 1/2 visibility, archive/replacement and no protected nested/browser-asset/cache/media metadata leaks; use reviewed original/licensed fixtures.

## Phase 13: Cross-Cutting Validation and Delivery Evidence

- [ ] T048 Map every FR-001-FR-036 and SC-001-SC-009 to actual commands/outcomes in `specs/004-fg04-lessons-validation/quickstart.md`; prepare `../docs/test/fg04-lessons-validation.md` procedures/evidence for all AC/EC cases, human content review, desktop/viewport/accessibility/audio-image-graphic retry, access/cache matrix, real SQL races/restart and agreed performance conditions; obtain authorized access for files outside writable workspace.
- [ ] T049 Update `specs/004-fg04-lessons-validation/plan.md`, `specs/004-fg04-lessons-validation/checklists/requirements.md` and this `tasks.md` to reflect actual decisions and evidence; prepare submission exports including `specs/004-fg04-lessons-validation/tasks.pdf` and an accurate contribution entry for `../AI-LOG.md`; obtain authorized access separately for files outside the writable source workspace.
- [ ] T050 Record task-linked independent review and tested staging commit/build in `specs/004-fg04-lessons-validation/quickstart.md`; coordinate full-stack deployment/migrations, seed policy, backup/restore and recovery evidence with DevOps before release; use task branches from staging, PRs into staging and reviewed promotion to main under the Constitution, without marking unresolved gates as passed.

## Dependencies and Suggested Execution Order

```mermaid
flowchart TD
    A[Setup T001-T004] --> B[Interfaces and fixtures T005-T010]
    B --> C[US1 backend T011-T014]
    C --> D[US2 backend T015-T019]
    D --> E[US3 backend T020-T025]
    E --> F[Database foundation T026-T029]
    F --> G[US1 content adapter and seed T030-T032]
    G --> H[US2 SQL persistence T033-T035]
    H --> I[US3 SQL finalization and integrations T036-T040]
    I --> J[US1 UI T041-T043]
    J --> K[US2 UI T044-T045]
    K --> L[US3 UI T046-T047]
    L --> M[Validation and delivery T048-T050]
```

Additional phase dependencies: T006 -> T051-T053 -> guarded backend tests; T020-T021 -> T055-T056 -> T022-T025; T039-T040 -> T054; T046 and T055-T056 -> T057.

This is the recommended single-developer order. T020–T021 can be implemented immediately after T005–T008 to prioritize pure grading; the submit service still depends on start/save behavior. Backend US2 uses US1 content descriptors; US3 uses saved answers and shares the grader with FG03. Tests use deterministic fixtures to exercise each service independently.

Database prerequisites are staged deliberately: T028 needs real shared target/content tables; T031 needs those tables and fixture identity references; T033 needs T030's content-lock contract; T036 needs the transaction adapter and FG03 persistence agreement. Missing PostgreSQL availability does not block T001–T025/T051–T053/T055–T056. Missing FG01 login/authorization implementation does not block the isolated local/test backend stage using T051–T053; real deployment/authentication acceptance still requires T039–T040/T054. Missing reviewed scope/interfaces/toolchain can block the affected logic tasks and must remain visible.

Parallel examples after prerequisite implementation is stable: US1 T013 and T014; US2 T018 and T019; US3 T024 and T025. Foundation T007 and T008 can proceed independently after T006. These are scheduling opportunities, not instructions to launch agents.

## Coverage and Implementation Strategy

| Requirement | Main tasks |
| --- | --- |
| FR-001 published delivery | T002, T011–T014, T030–T032, T041–T043 |
| FR-002 key/grade protection | T002, T012, T014, T017, T019, T023, T025, T039–T040, T047 |
| FR-003 immutable membership/saved reload | T005–T006, T015–T019, T028–T029, T033–T035, T044–T045 |
| FR-004 ownership/item/option checks | T016–T019, T028–T029, T034–T035, T039–T040 |
| FR-005 deterministic complete grading | T020–T021, T025, T038, T046–T047 |
| FR-006 atomic/repeat-safe submission | T006, T009–T010, T022–T025, T036–T040 |
| FR-007 counts/accuracy/explanations | T002, T020–T025, T036, T046–T047 |
| FR-008 shared diagnostic grading | T007, T015, T021–T022, T037–T040 |
| FR-009 archival preservation/start denial | T015, T018, T024, T033, T035, T040, T047 |
| FR-010 accessible failure/state UI | T042–T048 |
| SC-001 all-format learning journeys | T031–T032, T040, T047–T048 |
| SC-002 expected grading/parity | T020–T021, T037, T040 |
| SC-003 repeat/concurrency/finalization | T024, T038, T040, T047 |
| SC-004 disclosure/access matrix | T014, T019, T025, T040, T047–T048 |

Additional revised-spec coverage (existing FR-001-FR-010 rows above still apply):

| Requirement | Main tasks |
| --- | --- |
| FR-011 | T005, T008, T010, T013 |
| FR-012 | T002, T005, T019, T020, T042 |
| FR-013 | T005, T008, T010, T013, T029 |
| FR-014 | T008, T011, T014, T025, T042-T043, T047 |
| FR-015 | T008, T011, T014, T025, T042-T043, T047 |
| FR-016 | T008, T010, T030-T032, T042-T043, T047 |
| FR-017 | T008, T010, T030-T032, T042-T043, T047 |
| FR-018 | T008, T010, T042-T043, T047 |
| FR-019 | T005, T008, T018, T035, T042-T043, T047 |
| FR-020 | T005, T008, T010, T030-T032, T042-T043, T047 |
| FR-021 | T005-T006, T008, T011, T028, T030, T033 |
| FR-022 | T001-T002, T005, T008, T030-T032 |
| FR-023 | T001, T005, T010, T031-T032, T048 |
| FR-024 | T005, T010, T013, T015, T042-T043 |
| FR-025 | T042-T043, T047-T048 |
| FR-026 | T001, T007, T040, T043 |
| FR-027 | T018, T042-T045, T047 |
| FR-028 | T008, T011, T018, T042-T043, T047 |
| FR-029 | T002, T011, T014, T023, T025, T032, T040, T047 |
| FR-030 | T005-T006, T015, T018, T028, T033, T035-T036, T038 |
| FR-031 | T020-T021, T022-T025, T036-T038, T046-T048, T055-T057 |
| FR-032 | T020-T021, T025, T036, T046-T047 |
| FR-033 | T020-T021, T025, T036-T037, T046-T047 |
| FR-034 | T002, T023, T025, T036, T046-T047 |
| FR-035 | T005-T008, T010, T015, T018, T031, T033, T035 |
| FR-036 | T008, T010, T031-T032, T040, T043, T047-T048 |
| SC-005 | T005, T008, T010, T013, T031-T032, T043, T047 |
| SC-006 | T018, T028-T029, T035, T038, T040, T047 |
| SC-007 | T020-T021, T025, T037, T046-T047, T055-T057 |
| SC-008 | T042-T048 |
| SC-009 | T001, T005, T008, T010, T031-T032, T048 |

**Suggested first milestone:** T001–T025 plus T051–T053/T055–T056, backend-only with memory fixtures and local/test user/admin switching before FG01 is available. The earliest US1 demonstration is T001–T014 plus T051–T053; the useful learner backend loop requires all three stories. **Second milestone:** T026–T040 plus T054, durable database-backed backend including explicit data loading and real FG01 integration. **Third milestone:** T041–T050 plus T057, complete learner journey, estimated-score feedback and release evidence. These are FG04 increments, not the project's complete FG01–FG08 MVP.

**Counts:** 57 tasks: 21 shared/setup/foundation/delivery tasks, 10 US1 tasks, 10 US2 tasks, 16 US3 tasks. Eight tasks have `[P]` markers. All tasks remain unchecked because this document proposes work; no application tests or runtime acceptance have been executed during task generation.

**Documentation handoff:** A draft `tasks.pdf` accompanies this proposal. The shared AI log is at `../AI-LOG.md`, outside the writable workspace; no entry has been written there. T049 includes the contributor's log update and refreshed exports after implementation/review.

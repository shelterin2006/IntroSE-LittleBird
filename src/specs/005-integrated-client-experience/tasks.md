# Tasks: Integrated Client Experience and Persistent Learner Profile
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Input:** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), and [contracts/http.md](contracts/http.md)
**Tests:** Mandatory companion unit tests for all business logic plus integration/browser evidence for critical flows, per the Constitution.
**Status:** Proposed tasks; Jira assignment, owner, reviewer, and branch confirmation are pending.

## Task Format
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- `[P]` means safe to implement in parallel because it targets different files and has no incomplete dependency.
- `[USn]` maps the task to the user story in `spec.md`.
- Every implementation task names its production path and companion test path.
- Paths are relative to `src/` unless explicitly prefixed with repository `docs/`.

## Phase 1 - Review and Setup
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] T001 Create and assign Jira tasks for backend foundation, FG01 client, FG03 profile/diagnostic, FG02 admin, FG04 learner UI, character assets, E2E, and documentation; record one accountable owner and independent reviewer for each.
- [ ] T002 Confirm `feat/integrated-client-experience` starts from the latest `staging`, targets `staging`, and does not mix unrelated work; record the Jira link in the PR draft.
- [ ] T003 Review `specs/005-integrated-client-experience/{spec,plan,research,data-model,quickstart,tasks}.md`, `contracts/http.md`, and `checklists/requirements.md` with FG01-FG04 owners; record decisions instead of silently changing domain ownership.
- [ ] T004 [P] Inventory and approve prototype character keys, generated PNG/WebP files, alt text, dimensions, SHA-256, and provenance in `database/seeds/characters/manifest.json`; obtain human visual/rights review.
- [ ] T005 [P] Capture the current `client/` versus `frontend/` dependency, route, test, and feature differences in `specs/005-integrated-client-experience/research.md`; confirm `client/` as the one target SPA.
- [ ] T006 Add only required non-secret environment placeholders and comments to `.env.example`; include API/database/import paths without credentials and test configuration parsing in the owning Go packages.

**Checkpoint:** Contracts, character catalog, ownership, task assignments, and branch/review path are approved.

## Phase 2 - Shared Backend and Client Foundations
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [x] T007 Add reversible `database/migrations/0007_integrated_profile_characters.up.sql` and `.down.sql` for `character_assets`, `profiles.avatar_asset_id`, and optimistic profile version; add schema assertions covering character constraints and profile references in the shared database schema suite.
- [ ] T008 Define the reviewed legacy onboarding snapshot transition in migration comments and `server/modules/profile/migration_test.go`; never convert client-written counts into verified diagnostic results without a matching attempt.
- [x] T009 [P] Create character domain types and validation in `server/modules/characters/model.go` and `validation.go`, with normal/boundary/invalid companion cases in `validation_test.go` for MIME, decoded format, dimensions, byte size, key, alt text, provenance, and hash.
- [ ] T010 Implement immutable character persistence/catalog/image reads and active→retired transition in `server/modules/characters/service.go` and `repository.go`; cover idempotency, referenced-delete denial, retired selection, and transaction races in `service_test.go` and `postgres_integration_test.go`.
- [ ] T011 Implement the environment-restricted idempotent importer in `server/cmd/importcharacters/main.go`; test manifest mismatch, corrupt bytes, duplicate run, production refusal, rollback, and expected counts in `main_test.go`.
- [ ] T012 Wire character catalog/image handlers through FG01 learner authentication in `server/modules/characters/http.go` and `server/cmd/api/main.go`; cover guest/admin/learner, ETag/304, headers, missing/retired assets, and hostile origin behavior in `http_test.go` and `server/cmd/api/main_test.go`.
- [ ] T013 Implement owner-only profile patch and Profile Overview composition in `server/modules/profile/http.go`, `onboarding.go`, and a new `overview.go`; cover field validation, stale version, active/retired asset selection, null sections, latest diagnostic ordering, and two-owner isolation in companion unit and PostgreSQL integration tests.
- [x] T014 Remove `assessmentResult`, `currentLevel`, and `evaluatedBand` as accepted authority from the onboarding request DTO in `server/modules/profile/onboarding.go`; update `onboarding_test.go` and HTTP contract tests to reject forged/unknown score fields and persist goal fields only.
- [ ] T015 Implement owner-scoped attempt summaries/list filters in `server/modules/lessons/attempts/list.go`, persistence ports, and `persistence/postgres/store.go`; test projection disclosure, pagination/filter validation, deterministic order, and owner isolation in matching unit/HTTP/PostgreSQL tests.
- [ ] T016 Add reviewed FG03 current diagnostic lookup/start wiring in `server/modules/profile/diagnostic.go` or the approved FG03 module, reusing FG04 start/grading; test unavailable current definition, resume discovery, role denial, immutable membership, and atomic result extension.
- [ ] T017 [P] Extend `client/shared/api.ts` with typed 401 invalidation hooks, no-store expectations, and binary image handling boundaries without reading cookies; cover JSON/error/204/network/401 behavior in `client/shared/api.test.ts`.
- [ ] T018 Run migration apply/rollback and `go test ./...` against disposable PostgreSQL; record commands, environment, schema counts, and failures in `docs/test/fg01-fg04-client-integration.md` without secrets.

**Checkpoint:** Server contracts are authoritative and independently testable before the integrated UI exists.

## Phase 3 - User Story 1: FG01 Session-Aware Client (P1)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Goal:** Register/login/logout/session restoration and strict learner/admin routing in the single client.

**Independent Test:** Register, log in, reload, enter the server-selected workspace, deny the other role, log out, and confirm protected API/UI access ends.

- [x] T019 [P] [US1] Define auth DTOs and wrappers for register/login/me/logout in `client/features/auth/auth-api.ts`; test request paths, payloads, response mapping, and generic failures in `auth-api.test.ts`.
- [x] T020 [US1] Implement the auth reducer/provider boot state machine in `client/features/auth/auth-context.tsx`; test unresolved/anonymous/authenticating/authenticated/error/logout/401 transitions in `auth-context.test.tsx`.
- [ ] T021 [P] [US1] Implement accessible prototype-styled `LoginPage.tsx` and `RegisterPage.tsx` in `client/features/auth/`; test validation, pending, duplicate email, invalid credentials, rate limit, preserved input, and successful navigation in companion component tests.
- [ ] T022 [P] [US1] Implement `RequireAuth`, `RequireRole`, and safe return-location handling in `client/shared/route-guards.tsx`; test guest, learner, admin, unresolved identity, forged client location, and redirect-loop cases in `route-guards.test.tsx`.
- [ ] T023 [US1] Refactor `client/app.tsx` into public, learner, and administrator route groups using the auth provider and guards; update `client/app.test.tsx` for role-specific navigation and no protected-content flash.
- [ ] T024 [US1] Build the shared prototype shell/navigation/logout control in `client/features/shell/`; test role navigation, logout failure/success, accessible landmark/focus behavior, and unavailable-feature labels in companion tests.
- [ ] T025 [US1] Add production-router integration cases in `server/cmd/api/main_test.go` for register→login→me→protected route→logout, learner/admin route inversion, disabled/expired/revoked sessions, spoofed user/role fields, and cross-origin denial.
- [ ] T026 [US1] Add browser tests in `tests/e2e/auth.spec.ts` for registration, required explicit login, reload restoration, direct URL denial, logout, multi-tab stale session, and safe return routing; pin the approved E2E dependency in `client/package.json`/lockfile.
- [ ] T027 [US1] Verify auth pages and shell by keyboard and supported desktop browsers; record actual results and screenshots/references in `docs/test/fg01-fg04-client-integration.md`.

**Checkpoint:** User Story 1 works without FG03/FG04 UI and establishes trustworthy role navigation.

## Phase 4 - User Story 5: Persistent Character Assets (P2, prerequisite for full US2 visual journey)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Goal:** Import, serve, select, retire, cache, and retain approved prototype character images from PostgreSQL.

**Independent Test:** Import twice, verify one asset version/hash, select it, reload, receive the same bytes/ETag, retire it, and confirm historical rendering but no new selection.

- [ ] T028 [P] [US5] Export the approved `city.js` learner character variants to bounded PNG/WebP files under `database/seeds/characters/` using a reviewed deterministic script in `client/scripts/export-character-assets.*`; add a deterministic hash/output test.
- [ ] T029 [US5] Complete `database/seeds/characters/manifest.json` with key/version/name/alt/provenance/hash and test that every file and only every file is represented in `server/cmd/importcharacters/main_test.go`.
- [ ] T030 [P] [US5] Implement character catalog client/types in `client/features/profile/character-api.ts`; test metadata and image URL handling without base64/local copies in `character-api.test.ts`.
- [ ] T031 [US5] Implement accessible character selection in `client/features/profile/CharacterPicker.tsx`; test loading, empty, selected, retired/stale, image failure, alt text, keyboard selection, and failed-save rollback in `CharacterPicker.test.tsx`.
- [ ] T032 [US5] Add browser/PostgreSQL coverage in `tests/e2e/character-profile.spec.ts` for import, select, reload, ETag, retirement, historical read, corrupt/unsupported import, and another user's profile isolation.
- [ ] T033 [US5] Record asset approval, exact hashes, import counts, database size, cache headers, and restore result in `docs/test/fg01-fg04-client-integration.md`.

**Checkpoint:** Character data is genuinely database-backed and safe; no profile yet depends on prototype-only image keys.

## Phase 5 - User Story 2: FG03 Onboarding, Diagnostic, and Hero Profile (P1)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Goal:** Durable owner profile/goals/character plus authoritative diagnostic resume/result in prototype screens.

**Independent Test:** Save onboarding, start/resume/submit diagnostic, clear browser storage, and recover the same Hero profile and result from PostgreSQL.

- [ ] T034 [P] [US2] Move approved FG03 types/options from `frontend/src` into `client/features/onboarding/` and remove production mock-result/local-profile dependencies; test option and form rules in `onboarding-model.test.ts`.
- [ ] T035 [P] [US2] Implement profile/onboarding/diagnostic API wrappers in `client/features/{profile,onboarding,diagnostic}/*-api.ts`; cover contract paths, rejected score fields, null/in-progress/submitted result mapping, and errors in companion tests.
- [ ] T036 [US2] Rebuild prototype onboarding as `client/features/onboarding/OnboardingPage.tsx` using CharacterPicker and owner-editable goals only; test boundaries, optional exam date, pending/failure/retry, stale profile version, and accessible progress in `OnboardingPage.test.tsx`.
- [ ] T037 [US2] Implement diagnostic discovery and durable resume decision in `client/features/diagnostic/DiagnosticStartPage.tsx`; test no current diagnostic, resumable attempt, start-over confirmation, role/session failure, and no local grader in `DiagnosticStartPage.test.tsx`.
- [ ] T038 [US2] Adapt FG04 attempt components for diagnostic playback policy and `placement` presentation in `client/features/diagnostic/DiagnosticAttemptPage.tsx`; test Part 1/2 protected text, saved answer reload, exit/resume, pending save, submit, and resource failures.
- [ ] T039 [US2] Implement `client/features/profile/ProfilePage.tsx` from the prototype `hero` screen; test null goals/avatar/diagnostic, in-progress state, submitted exact counts, weak skills, scoring label/version, image fallback, and no false official score in `ProfilePage.test.tsx`.
- [ ] T040 [US2] Add a backend journey test covering onboarding goal save → diagnostic attempt → answers → submit → Profile Overview in `server/modules/profile/overview_integration_test.go`; assert the same attempt ID/counts/stage/version and reject forged count fields.
- [ ] T041 [US2] Add `tests/e2e/onboarding-diagnostic-profile.spec.ts` for first-time onboarding, browser-storage clear, reload/resume, submit/reopen, skipped/no-evidence state, latest of multiple diagnostics, and two-owner denial.
- [ ] T042 [US2] Remove production imports/build instructions for `frontend/src` only after equivalent client component/unit/E2E tests pass; update root/source README and verify no route still writes completed profiles to local storage.
- [ ] T043 [US2] Run exact 40%/70% placement and 60% weak-skill boundary tests through the existing FG03 adapter and profile projection; record commands/results in the integration report.

**Checkpoint:** User Story 2 provides a durable profile with traceable server-authoritative diagnostic data.

## Phase 6 - User Story 3: FG04 Learner Journey in Prototype UI (P1)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Goal:** Discover published lessons on map/zone, resume persistent attempts, save/submit, and reopen feedback.

**Independent Test:** Publish a lesson, find it as a learner, start/save/reload/submit/reopen, then verify role and owner isolation.

- [ ] T044 [P] [US3] Implement owner attempt-list client/types in `client/features/lessons/attempt-api.ts`; test filters, pagination, summary disclosure, and error mapping in `attempt-api.test.ts`.
- [ ] T045 [P] [US3] Build a semantic published-lesson list and optional Phaser map adapter in `client/features/world/`; test equivalent keyboard selection, map unavailable fallback, locked preview labels, route mapping, and no hard-coded progression in companion tests.
- [ ] T046 [US3] Build prototype `zone` presentation from FG04 lesson summaries/details in `client/features/world/ZonePage.tsx`; test loading/empty/filter/archive-race/retry and learner-safe fields in `ZonePage.test.tsx`.
- [ ] T047 [US3] Refactor `client/features/lessons/LessonStudy.tsx` to discover/resume from server attempt lists instead of treating `sessionStorage` as authority; test no-cache, stale-cache, multiple attempts, archive race, and confirmed server ID in `LessonStudy.test.tsx`.
- [ ] T048 [US3] Restyle `AttemptStudy.tsx`, question/resource components, and audio controls into prototype `scene` without changing FG04 projections; update companion tests for nine formats, keyboard behavior, protected content, save states, and retry.
- [ ] T049 [US3] Restyle `AttemptFeedback.tsx` into prototype `result`; test immutable stored totals, unanswered arithmetic, skill/Part categories, post-submit disclosures, reopen behavior, and unavailable estimate labeling.
- [ ] T050 [US3] Extend production API integration tests for attempt list/start/save/reload/submit/review with learner/admin/other learner, expired/revoked session, archived content, restart recovery, and cross-origin mutation denial.
- [ ] T051 [US3] Add `tests/e2e/learner-lesson.spec.ts` for map→zone→scene→result, reload after confirmed answer, failed-save recovery, direct foreign attempt ID, keyboard/audio/image fallback, and server restart recovery.
- [ ] T052 [US3] Verify private response/cache headers prevent cross-user reuse while immutable character/media resources retain reviewed caching; record header evidence.
- [ ] T053 [US3] Record supported-browser and accessibility outcomes for lesson discovery, answering, playback, submission, and feedback in the integration report.

**Checkpoint:** User Story 3 is a real persisted learner journey rather than a click-through prototype.

## Phase 7 - User Story 4: FG02 Administrator Workspace (P2)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Goal:** Make existing FG02 authoring fully session/role-aware and visually coherent with the integrated client.

**Independent Test:** Admin creates/publishes/archives content; learner cannot access authoring and sees only allowed published content.

- [ ] T054 [P] [US4] Wrap existing `client/features/content` pages in the shared prototype shell and administrator route group; update component tests for role navigation, breadcrumbs, keyboard focus, and session failure.
- [ ] T055 [US4] Align FG02 forms/status banners with shared prototype tokens while preserving unsaved values and field errors; update `lesson-form.test.tsx`, `question-form.test.tsx`, and page tests for loading/empty/network/validation/lifecycle states.
- [ ] T056 [US4] Verify answer keys/explanations appear only in administrator DTO/components and never in learner list/detail/active attempts; extend content and delivery serializer tests.
- [ ] T057 [US4] Add `tests/e2e/admin-content.spec.ts` for admin create/edit/publish/archive and learner direct-URL/API denial, plus published appearance and archived new-start denial.
- [ ] T058 [US4] Record FG02 lifecycle and two-role evidence in `docs/test/fg01-fg04-client-integration.md`.

**Checkpoint:** User Story 4 works in the same SPA without weakening FG02 lifecycle or disclosure rules.

## Phase 8 - Full-Journey Quality and Delivery
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] T059 Remove or quarantine production use of `client/public/prototype/play.js` hard-coded user state; keep prototype exports as reference/demo only and add a build/test assertion that production routes do not import it.
- [ ] T060 Mark `tower`, `words`, `birdie`, XP, credits, focus, streaks, rewards, and locks as unavailable previews or remove them from production navigation; add component assertions that no fake persistence is claimed.
- [ ] T061 Run `go test ./...`, client unit tests, typecheck, build, and the approved E2E suite; record actual versions, commands, pass/fail counts, and unresolved failures.
- [ ] T062 Run the complete guest→learner and admin→publish→learner journey against disposable PostgreSQL with no mock assessment/profile source; verify database rows and restart recovery.
- [ ] T063 Run the guest/learner/admin/two-owner/disabled/expired/revoked/cross-origin security matrix and inspect responses/logs for tokens, passwords, keys, image bytes, and personal-data leakage.
- [ ] T064 Test character/profile/attempt backup and restore on the agreed environment; verify hashes, FKs, selected avatar, answers, and results after restore.
- [ ] T065 Execute the recorded performance workload with 100 representative concurrent map/lesson users where the environment supports it; report percentiles, hardware/network, dataset, bottlenecks, and whether project targets pass.
- [ ] T066 Complete keyboard, visible-focus, screen-reader announcement, reduced-motion, contrast, image-alt/fallback, and latest-two-browser-family checks; log issues as Jira bugs.
- [ ] T067 Update `README.md`, `src/README.md`, `.env.example`, architecture notes, and known limitations for the single SPA, migrations, character import, API/client startup, and test commands.
- [ ] T068 Update `AI-LOG.md` with accurate prompts/actions/review responsibility and remove any secrets/private data; do not claim human approval.
- [ ] T069 Export every changed Markdown deliverable to synchronized PDF, including this feature folder and the manual test report, and verify readable links/tables before submission.
- [ ] T070 Complete independent PR review, resolve findings, pass required CI, demonstrate in Staging, perform smoke tests, and record release/rollback evidence before Jira closure.

## Dependencies and Execution Order
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

1. Phase 1 gates all implementation.
2. Phase 2 gates every user story because it establishes contracts, migrations, profile authority, and attempt discovery.
3. US1 gates all protected client journeys.
4. US5 can run after Phase 2 and should finish before the complete visual onboarding path in US2; US2 may initially support a null avatar.
5. US2 and US3 can proceed after US1 and Phase 2, provided shared FG04 files are coordinated.
6. US4 can proceed after US1 and existing FG02 contracts; its final E2E depends on US3 learner discovery.
7. Phase 8 starts only after the stories selected for the release have passed their independent checkpoints.

## Suggested Parallel Work
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Character validation/importer, client auth components, and attempt-list backend can proceed in separate files after contract review.
- Profile UI and world/map UI can proceed after typed contract fixtures exist, but neither may replace real integration evidence with mocks.
- FG02 page styling and character picker UI are separate from FG04 attempt component changes.
- Database migrations and production router composition require coordinated ownership and should not be edited concurrently without explicit file ownership.

## Definition of Done
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- All requested FG01-FG04 integrations and mapped prototype screens work against PostgreSQL-backed APIs.
- Durable state is restored without browser storage; client-authoritative diagnostic score writes are removed.
- Character image bytes and metadata are verified in PostgreSQL and served with safe headers.
- Role, ownership, origin, disclosure, lifecycle, and failure tests pass.
- Every business rule has a meaningful companion unit test; critical data flows have integration/browser evidence.
- Documentation, PDFs, AI log, Jira, independent review, CI, staging, backup/restore, and rollback evidence are complete.
- Disabled out-of-scope prototype functions do not claim to work or persist.

---
description: "Dependency-ordered implementation tasks for Little Bird TOEIC Repair"
---

# Tasks: Little Bird TOEIC Repair

**Inputs**: [Spec](spec.md), [plan](plan.md), [research](research.md), [data model](data-model.md), [HTTP contract](contracts/http.md), [provisioning contract](contracts/provisioning.md), [quickstart](quickstart.md), and the [test plan and case catalog](../../../docs/test/littlebird-repair/TEST_PLAN.md).

**Branch and review**: Each suggested task branch starts from current reviewed `staging`. Open task PRs into `staging` and assign an independent reviewer. Owner and reviewer names below are role assignments for planning. Identify the actual people and Jira reference in each PR. Update shared files sequentially and rebase to the latest approved integration state.

**Safety and evidence**: No DDL, schema/migration edits (including 0016), automatic initialization changes, production access, secret printing or unreviewed data changes. Never use shared development, staging or production as `TEST_DATABASE_URL`. Contract assertions and companion Go/TypeScript unit tests precede or travel with the implementation they cover. Keep tests in the same review. SQL, browser and real-server results supplement unit tests. Use [the traceability matrix](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md) to link every changed rule to its companion and eventual execution result. Live tasks require approved identity, isolated fixtures and explicit authorization where they mutate. Record NOT_RUN or BLOCKED if evidence is absent. Custom checklist review markers belong to the reviewers.

`[P]` marks tasks eligible to run alongside other ready tasks with disjoint write paths. The eight phases group work by ownership and evidence. Explicit dependencies set execution order, including forward references to stable IDs. Unlisted file paths in a task's documentation field are evidence destinations. Runtime files listed for inspection are not permission to change them. Review document-only tasks locally. CI and staging evidence for runtime tasks is due at the stated stage.

**SQL execution gate (E2).** T035 is mandatory before every SQL-backed test command on local or CI targets, including wrapped Go suites, T024 route/journey integration, T031 and any SQL-backed recovery rehearsal. Verify the actual target and receipt on each invocation. Without approved identity, V6 baseline or approved empty state, isolation, fixture policy and applicable credential containment, record BLOCKED and do not enable the SQL suite. Feature implementation and database-free unit commands do not depend on T035. Run Go unit commands from `src/` with `TEST_DATABASE_URL` and `DATABASE_URL` unset and use fakes. Run client unit commands from `src/client/`. Existing SQL suites skipped in a database-free run must be reported as skipped. Stage-only E2E uses the separately approved running application and never the integration test harness.

**Priority.** P0 is required to complete or safely validate the core MVP. P1 is the remaining approved usability and layout work. Release gates apply to staging and have no dependency edges into local implementation.

## Phase 0 ? Foundation verification

- [X] T001 Record the pinned V6 and Repair commits, direct and merge-base SQL diffs, and untracked inventory using `docs/analysis-and-design/littlebird-repair-baseline.md`. Runtime evidence is handled by T035, T031 and T034.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· ops/documentation Â· Delivery gate Â· [TC-INT-SCHEMA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-schema-001), [TC-INT-ISOLATE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-isolate-001). FR-014 Â· DB/DevOps Â· pinned direct, merge-base and worktree diff evidence.
  - **Depends on** Â· None.
  - **Owner / reviewer** Â· DevOps / DB and QA reviewers.
  - **Branch / commit** Â· `docs/repair-baseline` / `docs(repair): record staging baseline and fixture rules`.
  - **Local** Â· Compare approved reference using quickstart. Record missing access as BLOCKED. **CI** Â· Review evidence; CI does not query staging. **Staging** Â· Authorized read-only ledger and catalog evidence; no fixture writes.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

- [X] T002 [P] Add a pinned V6 65c3bed diff guard for direct and merge-base comparisons plus working-tree changes for tracked DB migrations, embedded inventory and Docker entrypoint, with a local positive and negative fixture. Preserve existing build/deploy paths. Files: `scripts/check-repair-schema.sh`, `scripts/test-repair-schema.sh`, `.github/workflows/lint.yml`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· guardrails Â· Delivery gate Â· [TC-INT-SCHEMA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-schema-001), [TC-INT-CI-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-ci-001). FR-014 Â· DevOps/DB Â· pass the clean pin and reject staged, unstaged or untracked migration drift.
  - **Depends on** Â· T001.
  - **Owner / reviewer** Â· DevOps / DB reviewer.
  - **Branch / commit** Â· `ci/repair-schema-guard` / `ci(repair): guard immutable schema and startup`.
  - **Local** Â· Run bash scripts/test-repair-schema.sh; confirm a disposable diff is rejected. **CI** Â· Require guard and unit/lint conclusions at PR SHA. **Staging** Â· Compare exact image inventory to staging ledger at T026.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [X] T003 [P] Validate application configuration and approved origins without exposing connection or storage credentials. App-level checks do not protect startup migrations. Configure staging origin/bucket protection and fail closed on mismatches in staging; preserve existing local and legacy behavior. Add sanitized config examples only. Files: `src/server/shared/media/config.go`, `src/server/shared/media/config_test.go`, `.env.example`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· runtime config Â· FR-009 FR-014 FR-015 Â· [TC-INT-ISOLATE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-isolate-001), [TC-INT-CORS-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-cors-001).
  - **Depends on** Â· T001.
  - **Owner / reviewer** Â· DevOps / FG04 / Security reviewer.
  - **Branch / commit** Â· `feat/repair-staging-config` / `feat(media): validate staging resource configuration`.
  - **Companion unit tests** Â· FG04 media config.go â†’ config_test.go covers valid isolated settings, missing required fields, and wrong origin or bucket denial without leaking values.
  - **Database-free validation** Â· `go test ./server/shared/media`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· Validate operator configuration with redacted evidence, then test approved origin in T026.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

- [X] T004 [P] Author deterministic disposable identities and grouped fixtures, synthetic source values, and cleanup receipts. Document staging account, ID, object key and reference ownership checks. Keep any mutable staging fixtures separately authorized. Files: `src/server/modules/lessons/testsupport/repair_fixtures.go`, `src/server/modules/lessons/testsupport/repair_fixtures_test.go`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· QA fixtures Â· FR-007 FR-014 FR-015 Â· [TC-INT-ISOLATE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-isolate-001), [TC-INT-R2CLEAN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-r2clean-001), [TC-FG03-POOL-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-pool-001).
  - **Depends on** Â· T001.
  - **Owner / reviewer** Â· QA / FG01 and FG02 reviewers.
  - **Branch / commit** Â· `test/repair-isolated-fixtures` / `test(repair): define isolated fixtures and cleanup receipts`.
  - **Companion unit tests** Â· FG04 testsupport/repair_fixtures.go â†’ repair_fixtures_test.go covers deterministic identities and group parity, with no accidental shared-target inputs. Generate fixtures in memory here.
  - **Database-free validation** Â· `go test ./server/modules/lessons/testsupport`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· Stage only approved isolated fixtures; leave referenced assets and report retained keys.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

- [X] T030 [P] Enforce and record the declared Go, Node and dependency baseline. Resolve a published Node 24.22.x artifact, record the approved image digest or distribution checksum, fail on mismatch before dependency installation or build in test, lint, and deploy CI and the Docker client stage, and verify exact TypeScript, React, Vite and Phaser versions plus strict mode. Files: `requirements.txt`, `.github/workflows/test.yml`, `.github/workflows/lint.yml`, `.github/workflows/deploy.yml`, `docker/Dockerfile`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· FR-014, FR-015 Â· CI/DevOps Â· exact runtime evidence and a clean build.
  - **Depends on** Â· T002.
  - **Validation and evidence** Â· Record Go language/toolchain, exact Node patch, lockfile versions and strict TypeScript. Run clean install, typecheck, lint, tests and CI/container builds. Verify the version assertion rejects an out-of-line Node runtime before install.

- [X] T035 [P] Verify and authorize the isolated V6 test target before any SQL-enabled test. Record and recheck the receipt before each invocation, including CI, local, indirect T024 suites, and rehearsal. Files: `src/specs/006-littlebird-toeic-repair/quickstart.md`, `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· FR-012, FR-014, FR-015 Â· QA/DB Â· CHK036/040 and E2 Â· TC-INT-ISOLATE-001.
  - **Depends on** Â· T001.
  - **Owner / reviewer** Â· Test owner and DB operator / Independent DB reviewer.
  - **Validation and evidence** Â· Use the quickstart read-only gate to verify isolated DB identity, PostgreSQL version, approved catalog and migration ledger or approved empty baseline, namespace and role isolation, fixture/setup policy and applicable credential containment. Ensure fixture DDL cannot affect shared data. Record sanitized identity and scope, never a connection string. Stop SQL test execution on missing evidence or drift. This task establishes eligibility and does not execute SQL tests.


US4 Â· Prove admin account changes, role and origin denial, revocation, retention and last-enabled-admin safety with disposable identities.

## Phase 1 ? FG01 account administration

- [ ] T018 [P] [US4] Implement admin list/create/role/status/revoke/delete. Validate learner/admin and active/disabled, recheck role and CSRF, preserve final enabled admin under concurrency, restrict deletion by affirmative retention/dependencies, revoke sessions transactionally, and redact all sensitive logs. Files: `src/server/modules/auth/admin_users.go`, `src/server/modules/auth/admin_users_test.go`, `src/server/modules/auth/admin_http.go`, `src/server/modules/auth/admin_http_test.go`, `src/server/modules/auth/admin_integration_test.go`, `src/server/modules/auth/session.go`, `src/server/modules/auth/session_test.go`. Reuse active account/session checks and existing origin guard. Deny unauthorized mutations and redact personal email by default. Last-enabled-admin and retention failures preserve references and session state. Additional files: `src/server/modules/auth/middleware.go`, `src/server/modules/auth/middleware_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US4 Â· admin server Â· FR-001 FR-002 FR-014 AC-13 AC-14 AC-15 Â· [TC-FG01-LIST-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-list-001), [TC-FG01-CREATE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-create-001), [TC-FG01-RBAC-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-rbac-001), [TC-FG01-ROLE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-role-001), [TC-FG01-DEMOTE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-demote-001), [TC-FG01-DISABLE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-disable-001), [TC-FG01-REVOKE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-revoke-001), [TC-FG01-DELETE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-delete-001), [TC-FG01-RETAIN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-retain-001), [TC-FG01-LAST-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-last-001), [TC-FG01-CSRF-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-csrf-001), [TC-FG01-LOG-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-log-001).
  - **Depends on** Â· T002, T004.
  - **Owner / reviewer** Â· FG01 backend / Security and DB reviewers.
  - **Branch / commit** Â· `feat/repair-admin-accounts` / `feat(auth): manage accounts with protected lifecycle rules`.
  - **Companion unit tests** Â· FG01 admin_users.go â†’ admin_users_test.go, admin_http.go â†’ admin_http_test.go, session.go â†’ session_test.go and any changed middleware.go â†’ middleware_test.go. Assert wrong role, revoked/disabled user, unknown retention, last-admin denial and rollback on fake ports. Real authorization and concurrent cases are under T031.
  - **Database-free validation** Â· `go test ./server/modules/auth`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 checks dedicated account lifecycle; last-admin races and destructive eligible deletion stay disposable.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [X] T019 [P] [US4] Add paginated account workspace and accessible role/lifecycle dialogs. Keep credential inputs transient, present restricted deletion with disable/revoke alternatives, and reflect 401/403 or stale sessions without treating UI visibility as permission. Files: `src/client/features/auth/AdminUsersPage.tsx`, `src/client/features/auth/AdminUsersPage.test.tsx`, `src/client/features/auth/admin-users-api.ts`, `src/client/features/auth/admin-users-api.test.ts`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US4 Â· admin UI Â· FR-001 FR-002 AC-13 AC-14 AC-15 Â· [TC-FG01-LIST-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-list-001), [TC-FG01-CREATE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-create-001), [TC-FG01-RBAC-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-rbac-001), [TC-FG01-DISABLE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-disable-001), [TC-FG01-RETAIN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-retain-001).
  - **Depends on** Â· T018.
  - **Owner / reviewer** Â· FG01 client / Security and accessibility reviewers.
  - **Branch / commit** Â· `feat/repair-admin-account-ui` / `feat(auth): add admin account controls`.
  - **Companion unit tests** Â· FG01 AdminUsersPage.tsx â†’ AdminUsersPage.test.tsx and admin-users-api.ts â†’ admin-users-api.test.ts. Cover allowed role actions, invalid inputs, denied or stale session, restricted deletion, and credential input clearing.
  - **Database-free validation** Â· `npm test -- AdminUsersPage admin-users-api`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T027 checks approved QA personas and denied views.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).


US3 Â· Prove owner-scoped save, original-item grading, protected review, atomic finalization and repeatable submission with fake transactions before UI layout work.

## Phase 2 ? FG02 publication foundation

- [X] T005 [P] [US2] Map authentic source ordinal and difficulty in content and importer. Enforce nullable source_number 1â€“200 unique per lesson; nullable difficulty_level 1â€“6 paired with automatic_estimate or reviewed; preserve legacy nulls and recorded values, and keep FG04 game level 1â€“10 separate. Files: `src/server/modules/content/model.go`, `src/server/modules/content/repository.go`, `src/server/modules/content/question_metadata.go`, `src/server/modules/content/question_metadata_test.go`, `src/server/cmd/importexam/main.go`, `src/server/cmd/importexam/main_test.go`. Additional files: `src/server/modules/content/repository_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· metadata Â· FR-005 FR-006 FR-007 AC-06 AC-08 Â· [TC-FG02-COMPILER-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-compiler-001), [TC-FG03-DIFFICULTY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-difficulty-001), [TC-FG03-MAX-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-max-001).
  - **Depends on** Â· T002, T004.
  - **Owner / reviewer** Â· FG02 backend / FG04 reviewer.
  - **Branch / commit** Â· `feat/repair-source-metadata` / `feat(content): preserve source question metadata`.
  - **Companion unit tests** Â· FG02 content/model.go, repository.go and question_metadata.go â†’ question_metadata_test.go for normalization and repository_test.go for mapping/parameter behavior on fake DBTX. importexam/main.go â†’ main_test.go for genuine source metadata, nulls and no game-level inference. Boundary cases: 1/200, 1/6, invalid pair and duplicate source number.
  - **Database-free validation** Â· `go test ./server/modules/content ./server/cmd/importexam`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· Read-only compare approved metadata and game level; no backfill.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).

- [X] T006 [US2] Complete canonical candidate preparation, shared compiler and actual Admin/importer validation integration for valid Question-only, Teaching-only and Mixed lessons; reject empty or independently invalid content, preserve original question grading, private/public projections and historical snapshots. Close on practical local implementation evidence for applicable checkpoints. Final transaction commit/rollback belongs to T007. Files: `src/server/modules/content/publication.go`, `src/server/modules/content/publication_test.go`, `src/server/modules/content/service.go`, `src/server/cmd/importexam/main.go`, `src/server/modules/lessons/persistence/codec.go`, `src/server/modules/lessons/persistence/codec_test.go`, `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· compiler Â· FR-003 FR-005 FR-006 FR-014 AC-06 AC-08 Â· [TC-FG02-MIX-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-mix-001), [TC-FG02-PART-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-part-001), [TC-FG02-P3P4-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-p3p4-001), [TC-FG02-PASSAGE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-passage-001), [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001).
  - **Depends on** Â· T002, T004.
  - **Owner / reviewer** Â· FG02 backend / FG04 contract / FG03 reviewer.
  - **Branch / commit** Â· `feat/repair-publication-compiler` / `feat(content): compile immutable lesson manifests`.
  - **Companion unit tests** Â· FG02 publication.go â†’ publication_test.go covers all three compositions, choice counts, complete memberships and invalid publish without output. FG04 persistence/codec.go â†’ codec_test.go covers typed draft, published teaching and legacy Question-only and current Mixed envelopes plus safe prior-schema decode. Earlier passing Mixed-rejection assertions are superseded requirements, not failed historical executions.
  - **Database-free validation** Â· `go test ./server/modules/content ./server/modules/lessons/persistence`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· Publish only through T021/T027 with isolated fixtures.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).

### T006 completion checkpoints â€” ordered within US2

Each checkpoint below is open until its own command and assertions are recorded in `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`. These are subdivisions of T006, not new top-level tasks. Aâ€“H and J share publication/codec contracts and are sequential; I follows H and T035. No checkpoint here is marked `[P]`. Existing test executions remain historical evidence, including the former Mixed-rejection PASS.

- [X] T006-A [US2] Audit current `CompilePublication`, `CompileDraftPublication`, `PreparePublicationCandidate`, `EncodeDraft`/`DecodeDraft`, Admin `Service.Publish`, importer and persisted FG02 rows; retain proven flat Part 5, grouped Part 3, versioned draft, teaching loader and public filtering behavior. Files: `src/server/modules/content/publication.go`, `src/server/modules/content/service.go`, `src/server/modules/content/repository.go`, `src/server/cmd/importexam/main.go`, `src/server/modules/lessons/persistence/codec.go`, `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`. Depends on baseline T001. FR-003/005/006/014; AC-06/08; TC-FG02-COMPILER-001, TC-INT-HISTORY-001. Acceptance: record each actual consumer, supported payload/version and gap against revised spec; no code rewrite or claimed PASS from inspection. Evidence: `rg` source audit and existing focused Go results.

- [X] T006-B [US2] Replace blanket Mixed rejection with composition-aware validation in `src/server/modules/content/publication.go`, `src/server/modules/content/validate.go` and companion `src/server/modules/content/publication_test.go`; update `src/server/modules/content/integration_test.go` to accept valid Mixed. Depends on T006-A. FR-003/005/014; AC-06/08; TC-FG02-MIX-001. Acceptance: Question-only, Teaching-only and valid Mixed compile; empty fails; invalid Mixed fails for its actual bad question/teaching/group/resource; no graded item or key is fabricated. Evidence: `go test ./server/modules/content` with revised positive and negative cases.

- [X] T006-C [US2] Resolve authoritative `questions`, `question_options`, `answer_keys` and ordered `teachings` through the existing FG02 loaders and adapt both collections in `src/server/modules/content/repository.go`, `src/server/modules/content/publication.go`, `src/server/modules/content/service.go` and companion `src/server/modules/content/publication_test.go`, `src/server/modules/content/integration_test.go`. Depends on T006-B. FR-003/005/006; AC-06/08; TC-FG02-MIX-001, TC-FG02-TEACH-001, TC-FG02-COMPILER-001. Acceptance: preserve IDs, source_number, nullable difficulty/provenance, teaching kind/title/body_md/display_phase/position, Part and skill; reject missing or duplicate references; teaching metadata is never independently edited in draft JSONB. Evidence: `go test ./server/modules/content` and isolated SQL tests only after T035 identity check.

- [X] T006-D [US2] Preserve explicit question/group membership and order, versioned resource references, shared Part 3/4 audio and ordered Part 6/7 passage resources. Reject insufficient metadata. Exercise synthetic Part 5, grouped listening and passage cases and the draft codec.

- [X] T006-E [US2] Use the shared canonical compiler from Admin and importer for all three compositions. Support flat Part 5 without draft metadata and accept internal Teaching input. Verify consumer parity using synthetic input. External Part tips parsing is deferred.

- [X] T006-F [US2] Persist and edit ordered draft teachings and expose instructional sections in Lesson detail. Mixed instruction includes before/both. Teaching-only instruction includes every section. Reuse existing grading and protected resource boundaries. Exercise storage and delivery.

- [X] T006-G [US2] Derive composition from collections. Teaching-only retains inherited Part and skill, is readable via Lesson detail, and is ineligible for graded Start. Test all three compositions.

- [X] T006-H [US2] NOT_APPLICABLE - Teaching is new and historical Mixed compatibility is outside scope. Retain the existing Question-only regression.

- [X] T006-I [US2] Run practical local tests and available disposable PostgreSQL integration under T035. Exercise the compiler, order, codecs, Teaching storage and delivery, both consumers and existing Question-only behavior.

- [X] T006-J [US2] Record executed local tests and reconcile completion. Treat external dataset verification and release evidence as separate work.

- [X] T007 [US2] Orchestrate atomic publication using the T006-integrated Admin/importer compiler: recheck authorization and draft identity/revision, persist manifest, status and publication metadata together with the supplied FG06 placement port, roll back faults, preserve prior versions and pinned attempts, and submit replacements under distinct lesson IDs. Retain and verify existing partial transaction code rather than duplicating it. Files: `src/server/modules/content/service.go`, `src/server/modules/content/service_test.go`, `src/server/modules/content/import.go`, `src/server/modules/content/import_test.go`, `src/server/modules/content/publication_integration_test.go`, `src/server/cmd/importexam/main.go`, `src/server/cmd/importexam/main_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· publish transaction Â· FR-004 FR-005 FR-006 FR-014 AC-06 AC-08 Â· [TC-FG02-COMPILER-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-compiler-001), [TC-FG02-ROLLBACK-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-rollback-001), [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001).
  - **Depends on** Â· T005, T006-B/C/D/E canonical boundary for the paths exercised; T035 precedes each SQL-backed T007 test.
  - **Owner / reviewer** Â· FG02 backend / FG06 and FG04 reviewers.
  - **Branch / commit** Â· `feat/repair-publication-transaction` / `feat(content): publish validated drafts atomically`.
  - **Companion unit tests** Â· FG02 service.go â†’ service_test.go, import.go â†’ import_test.go and importexam/main.go â†’ main_test.go. With fake ports assert that the final transaction invokes the established T006 validator, rejects stale revisions, has no partial publish on failure and preserves distinct replacement IDs and prior snapshots. Do not redefine compiler rules. Placement port uses fakes here. Actual FG06 adapter is wired by T021/T024. SQL rollback and failure injection are T007/T031 acceptance evidence.
  - **Database-free validation** Â· `go test ./server/modules/content ./server/cmd/importexam`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 verifies isolated publication and rollback evidence; no importer write by default.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

## Phase 3 ? FG02 authoring and FG06 placement

- [ ] T020 [US2] Implement partial patch and stale revision conflict. Keep group metadata in draft manifest JSONB, original items in existing tables, and teaching rows with vocabulary/grammar/tips_tricks/strategy/examples and before/after/both. Expose published-only learner reads and atomically retain draft on failure. Files: `src/server/modules/content/draft_definition.go`, `src/server/modules/content/draft_definition_test.go`, `src/server/modules/content/draft_http.go`, `src/server/modules/content/draft_http_test.go`, `src/server/modules/content/draft_integration_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· draft persistence Â· FR-003 FR-005 FR-006 FR-014 AC-06 AC-08 Â· [TC-FG02-DRAFT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-draft-001), [TC-FG02-STALE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-stale-001), [TC-FG02-MIX-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-mix-001), [TC-FG02-ROLLBACK-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-rollback-001).
  - **Depends on** Â· T007.
  - **Owner / reviewer** Â· FG02 backend / FG04 and DB reviewers.
  - **Branch / commit** Â· `feat/repair-lesson-drafts` / `feat(content): persist typed versioned lesson drafts`.
  - **Companion unit tests** Â· FG02 draft_definition.go â†’ draft_definition_test.go and draft_http.go â†’ draft_http_test.go. Cover partial updates, stale/unauthorized changes, derived composition and teaching phase constraints, retained draft after failure, and no prepublication exposure. A valid Mixed draft is editable and publishable.
  - **Database-free validation** Â· `go test ./server/modules/content`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 demonstrates isolated edit preservation and denial to learner.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [ ] T029 [P] [US2] Implement lesson-scoped authorized asset selection and registration with live registration gated on verified private immutable storage. Bind returned ID/version and validate shared audio, ordered pages, complete groups and denial paths. Use `src/server/modules/content/draft_media.go`, `src/server/modules/content/draft_media_test.go`, `src/client/features/content/group-builder.tsx`, `src/client/features/content/group-builder.test.tsx`, `src/client/features/content/content-api.ts` and `src/client/features/content/content-api.test.ts`. Implement existing-resource selection and own the live private create-only upload adapter, with an injected fake for unit tests. Validate minimal attribution and authenticated admin attestation before uploading and recheck session and draft revision before committing. Store registeredAssets in existing draft manifest JSONB after session and revision recheck. Bind and publish via server-resolved IDs/versions and reject cross-draft, unauthorized and stale references. Validate the committed object before referencing it. Failed or ambiguous registration must not expose a selectable asset. Record exact orphan candidates and retain any object whose commit, in-flight state or references cannot be ruled out. No request-path or bulk deletion. Live registration remains off until T036 records the capability evidence. Additional files: `src/server/modules/content/draft_media_http.go`, `src/server/modules/content/draft_media_http_test.go`, `src/server/shared/media/private_upload.go`, `src/server/shared/media/private_upload_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· FR-005, FR-006, FR-014 Â· FG02 Â· draft-bound media authorization and immutable retention Â· TC-FG02-ASSETBIND-001.
  - **Depends on** Â· T020.
  - **Companion unit tests** Â· FG02 content/draft_media.go â†’ draft_media_test.go and planned draft_media_http.go â†’ draft_media_http_test.go. Use private_upload_test.go to assert private conditional create, collision and integrity failure without overwrite or a committed descriptor. Assert normalized provenance and server-authenticated attester, reject missing or invalid provenance before storage, and assert one committed draft descriptor and no selectable asset on stale recording, no writes on denied binding/publish, and no protected bytes or keys disclosed. TS content-api.ts â†’ content-api.test.ts and group-builder.tsx â†’ group-builder.test.tsx cover binding, revision refresh and disabled provider.
  - **Database-free validation** Â· `go test ./server/modules/content ./server/shared/media` and `npm test -- content-api group-builder`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035.

- [X] T021 [P] [US2] Implement deterministic first map by ascending slug and confirmed published matching-Part training location. Check location belongs to map and constraints at publish. Do not relocate historical attempts. Add the FG06 learner sector read in the existing placement adapter. Filter published, Part-compatible, eligible map/location/placement/lesson chains and return teaching/question kind. Reuse the placement access decision for direct learner opens and new Starts without changing legacy route contracts or historical attempt access. Files: `src/server/modules/world/placement.go`, `src/server/modules/world/placement_test.go`, `src/server/modules/world/placement_postgres.go`, `src/server/modules/world/placement_integration_test.go`, `src/server/modules/world/placement_http.go`, `src/server/modules/world/placement_http_test.go`. Use 409 PLACEMENT_STALE for obsolete selection, 503 PLACEMENT_UNAVAILABLE for transient failure and 422 for incompatible input. Assert no publication or placement mutation on rejection. Additional files: `src/server/modules/world/placement_postgres_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· placement adapter Â· FR-004 FR-006 FR-014 AC-05 AC-08 Â· [TC-FG02-MAP-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-map-001), [TC-FG02-MAPNONE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-mapnone-001), [TC-FG02-PART-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-part-001), [TC-FG02-ROLLBACK-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-rollback-001).
  - **Depends on** Â· T007.
  - **Owner / reviewer** Â· FG06 backend / FG02 and FG03 reviewers.
  - **Branch / commit** Â· `feat/repair-world-placement` / `feat(world): validate compatible published placements`.
  - **Companion unit tests** Â· FG06 placement.go â†’ placement_test.go, placement_postgres.go â†’ placement_postgres_test.go for transaction decisions with fakes, placement_http.go â†’ placement_http_test.go for map default and error results. Test sector selection, status and eligibility filtering, wrong-Part exclusion, and direct-path denial. Real V6 joins and transaction cases are under T031 after T035.
  - **Database-free validation** Â· `go test ./server/modules/world`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 uses an approved map/location fixture and verifies published discovery.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [ ] T022 [US2] Allow independent question and teaching editing with derived composition, including Mixed, group builder, teaching edit and FG06 compatible map/location choices; handle stale edits, failed publish, and no-eligible-location draft state. Include form and result ARIA cues. Files: `src/client/features/content/lesson-editor-page.tsx`, `src/client/features/content/lesson-editor-page.test.tsx`, `src/client/features/content/content-api.ts`, `src/client/features/content/content-api.test.ts`, `src/client/features/content/group-builder.tsx`, `src/client/features/content/group-builder.test.tsx`. Handle stale placement with refresh and re-selection, unavailable placement with retry, and disabled registration with existing-resource selection still enabled.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· authoring UI Â· FR-003 FR-004 FR-005 FR-006 AC-05 AC-06 AC-08 Â· [TC-FG02-DRAFT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-draft-001), [TC-FG02-STALE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-stale-001), [TC-FG02-MIX-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-mix-001), [TC-FG02-MAP-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-map-001), [TC-FG02-MAPNONE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-mapnone-001), [TC-FG02-P3P4-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-p3p4-001), [TC-FG02-PASSAGE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-passage-001).
  - **Depends on** Â· T021, T029.
  - **Owner / reviewer** Â· FG02 client / FG06 and accessibility reviewers.
  - **Branch / commit** Â· `feat/repair-lesson-group-editor` / `feat(content): edit question and teaching lessons`.
  - **Companion unit tests** Â· FG02 content/lesson-editor-page.tsx â†’ lesson-editor-page.test.tsx, content-api.ts â†’ content-api.test.ts and group-builder.tsx â†’ group-builder.test.tsx. Extend T029's same-file units for edit conflicts, authorized asset binding, placement failures, and accessible status.
  - **Database-free validation** Â· `npm test -- lesson-editor-page content-api group-builder`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T027 publishes isolated question and teaching lesson with accessible draft/publish feedback.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).


US3 Â· Prepare at both approved widths with zero-media handling, full-body browser transfers, grouped playback, independent answers, historical fallback and accessible zoom.

## Phase 4 ? FG04 shared delivery

- [X] T023 [P] [US2] Deliver the FG04 published teaching reader. Keep teaching-only cards out of graded-only selectors and reject it before attempt creation on legacy lesson, legacy diagnostic and prepared Start. Use each existing error envelope with teaching reader guidance. Update and test `src/server/modules/lessons/attempts/service.go` with `src/server/modules/lessons/attempts/service_test.go`. Preserve legacy content, sanitize renderable markup. Do not create attempts, scores, XP. Files: `src/server/modules/lessons/delivery/teaching.go`, `src/server/modules/lessons/delivery/teaching_test.go`, `src/server/modules/lessons/delivery/teaching_http.go`, `src/server/modules/lessons/delivery/teaching_http_test.go`, `src/client/features/lessons/TeachingReader.tsx`, `src/client/features/lessons/TeachingReader.test.tsx`. Own the shared teaching-only eligibility rule and both legacy handlers. In the diagnostic route check each input. Legacy returns 422 CONTENT_INVALID and reader guidance. Prepared maps the same rule to 409 under T008. Preserve question-only and historical mixed content, with zero attempt/result or grading XP writes. Additional files: `src/server/modules/lessons/attempts/http.go`, `src/server/modules/lessons/attempts/http_test.go`, `src/server/modules/lessons/delivery/service.go`, `src/server/modules/lessons/delivery/service_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US2 Â· teaching delivery Â· FR-003 FR-014 AC-07 Â· [TC-FG02-TEACH-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-teach-001), [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001).
  - **Depends on** Â· T006.
  - **Owner / reviewer** Â· FG04 delivery / FG09 interface / FG02 and QA reviewers.
  - **Branch / commit** Â· `feat/repair-teaching-reader` / `feat(lessons): deliver teaching without grades or XP`.
  - **Companion unit tests** Â· FG04 attempts/service.go â†’ service_test.go and http.go â†’ http_test.go for both legacy Starts and zero writes. delivery/teaching.go â†’ teaching_test.go, teaching_http.go â†’ teaching_http_test.go, and service.go â†’ service_test.go if filtering is changed there. TeachingReader.tsx â†’ TeachingReader.test.tsx verify reader authorization and phase behavior. T008 owns prepared_http.go and its companion.
  - **Database-free validation** Â· `go test ./server/modules/lessons/delivery ./server/modules/lessons/attempts` and `npm test -- TeachingReader`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 records teaching-only view and unchanged attempt/score/XP.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).


US1 Â· Compile all ten ordered slots on controlled fixtures, confirm the original-item result total, and test version conflicts, pinned attempts and transactional placement.

- [ ] T008 [P] [US3] Implement prepared lesson descriptors and Start contract with reusable diagnostic target port, auth, version revalidation, MIME and URL allowlisting, same-origin delivery, sanitized errors, private cache policy, and no disclosure. Preserve legacy start, resource and attempt contracts. Files: `src/server/modules/lessons/delivery/preflight.go`, `src/server/modules/lessons/delivery/preflight_test.go`, `src/server/modules/lessons/delivery/http.go`, `src/server/modules/lessons/delivery/http_test.go`, `src/server/modules/lessons/attempts/prepared_http.go`, `src/server/modules/lessons/attempts/prepared_http_test.go`. Wrap Prepared Start with the shared teaching eligibility rule. Reuse the session guard and learner role, reject unauthorized or stale prepared activities, and keep protected resources out of preflight metadata.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US3 Â· preflight backend Â· FR-008 FR-009 FR-012 FR-014 AC-09 AC-12 Â· [TC-FG04-MEDIA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-media-001), [TC-FG03-STALESTART-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-stalestart-001), [TC-INT-DISCLOSE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-disclose-001), [TC-INT-CORS-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-cors-001).
  - **Depends on** Â· T003, T023.
  - **Owner / reviewer** Â· FG04 backend / FG01 security reviewer.
  - **Branch / commit** Â· `feat/repair-media-preflight` / `feat(lessons): authorize versioned media preflight`.
  - **Companion unit tests** Â· FG04 delivery/preflight.go â†’ preflight_test.go, http.go â†’ http_test.go, and attempts/prepared_http.go â†’ prepared_http_test.go. Assert private cache headers, wrong activity 409, stale version denial, continued question-only success and zero insert on denial.
  - **Database-free validation** Â· `go test ./server/modules/lessons/delivery ./server/modules/lessons/attempts`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 confirms authorized descriptors and pre-attempt resource denial.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).

- [X] T009 [P] [US3] Implement typed preflight client, unique versioned asset counting, full usable bytes and retry/expiry/cancellation with no ready state after eviction. Abort partial loads on leave, replacement and unmount, ignore late completions, and revoke owned URLs after last use. Validate initial budgets of 24 MiB per asset, 96 MiB per activity, three transfers, 30s per request and 180s overall before rollout. Files: `src/client/features/lessons/lesson-api.ts`, `src/client/features/lessons/lesson-api.test.ts`, `src/client/features/lessons/types.ts`, `src/client/features/lessons/media-readiness.ts`, `src/client/features/lessons/media-readiness.test.ts`, `src/client/features/lessons/LessonStudy.tsx`, `src/client/features/lessons/LessonStudy.test.tsx`. Treat an authorized empty required-resource array as ready. Use full-body GET, no Range, and no credentials or custom headers for public CORS. Reject partial or unusable bodies.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US3 Â· browser readiness Â· FR-009 FR-014 AC-09 Â· [TC-FG04-MEDIA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-media-001), [TC-FG04-QUOTA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-quota-001), [TC-FG04-EXPIRY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-expiry-001), [TC-INT-MEDIAFAIL-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-mediafail-001).
  - **Depends on** Â· T008.
  - **Owner / reviewer** Â· FG04 client / QA reviewer.
  - **Branch / commit** Â· `feat/repair-media-readiness` / `feat(lessons): gate start on usable media bytes`.
  - **Companion unit tests** Â· FG04 lesson-api.ts â†’ lesson-api.test.ts, media-readiness.ts â†’ media-readiness.test.ts, LessonStudy.tsx â†’ LessonStudy.test.tsx. Cover zero media, expiry, wrong MIME, partial transfer, size/timeout limits, cancellation and late responses. types.ts is declarative.
  - **Database-free validation** Â· `npm test -- media-readiness lesson-api LessonStudy`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T027 runs real origin GET, CORS, MIME, cache and controlled browser failure without changing shared R2 rules.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [X] T012 [P] [US3] Keep group navigation separate from original ID answer and scoring state. Retain confirmed selections across reload, reject foreign or invalid choices, enforce safe label timing, and cover grading counts, simultaneous save and submit, and immutable duplicate-submit result. Files: `src/client/features/lessons/AttemptStudy.tsx`, `src/client/features/lessons/AttemptStudy.test.tsx`, `src/client/features/lessons/useAttempt.ts`, `src/client/features/lessons/useAttempt.test.ts`, `src/server/modules/lessons/attempts/save.go`, `src/server/modules/lessons/attempts/save_test.go`, `src/server/modules/lessons/attempts/submit_test.go`. Use the current FG04 grader and transaction ports. Verify one result per original ID and correct + incorrect answered + unanswered = total. Exercise owner, finalization and protected review checks. This task owns shared answer and grading behavior and can run against view fixtures before layout work. Additional files: `src/server/modules/lessons/attempts/submit.go`, `src/server/modules/lessons/attempts/resource_http.go`, `src/server/modules/lessons/attempts/resource_http_test.go`, `src/server/modules/lessons/grading/grade.go`, `src/server/modules/lessons/grading/grade_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US3 Â· answer navigation Â· FR-011 FR-012 FR-014 AC-02 AC-11 AC-12 Â· [TC-FG04-GRADE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-grade-001), [TC-FG04-P03-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p04-001), [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001).
  - **Depends on** Â· T002, T004.
  - **Owner / reviewer** Â· FG04 full stack / FG03 and QA reviewers.
  - **Branch / commit** Â· `feat/repair-grouped-answers` / `feat(lessons): preserve independent answers across group navigation`.
  - **Companion unit tests** Â· FG04 attempts/save.go â†’ save_test.go, submit.go â†’ submit_test.go, resource_http.go â†’ resource_http_test.go, grading/grade.go â†’ grade_test.go. Fake store asserts no writes on denial, original membership, immutable result replay and grading counts. AttemptStudy.tsx â†’ AttemptStudy.test.tsx and useAttempt.ts â†’ useAttempt.test.ts for confirmed state, retry and protected output.
  - **Database-free validation** Â· `go test ./server/modules/lessons/attempts ./server/modules/lessons/grading` and `npm test -- AttemptStudy useAttempt`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 records shared-player group answers, restart/resume and results.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).


US2 Â· Prove compiler parity, valid draft edits and authorized media binding. Preserve previous publication on failure and route teaching-only content to its reader.

## Phase 5 ? FG03 NEXUS

- [X] T013 [P] [US1] Compile ordered slots using source 3/5 for singleton Parts 1/2/5, complete max-5 groups for Parts 3/4/6/7, unique original items, known member difficulty, and deterministic verified-pool reuse before bank fallback. Reject unknown or incomplete coverage. Files: `src/server/modules/profile/nexus/selection.go`, `src/server/modules/profile/nexus/selection_test.go`. Use bank data with verified source provenance. Unknown coverage is not a shortage. Reject duplicate originals and incomplete groups before ranking deterministic candidates.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US1 Â· selection compiler Â· FR-005 FR-007 FR-008 AC-01 AC-04 Â· [TC-FG03-DIFFICULTY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-difficulty-001), [TC-FG03-MAX-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-max-001), [TC-FG03-COMPLETE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-complete-001), [TC-FG03-POOL-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-pool-001), [TC-FG03-UNKNOWN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-unknown-001).
  - **Depends on** Â· T005 source metadata and T006-D group contract.
  - **Owner / reviewer** Â· FG03 / FG02 data reviewer.
  - **Branch / commit** Â· `feat/repair-nexus-selection` / `feat(nexus): resolve the ten default groups`.
  - **Companion unit tests** Â· FG03 selection.go â†’ selection_test.go. Cover all ten slots, tie-breaks, duplicate IDs, unknown source values, gapped members, wrong max and missing media.
  - **Database-free validation** Â· `go test ./server/modules/profile/nexus`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T016 classifies only verified staging coverage.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).

- [ ] T014 [US1] Persist nexus_checkpoint form drafts, distinct reference IDs and one immutable current publication per slug. Apply positive versions, unique slug/version, object payload with schema version/hash, and draft-only definition. Check draft token plus expected current form under the per-slug row-lock protocol, including the initial null case. Return 409 with latest safe metadata and no writes for stale requests. Archive the prior current revision atomically and preserve pinned attempts; implement admin forms and conflicts. Files: `src/server/modules/profile/nexus/forms.go`, `src/server/modules/profile/nexus/forms_test.go`, `src/server/modules/profile/nexus/forms_postgres.go`, `src/server/modules/profile/nexus/forms_postgres_test.go`, `src/server/modules/profile/nexus/admin_http.go`, `src/server/modules/profile/nexus/admin_http_test.go`. Distinguish omitted, explicit null and concrete expectedCurrent values in PUT. Require matching draft token and reviewed current version before rebase, return safe 409 metadata, and test a successful explicit refresh/retry without changing accepted edits or history.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US1 Â· form versioning Â· FR-006 FR-007 FR-008 AC-01 AC-03 AC-04 Â· [TC-FG03-DEFAULT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-default-001), [TC-FG03-VERSION-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-version-001), [TC-FG03-INVALID-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-invalid-001).
  - **Depends on** Â· T013.
  - **Owner / reviewer** Â· FG03 backend / FG04 and DB reviewers.
  - **Branch / commit** Â· `feat/repair-nexus-forms` / `feat(nexus): publish versioned assessment forms`.
  - **Companion unit tests** Â· FG03 forms.go â†’ forms_test.go, admin_http.go â†’ admin_http_test.go, and forms_postgres.go â†’ forms_postgres_test.go for unit lock/rollback paths with fake transactions. Concurrent real PostgreSQL publication is a separate T031 case. Verify rejected edits do not change refs.
  - **Database-free validation** Â· `go test ./server/modules/profile/nexus`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 uses a dedicated test form and preserves the current default outside the approved window.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [X] T015 [US1] Connect exact form ID/version preflight and Start to kind=diagnostic, preserving legacy start and profile. Store original snapshot without test-kind details. Finalize grade, placement and status atomically. Test stale Start, old snapshots, rollback and same result on retry. Files: `src/server/modules/lessons/attempts/nexus.go`, `src/server/modules/lessons/attempts/nexus_test.go`, `src/server/modules/lessons/attempts/submit.go`, `src/server/modules/lessons/attempts/submit_test.go`, `src/server/modules/lessons/persistence/postgres/store.go`, `src/server/modules/lessons/persistence/postgres/results_test.go`, `src/server/modules/profile/onboarding.go`, `src/server/modules/profile/onboarding_test.go`. Recheck current publication under the per-slug lock before Start. Verify 12 plus full Part 6 and Part 7 membership and rollback on placement failure. Additional files: `src/server/modules/lessons/persistence/postgres/store_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US1 Â· diagnostic runtime Â· FR-008 FR-009 FR-012 FR-014 AC-01 AC-02 AC-03 AC-09 Â· [TC-FG03-VERSION-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-version-001), [TC-FG03-STALESTART-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG03-PLACEMENT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-placement-001), [TC-FG04-GRADE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-grade-001).
  - **Depends on** Â· T008, T012, T014.
  - **Owner / reviewer** Â· FG03 / FG04 backend / Profile and security reviewers.
  - **Branch / commit** Â· `feat/repair-nexus-attempts` / `feat(nexus): pin forms and finalize placement`.
  - **Companion unit tests** Â· FG04 attempts/nexus.go â†’ nexus_test.go and submit.go â†’ submit_test.go extend the existing unit harness. FG04 postgres/store.go â†’ store_test.go for new transaction decisions using a fake, with results_test.go for SQL integration. FG03 onboarding.go â†’ onboarding_test.go for same pinned placement result on retry.
  - **Database-free validation** Â· `go test ./server/modules/lessons/attempts ./server/modules/lessons/persistence/postgres ./server/modules/profile`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 verifies exact form + profile placement readback.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [ ] T016 [P] [US1] Implement read-only audit and dry-run, checksum and drift validation, transaction-scoped idempotent apply and dry-run/approved rollback. Verify DB identity and use approved inputs. Test full-coverage no-op, absent-form-only publication, shortage inserts, and preservation of referenced rows. Record live evidence only when approved. Files: `src/server/cmd/nexusprovision/main.go`, `src/server/cmd/nexusprovision/main_test.go`, `src/server/modules/profile/nexus/provision.go`, `src/server/modules/profile/nexus/provision_test.go`, `src/server/modules/profile/nexus/provision_integration_test.go`. Require expected-current fingerprints under the same publication and compensation lock. Classify covered, missing and unknown eligibility. Unknown input blocks apply and an already-correct default is a no-op.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US1 Â· audit and provisioner Â· FR-007 FR-008 FR-015 AC-01 AC-04 Â· [TC-FG03-AUDIT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-audit-001), [TC-FG03-UNKNOWN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-unknown-001), [TC-FG03-NOOP-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-noop-001), [TC-INT-DRIFT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-drift-001), [TC-INT-DML-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-dml-001).
  - **Depends on** Â· T003, T014, T013.
  - **Owner / reviewer** Â· FG03 / DevOps / Independent DB and content reviewers.
  - **Branch / commit** Â· `feat/repair-nexus-provisioner` / `feat(nexus): audit coverage and plan reviewed provisioning`.
  - **Companion unit tests** Â· FG03 provision.go â†’ provision_test.go and cmd/nexusprovision/main.go â†’ main_test.go for scope validation, exact plan receipt, drift denial, default no-op, form-only provisioning and shortage-only fixture writes. SQL apply and compensation tests run under T031.
  - **Database-free validation** Â· `go test ./server/cmd/nexusprovision ./server/modules/profile/nexus`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· Authorized read-only audit against reported 30 and bank; record missing/unknown per slot. Live apply belongs to T025.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

- [X] T017 [US1] Connect DiagnosisPage to published form preparation, stale refresh, Start and existing attempt/result views. Remove assumptions that ten displays equal ten items. Preserve legacy caller contract. Files: `src/client/features/diagnostic/DiagnosisPage.tsx`, `src/client/features/diagnostic/DiagnosisPage.test.tsx`, `src/client/features/diagnostic/nexus-api.ts`, `src/client/features/diagnostic/nexus-api.test.ts`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· US1 Â· NEXUS learner flow Â· FR-007 FR-008 FR-009 FR-012 FR-014 AC-01 AC-02 AC-03 AC-09 Â· [TC-FG03-DEFAULT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-default-001), [TC-FG03-STALESTART-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-stalestart-001), [TC-FG03-PLACEMENT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-placement-001).
  - **Depends on** Â· T009, T015.
  - **Owner / reviewer** Â· FG03 client / FG04 and QA reviewers.
  - **Branch / commit** Â· `feat/repair-nexus-onboarding` / `feat(nexus): use published onboarding assessment`.
  - **Companion unit tests** Â· FG03 DiagnosisPage.tsx â†’ DiagnosisPage.test.tsx and nexus-api.ts â†’ nexus-api.test.ts. Cover stale prep, reprepare, pinned Start, correct group/item count and the legacy fallback.
  - **Database-free validation** Â· `npm test -- DiagnosisPage nexus-api`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T027 captures all ten groups, 12 + full Part 6 + full Part 7 graded members, and placement.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).


US2 Â· Publish question and teaching lessons into approved Part-compatible locations, with deterministic map default and actionable failure responses.

## Phase 6 ? FG04 TOEIC presentation

- [X] T010 [P] [US3] Implement one icon-only named Play and consumed state keyed by attempt, group and audio version. Permit retry before confirmed playback, withhold ordinary pause/resume/replay after start, and restore same-tab marker best effort. Record that client state cannot enforce anti-replay server-side. Files: `src/client/features/lessons/AudioPlayer.tsx`, `src/client/features/lessons/AudioPlayer.test.tsx`, `src/client/features/lessons/listening-state.ts`, `src/client/features/lessons/listening-state.test.ts`.
  - **Priority** Â· P1.
  - **Scope and traceability** Â· US3 Â· audio controller Â· FR-010 FR-012 AC-10 AC-12 Â· [TC-FG04-INTERRUPT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-interrupt-001), [TC-FG04-P03-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p04-001).
  - **Depends on** Â· T004.
  - **Owner / reviewer** Â· FG04 client / Accessibility reviewer.
  - **Branch / commit** Â· `feat/repair-listening-controller` / `feat(lessons): consume restricted playback on audio start`.
  - **Companion unit tests** Â· FG04 AudioPlayer.tsx â†’ AudioPlayer.test.tsx and listening-state.ts â†’ listening-state.test.ts. Cover pre-start retry, first confirmed playback, interruption, same-tab recovery, and absence of ordinary replay after start.
  - **Database-free validation** Â· `npm test -- AudioPlayer listening-state`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T027 records interruption, reload and keyboard playback in actual browser.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

- [ ] T011 [US3] Deliver Part 1 image and Play, Part 2 three-choice row, Parts 3/4 shared players and three independent members, unchanged Part 5 semantics, and full image-based Parts 6/7. Add keyboard, focus return and responsive zoom modal, with historical fallback. Files: `src/client/features/lessons/QuestionGroup.tsx`, `src/client/features/lessons/Question.tsx`, `src/client/features/lessons/ImageZoomDialog.tsx`, `src/client/features/lessons/ImageZoomDialog.test.tsx`, `src/client/features/lessons/LessonStudy.test.tsx`. Verify 1280Ã—800 and 1024 px width, ordered reflow with no horizontal page scrolling, named controls, announced status, Escape zoom dismissal and restored trigger focus. Compare Part 5 with the historical fixture. Additional files: `src/client/features/lessons/QuestionGroup.test.tsx`, `src/client/features/lessons/Question.test.tsx`.
  - **Priority** Â· P1.
  - **Scope and traceability** Â· US3 Â· part rendering Â· FR-005 FR-010 FR-011 FR-012 FR-014 AC-06 AC-10 AC-11 Â· [TC-FG04-P01-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p01-001), [TC-FG04-P02-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p02-001), [TC-FG04-P03-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p03-001), [TC-FG04-P04-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p04-001), [TC-FG04-P05-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p05-001), [TC-FG04-P06-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p06-001), [TC-FG04-P07-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-p07-001).
  - **Depends on** Â· T009, T010, T012.
  - **Owner / reviewer** Â· FG04 client / Accessibility and FG02 reviewers.
  - **Branch / commit** Â· `feat/repair-toeic-renderers` / `feat(lessons): render all TOEIC parts by group`.
  - **Companion unit tests** Â· FG04 QuestionGroup.tsx â†’ QuestionGroup.test.tsx for independent original IDs, membership/order, one shared control, ordered pages and historical fallback. Question.tsx â†’ Question.test.tsx for callback ID, selected state, disabled behavior and protected feedback. ImageZoomDialog.tsx â†’ ImageZoomDialog.test.tsx for Escape/focus. LessonStudy.test.tsx supplements direct companions.
  - **Database-free validation** Â· `npm test -- QuestionGroup Question ImageZoomDialog LessonStudy`. Record changed rule, companion assertion, actual result and source SHA. **Staging** Â· T027 records all seven Parts and approved accessible layout evidence.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).


Run both approved vertical slices on local fixture or authorized isolated V6 paths and record actual results. Verify real storage separately from mocks.

## Phase 7 ? Integration and acceptance

- [ ] T024 Wire staged config and feature handlers into existing Go router and React routing. Cover redaction, legacy clients, archived attempts and account/learner separation end to end. Add an accessible protected NEXUS form editor for draft selection/order and publication, preserving untouched default behavior. Files: `src/server/cmd/api/main.go`, `src/server/cmd/api/main_test.go`, `src/client/app.tsx`, `src/client/app.test.tsx`, `src/client/features/diagnostic/NexusFormEditor.tsx`, `src/client/features/diagnostic/NexusFormEditor.test.tsx`, `src/server/modules/lessons/attempts/journey_test.go`. Keep navigation and media wiring as two responsibilities under T024. Keep live registration disabled until T036 passes. Add `src/server/modules/lessons/delivery/private_media.go` with `src/server/modules/lessons/delivery/private_media_test.go` to share scoped delivery for preflight and pinned attempt resources. Preserve legacy JSON routes. Keep fixture-only composition separate from T031 SQL execution. Route new mutations through existing session and cross-origin middleware. The NEXUS editor must refresh, review, explicitly rebase, and publish with the returned token. Never auto-retry publication. Additional files: `src/server/cmd/api/main_unit_test.go`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· cross-feature assembly Â· FR-001 FR-006 FR-008 FR-012 FR-014 AC-03 AC-04 AC-12 AC-14 Â· [TC-FG03-VERSION-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-version-001), [TC-FG03-INVALID-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-invalid-001), [TC-INT-DISCLOSE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-disclose-001), [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001), [TC-FG04-GRADE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-grade-001).
  - **Depends on** Â· T017, T019, T021, T022, T023, T029, T011, T012.
  - **Owner / reviewer** Â· Integration lead / Independent cross-FG reviewer.
  - **Branch / commit** Â· `feat/repair-integrated-routes` / `feat(repair): compose repaired service and client routes`.
  - **Placement-aware navigation (FG06/FG04)** Â· Register the T021 learner read behind session and role guards. Update `src/client/features/world/SectorPage.tsx` and `src/client/features/world/SectorPage.test.tsx` to use it. Teaching opens the reader without a graded Start. Questions open preparation and Start only through that flow. Preserve layout and existing resume/review links. Test direct access denial, stale placement and retained attempts in the Go router and T031 journey cases.
  - **Authenticated media integration (FG02/FG04)** Â· Wire T029's live upload adapter and version-pinned private byte delivery behind the existing guards. Assert returned byte equality or matching SHA-256 before and after replacement. Preserve legacy JSON responses. Record fake-provider, T035-backed SQL and T036-backed storage results separately.
  - **Companion unit tests** Â· Go cmd/api/main.go â†’ planned main_unit_test.go uses fake handlers to prove origin, role and route guards and that live registration is disabled until the capability gate is satisfied. Pair private_media.go with private_media_test.go for authorized bytes, wrong owner or version, protected review denial before submission and pinned playback after replacement using actual response byte equality or SHA-256. Existing main_test.go and attempts/journey_test.go are SQL integration under T031. TS client/app.tsx â†’ app.test.tsx and NexusFormEditor.tsx â†’ NexusFormEditor.test.tsx cover route/role boundaries, 409 refresh and explicit retry.
  - **Database-free validation** Â· `go test ./server/cmd/api ./server/modules/lessons/attempts ./server/modules/lessons/delivery` and `npm test -- app NexusFormEditor SectorPage`. Record changed rule, companion assertion, actual result and source SHA. Run any SQL-backed coverage separately under T031 after T035. **Staging** Â· T027 verifies authorized routes and historical comparison on QA fixtures.
  - **Documentation** Â· [TRACEABILITY_MATRIX.md](../../../docs/test/littlebird-repair/TRACEABILITY_MATRIX.md).

- [ ] T031 Run all planned SQL-backed integration and concurrency suites only after T035. Use pinned V6 fixtures to verify schema compatibility, both MVP journeys, NEXUS publication races and explicit rebase, placement rollback, retention, and historical review. Files: `src/database/unified_schema_test.go`, `src/server/cmd/api/main_test.go`, `src/server/modules/lessons/attempts/journey_test.go`, `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· FR-012, FR-014, FR-015 Â· QA/DB Â· authorized V6 catalog, SQL compatibility, replays and failures.
  - **Depends on** Â· T024, T030, T035, T016.
  - **Validation and evidence** Â· Run the verified isolated SQL invocation in quickstart. Capture receipt, actual case results/skips, migration and isolation evidence. Run mocked media and local browser regression separately from live provider verification.

- [ ] T036 Verify the private immutable media capability for real registration on an authorized isolated object target. Files: `src/specs/006-littlebird-toeic-repair/contracts/http.md`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`.
  - **Priority** Â· P0.
  - **Scope and traceability** Â· FR-005, FR-006, FR-009, FR-014 Â· FG02/DevOps Â· CHK005/010/011/022 and H2 Â· TC-FG02-ASSETBIND-001.
  - **Depends on** Â· T003.
  - **Owner / reviewer** Â· Media owner and FG02 / Security reviewer.
  - **Validation and evidence** Â· Record applicable credential containment, authorized storage scope, private unauthenticated-denial result, conditional create and overwrite denial, byte-integrity check, policy retention and approved same-origin delivery. No protected storage probe without owner approval. If unverified, record BLOCKED for real registration only. Existing-resource selection and fake-provider implementation remain eligible.

- [ ] T032 Establish recovery readiness and applicable credential containment before protected release operations. Record owner-attested credential containment, compatible prior immutable image/digest and catalog, approved publication compensation, permitted data compensation and retained history/resource checks. Files: `docs/test/littlebird-repair/STAGING_VERIFICATION.md`. Establish readiness before protected operations. Record a recovery rehearsal without requiring an accepted rollout. Use T035 if the rehearsal runs SQL-backed tests.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· FR-014, FR-015 Â· Release/DB Â· containment and recovery readiness, including a compatible digest and reviewed compensation.
  - **Depends on** Â· T001.
  - **Validation and evidence** Â· Release and DB owners review receipts and isolated rehearsal. Independently safe local work remains eligible.

- [ ] T033 Authorize staging integration before any deploy-capable merge. Verify inherited V6 approval and demonstrate enforced deploy hold before merge, including webhook/environment protection and alternate paths. Files: `.github/workflows/deploy.yml`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· FR-014, FR-015 Â· Repository/Release Â· approved inherited V6 integration and proven pre-merge hold.
  - **Depends on** Â· T002, T031, T032, T036.
  - **Validation and evidence** Â· Capture owner approval, CI evidence and hold enforcement. Block integration if its merge can bypass the hold.

- [ ] T025 Review the read-only receipt and schema parity. Use zero writes if correct form exists, separately reviewed form-only DML if coverage is sufficient and the default is absent, and approved insert-only fixture DML only for verified shortages. Record exact approval and before/after IDs, repeat/no-op evidence and rollback receipt. Stop if missing access, coverage or authorization. Files: `src/server/cmd/nexusprovision/main.go`, `src/server/cmd/nexusprovision/main_test.go`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`. Before staging audit or apply verify authorized staging identity, catalog, ledger and applicable credential containment. Require separate data approval for any write. The operator CLI does not start the application or the migrator.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· approved staging data Â· FR-007 FR-008 FR-014 FR-015 AC-01 AC-04 Â· [TC-FG03-AUDIT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-audit-001), [TC-FG03-NOOP-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-noop-001), [TC-INT-DML-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-dml-001), [TC-INT-DRIFT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-drift-001).
  - **Depends on** Â· T016, T033.
  - **Owner / reviewer** Â· Authorized staging operator / FG03 / Independent DB and data reviewers.
  - **Branch / commit** Â· `docs/repair-provision-evidence` / `docs(staging): record approved NEXUS provisioning evidence`.
  - **Validation and evidence** Â· Use previously recorded T031 disposable apply/replay/compensation results. Execute authorized read-only staging coverage review and approved apply only if needed. Record exact approval and actual no-op or DML evidence.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

- [ ] T034 Approve exact candidate startup and deployment before webhook invocation. Verify candidate SHA/digest, embedded up SQL inventory, database identity, applied ledger, catalog compatibility, zero pending SQL and recovery receipt. Files: `.github/workflows/deploy.yml`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· FR-014, FR-015 Â· Release/DB Â· exact digest and approved DB ledger, zero pending SQL, and recovery readiness before webhook.
  - **Depends on** Â· T033, T025.
  - **Validation and evidence** Â· Record release and DB owner approval tied to candidate evidence. Verify denial if any evidence is missing or differs.

- [ ] T026 Record reviewed PR authorization, required CI and evaluated SHA, GHCR immutable digest, Coolify webhook receipt, and actual running digest and OCI revision as distinct evidence. Confirm no pending startup SQL and unchanged catalog before rollout. Reject static-only health or SHA/digest mismatch. Follow the existing pipeline. Files: `.github/workflows/test.yml`, `.github/workflows/lint.yml`, `.github/workflows/deploy.yml`, `docker/Dockerfile`, `docker/entrypoint.sh`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`. Use only the candidate approved by T034. Record CI, registry, webhook and running identity separately. A failure or blocked verification can trigger T028.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· PR and deployment evidence Â· FR-014 FR-015 Delivery gate Â· [TC-INT-SCHEMA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-schema-001), [TC-INT-CI-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-ci-001), [TC-INT-DEPLOY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-deploy-001).
  - **Depends on** Â· T034.
  - **Owner / reviewer** Â· Authorized DevOps operator / Independent release and DB reviewers.
  - **Branch / commit** Â· `docs/repair-deploy-evidence` / `docs(staging): record running image and rollout gates`.
  - **Validation and evidence** Â· Use the evidence from T033/T034 and execute only authorized rollout. Verify running digest, revision, backend health and authenticated DB-backed response. Evidence is distinct from E2E acceptance.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md).

- [ ] T027 Run only authorized real staging test cases on the verified deployment, including ten-slot default and count, profile placement, role controls, authoring and teaching, each Part, independent saves, media CORS/MIME/cache, replay limitations and public/private boundaries. Link each actual result, timestamp, SHA, image, evidence and defect; preserve blocked status. Files: `docs/test/littlebird-repair/TEST_CASES.md`, `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`, `docs/test/littlebird-repair/BUG_REPORTS.md`, `docs/test/littlebird-repair/STAGING_VERIFICATION.md`.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· real-server acceptance Â· FR-001â€“FR-015 AC-01â€“AC-15 Delivery gate Â· [TC-FG01-CREATE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-create-001), [TC-FG01-DISABLE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg01-disable-001), [TC-FG02-TEACH-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-teach-001), [TC-FG03-DEFAULT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-default-001), [TC-FG03-AUDIT-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-audit-001), [TC-INT-CORS-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-cors-001), [TC-INT-MEDIAFAIL-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-mediafail-001), [TC-INT-DISCLOSE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-disclose-001), [TC-INT-DEPLOY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-deploy-001).
  - **Depends on** Â· T026.
  - **Owner / reviewer** Â· QA / all FG owners / Independent integration reviewer.
  - **Branch / commit** Â· `test/repair-staging-acceptance` / `test(staging): record real-server acceptance evidence`.
  - **Validation and evidence** Â· Use T031 local evidence and run authorized real staging cases on the exact candidate. Capture actual case status, immutable digest, redacted proof and defects. Failed or blocked E2E can trigger T028 without any E2E PASS.
  - **Documentation** Â· [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md), [BUG_REPORTS.md](../../../docs/test/littlebird-repair/BUG_REPORTS.md).

- [ ] T028 Execute separately authorized recovery when a rollout verification gate fails or is blocked using prior compatible immutable digest, explicit schema/migration parity and smoke E2E. Reconcile only approved, scoped compensation and record retained or residual fixtures. Preserve retained attempts and public assets and record residual fixtures. Files: `docs/test/littlebird-repair/STAGING_VERIFICATION.md`, `docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md`, `docs/test/littlebird-repair/BUG_REPORTS.md`. Conditional trigger: rollout identity mismatch, health failure, or failed/blocked acceptance after rollout. No successful T026 or T027 prerequisite. Separate compatible image rollback, approved new publication/withdrawal, and authorized data or asset compensation. No down migrations.
  - **Priority** Â· Release gate.
  - **Scope and traceability** Â· Cross-cutting (US1â€“US4 where applicable) Â· rollback and cleanup Â· FR-006 FR-007 FR-014 FR-015 Delivery gate Â· [TC-INT-DML-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-dml-001), [TC-INT-R2CLEAN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-r2clean-001), [TC-INT-ROLLBACK-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-rollback-001), [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001).
  - **Depends on** Â· T032.
  - **Owner / reviewer** Â· Authorized DevOps / QA operators / Independent DB and release reviewers.
  - **Branch / commit** Â· `docs/repair-recovery-evidence` / `docs(staging): record recovery and scoped cleanup`.
  - **Validation and evidence** Â· Verify authorization, compatible digest and zero pending SQL before any protected restart. Independently record recovery outcome and retained attempts/media. A SQL-backed rehearsal requires T035. Archive or retain uncertain fixtures.
  - **Documentation** Â· [STAGING_VERIFICATION.md](../../../docs/test/littlebird-repair/STAGING_VERIFICATION.md), [TEST_EXECUTION_RESULTS.md](../../../docs/test/littlebird-repair/TEST_EXECUTION_RESULTS.md).

## Recommended implementation batches

1. **Foundations and first data-free units.** Complete T001 and T002. Run config and fixture preparation in parallel when ready. T030 owns generation of compliant build evidence and follows T002 because both touch lint CI. T035 can verify the isolated target independently.
2. **Account, shared attempts and content foundations.** T018 and T012 can run alongside T005 where write paths are disjoint. T006-A through T006-J then run in order over shared compiler/codec contracts; none are independently parallel. T019 follows the account API. T007 follows completed T006 and owns atomic publication; T023 can proceed after T006 and owns the shared teaching guard before T008 touches Prepared Start.
3. **NEXUS, authoring and placement.** T013 â†’ T014 â†’ T015 covers selection, concurrency and pinned diagnostic persistence. T016 can proceed after the form contract. T020 and T021 can run in parallel against the draft and placement contracts. T029 owns media binding UI files first, then T022 completes draft and placement integration. Prove the default from fixtures first. Real slot coverage and live registration remain separate from fixture success.
4. **Delivery and end-to-end checks.** T008 â†’ T009 and the independent T010 feed T011. T017 follows T009 and T015. Compose routes and both local vertical slices in T024. Run integrated SQL under T031 only after T035. Use the same saved cases to run browser regression at both widths. T036 is the independent proof gate for live media registration.
5. **Protected release.** Establish T032 recovery readiness and applicable containment. With integration, provider and hold evidence, approve T033. Review the staging default under T025, then approve the exact candidate under T034. Verify rollout in T026 and real E2E in T027. On failed or blocked verification after rollout, use authorized T028 recovery without a PASS dependency.

## Companion unit test and gate checks

The task mappings distinguish planned companion files from existing ones. Every changed Go or TypeScript business rule requires a colocated unit assertion for normal, boundary, denial and failure behavior, including expected writes or no writes. Attach actual command, result, source SHA and rule-to-test mapping. Integration and manual cases supplement the companions. New rules discovered during implementation require their own direct mapping before review.

| Case | Tasks | Requirement |
| --- | --- | --- |
| [TC-FG02-MIX-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-mix-001) | T006-B, T006-C, T006-E, T006-H, T006-I, T020 | FR-003, FR-005, AC-06 |
| [TC-FG02-COMPILER-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-compiler-001) | T006-A, T006-D, T006-E, T006-I, T007 | FR-005, FR-006, AC-08 |
| [TC-FG02-ROLLBACK-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-rollback-001) | T007, T020, T031 | FR-004, FR-006, AC-08 |
| [TC-FG02-P3P4-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-p3p4-001) | T006-D, T022 | FR-005, AC-06 |
| [TC-FG02-PASSAGE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-passage-001) | T006-D, T022 | FR-005, FR-006, AC-06 |
| [TC-FG02-TEACH-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-teach-001) | T006-C, T006-G, T023, T027 | FR-003, FR-004,, AC-07 |
| [TC-INT-DISCLOSE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-disclose-001) | T006-F, T008, T023, T024, T027 | FR-003, FR-005, FR-014 |
| [TC-INT-HISTORY-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-history-001) | T006-A, T006-H, T006-I, T007, T031 | FR-003, FR-006, FR-014 |
| [TC-INT-SCHEMA-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-schema-001) | T001, T002, T006-J, T031 | FR-014 |
| [TC-FG02-LEGACYSTART-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-legacystart-001) | T023 | FR-003, FR-014 |
| [TC-FG06-SECTOR-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg06-sector-001) | T021, T024, T031 | FR-003, FR-004, FR-009, FR-014, SC-002 |
| [TC-FG02-ASSETBIND-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg02-assetbind-001) | T029, T024, T036 | FR-005, FR-006, FR-009, FR-012 |
| [TC-FG03-DRAFTLOCK-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-draftlock-001) | T014, T024, T031 | FR-008, FR-012 |
| [TC-FG03-DIAGSTORE-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg03-diagstore-001) | T015 | FR-008, FR-012, FR-014 |
| [TC-FG04-TEARDOWN-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-fg04-teardown-001) | T009 | FR-009, FR-010 |
| [TC-INT-RELEASEHOLD-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-releasehold-001) | T032, T033, T034, T026 | FR-014, FR-015 |
| [TC-INT-RECOVERYFAIL-001](../../../docs/test/littlebird-repair/TEST_CASES.md#tc-int-recoveryfail-001) | T032, T028 | FR-014, FR-015 |

## Revised execution phases and acceptance boundaries

| Phase | Primary ownership and work | Dependencies and acceptance |
| --- | --- | --- |
| 0 | Supporting foundation T001?T004, T030, T035 | Preserve recorded evidence. Require a fresh T035 receipt for each SQL execution. |
| 1 | FG01 T018/T019 | UI can proceed against the agreed API while backend lifecycle and concurrency tests proceed. |
| 2 | FG02 T005, T006, T007 | T005 is partial: preserve ordinal and FG02 metadata evidence, add export difficulty parsing and persistence. T006-D requires ordered images for new Parts 6/7. T006-E must exercise no-manifest Part 5 through the canonical path, reject missing explicit grouping elsewhere, and verify importer parity and immutable retries. T007 owns commit/rollback and concurrent publication. |
| 3 | FG02 T020/T022/T029 and FG06 T021 | T020 owns stale draft writes. T021 may design and test its placement port independently; integrated publication uses T007. T022 depends on stable draft, media and placement contracts. |
| 4 | FG04 T006-F/G, T023, T008/T009/T012 | T006-F/G supply Lesson detail, simple rendering and the legacy Start guard. T023 owns broader reader routing and discovery. T008 owns prepared Start. |
| 5 | FG03 T013?T017 | Validate the ten slots on fixtures first. Verify actual source coverage before provisioning. |
| 6 | FG04 T010/T011 | Use shared attempt and media contracts. |
| 7 | Integration T024/T031 and separately authorized release gates T025?T028, T032?T034, T036 | Link named tests and actual outcomes. |

External Part tips format/real-data verification is deferred. T006-H is not applicable.

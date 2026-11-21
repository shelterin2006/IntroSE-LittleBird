# Implementation Plan: FG04 Lessons, Questions, and Answer Validation
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

**Branch:** `docs/foundation-spec-plan` | **Date:** 2026-11-12 | **Revised:** 2026-11-16 | **Spec:** [spec.md](spec.md)

**Owner:** Nguyễn Diệp Thân | **Status:** Draft proposal; upstream contracts, assigned Jira and technical review remain unresolved.

## Summary
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

Deliver a reusable engine for nine TOEIC question formats across Parts 1-7, all with SINGLE_CHOICE answers and one canonical Question Level from Lv1-Lv10. The level catalog uses contiguous cumulative EXP thresholds and reaches Night City Legend at 7,500 EXP; it classifies content without defining EXP awards. Group/resource presentation is separate from one deterministic question-level grader. Start/save/submit services preserve immutable question, option, group and resource versions. Finalization stores base feedback and any FG03 diagnostic extension atomically. Follow the requested order: backend logic without a database, database integration and data loading, then learner UI.

## Technical Context
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

- Baseline from repository-root `requirements.txt`: Go 1.27/toolchain go1.27.3; TypeScript 6.0.3 strict; React/React DOM 19.3.1; Node.js 24.22.x; Vite 8.3.6. Phaser is unnecessary for this DOM question interface.
- The checked-in shared Go module is `src/go.mod` (module `littlebird`) with `go 1.27` and `toolchain go1.27.3`; FG04 packages live below `server/modules/lessons/` and reuse the existing chi/httpx/auth scaffolding. The production API currently opens PostgreSQL, while the database-free FG04 slice uses a separate local/test harness. The React browser SPA already exists under `client/`.
- PostgreSQL 18 now runs through the disposable `database/compose.yaml`; pgx v5 and the repository migration runner implement the reviewed lock/transaction approach recorded in `research.md`. FG03 `foundation-v1` placement now joins the same result transaction, and the production router's FG01 database-session/role/ownership/origin matrix is covered by integration tests.
- The learner UI reuses React Router 8.5.1 and the existing credentialed `fetch` wrapper; no client query/cache library is introduced. Component tests use the lockfile-resolved Vitest 5.1.1, Testing Library React 16.3.3, user-event 14.6.13 and jsdom 29.1.1. These choices still require peer review before release.
- The project does not use Figma for this feature. The learner UI follows the established implementation, design tokens and interaction language already present in `client/`, including `client/styles.css` and the merged `client/public/prototype/story.html`; a separate Figma artifact is not a T041 prerequisite.
- Native audio and structured DOM documents/images handle shared resources, pauses/replay, blanks and insertion. No waveform, speech recognition, automatic TTS, timer or runtime question generator is needed.
- Unit tests exercise structural validation, projection, grading and lifecycle without database access. Contract tests exercise actual serializers. Real PostgreSQL integration tests now prove constraints, locks, rollback, concurrent finalization, atomic diagnostic placement, all-format save/submit/replay and restart durability. Vitest component cases cover all nine renderers, save-state races, immutable feedback and score-estimate disclosure; full browser E2E/manual/accessibility evidence remains pending.
- Proposed budgets: audio <2s, navigation <1s, ordinary API <500ms. Agree workload/percentile/network/device before acceptance; no measured claim.
- Keep FG03 baseline two lessons/six questions separate from expanded FG04 fixtures: nine formats, minimum nine groups/19 items plus another complete Part 3 group for both speaker counts (ten groups/22 items), with additional negative/document/competency variants. No full mock or production bank requirement.

## Constitution Check
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

| Gate | Outcome | Evidence / follow-up |
| --- | --- | --- |
| Scope and ownership | Unresolved | Canonical FG04 boundary preserved; all Parts required by Project Plan; Jira and upstream educational/content decisions not evidenced |
| Technical decisions | Unresolved | Required baseline retained; shared interfaces, PostgreSQL, dependencies, layout and build compatibility require review |
| Structure and documentation | Satisfied for proposal only | FG04 Markdown synchronized, PDF submission exports refreshed; AI log handoff remains outside writable workspace |
| Validation | Automated implementation suite passed | FR-001-FR-036 and SC-001-SC-009 mapped in quickstart; browser/manual/human/release gates remain explicit |
| Security/accountability | Implemented locally; unresolved for rollout | Server projections, ownership, media/cache disclosure, real database sessions and atomicity pass local integration tests; independent review/staging remain pending |
| Delivery/review | Unresolved | Task branches from staging, independent PR review, staging evidence and release promotion still required |
| Product quality | Partially measured | Component playback/navigation/resource retry and diagnostic policy tests pass; full browser accessibility/desktop/performance protocols remain pending |

This proposal does not grant implementation, merge or release clearance or claim exceptions to the Constitution.

## Project Structure
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

Within repository `src/`: the shared module manifest is `go.mod`; FG04 uses `server/modules/lessons/{content,delivery,attempts,grading,persistence,testsupport}/`, `server/cmd/fg04dev/`, `client/features/lessons/`, `contracts/`, `database/{migrations,seeds}/` and `tests/e2e/`. References in tasks.md are relative to this source workspace. Existing feature design documents remain under `specs/004-fg04-lessons-validation/`.

## Phase A: Backend Logic and Contracts Without Database
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

1. Review FG02 content/group/resource/protected-field extensions and the implemented FG03 grouping/playback/`foundation-v1` placement integration. Finalize transport/result schemas and content enums. No competing FG02 authoring interface is implemented here.
2. Define domain validators, learner-safe projections, immutable attempt manifest and one grader. Separate format from answerType; Parts 1/2 expose labels without protected option text.
3. Define transaction-scoped content/attempt/result interfaces. Provide server-only deterministic fixtures and an atomic rollback-capable memory test adapter, injected identity/clock/IDs and no production auth bypass.
4. Implement published list/detail and start/read/save/submit through those interfaces. Retain complete group membership or explicitly declared subsets, all original versions and one result. FG03 derives placement before the same finalization commits.
5. Prove deterministic grades, aggregate arithmetic, disclosure, ownership, invalid content rejection, lifecycle and memory-adapter rollback. Memory serialization is not evidence of SQL concurrency/durability.

**Tasks:** T001-T025. The pure grader can start after domain/fixture types; no running database or seed prerequisite is introduced.

## Phase B: Database Integration and Explicit Data Loading
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

1. Review database version/tooling and actual FG01/FG02/FG03 schema ownership. Shared FG02 content changes must land separately; FG04 does not create competing content tables.
2. Apply attempt/result migrations and constraints for versioned group/question/resource memberships and selected options. Resolve retention of immutable media/documents with FG02.
3. Implement SQL adapters for the previously tested transaction interfaces. Start locks target and source content in deterministic order; save/submit lock the same attempt row. Persist complete base/diagnostic feedback and state in one commit.
4. Load original/licensed expanded format fixtures through the reviewed FG02 provisioning path, explicitly separate from FG03 sample data. Refuse fixture loading in production; reruns preserve counts and learner-owned data.
5. Run real multi-connection concurrency, rollback, schema, retention and restart tests; the local suite now wires real FG01 database-session/origin protection and the FG03 placement extension. Independent review, staging and release checks remain gates rather than stub-based passes.

**Tasks:** T026-T040. Migration, adapters and seed are separate tasks; preserve backend service logic while replacing storage adapters.

## Phase C: Learner UI and Acceptance
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

Render shared audio/photos/graphics and structured single/multiple documents in original order. Provide Parts 1/2 label-only choices, Part 5/6 blanks, Part 7 insertion/cross-passage access, navigation, confirmed-save states, keyboard playback and resource retry. Untimed lessons permit pause/resume/replay; diagnostics obey reviewed FG03 policy. Submit coordinates pending saves; feedback shows reconciled counts/skill/Part results and post-submit review resources.

**Tasks:** T041-T050. Record review of the in-client design, browser/E2E/manual outcomes, accessibility, disclosure, performance conditions, staging/release and recovery evidence. Do not claim the complete FG01-FG08 project MVP from this FG04 increment.

## Complexity and Open Decisions
Performed by: OpenCode (original draft), Codex (design revision) | Reviewed by: Pending peer review | Edited by: Codex

One content validator/projection boundary, one shared attempt service, one pure grader and interchangeable persistence adapters are implemented. No policy exception is requested. FG02 rights/human educational review, production media delivery, full browser diagnostic acceptance and release operations remain explicit review items. See [research.md](research.md), [data-model.md](data-model.md), [contracts/http.md](contracts/http.md), [tasks.md](tasks.md) and [quickstart.md](quickstart.md).

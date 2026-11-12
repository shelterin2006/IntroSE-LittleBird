# Implementation Plan: FG04 Lessons, Questions, and Answer Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Branch:** `docs/foundation-spec-plan` · **Date:** 2026-11-12 · **Spec:** [spec.md](spec.md)

**Owner:** Nguyễn Diệp Thân · **Status:** Draft design; implementation blocked on unresolved gates.

## Summary
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Build published lesson delivery, learner question/audio/feedback screens, and shared attempt persistence/validation used by FG03 diagnostics. A pure grading function handles item correctness; an FG03 extension calculates placement before the same submission transaction commits.

## Technical Context
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- **Language/Version:** Go 1.27/toolchain go1.27.3; TypeScript 6.0.3 strict; React/React DOM 19.3.1; Node.js 24.22.x; Vite 8.3.6 from root baseline.
- **Primary Dependencies:** Go baseline and browser audio; PostgreSQL driver/migrations and frontend query/router/test packages require exact reviewed manifests. No Phaser needed for question UI.
- **Storage:** Planned PostgreSQL, shared lesson/diagnostic attempts and immutable question membership; version pending.
- **Testing:** Planned Go grading/state-transition tests, transactional database tests, response-contract and UI/E2E checks. Actual application tooling is not installed.
- **Target Platform / Project Type:** Desktop browser learning SPA with Go JSON service, same-origin deployment proposed.
- **Performance Goals:** Audio-start <2s, page change <1s and ordinary API <500ms are unmeasured proposals; record network/device/workload and agreed distribution before acceptance.
- **Constraints / Scale:** Single choice; two lessons/six sample questions; no free-text validation, timed full exam, rewards or AI hint engine.

## Constitution Check
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Gate | Pre / post outcome | Evidence and follow-up |
| --- | --- | --- |
| Scope and ownership | Unresolved / unresolved | Canonical FG04, Thân; acceptance cases in spec; assigned Jira missing. |
| Technical decisions | Unresolved / unresolved | Required baseline retained; database/tooling and proposed layout await approval/compatibility checks. |
| Structure and documentation | Satisfied / satisfied for draft | Spec Kit-generated design structure, attribution, PDF exports; no application scaffold claimed. |
| Validation | Satisfied for plan / unresolved for implementation | Grading/concurrency/access cases defined; not run against application code. |
| Security and AI accountability | Satisfied for draft / unresolved for rollout | No client-trusted score/key, owner guards, AI log; concrete auth integration pending. |
| Delivery and review | Unresolved / unresolved | Existing docs branch from staging; Jira, review, CI/staging acceptance pending. |
| Product quality | Satisfied for plan / unresolved for acceptance | Keyboard/focus, 24px question text, contrast, browser/audio/reliability checks planned, not measured. |

**Gate result:** No implementation or merge clearance. Proposed locking semantics resolve design ambiguity but do not certify a database implementation.

## Project Structure
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Documentation (this feature)

`src/specs/004-fg04-lessons-validation/`: spec, plan, research, data model, contracts, quickstart, and checklist. This is Phase 1 design, not a generated task list or implementation.

### Source Code (repository root)

Proposed: `src/server/modules/lessons/{delivery,attempts,grading}/`, `src/client/features/lessons/`, `src/contracts/`, `src/database/migrations/`, `tests/{unit,integration,contract,e2e}/`. Keep existing tooling; reconcile naming with frontend ADR before scaffolding.

## Phase 0 — Research
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

[research.md](research.md) documents authoritative grading, result durability, serialized writes, and immutable content integration. Thân and Ngọc must review the atomic grading/placement extension contract together.

## Phase 1 — Design and Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Freeze [data-model.md](data-model.md) and [contracts/http.md](contracts/http.md), particularly result shape, state transitions and concurrency behavior.
2. Define pure grading tests for correct/incorrect/unanswered and malformed membership/option inputs; define contract tests proving key-free pre-submit responses.
3. After approvals, implement transactional attempt creation, saved-answer writes, submission and stored result reads. Serialize answer saves and submission using an attempt-row lock; never grade from a client payload.
4. Lock relevant lesson/diagnostic availability while starting; copy item membership atomically. Archive either follows a successful start or causes a clear rejection.
5. Build learner screens, audio errors, save confirmation/retry and feedback; integrate FG01 identity, FG02 published items, and FG03 diagnostic result extension.
6. Run [quickstart.md](quickstart.md), including concurrent save/submit and repeated submit. Record test commands/outcomes under `docs/test/` and verify on staging before full milestone release.

## Complexity Tracking
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

No exception is requested. One shared attempt service and pure grader avoid duplicated diagnostic infrastructure; PostgreSQL transaction/lock behavior must still be proved by integration tests.

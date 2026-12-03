# Implementation Plan: FG05 — Progress / EXP / Skills / Level

**Branch:** `feat/fg05-progress-exp` from `staging` · **Date:** 2026-11-28 · **Input:** [Tech T04 / P0](spec.md)

## Summary and technical context

### Extension design: question → result → profile → next activity

The original T04 backend below already exists on this branch. The new work connects it to the learner journey and adds a deterministic recommendation read. See [ranking decisions](research.md), [read models](data-model.md), [HTTP contract](contracts/study.md) and [acceptance fixtures](quickstart.md). This is a design, not implementation evidence.

1. In `src/client/features/lessons/AttemptStudy.tsx`, show confirmed answered/total between questions. In `AttemptFeedback.tsx`, pair stored item feedback with the reward for **that attempt** and a link to `/learn/profile`. Refresh on navigation/reload; do not infer a reward by subtracting two profile totals.
2. Extend the learner DTO in `src/client/features/world/progress-api.ts`. In `src/client/features/profile/ProfilePage.tsx`, show the server's level name, EXP and next threshold, Listening/Reading aggregates and all seven existing chip rows from `sectors.ts`. Keep the latest diagnostic breakdown separate. No derived fields enter the editable profile PATCH or increment `profileVersion`.
3. Implement the ranking in `src/server/modules/lessons/progress/`, reading owner-scoped inputs in `persistence/postgres/`. Add one private recommendation read and one attempt-scoped reward read; extend summary fields additively. The profile links to existing lesson routes. A recommendation failure gets a local retry without preventing profile reads/edits.
4. Use Go, chi, pgx and PostgreSQL in the existing API; React 19.3.1, strict TS 6.0.3, Vite 8.3.6 and Node 24.22.x on desktop. No extra worker, ML model or client-side grading. No new migration for this extension. Go/Vitest and real PostgreSQL cover the API-to-profile boundary.

### Extension constitution checks (before research → after design)

| Gate | Assessment |
| --- | --- |
| Scope/ownership | The requester confirmed [SCRUM-44](https://nguyendiepthan.atlassian.net/browse/SCRUM-44) covers US4–US6, with Huynh Thanh Phuc accountable, and authorized implementation of `study-v1`. The existing [Hero sheet design](../../../docs/analysis-and-design/ui-design/ui-design.md) supplies the profile layout and components; the course Figma reference still needs verification before release. |
| Technical choices | Existing stack → same stack, read-only projections, deterministic v1 rules; see research. |
| Structure | Existing modules and feature folder → keep those locations; update `docs/test/fg05-progress-manual-tests.md` and course submission exports at delivery. |
| Validation | Companion tests required → map scenarios in quickstart to unit, HTTP, database and rendered UI tests. |
| Security | Private goals/results and untrusted browser → derive owner from session, restrict projections, apply `private, no-store` on the two new reads, and exercise the [spec security checks](spec.md#security-requirements). No AI service or additional secrets. Record AI assistance in contributor AI-LOG and PR. |
| Delivery | Task branch from staging → implementation checks and independent PR review into staging, staging smoke test then release review; coordination and validation remain pending. |
| Product quality | Desktop usability and read latency applicable → check keyboard operation, text labels, null vs zero, layout at 1024 px, supported desktop browsers, and record timings with representative catalog/attempt data; 500 ms API is a proposed target, not measured here. Review profile changes against Figma before shipping. |

No complexity exception is needed. The original delivery plan and its evidence follow.

Use `lesson_attempts` and `attempt_results` as the source of history; add a reward ledger per learner and lesson. Extend `GET /api/v1/progress/me` while retaining `lessons` and `parts` for existing clients. Add a paginated history API. Stack: Go 1.27 / toolchain go1.27.3, chi, pgx, PostgreSQL and Go `testing`. Add no dependency or service.

## Priority: persist lesson completion and history

1. Use the existing FG04 submit transaction as the single write point. Commit `submitted_at` and the graded result together; history must not depend on whether an attempt earned EXP. Read eligible existing attempts directly, without copying or backfilling history.
2. Use `lessons[].submittedCount` in the summary to identify completion. For each lesson, `lastSubmittedAttemptId` must match that lesson's first history entry when read against the same database state; use `submitted_at DESC, id DESC` in both queries.
3. Accept the feature using one learner and two content versions of a lesson: check an in-progress attempt, submit, replay, retry and archive. Compare the summary, history list and each attempt's details against the [scenarios](quickstart.md). This portion can be verified separately from the EXP policy.

## Implementation steps for all FG05

1. **DB:** add a migration pair after `0008` in `src/database/migrations/`. Add the lesson's configured 10/20/30 EXP, constraints and 10 EXP historical backfill according to [data-model.md](data-model.md); test migration on an empty DB and one containing pre-FG05 results.
2. **Writes:** extend the transaction in `src/server/modules/lessons/attempts/submit.go`, the PostgreSQL store and corresponding test doubles. After writing a lesson result, try to write the reward in the same transaction; a real error must roll back the submit. Preserve the existing replay and diagnostic branches.
3. **Reads:** in `src/server/modules/lessons/progress/` and `persistence/postgres/`, aggregate EXP and skills by owner and use `attempts.LevelForExperience`; read history using an index. Read all parts of one summary in the same PostgreSQL snapshot so a concurrent submit cannot produce an internally inconsistent response.
4. **API and tests:** retain the existing learner/session/origin middleware; compare DTOs, status codes and cursors with the [contract](contracts/progress.md). Add companion `*_test.go` files for rewards, skill/level calculations, pagination, authorization and rollback; use PostgreSQL integration tests to demonstrate uniqueness under real contention. See [quickstart.md](quickstart.md).

## Constitution check — before research and after design

These statuses describe the current design and outstanding evidence, not completed validation.
No separate before-research assessment was recorded; it cannot be reconstructed as a
contemporaneous result. The table records the current post-design review and follow-up work.

| Gate | Status and evidence or follow-up |
| --- | --- |
| Scope and ownership | **Satisfied:** FG05 / Tech T04 is linked to [SCRUM-44](https://nguyendiepthan.atlassian.net/browse/SCRUM-44). Huynh Thanh Phuc confirmed that he is the accountable owner. Acceptance scenarios are in [spec.md](spec.md). |
| Technical decisions | **Satisfied for design:** `requirements.txt` and the existing module structure establish the stack. The owner approved the [tiered 10/20/30 EXP policy](research.md) and 10 EXP legacy fallback. Verify the actual manifests, builds, lint and tests before delivery. |
| Structure and documentation | **Unresolved:** application work is planned under `src/`; add core-use-case manual cases in `docs/test/`, with the repository's course-document attribution conventions, and arrange required submission exports. |
| Validation | **Satisfied locally:** [tasks.md](tasks.md) maps companion tests to rules and records the commands and results. Manual and database evidence is in [the FG05 test record](../../../docs/test/fg05-progress-manual-tests.md). Staging verification is pending. |
| Security and AI accountability | **Satisfied locally:** [spec.md](spec.md) defines controls and checks; the local test record covers authorization, isolation and rollback. Record AI assistance in the PR's AI Assistance Disclosure section. No new environment variable is required. |
| Delivery and review | **Unresolved:** use the task branch and a PR into `staging`, the PR template, independent review, local checks, staging verification and release promotion to `main`. Record results rather than claiming them in advance. Migration coordination and recovery need verification beyond the existing deploy workflow. |
| Product quality | **Unresolved:** verify authorization, privacy, reliability and applicable performance conditions; record usability and compatibility as not applicable with a reason if the team confirms this DB/API-only scope. The sub-500 ms API target is a proposal, not a measured or approved gate. Record workload, percentiles and errors and check the history index. |

**Phase 0–1 outputs:** [decisions](research.md), [model](data-model.md), [API](contracts/progress.md), [verification](quickstart.md). DB/API/tests are outputs of the next implementation step.

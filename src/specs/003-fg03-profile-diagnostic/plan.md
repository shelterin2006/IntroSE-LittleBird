# Implementation Plan: FG03 Profile, Onboarding, and Diagnostic
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Branch:** `docs/foundation-spec-plan` · **Date:** 2026-11-12 · **Spec:** [spec.md](spec.md)

**Owner:** Lê Trần Nguyên Ngọc · **Status:** Draft design; implementation blocked on unresolved gates.

## Summary
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Deliver profile/goals persistence and screens, a six-question diagnostic journey, deterministic versioned placement, and safe repeatable fixtures. Reuse FG04's attempt/grading service. Persist placement together with final grade, not by recomputing from current rules on every read.

## Technical Context
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- **Language/Version:** Go 1.27/toolchain go1.27.3; TypeScript 6.0.3 strict; React/React DOM 19.3.1; Node.js 24.22.x; Vite 8.3.6, per root baseline.
- **Primary Dependencies:** Baseline only; database/migration and frontend test/form packages require approved manifests. No Phaser runtime needed for this slice.
- **Storage:** Planned PostgreSQL; profiles, goals, diagnostic definitions/membership, and persisted diagnostic results.
- **Testing:** Planned Go unit tests for goals/placement, database integration and UI/contract/E2E cases. No application harness currently exists.
- **Target Platform / Project Type:** Desktop SPA with Go service; current static container does not establish full-stack deployment readiness.
- **Performance Goals:** Inherit unmeasured UI/API proposals; define workload/percentiles before performance gates. Do not infer official score validity from responsiveness.
- **Constraints / Scale:** Two seeded lessons, six questions, two skills, one designated current diagnostic; fixture runner restricted to development/test.

## Constitution Check
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Gate | Pre / post outcome | Evidence and follow-up |
| --- | --- | --- |
| Scope and ownership | Unresolved / unresolved | Canonical FG03, Ngọc; profile is supporting scope. Assigned Jira link and Foundation inclusion of post-MVP diagnostic need team confirmation. |
| Technical decisions | Unresolved / unresolved | Baseline followed; database/tooling approvals pending. Proposed scoring v1 is not educational validation or content approval. |
| Structure and documentation | Satisfied / satisfied for draft | Resolved Spec Kit templates, per-feature artifacts, attribution and PDF exports. |
| Validation | Satisfied for plan / unresolved for implementation | Boundary/fixtures/flow cases specified; no application test execution claimed. |
| Security and AI accountability | Satisfied for draft / unresolved for rollout | Owner-only data, no committed credentials, environment guard and AI log planned/recorded appropriately. |
| Delivery and review | Unresolved / unresolved | Actual Jira, independent review, CI and staging acceptance missing. |
| Product quality | Satisfied for plan / unresolved for acceptance | Accessible UI, internal-guidance labels and browser/media checks defined; content approval pending. |

**Gate result:** Implementation/merge blocked. Diagnostic is explicitly requested for this Foundation design, not a claim that the Project Plan's MVP scope changed.

## Project Structure
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Documentation (this feature)

`src/specs/003-fg03-profile-diagnostic/` contains the complete draft design set; tasks follow separate review.

### Source Code (repository root)

Proposed: `src/server/modules/{profile,diagnostic}/`, `src/client/features/{profile,onboarding,diagnostic}/`, `src/database/{migrations,seeds}/`, `tests/{unit,integration,contract,e2e}/`. FG04 owns shared attempts and grading; FG01 calls an agreed profile initializer in its user-creation transaction.

## Phase 0 — Research
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

See [research.md](research.md) for placement/rule persistence, immutable diagnostic definitions, fixture safety, and current-diagnostic selection. Content rules and thresholds are proposed defaults routed for human approval.

## Phase 1 — Design and Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Agree [data-model.md](data-model.md) and [contracts/http.md](contracts/http.md) with FG01/FG04; avoid duplicate attempt tables or graders.
2. Specify tests at goal limits and exact 40%/70%/60% placement thresholds using synthetic question sets, since six items alone cannot express every boundary.
3. After gate clearance, build profile/goals and diagnostic UI against agreed mocks, then connect real owner-protected services.
4. Integrate shared attempt submission with a diagnostic-result provider inside the same transaction; persist `scoringVersion` and skill counts with grade finalization.
5. Add original/licensed playable audio and deterministic seed scenarios only after content approval; refuse production and missing local demo-password configuration before writes.
6. Run [quickstart.md](quickstart.md): reload/resume, repeated submit, foreign-user denial, repeatable fixtures and production refusal. Save evidence under `docs/test/`.

## Complexity Tracking
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

No exceptions. One immutable diagnostic version and an explicit current pointer avoid ambiguous selection; placement is a small separate service, not an adaptive planning engine.

# Implementation Plan: FG02 Content Management
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Branch:** `docs/foundation-spec-plan` · **Date:** 2026-11-12 · **Spec:** [spec.md](spec.md)

**Owner:** Tạ Đức Dũng · **Status:** Draft design; implementation blocked on unresolved gates.

## Summary
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Create relational content repositories/services, administrator CRUD forms, and transactional publication/archive. Provide immutable published content and server-only answer keys to FG04 and FG03. Published replacement content uses a distinct identity/version rather than modifying historical questions.

## Technical Context
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- **Language/Version:** Go 1.27/toolchain go1.27.3; TypeScript 6.0.3 strict; React/React DOM 19.3.1; Node.js 24.22.x; Vite 8.3.6. Root `requirements.txt` is authoritative.
- **Primary Dependencies:** Existing baseline only; PostgreSQL driver/migrations and frontend forms/router/query libraries need approved exact dependencies. The frontend ADR is a proposal, not an installed manifest.
- **Storage:** Planned PostgreSQL, with FK/uniqueness constraints and transactions; version pending.
- **Testing:** Planned Go unit/integration and response-contract tests; proposed frontend/component/browser tooling requires approval and setup.
- **Target Platform / Project Type:** Desktop-browser admin SPA and Go JSON service; no production uploads in this slice.
- **Performance Goals:** Ordinary API <500ms is an unmeasured proposal; define percentile, data size, and workload before performance acceptance.
- **Constraints / Scale:** Initial two lessons and six questions; single-choice only; 3–4 options per question; no AI authoring or bulk import.

## Constitution Check
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Gate | Pre / post outcome | Evidence and follow-up |
| --- | --- | --- |
| Scope and ownership | Unresolved / unresolved | Canonical FG02, Dũng; spec defines scope/scenarios, actual assigned Jira link missing. |
| Technical decisions | Unresolved / unresolved | Required baseline preserved; unlisted dependencies, PostgreSQL version and path naming require ADRs. |
| Structure and documentation | Satisfied / satisfied for draft | Spec Kit artifacts use resolved templates; attribution and PDF exports included. |
| Validation | Satisfied for plan / unresolved for implementation | Publication/immutability tests defined, not executed against an application. |
| Security and AI accountability | Satisfied for draft / unresolved for rollout | Privileged DTO separation specified; media allowlist configuration needs approval; AI log maintained. |
| Delivery and review | Unresolved / unresolved | Docs branch follows naming/base; Jira, review, CI and staging evidence pending. |
| Product quality | Satisfied for plan / unresolved for acceptance | Empty/error/permission/UI cases defined; real browser/content review pending. |

**Gate result:** No implementation/merge clearance. Post-design review identifies follow-up work, not approvals.

## Project Structure
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Documentation (this feature)

`src/specs/002-fg02-content-management/`: spec, plan, research, data model, contracts, quickstart, checklist. Tasks are a later workflow step.

### Source Code (repository root)

Proposed: `src/server/modules/content/`, `src/client/features/content/`, `src/database/migrations/`, `src/contracts/`, `tests/{unit,integration,contract,e2e}/`. Preserve `.specify`/`.agents`; confirm naming against the older frontend ADR before scaffolding.

## Phase 0 — Research
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

[research.md](research.md) records proposed publication/versioning, DTO separation, safe media references, and transaction choices. Dũng reviews with Phúc/Thân before any dependent implementation.

## Phase 1 — Design and Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Freeze [data-model.md](data-model.md) and [contracts/http.md](contracts/http.md), including input bounds and publication validation, with FG03/FG04 consumers.
2. Define tests for draft CRUD, invalid keys/options/parts/audio, duplicate ordering/slugs, permission denial, and key-free learner serialization.
3. After approvals, implement transactional CRUD/publication/archive, followed by administrator forms and safe error states. Use actual contracts for mocks, not private keys embedded in client bundles.
4. Integrate FG01 guards. Serialize publication/archive versus FG04 attempt creation and lock the relevant content before validating availability.
5. Prove immutable published items and archive-safe historical attempts through [quickstart.md](quickstart.md); attach evidence under `docs/test/`.

## Complexity Tracking
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

No approved exception. Replacements use new identities to avoid a premature revision-storage subsystem; Jira/ADR and tooling gates remain blocking.

# Implementation Plan: FG01 Authentication and RBAC
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

**Branch:** `docs/foundation-spec-plan` · **Date:** 2026-11-12 · **Spec:** [spec.md](spec.md)

**Owner:** Huỳnh Thanh Phúc · **Status:** Draft design; implementation blocked on the unresolved gates below.

## Summary
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Build registration/login/logout/current-user services, opaque server sessions, server RBAC, and minimal authentication screens. Account/profile creation uses one transaction with an FG03 profile initializer, not a cross-module persistence bypass. FG01 provides `{userId,role}` to other packages.

## Technical Context
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- **Language/Version:** Go 1.27, toolchain go1.27.3; TypeScript 6.0.3 strict, React/React DOM 19.3.1; Node.js 24.22.x, Vite 8.3.6, per root `requirements.txt`.
- **Primary Dependencies:** Go standard HTTP/crypto primitives plus a maintained password-hashing implementation and PostgreSQL driver; exact unlisted dependencies await team ADR approval. No dependency installation is authorized by this plan.
- **Storage:** Planned PostgreSQL; version, driver, and migration runner require approval.
- **Testing:** Go unit/integration tests are planned; frontend Vitest/RTL/Playwright remain proposed, not installed. Current available checks are Markdown lint and Spec Kit prerequisite/script checks.
- **Target Platform / Project Type:** Desktop browser SPA and Go JSON web service, same-origin deployment preferred; current nginx image does not yet run that application.
- **Performance Goals:** Proposed dashboard <2s and ordinary API <500ms are unmeasured; percentile, workload, and acceptance conditions require agreement before gating.
- **Constraints / Scope:** Two roles; no OAuth/MFA/recovery implementation in this slice. Recovery remains required for broader product completion.

## Constitution Check
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Pre-research and post-design outcomes are the same unless noted. They are not human approvals.

| Gate | Pre / post outcome | Evidence and follow-up |
| --- | --- | --- |
| Scope and ownership | Unresolved / unresolved | Canonical FG01; Phúc owns it; spec has acceptance scenarios. Actual assigned Jira link missing. |
| Technical decisions | Unresolved / unresolved | Baseline read; session/hash/CSRF/driver ADR and compatibility evidence pending. |
| Structure and documentation | Satisfied / satisfied for draft | Existing Spec Kit templates/scripts used; feature artifacts and submission PDFs accompany the design. Proposed paths need team confirmation. |
| Validation | Satisfied for plan / unresolved for implementation | Cases below are defined; no application test harness/build exists. |
| Security and AI accountability | Satisfied for draft / unresolved for rollout | No credentials added; AI log updated. Security parameters and admin bootstrap need approval. |
| Delivery and review | Unresolved / unresolved | Existing docs branch from staging; Jira, independent review, CI and staging acceptance pending. |
| Product quality | Satisfied for plan / unresolved for acceptance | Permission/privacy/UI/browser cases defined; no execution claimed. |

**Gate result:** Not cleared for implementation or merge. Research records proposed resolutions, not exceptions or approvals.

## Project Structure
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

### Documentation (this feature)

`src/specs/001-fg01-auth-rbac/` contains spec, plan, research, data model, contracts, quickstart, and requirements checklist. `tasks.md` is not generated at the planning stage.

### Source Code (repository root)

Proposed paths: `src/server/modules/auth/`, `src/server/shared/authorization/`, `src/client/features/auth/`, `src/client/shared/session/`, `src/database/migrations/`, `tests/{unit,integration,contract,e2e}/`. Preserve Spec Kit tooling. The older ADR's frontend/backend naming remains a decision to reconcile before scaffolding.

## Phase 0 — Research
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

See [research.md](research.md). Phúc submits dependency, hash parameters, session expiry/rotation, cookie scope, CSRF, throttling, and production admin-bootstrap choices to team review. Approved decisions must precede code/dependency changes.

## Phase 1 — Design and Validation
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

1. Review [data-model.md](data-model.md) and [contracts/http.md](contracts/http.md) with FG03/FG04 owners; freeze the account/profile transaction and principal interface.
2. Plan failing business-rule tests before implementation: normalized-email collisions, validation, role injection, disabled accounts, expiry/revocation, and safe logout.
3. Implement persistence/services and then HTTP/screens only after gate clearance. Parameterize SQL; never expose/log credential material.
4. Test guest/learner/admin access, cross-owner resources, CSRF/untrusted Origin, throttling, cookie deletion and disabled-account session rejection.
5. Exercise [quickstart.md](quickstart.md), attach evidence under `docs/test/`, and coordinate staging integration before milestone release.

## Complexity Tracking
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

No policy exception is requested. Missing Jira, ADR approval, and application tooling block implementation; this draft does not waive them.

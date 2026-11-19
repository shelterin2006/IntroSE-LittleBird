# FG01 Research and Decision Proposals
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Sources and Findings
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Read root `requirements.txt`, CONTRIBUTING, Spec Kit Constitution, frontend ADR, and shared Foundation documents. Read-only research identified unapproved dependency/session choices and the account/profile transaction boundary. No runtime compatibility or benchmark claim follows from source review.

## Decisions Proposed for Review
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

| Decision | Rationale | Alternative considered |
| --- | --- | --- |
| Preserve recorded Go/React/Vite baseline | Constitution mandates root version source | Re-selecting framework: rejected |
| Opaque hashed server-session tokens in HttpOnly cookie | Simple revocation and no browser-readable session secret | Local-storage bearer token: rejected for this slice |
| Prefer Argon2id through a maintained approved library | Established password-hashing approach | Custom hashing: rejected; library/parameters not yet approved |
| Owner guards plus role guards | Admin authorization does not substitute for learner ownership | Client route checks alone: insufficient |
| Profile initializer accepts the user-creation transaction | One identity/profile outcome without cross-module SQL writes | Separate nontransactional profile creation: can leave orphaned onboarding state |
| Check account status on every authenticated request | Disablement must stop existing sessions too | Checking only at login: leaves active access |

These are proposals; precise session lifetime, idle expiry, rotation, CSRF mechanism, cookie path/domain, hash costs, throttling budgets, and admin bootstrap require an approved ADR. Phúc coordinates team approval; a technical tie-break is not blanket unilateral approval.

## Implementation Blockers
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Actual Jira assignment; PostgreSQL/driver/migration versions; app manifests/tooling compatibility; policy parameters; frontend library choices; full-stack deployment/backup/rollback plan. Research does not authorize implementation while these gates remain unresolved.

# Requirements Quality Checklist: Integrated Client Experience
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Purpose:** Reviewer-owned check of requirement clarity, completeness, consistency, security, and testability.
**Created:** 2026-11-20
**Feature:** [spec.md](../spec.md)
**Marker semantics:** `[x]` means an independent reviewer verified the requirement-quality criterion. It does not mean implementation is complete. The AI-assisted author leaves all markers unchecked pending review.

## Scope and Ownership
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK001 The specification clearly limits this feature to FG01-FG04 integration and identifies excluded prototype features.
- [ ] CHK002 FG01 identity/session/role, FG02 content, FG03 profile/diagnostic, and FG04 attempt/grading ownership do not conflict or duplicate authority.
- [ ] CHK003 `src/client` is explicitly the one production SPA and the disposition of `src/frontend` is unambiguous.
- [ ] CHK004 Every prototype screen included in scope maps to a production responsibility and independently testable journey.
- [ ] CHK005 FG02 administrator styling is required without inventing a game-world authoring workflow or changing lifecycle semantics.
- [ ] CHK006 Jira ownership, human character approval, peer review, staging, and release gates are not presented as already satisfied.

## Authentication and RBAC
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK007 Registration, explicit login, session restoration, logout, expiry/revocation, disabled account, and error states are specified.
- [ ] CHK008 The raw session token is prohibited from JavaScript/browser storage/logs and the existing HttpOnly cookie remains authoritative.
- [ ] CHK009 Client route guards are described as UX only, with server authentication/role/owner enforcement required independently.
- [ ] CHK010 Guest, learner, administrator, two-owner, disabled, expired, revoked, spoofed-field, and cross-origin cases have expected outcomes.
- [ ] CHK011 Administrators are not implicitly treated as learners and self-registration cannot choose a privileged role.
- [ ] CHK012 401, 403, and non-disclosing 404 semantics are consistent across spec and contract.

## Profile and Diagnostic Authority
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK013 Profile fields, onboarding goals, avatar metadata, and diagnostic fields are explicitly separated by authority.
- [ ] CHK014 Client-calculated assessment counts/stages are explicitly rejected as server authority.
- [ ] CHK015 The latest diagnostic result selection is deterministic and tied to one owner-scoped submitted attempt.
- [ ] CHK016 Missing evidence is represented as not assessed rather than a numeric zero.
- [ ] CHK017 FG03 output is labeled internal placement guidance rather than an official TOEIC score.
- [ ] CHK018 Legacy client-written diagnostic snapshot columns have a safe audit/migration requirement without false verification.
- [ ] CHK019 Profile concurrency, multiple diagnostics, skip semantics, reload/resume, and later scoring-version changes are covered.

## FG02 and FG04 Integration
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK020 FG02 create/edit/publish/archive and error states are complete and retain existing immutability/disclosure rules.
- [ ] CHK021 Published-only learner discovery and authoring-key isolation are explicit.
- [ ] CHK022 FG04 start/read/save/submit/resource/result behavior includes pending, confirmed, failure, retry, reload, archive, and idempotency cases.
- [ ] CHK023 Durable attempt discovery does not depend on browser storage and its projection excludes protected manifest data.
- [ ] CHK024 Foreign-owner attempt/resource/result behavior is non-disclosing and testable.
- [ ] CHK025 Prototype UI requirements do not replace authoritative FG02/FG04 content, grade, or lifecycle rules.

## Character Image Persistence
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK026 The requirement to store actual character image bytes in PostgreSQL is explicit.
- [ ] CHK027 Stable key, version, dimensions, byte length, MIME, SHA-256, alt text, provenance, status, and lifecycle constraints are defined.
- [ ] CHK028 Allowed formats, 256 KiB limit, 512×512 limit, decoded-type validation, hash verification, and idempotency are measurable.
- [ ] CHK029 Arbitrary learner upload, SVG/HTML/data URLs, and large lesson media are clearly out of scope.
- [ ] CHK030 Active selection, retired historical rendering, new-selection denial, and referenced-delete prohibition are consistent.
- [ ] CHK031 Image endpoint requirements cover MIME, length, ETag/304, `nosniff`, caching, and base64 exclusion from profile JSON.
- [ ] CHK032 Character rights/provenance and human visual approval are explicit gates.

## Security, Privacy, and Failure Handling
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK033 Threats include token theft, CSRF, role/owner spoofing, score forgery, answer-key disclosure, image confusion/abuse, cache leakage, and development bypass.
- [ ] CHK034 Protected fields and logging exclusions cover credentials, tokens, keys, transcripts/evidence, image bytes, and unnecessary personal data.
- [ ] CHK035 Failed writes are never displayed as saved and retries have defined non-duplication behavior.
- [ ] CHK036 Cross-tab logout, API boot failure, session role/status change, avatar load failure, and content archive races are specified.
- [ ] CHK037 Development fixtures/importers refuse staging/production and are not accepted as real FG01 evidence.

## Quality and Acceptance
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- [ ] CHK038 Every functional requirement is testable and maps to tasks with concrete implementation/test paths.
- [ ] CHK039 Mandatory companion unit tests cover all new/modified frontend and backend business rules.
- [ ] CHK040 Critical auth, role, profile, diagnostic, image, content, and attempt flows require real PostgreSQL integration or browser evidence.
- [ ] CHK041 Persistence acceptance clears browser storage and restarts services rather than relying on in-memory state.
- [ ] CHK042 Accessibility requirements cover keyboard, focus, semantics, announcements, non-color status, alt/fallback, reduced motion, and canvas fallback.
- [ ] CHK043 Browser/performance targets identify the required environment/workload evidence and do not claim unmeasured success.
- [ ] CHK044 Backup/restore, reversible migration, rollback, and asset/result integrity checks are included.
- [ ] CHK045 Out-of-scope prototype features cannot appear to function or persist falsely.
- [ ] CHK046 Documentation, `.env.example`, manual evidence, AI log, PDF export, independent review, CI, staging, and release requirements are present.

## Review Notes
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Record reviewer findings and links inline or in the PR.
- Any unchecked security, authority, migration, testability, or provenance item blocks implementation/merge until resolved.
- `/speckit-implement` or implementation work must not change reviewer markers to bypass this gate.

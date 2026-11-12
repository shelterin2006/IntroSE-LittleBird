# FG01 Data Model
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

## Entities and Constraints
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

Proposed PostgreSQL tables; UUID PKs and UTC creation/update timestamps. Phúc owns migrations for this package and coordinates global migration IDs.

| Entity | Fields and invariants |
| --- | --- |
| `users` | `id`, normalized `email` UNIQUE NOT NULL, `password_hash` NOT NULL, `role` CHECK learner/admin, `status` CHECK active/disabled |
| `sessions` | `id`, `user_id` FK, `token_hash` UNIQUE NOT NULL, `expires_at`, nullable `revoked_at`; index expiry and user |
| `profiles` (FG03-owned) | UNIQUE user FK and initial display name; initialized through an FG03 interface within registration transaction |

Raw passwords and opaque raw session tokens are never persisted or logged. Token digest collisions/reuse fail closed. Password/email validation precedes persistence; UNIQUE constraint remains authoritative for registration races.

## State and Transaction Rules
Performed by: OpenCode (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: OpenCode

- Registration: validate → hash → transaction creates user + profile → commit, or rollback both.
- Login: active user + verified password → new session; no implicit registration login.
- Access: session must exist, not be revoked/expired, and reference a currently active account. Check roles from authoritative identity, never request body.
- Logout: mark session revoked and clear matching cookie attributes; repeating without a session returns success without new data.
- New authentication establishes a fresh token; privilege changes require session invalidation under the final ADR. Public role mutation is absent.
- Account lifecycle deletion/retention is not implemented here; never cascade-delete learning history by default.

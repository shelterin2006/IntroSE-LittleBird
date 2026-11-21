# Research: Integrated Client Experience and Persistent Learner Profile
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

## Decision 1 - Use one production SPA
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** `src/client` is the only production React/Vite application. Required FG03 onboarding code from `src/frontend` will be migrated into feature folders under `src/client`, then legacy build/run instructions will be removed.

**Rationale:** Authentication, administrator content management, learner lessons, and the shared API wrapper already exist in `src/client`. Keeping two SPAs creates duplicate routing, dependencies, API handling, local state, and conflicting ownership of onboarding.

**Rejected alternatives:**

- Keep both apps and link between ports: sessions may work through proxies, but navigation, error handling, build/deployment, and ownership remain fragmented.
- Move all current client features into `src/frontend`: this discards the more complete FG02/FG04 integration and test setup.

## Decision 2 - Keep FG01 opaque cookie sessions
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** Add a typed auth client/context around `/auth/register`, `/auth/login`, `/auth/logout`, and `/auth/me`; continue using `credentials: "include"` and the existing HttpOnly opaque cookie.

**Rationale:** FG01 already hashes passwords with Argon2id, stores only session-token digests, rechecks role/status/expiry/revocation per protected request, and protects same-origin mutations. A second token format would weaken and duplicate the security model.

**Rejected alternatives:**

- JWT in local storage: creates a second auth mechanism and exposes the bearer token to JavaScript/XSS.
- Trust role from client state: role changes and disabled accounts would not take effect authoritatively.

## Decision 3 - Treat route guards as UX, not security
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** The SPA will resolve identity before protected rendering and provide `RequireAuth`/`RequireRole` components, while every API keeps server-side authentication, role, and owner checks.

**Rationale:** Client guards prevent confusing navigation and data flashes, but users can bypass browser routing. Only server guards can protect data.

## Decision 4 - Compose the profile instead of duplicating diagnostic scores
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** `GET /profile/me` returns a Profile Overview composed from `profiles`, `onboarding`, selected character metadata, and the latest owner-scoped submitted diagnostic in `lesson_attempts` + `attempt_results` + `diagnostic_results`.

**Rationale:** Diagnostic results already have immutable attempt membership, authoritative grade counts, placement stage, weak skills, and a scoring version. Copying these values into profile/onboarding rows creates stale or contradictory data.

**Rejected alternatives:**

- Continue accepting `assessmentResult`, `currentLevel`, or `evaluatedBand` from the browser: a learner can forge a score.
- Recalculate placement on every profile read: later scoring-rule changes would reinterpret historical results.
- Copy latest results into profiles: requires synchronization and introduces two sources of truth.

## Decision 5 - Make diagnostic resume server-discoverable
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** Add an owner-scoped attempt-list endpoint supporting `kind`, `status`, pagination, and deterministic order. The client may cache IDs for convenience but uses the server endpoint to restore durable work.

**Rationale:** Current lesson code records an active attempt ID in `sessionStorage`; clearing storage or changing browsers loses discovery even though the attempt remains in PostgreSQL.

## Decision 6 - Store curated character binaries in PostgreSQL
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** Create immutable `character_assets` rows containing reviewed PNG/WebP bytes and metadata. `profiles.avatar_asset_id` references a row. V1 imports only curated prototype characters through an environment-restricted command; learners cannot upload files.

**Rationale:** The requirement explicitly asks for character image data in the database. The prototype characters are small pixel-art assets, so bounded PostgreSQL `bytea` storage is operationally simple and provides transactional referential integrity for profile selection.

**Rejected alternatives:**

- Store only `avatar_key`: does not satisfy database storage of image data and leaves rendering dependent on prototype JavaScript.
- Store base64 in profile JSON: inflates every profile response, weakens caching, and duplicates bytes.
- Allow arbitrary user uploads: expands moderation, malware/content-sniffing, privacy, storage, and abuse scope beyond the request.
- Move all media into PostgreSQL: lesson audio/documents have different scale and lifecycle and remain under FG02/FG04 media policy.

## Decision 7 - Preserve retired assets without allowing new selection
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** Character versions are immutable. Active assets appear in the selection catalog; retired assets remain readable for profiles that already reference them. Referenced rows cannot be deleted.

**Rationale:** Profile history must remain renderable, while art can be removed from future selection without rewriting users' choices.

## Decision 8 - Convert prototype state into feature-owned React state
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** Reuse prototype CSS tokens, art, screen hierarchy, and optional Phaser world rendering, but implement auth/forms/questions in React components backed by APIs. The production bundle MUST NOT use `play.js` hard-coded state as user truth.

**Rationale:** The prototype currently initializes fixed XP, credits, battery, saved words, lesson progress, answers, and character values in memory. It demonstrates interaction but provides no durable identity, role, ownership, or concurrency guarantees.

**Rejected alternatives:**

- Embed the prototype in an iframe and synchronize it: introduces an additional state protocol and inaccessible duplicate controls.
- Rewrite every interaction in Phaser: forms, accessibility, automated tests, and server data handling are better supported by semantic DOM.

## Decision 9 - Keep domain ownership across FG01-FG04
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** FG01 owns identity/session/role; FG02 owns authoring/publication and learner-safe content; FG03 owns profile/goals/diagnostic placement; FG04 owns attempts, saved answers, grading, and feedback. This integration adds read models and UI orchestration, not duplicate domain services.

**Rationale:** Existing contracts already cross these boundaries. Preserving them prevents competing graders, content tables, and authorization schemes.

## Decision 10 - Explicitly limit the prototype slice
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Decision:** Implement only the `landing`, `onboarding`, `placement`, `world-map`/`zone`, `scene`, `result`, and `hero` behaviors that map to FG01-FG04. Other prototype screens are disabled previews.

**Rationale:** XP, vocabulary review, AI chat, rewards, and full mocks have different feature owners and persistence rules. Fabricating them would conflict with the requirement that functions shown as working are actually saved.

## Security Threat Model
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

| Threat | Control | Acceptance evidence |
| --- | --- | --- |
| Session theft through JavaScript | HttpOnly cookie; no token storage/logging | Browser/storage inspection and unit tests |
| CSRF/cross-origin mutation | SameSite cookie plus server cross-origin protection | Same-origin success and hostile-origin denial tests |
| Role or owner spoofing | DB-derived principal; ignore/reject privileged fields | Guest/learner/admin/two-owner integration matrix |
| Forged diagnostic score | Derive profile score only from finalized server result | Contract rejection plus database journey test |
| Answer-key disclosure | Existing FG02/FG04 projections and owner/state guards | Active/submitted/foreign-owner response assertions |
| Character polyglot or content sniffing | Decode allowlisted PNG/WebP, size/dimension/hash checks, `nosniff` | Import negative cases and image response tests |
| Oversized binary/database abuse | 256 KiB and 512×512 limits; no public upload | Boundary unit/integration tests |
| Cross-user cache leakage | Owner-scoped APIs; private/no-store profile/attempt data; asset cache only by immutable ID/hash | Header and two-user cache tests |
| Development bypass in production | Existing `APP_ENV=development` guard; seed refusal elsewhere | Startup/import production-refusal tests |

## Remaining Review Decisions
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Product/UX review must approve which prototype character variants and names are included.
- FG03 owner must approve retirement of client-authoritative assessment snapshot writes and the migration treatment of existing rows.
- FG02 owner must confirm how administrator forms adopt prototype styling without changing lifecycle semantics.
- FG04 owner must review the attempt-list response and verify it does not expose protected manifest data.
- The team must assign Jira tasks, owner/reviewer, test environment, performance workload, character provenance approval, and PDF export responsibility.

# Feature Specification: Integrated Client Experience and Persistent Learner Profile
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

**Feature Branch:** `feat/integrated-client-experience`
**Created:** 2026-11-20
**Status:** Draft
**Input:** Connect FG01 and FG02 to the main client UI; build a profile from FG03 onboarding and diagnostic results; apply role-based access to FG04; turn the FG01-FG04 journeys represented by `client/public/prototype` into working, persisted client/backend features; and store character image data in the database.

## Feature Overview and Scope
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

This feature delivers one coherent browser application in `src/client`. It connects the implemented FG01 session APIs, FG02 administrator content APIs, FG03 onboarding/diagnostic data, and FG04 learner lesson/attempt APIs. The visual language and screen sequence come from `src/client/public/prototype`, while PostgreSQL and the existing Go API remain authoritative for identity, roles, profiles, content, attempts, diagnostic results, and character assets.

The prototype screens map to production responsibilities as follows:

| Prototype screen | Production responsibility |
| --- | --- |
| `landing` | Public landing, registration, and login entry points (FG01) |
| `onboarding` | Learner profile, approved character selection, and learning goals (FG03) |
| `placement` | Current diagnostic, saved answers, submission, and result (FG03 + FG04) |
| `world-map`, `zone` | Published lesson discovery and navigation (FG02 read model + FG04) |
| `scene` | Persistent lesson attempt and question interaction (FG04) |
| `result` | Authoritative submitted feedback (FG04) |
| `hero` | Profile, goals, avatar, and latest diagnostic summary (FG03) |

The FG02 administrator interface is not represented as a complete prototype screen. It MUST reuse the prototype design tokens, layout language, navigation, feedback states, and character art without forcing authoring forms into the game-world interaction model.

`words`, `birdie`, the full `tower` mock, XP/credits/focus economies, streak rewards, and world unlock rules belong to later feature groups. They may remain visible only as clearly disabled previews and MUST NOT pretend to persist or function in this feature.

## User Scenarios and Testing
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### User Story 1 - Register, sign in, and enter the correct workspace (Priority: P1)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

A visitor can register or sign in through the prototype-styled client. On reload, the client restores the authenticated identity from FG01. A learner enters the learner journey; an administrator enters content management. Signing out ends the server session and returns to the public landing page.

**Why this priority:** Every FG02-FG04 integration depends on a verified user and role.

**Independent Test:** Register a new learner, sign in, reload the browser, verify the learner shell is restored, sign out, and confirm protected routes can no longer be used. Separately sign in as an administrator and verify the administrator workspace is shown.

**Acceptance Scenarios:**

1. **Given** a visitor with valid registration details, **When** registration succeeds, **Then** the client confirms account creation and asks the visitor to sign in without inventing a logged-in state.
2. **Given** valid active credentials, **When** login succeeds, **Then** the browser receives the FG01 HttpOnly session cookie and the client renders navigation for the server-reported role.
3. **Given** an authenticated browser, **When** the page reloads, **Then** the client calls `/auth/me`, restores the identity, and does not store a session token in local or session storage.
4. **Given** a learner, **When** the learner opens an administrator URL, **Then** the UI shows a permission-safe route and the API independently denies administrator data.
5. **Given** an administrator, **When** the administrator opens a learner attempt URL, **Then** FG04 denies the learner-only operation rather than treating administrators as learners.
6. **Given** an authenticated session, **When** logout succeeds, **Then** the session is revoked, role-specific state is cleared, and protected requests return 401.

---

### User Story 2 - Complete onboarding, diagnostic, and view a durable profile (Priority: P1)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

A learner creates a profile using the prototype onboarding screen, chooses an approved character, saves FG03 goals, completes or resumes the current diagnostic, and sees the authoritative diagnostic result on the Hero profile. Reloading or using another browser session shows the same server-persisted data.

**Why this priority:** The requested profile must combine FG03 personal information with FG03 diagnostic evidence without trusting client-calculated scores.

**Independent Test:** Save a name, occupation, avatar, target score, daily commitment, motivation, and optional exam date; start a diagnostic, save some answers, reload and resume it, submit it, then confirm the Hero page shows the persisted FG03 result and selected character.

**Acceptance Scenarios:**

1. **Given** a new learner, **When** valid onboarding details and an approved character are saved, **Then** the profile and goals are persisted for that authenticated owner.
2. **Given** a learner selecting a character, **When** the asset is active, **Then** the profile references the database asset and the same image is used in the shell, onboarding, map, and Hero screen.
3. **Given** an in-progress diagnostic, **When** the learner reloads or signs in again, **Then** the server returns the same attempt and confirmed selections.
4. **Given** a submitted diagnostic, **When** the learner views the Hero profile, **Then** overall and per-skill counts, starting stage, weak skills, scoring version, and completion time come from the server-finalized diagnostic result.
5. **Given** no submitted diagnostic, **When** the profile is displayed, **Then** it says “not assessed” and does not present zero as a measured score.
6. **Given** a client that submits fabricated assessment counts or another user's identifier, **When** the request reaches the API, **Then** the fields are rejected or ignored and cannot change the authoritative profile result.
7. **Given** a diagnostic result created under an older scoring version, **When** rules later change, **Then** the original persisted stage and counts remain unchanged.

---

### User Story 3 - Study published content through the prototype journey (Priority: P1)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

A learner discovers FG02-published lessons through the prototype map/zone presentation, starts or resumes an FG04 attempt, saves answers, submits once, and sees persisted feedback on the result screen.

**Why this priority:** This is the complete learning path that connects content, roles, attempts, and the requested prototype UI.

**Independent Test:** Publish a lesson as an administrator, sign in as a learner, find it in the map/zone UI, start an attempt, answer and reload, resume from the server, submit, and reopen the same immutable result.

**Acceptance Scenarios:**

1. **Given** published and draft FG02 lessons, **When** a learner opens the map or zone, **Then** only published learner-safe content appears.
2. **Given** a learner starts a lesson, **When** FG04 creates the attempt, **Then** the client navigates to the server attempt ID and does not create a local-only attempt.
3. **Given** confirmed answers, **When** the page reloads, **Then** the selections are restored from the owner-scoped FG04 attempt.
4. **Given** a failed answer save, **When** the client reports the failure, **Then** it retains the pending choice visually but does not label it saved until the server confirms it.
5. **Given** a submitted attempt, **When** the result screen opens later, **Then** the same server result and allowed review data are shown.
6. **Given** learner A knows learner B's attempt ID, **When** learner A requests it, **Then** the API returns a non-disclosing denial and no answer, result, media, or metadata leaks.
7. **Given** an administrator, **When** the administrator calls learner lesson/attempt routes, **Then** role guards return 403.

---

### User Story 4 - Manage learning content in the integrated client (Priority: P2)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

An administrator can use the same client shell and design system to list, create, edit, publish, archive, and otherwise manage FG02 lessons and questions. Learners cannot see authoring links or receive authoring data.

**Why this priority:** FG02 already exposes administrator operations, but the requested integration requires a usable, session-aware UI in the main client.

**Independent Test:** Sign in as an administrator, create a draft lesson and valid question, publish it, verify it appears to a learner, archive it, and verify no new learner attempt can start while existing attempts remain readable.

**Acceptance Scenarios:**

1. **Given** an administrator, **When** an FG02 form is submitted successfully, **Then** the UI renders the persisted server response and lifecycle state.
2. **Given** invalid FG02 content, **When** publication is attempted, **Then** field and lifecycle errors appear without losing unsaved form input.
3. **Given** a learner or guest, **When** an administrator route is requested directly, **Then** both client routing and server authorization deny access.
4. **Given** published or referenced content, **When** destructive operations are attempted, **Then** FG02 immutability and archive rules remain authoritative.

---

### User Story 5 - Serve approved character images from persistent storage (Priority: P2)
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

The system imports the approved pixel-art learner characters from the prototype into PostgreSQL and serves them through stable, cache-aware endpoints. A learner profile can reference only an active approved asset.

**Why this priority:** The user explicitly requires character image data to be stored in the database rather than existing only in prototype JavaScript.

**Independent Test:** Seed the approved character catalog, verify bytes and hashes in PostgreSQL, select one character, reload the client, and confirm every profile placement renders the database-served asset. Retire an asset and verify existing profiles remain renderable while new selection is blocked.

**Acceptance Scenarios:**

1. **Given** an approved prototype character, **When** the seed/import command runs twice, **Then** exactly one immutable asset version exists for the same stable key and content hash.
2. **Given** an active asset, **When** the image endpoint is requested, **Then** it returns the stored bytes with the correct MIME type, length, ETag, and `X-Content-Type-Options: nosniff`.
3. **Given** an unknown, retired, oversized, corrupt, or unsupported asset, **When** selection/import is attempted, **Then** the operation fails safely without changing the profile.
4. **Given** an existing profile referencing a retired asset, **When** the profile is read, **Then** the historical image remains available but is absent from the catalog for new selections.

## Edge Cases
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Registration succeeds but the following login fails; the client MUST keep the account-created confirmation and allow retry without resubmitting registration.
- `/auth/me` is slow, unavailable, or returns 401 during boot; protected content MUST not flash before identity resolution.
- A role changes or an account is disabled while the SPA is open; the next protected API response MUST clear stale UI authorization and return to a safe screen.
- A user opens multiple tabs and logs out in one tab; later protected requests in other tabs MUST fail and clear their cached identity.
- An onboarding save races with a profile/avatar update; updates MUST use a defined transaction or optimistic version and MUST not silently overwrite unrelated fields.
- A learner skips the diagnostic; the profile MUST distinguish `not_started`, `in_progress`, `submitted`, and explicitly skipped onboarding guidance.
- Multiple submitted diagnostics exist; the profile MUST select the latest by authoritative `submitted_at`, with attempt ID as a deterministic tie-breaker, while retaining history.
- A diagnostic or lesson answer is saved after submission begins; FG04 locking and lifecycle rules MUST prevent a partial or contradictory result.
- A published lesson is archived while the map is open; starting a new attempt MUST fail safely and prompt refresh, while an existing attempt keeps its original content.
- The selected avatar endpoint fails; textual identity and alt text MUST remain usable and the UI MUST show a non-sensitive fallback.
- Browser storage is cleared; all durable profile, avatar, diagnostic, lesson attempt, and result data MUST still be restored from the API.
- Prototype JavaScript contains hard-coded XP, credits, scores, or characters; production components MUST not treat those constants as persisted user data.

## Requirements
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### Functional Requirements
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- **FR-001:** The system MUST use `src/client` as the single production React SPA for FG01-FG04 and migrate required FG03 components from `src/frontend`; the legacy app MUST not remain a competing runtime or source of persisted truth.
- **FR-002:** The client MUST provide prototype-styled registration, login, logout, and session-restoration flows using the existing FG01 endpoints and credentialed same-origin requests.
- **FR-003:** The client MUST keep the opaque session token exclusively in the FG01 HttpOnly cookie and MUST NOT copy it into JavaScript state, local storage, session storage, URLs, logs, or analytics.
- **FR-004:** The client MUST resolve `/auth/me` before rendering protected routes and MUST derive visible navigation from the server-returned role.
- **FR-005:** The server MUST remain authoritative for authorization: guests receive 401, authenticated callers with the wrong role receive 403, and non-owners receive a non-disclosing denial.
- **FR-006:** Self-registration MUST continue to assign only `learner`; this feature MUST NOT add a public role-selection or role-escalation path.
- **FR-007:** Learner routes for profiles, onboarding, diagnostics, published lessons, attempts, answers, resources, and results MUST require an active learner principal.
- **FR-008:** FG02 authoring routes and answer-key-bearing responses MUST require an active administrator principal; learner and guest clients MUST not receive them even if UI routing is bypassed.
- **FR-009:** The client MUST expose FG02 lesson/question list, create, edit, publish, archive, validation, loading, empty, denied, network-failure, and success states through the integrated shell.
- **FR-010:** The profile MUST expose the authenticated learner's display name, occupation, selected character, FG03 goals, onboarding state, and latest authoritative diagnostic summary.
- **FR-011:** Profile and onboarding writes MUST accept only owner-editable fields; user ID, role, account status, diagnostic counts, starting stage, weak skills, scoring version, and submission timestamps MUST be server-owned.
- **FR-012:** The onboarding API MUST stop accepting client-calculated assessment counts as authority. Existing client-written snapshot columns MUST be migrated, deprecated, or removed without presenting them as verified diagnostic results.
- **FR-013:** The latest diagnostic summary MUST be composed from an owner-scoped submitted diagnostic attempt, FG04 `attempt_results`, and FG03 `diagnostic_results`; it MUST include exact overall/per-skill counts, stage, weak skills, scoring version, attempt ID, and submitted time.
- **FR-014:** Missing diagnostic evidence MUST be represented as not assessed, not as a zero score. The UI MUST label FG03 guidance as internal placement, not an official TOEIC score.
- **FR-015:** The client MUST start, resume, save, submit, and reopen diagnostic attempts using the shared FG04 attempt and grading lifecycle; no separate client grader may finalize a result.
- **FR-016:** The client MUST discover FG02-published lessons through the prototype map/zone presentation and MUST render only learner-safe FG04 projections.
- **FR-017:** The system MUST provide an owner-scoped way to list resumable and recent lesson/diagnostic attempts so durable resume does not depend on browser storage.
- **FR-018:** FG04 answer saves MUST show pending, confirmed, and failed states; reload MUST restore only server-confirmed selections.
- **FR-019:** FG04 submission MUST remain atomic and idempotent, and the prototype result screen MUST render the stored result rather than recalculating it in the browser.
- **FR-020:** Existing FG02 publication/immutability/archive and FG04 content-version/disclosure rules MUST remain intact when presented through prototype-styled UI.
- **FR-021:** The production UI MUST reuse the prototype's visual assets, screen hierarchy, design tokens, and interaction language, but MUST replace hard-coded prototype state and event handlers with typed React components and API-backed state.
- **FR-022:** Phaser MAY render the navigable world presentation, but authentication, forms, questions, accessibility semantics, and server state MUST remain in React/DOM boundaries that can be tested without a canvas.
- **FR-023:** Disabled prototype areas outside FG01-FG04 MUST be labeled unavailable or preview-only and MUST NOT fabricate saved XP, credits, streaks, words, AI chat, full mock scores, or unlock progress.
- **FR-024:** The database MUST store approved character image bytes, stable key, display name, MIME type, dimensions, content hash, lifecycle status, provenance, and timestamps; profile rows MUST reference assets by foreign key rather than free-form `avatar_key` input.
- **FR-025:** V1 MUST seed/import a reviewed allowlist of small prototype character images and MUST NOT permit arbitrary learner image upload.
- **FR-026:** Character import MUST accept only approved PNG or WebP assets, verify decoded type and dimensions, enforce a 256 KiB byte limit and maximum 512×512 dimensions, calculate SHA-256, and be idempotent by stable key plus content hash.
- **FR-027:** Character image responses MUST use stored binary bytes, correct content type/length, ETag, `nosniff`, and safe cache rules; base64 image bodies MUST NOT be embedded in normal profile JSON.
- **FR-028:** Retiring an asset MUST block new selection but preserve historical profile rendering; deleting a referenced asset MUST be prohibited.
- **FR-029:** All state-changing cookie-authenticated requests MUST retain FG01 same-origin/cross-origin protection and SameSite cookie behavior; client and server tests MUST cover denied cross-origin mutations.
- **FR-030:** The integrated client MUST provide keyboard-reachable navigation/actions, visible focus, semantic form labels, non-colour-only state, descriptive image alternatives, reduced-motion handling, and usable loading/error announcements.
- **FR-031:** Every new or modified frontend and backend business rule MUST have a companion unit-test file; critical auth, role, profile, diagnostic, asset, content, and attempt flows MUST also have integration or browser tests.
- **FR-032:** The implementation MUST record manual evidence for visitor, learner, administrator, two-owner isolation, disabled/expired/revoked session, reload/resume, archive, diagnostic, image failure, and supported desktop-browser journeys.

### Security and Privacy Requirements
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- **SR-001:** Trust identity, role, ownership, grade, diagnostic placement, lesson lifecycle, and image validation only after server verification.
- **SR-002:** Prevent user enumeration, session-token disclosure, CSRF/cross-origin mutations, role spoofing, insecure direct object references, answer-key disclosure, image content-type confusion, oversized asset ingestion, and cross-user cache leakage.
- **SR-003:** Profile and diagnostic responses MUST contain only the current owner's required information; logs MUST exclude passwords, raw session tokens, image bytes, answer keys, and unnecessary personal fields.
- **SR-004:** Character assets MUST have recorded provenance and approval; executable SVG, HTML, data URLs, and remote user-controlled URLs are excluded from V1.
- **SR-005:** Development fixture principals and seed commands MUST refuse non-development/test environments and MUST never become a production login bypass.

### Key Entities
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- **User:** FG01 account with email, password hash, status, and exactly one role (`learner` or `admin`).
- **Session:** Server-side FG01 session whose opaque raw token exists only in the browser cookie and whose digest is persisted.
- **Profile:** Owner-only learner identity containing display name, occupation, and an approved character asset reference.
- **Onboarding Goals:** FG03 target score, daily study commitment, motivation, optional exam date, and completion timestamps; it does not own diagnostic grades.
- **Character Asset:** Immutable approved image version stored as binary data with validation metadata, provenance, lifecycle status, and a stable catalog key.
- **Diagnostic Attempt/Result:** FG04 attempt with kind `diagnostic`, immutable membership and answers, plus FG03 stage/weak-skill/scoring-version extension.
- **Lesson:** FG02-authored lifecycle entity projected safely for learners after publication.
- **Lesson Attempt/Result:** FG04 owner-scoped immutable attempt, confirmed answers, and authoritative grade/feedback.
- **Profile Overview:** A read model composed from Profile, Onboarding Goals, selected Character Asset metadata, and the latest authoritative Diagnostic Result; it is not a separate source of truth.

## Success Criteria
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

### Measurable Outcomes
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- **SC-001:** Automated browser tests complete the visitor → register → login → onboarding → diagnostic → profile → lesson → result → logout journey with no mock data source and with all durable records verified in PostgreSQL.
- **SC-002:** After browser storage is cleared and the application is reopened, 100% of confirmed profile fields, avatar selection, diagnostic result, in-progress answers, and submitted feedback are restored from the API.
- **SC-003:** The guest/learner/admin/two-learner/disabled/expired/revoked matrix produces zero unauthorized profile, authoring, attempt, result, answer-key, or character-management disclosures or changes.
- **SC-004:** Forged client diagnostic counts, roles, user IDs, attempt owners, and asset identifiers produce zero changes to server-authoritative values.
- **SC-005:** Every reviewed prototype character imports idempotently, matches its stored SHA-256 digest when served, and is rendered from the database-backed endpoint in every integrated profile placement.
- **SC-006:** All affected business rules have passing companion unit tests, and critical full-stack journeys have passing PostgreSQL integration and browser tests before merge.
- **SC-007:** On the agreed test deployment and current supported desktop browsers, the landing route becomes usable within 2 seconds and ordinary authenticated API responses meet the project target of under 500 ms for the recorded representative workload.
- **SC-008:** Keyboard-only manual tests complete registration, login, onboarding, diagnostic, lesson answering/submission, profile viewing, and administrator lesson publication with visible focus and announced errors.
- **SC-009:** A reviewer can trace every displayed profile diagnostic value to one persisted submitted attempt, result record, diagnostic extension, scoring version, and submission timestamp.

## Assumptions and Dependencies
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- Existing FG01 email/password session authentication remains the only V1 login mechanism; password recovery and social login are separate features.
- `src/client` is the target SPA. `src/frontend` is a legacy FG03 implementation to migrate and then remove from production build/run instructions.
- Existing FG01, FG02, FG03, and FG04 domain ownership remains unchanged; this feature integrates contracts and presentation rather than duplicating their tables or graders.
- “Điểm số từ bài test FG03” means the latest authoritative FG03 diagnostic result and internal placement guidance, not an official TOEIC score.
- V1 supports selection from reviewed built-in character art. User-uploaded avatars, cropping, moderation, and external image hosting are out of scope.
- Small curated pixel-art assets are intentionally stored in PostgreSQL. Large lesson audio, photos, and documents continue to follow FG02/FG04 media policy and are not moved into the character table.
- The current prototype is a design/interaction reference. Its hard-coded state, browser speech synthesis, XP economy, and demo answers are not production authority.
- Jira assignment, content/character approval, independent security review, PDF export, staging evidence, and release approval remain required before implementation can be considered complete.

## Out of Scope
Performed by: Codex (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Codex

- OAuth/social login, email verification, password reset, multi-factor authentication, and public administrator creation.
- Arbitrary avatar upload, animated avatar lifecycle, image editing, moderation, CDN/object-storage migration, and large binary media storage.
- FG05+ progression economy, quests, vocabulary scheduling, full 200-question mock, Birdie AI chat, rewards, leaderboards, streaks, credits, hearts/focus, and unlock rules.
- Replacing FG02 publication policy, FG03 placement rules, or FG04 grading with client logic.
- Mobile-native applications or a complete responsive redesign below the project's desktop target.

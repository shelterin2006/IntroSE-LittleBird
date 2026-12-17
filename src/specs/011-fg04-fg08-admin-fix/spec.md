# Feature Specification: FG04-FG08-Admin Fix

**Feature Branch**: `fix/fg04-fg08-admin-fix`  
**Spec Directory**: `src/specs/011-fg04-fg08-admin-fix`  
**Created**: 2026-12-17  
**Status**: Draft  
**Target Branch**: `staging`  
**Related QA Evidence**: PR #55 (`docs/test/fg04-fg08-test-report-task82.md`, TASK-82)

**Input**: User description: "xây dựng specs tên FG04-FG08-Admin fix và xây dựng kế hoạch và lỗi, không thay đổi các feature đã có của FG04 và FG08 bên user, nếu cần hãy tóm tắt thành một report cho tôi"

## Scope & Strict Learner Non-Modification Boundary *(mandatory)*

This specification addresses the five defects (`BUG-ADM-01` through `BUG-ADM-05`) and one UX persistence defect (`UI-ADM-05`) discovered during end-to-end Admin QA (`ADM-01`–`ADM-07`) on `staging` (`4ea6dd3`).

**Hard Boundary — Zero Changes to Existing Learner FG04 & FG08 Features:**
- **FG04 Learner Surface (MUST NOT CHANGE):** Learner lesson catalogue, lesson briefing/preflight, media playback, answer locking/reload/resume, submission idempotency, grading/scoring formulas, score breakdown tables, attempt review, and pinned archived-attempt behavior MUST remain completely unchanged.
- **FG08 Learner Surface (MUST NOT CHANGE):** Birdie AI prompt policy, agentic RAG retrieval loop, direct LLM fallback, World Map / Lesson Prepare / Submitted Review contexts, assessment-page Birdie restrictions, quota enforcement, and learner `BirdieWidget` UI MUST remain completely unchanged.
- **Permitted Change Surface:** Admin-only content authoring endpoints under `/api/v1/admin/**`, Admin content UI components under `src/client/features/content/**`, Admin media registration backed by the existing `media_assets` table, the operator opt-in environment gate `autoApprovePublished` in `src/server/modules/birdie/runtime.go` (strictly expanding `APP_ENV` acceptance from `staging` only to `{staging, production}` so `main` and `staging` deployments behave identically when `BIRDIE_AUTO_APPROVE_PUBLISHED=true`), and companion unit/integration/E2E tests.

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Monitor Teachings and Questions Across All Lesson Statuses (Priority: P1)

As an administrator inspecting the lesson database, I want to view both questions and teachings on any lesson—whether it is `draft`, `published`, or `archived`—and receive consistent camelCase teaching data from the admin API, so that I can audit all published study materials without falling back to raw database queries.

**Addresses**: `BUG-ADM-01`, `BUG-ADM-02`

**Why this priority**: Monitoring existing content is the baseline operator workflow (`ADM-01`). Currently 70 migrated published teaching lessons (140 teaching entries) are completely invisible inside the Admin UI editor, and the admin teachings API violates the repository's camelCase JSON contract.

**Independent Test**: Sign in as an admin, call `GET /api/v1/admin/lessons/{id}/teachings` on a published teaching lesson to verify camelCase JSON fields, then open `/admin/lessons/{id}` in the browser for a `published` lesson and an `archived` lesson and confirm all teaching sections render in read-only mode alongside questions.

**Acceptance Scenarios**:

1. **Given** a `published` lesson with two teachings and five questions, **When** an administrator opens `/admin/lessons/{id}`, **Then** the page displays both the read-only `Lesson details`, all five `Questions`, and a read-only `Teachings (2)` section showing each teaching's kind, title, display phase, position, and body—with no edit or delete buttons.
2. **Given** an `archived` lesson with teachings, **When** an administrator opens `/admin/lessons/{id}`, **Then** the page displays the archived status banner and the read-only `Teachings` list identically to published lessons.
3. **Given** an authenticated admin session, **When** requesting `GET /api/v1/admin/lessons/{id}/teachings`, **Then** every returned teaching object uses camelCase keys (`id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`) and HTTP 200.
4. **Given** an authenticated learner session or unauthenticated request, **When** requesting `GET /api/v1/admin/lessons/{id}/teachings`, **Then** the server denies access with HTTP 403 (learner) or HTTP 401 (guest).

---

### User Story 2 - Delete Teachings Cleanly and Keep Birdie RAG Synchronized (Priority: P1)

As an administrator maintaining TOEIC teaching material, I want to delete an unwanted teaching item from a draft lesson through the Admin UI and API, and have a clear, reliable workflow for removing a published teaching lesson from learner & Birdie RAG visibility, so that outdated or incorrect teachings are never cited by Birdie on the World Map.

**Addresses**: `BUG-ADM-04`, `BUG-ADM-05`

**Why this priority**: Without a teaching delete operation (`ADM-06` returned `405 METHOD_NOT_ALLOWED`), administrators cannot remove mistaken teachings even while a lesson is still in `draft`. In addition, `autoApprovePublished` previously accepted only `APP_ENV=staging`, causing newly published admin lessons/teachings on `main` (`APP_ENV=production`) to be ignored by Birdie RAG even when `BIRDIE_AUTO_APPROVE_PUBLISHED=true` is explicitly enabled.

**Independent Test**: Create a draft lesson with two teachings, delete one via the Admin UI (`Delete teaching` button -> `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}`), verify the deleted teaching is removed from PostgreSQL and omitted upon publish. Separately publish a teaching lesson under both `APP_ENV=staging` and `APP_ENV=production` (`main`) with `BIRDIE_AUTO_APPROVE_PUBLISHED=true`, confirm Birdie RAG cites it on the World Map (`mode=rag`), archive the lesson via Admin UI, and confirm Birdie immediately switches to direct LLM (`mode=llm`, `sources=[]`) without restarting the server.

**Acceptance Scenarios**:

1. **Given** a `draft` lesson with teaching `T1`, **When** an administrator clicks `Delete teaching` on `T1` and confirms, **Then** the API returns HTTP 204, removes `T1` from `teachings`, increments the draft revision, and updates the UI teaching list without deleting other teachings.
2. **Given** a `published` or `archived` lesson with teaching `T1`, **When** an administrator calls `DELETE /api/v1/admin/lessons/{id}/teachings/{T1}`, **Then** the API rejects the mutation with HTTP 409 `CONTENT_IMMUTABLE` (preserving published snapshot integrity and existing learner attempts).
3. **Given** a stale `baseRevision` query parameter on `DELETE /api/v1/admin/lessons/{id}/teachings/{T1}`, **When** another edit changed the draft first, **Then** the API rejects the deletion with HTTP 409 `STALE_VERSION`.
4. **Given** `APP_ENV=staging` OR `APP_ENV=production` (`main`) with `BIRDIE_RAG_ENABLED=true` and `BIRDIE_AUTO_APPROVE_PUBLISHED=true`, **When** an administrator publishes a new lesson/teaching without restarting the server, **Then** Birdie RAG automatically recognizes the newly published lesson/teaching; when `BIRDIE_AUTO_APPROVE_PUBLISHED` is unset or `false`, auto-approval remains off; invalid boolean values fail closed with `ErrInvalidConfiguration`.
5. **Given** a `published` teaching lesson whose teaching is no longer desired, **When** an administrator views the read-only Teachings section and archives the lesson (using the existing `Archive` action), **Then** the UI clearly communicates that archiving removes the teaching from learners and Birdie RAG immediately, and Birdie on the World Map stops citing that teaching without restarting the server.
6. **Given** an authenticated learner or guest, **When** calling `DELETE /api/v1/admin/lessons/{id}/teachings/{T1}`, **Then** the API returns HTTP 403 or HTTP 401 and makes no database changes.

---

### User Story 3 - Register and Attach New TOEIC Part 1 Image & Audio Media in Admin (Priority: P2)

As an administrator authoring new TOEIC Part 1 (Photo Description) or Listening lessons, I want to upload/register a new image or audio file from my workstation directly in the draft lesson editor and attach it to a question group, so that I can publish brand-new Part 1 questions that learners can take and have graded accurately without relying solely on previously published media.

**Addresses**: `BUG-ADM-03`

**Why this priority**: Core authoring flow (`ADM-04`) is currently blocked for new media because `POST /api/v1/admin/lessons/{id}/media-assets` is stubbed to HTTP 503 `MEDIA_UNAVAILABLE`. Reusing the existing `media_assets` table and existing learner preflight contract enables full Part 1 authoring with zero changes to learner FG04 code.

**Independent Test**: Open a Part 1 `draft` lesson in Admin UI, upload a valid PNG/JPEG photo and WAV/MP3 audio file via the media registration control (`POST /api/v1/admin/lessons/{id}/media-assets`), verify both appear in `GET /api/v1/admin/lessons/{id}/media-candidates`, attach them to a `PHOTO_DESCRIPTION` group, publish to Night City, then sign in as a learner and confirm existing unmodified FG04 preflight, photo/audio rendering, answer locking, and grading (`1/3`, `33.33%`) succeed end-to-end.

**Acceptance Scenarios**:

1. **Given** a `draft` Part 1 lesson and a valid local image (`image/png`, `image/jpeg`, or `image/webp` within size limit) or audio file (`audio/mpeg`, `audio/wav`, `audio/ogg`, `audio/mp4` within size limit), **When** an administrator uploads it via `POST /api/v1/admin/lessons/{id}/media-assets`, **Then** the server validates actual file magic bytes/MIME, computes SHA-256, stores the object in the configured storage backend (local fixtures folder in `development` or configured R2 bucket when credentials are present), inserts/deduplicates a row in `media_assets`, and returns HTTP 201 with a draft media candidate descriptor compatible with `GroupBuilder`.
2. **Given** a newly registered Part 1 image and audio asset, **When** the administrator calls `GET /api/v1/admin/lessons/{id}/media-candidates`, **Then** both existing published candidates and newly registered `media_assets` candidates for that TOEIC Part appear and can be attached to groups and compiled into `fg04_lesson_manifests` on publish.
3. **Given** an unsupported file type (e.g., `.exe`, `.svg`, `.html`, polyglot script), oversized file (> 24 MiB), mismatched MIME/magic bytes, or empty file, **When** an administrator uploads it to `POST /api/v1/admin/lessons/{id}/media-assets`, **Then** the server rejects the request with HTTP 422 `VALIDATION_ERROR` (or 413 for oversized payloads) and writes nothing to storage or `media_assets`.
4. **Given** a `published` or `archived` lesson, **When** an administrator attempts `POST /api/v1/admin/lessons/{id}/media-assets`, **Then** the server rejects it with HTTP 409 `CONTENT_IMMUTABLE`.
5. **Given** an environment where private object storage credentials are not configured (e.g., `staging` without R2 write credentials), **When** an administrator calls `POST /api/v1/admin/lessons/{id}/media-assets`, **Then** the server fails closed with HTTP 503 `MEDIA_UNAVAILABLE` and existing media candidates remain selectable.
6. **Given** a learner opening the newly published Part 1 lesson, **When** the unmodified FG04 learner preflight and attempt screen load, **Then** the uploaded image and audio render and grade identically to existing Part 1 lessons with zero changes to FG04 learner code.

---

### User Story 4 - Preserve Draft Save Confirmation Feedback in Admin Editor (Priority: P3)

As an administrator editing teachings or question groups inside a draft lesson, I want the `"Draft saved."` confirmation banner to remain visible after saving changes, so that I immediately know my update succeeded instead of seeing the banner vanish during panel refresh.

**Addresses**: `UI-ADM-05`

**Why this priority**: Low-severity UX bug discovered during `ADM-04`/`ADM-05` automation where `DraftPublicationPanel` remounted on `key={lesson.draftRevision}`, erasing its local `status` message right after `PUT /draft-definition` returned HTTP 200.

**Independent Test**: In a draft lesson, add a teaching or save question groups and verify a visible `role="status"` confirmation banner (`"Draft saved."`) remains displayed after `lesson.draftRevision` updates.

**Acceptance Scenarios**:

1. **Given** a `draft` lesson open in `/admin/lessons/:id`, **When** an administrator adds/edits/deletes a teaching or saves question groups, **Then** the draft revision updates cleanly AND a visible confirmation banner (`"Draft saved."` / `"Teaching deleted."`) persists in the page notice area until the next action.

---

### Edge Cases

- **Concurrent draft edits**: Two admin tabs edit or delete teachings on the same draft simultaneously; optimistic concurrency (`baseRevision`) MUST reject the stale request with HTTP 409 `STALE_VERSION` rather than silently overwriting changes.
- **Teaching-only lesson becomes empty**: Deleting the last teaching on a `draft` lesson with zero questions is allowed while in `draft` (composition transitions to `"empty"`), and subsequent publication MUST still be rejected (`422 PUBLICATION_INVALID` / missing questions or teachings).
- **Duplicate media upload**: Uploading the exact same image file twice (identical SHA-256 in the same storage + bucket) MUST deduplicate gracefully against `media_assets` without throwing an unhandled 500 unique-constraint error.
- **Filename traversal / malicious content**: Filenames containing `../`, backslashes, null bytes, or HTML/SVG payloads MUST never be used as storage paths; server generates UUID-based object keys and verifies magic bytes (`http.DetectContentType` + image/audio header checks).
- **Learner non-regression**: Existing published lessons, in-progress attempts, submitted attempt reviews, and Birdie RAG / Direct LLM / prompt-policy flows MUST pass unchanged before and after every fix.

---

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001 (Admin Read-Only Teachings UI — `BUG-ADM-01`)**: The Admin lesson detail page (`/admin/lessons/:id`) MUST display all teachings belonging to the lesson for `draft`, `published`, and `archived` statuses. For `published` and `archived` lessons, teachings MUST render in read-only mode without add/edit/delete controls and include an operator note explaining that archiving a published lesson immediately removes its teachings from learners and Birdie RAG.
- **FR-002 (Teaching JSON Contract — `BUG-ADM-02`)**: `GET /api/v1/admin/lessons/{id}/teachings`, `POST /api/v1/admin/lessons/{id}/teachings`, and `PUT /api/v1/admin/lessons/{id}/teachings/{teachingID}` MUST serialize `Teaching` objects with camelCase JSON keys: `id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`.
- **FR-003 (Admin Teaching Deletion — `BUG-ADM-04`)**: The system MUST expose `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` behind `requireAdmin`, supporting optional optimistic locking via `baseRevision` query parameter. It MUST delete the teaching row only when the parent lesson is `draft` and owns `teachingID`, returning `204 No Content`. It MUST return `409 CONTENT_IMMUTABLE` for `published`/`archived` lessons, `409 STALE_VERSION` on revision mismatch, and `404 NOT_FOUND` for missing/foreign IDs.
- **FR-004 (Admin UI Teaching Deletion — `BUG-ADM-04`)**: `DraftPublicationPanel` MUST render a `Delete` action per teaching item on `draft` lessons (with confirmation prompt), calling `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}?baseRevision=<rev>` and refreshing the draft cleanly.
- **FR-005 (Admin Media Upload & Registration — `BUG-ADM-03`)**: `POST /api/v1/admin/lessons/{id}/media-assets` MUST accept authenticated admin `multipart/form-data` uploads (`file`, `role`, optional `description`), validate file size (<= 24 MiB) and magic bytes against allowed image (`png`, `jpeg`, `webp`) and audio (`mp3`, `wav`, `ogg`, `m4a`) formats, store bytes in the configured storage adapter (local `MEDIA_FIXTURES_DIR` in `development` or S3-compatible Cloudflare R2 when R2 write credentials are configured; fail closed with `503 MEDIA_UNAVAILABLE` otherwise), persist metadata in the existing `media_assets` table, and return HTTP `201 Created` with a `draftMediaCandidate` descriptor.
- **FR-006 (Media Candidate Discovery & Group Binding — `BUG-ADM-03`)**: `GET /api/v1/admin/lessons/{id}/media-candidates` and `PUT /api/v1/admin/lessons/{id}/draft-definition` MUST include both existing published manifest candidates and active registered `media_assets` candidates compatible with the lesson's TOEIC Part so newly uploaded Part 1 images and audio can be attached to groups and compiled into `fg04_lesson_manifests` on publish using URLs already permitted by learner preflight (`allowedMediaURL`).
- **FR-007 (Admin UI Media Upload — `BUG-ADM-03`)**: `DraftPublicationPanel` MUST provide an upload form (file picker + role selector `photo`/`audio`/`graphic` + description) when the lesson is a `draft` listening/Part 1–4 lesson, refreshing the `Existing resource` selector upon upload and displaying clear inline errors when upload is rejected (`422`) or storage is unconfigured (`503`).
- **FR-008 (Draft Save Feedback Persistence — `UI-ADM-05`)**: Saving teachings or question groups in `DraftPublicationPanel` MUST lift or preserve its success status notice across `draftRevision` reloads so `"Draft saved."` remains visible to the operator.
- **FR-009 (Zero Learner Feature Modification — Hard Constraint)**: No files under learner FG04 delivery/grading/attempts (`src/server/modules/lessons/**`, `src/client/features/lessons/**`) or learner FG08 Birdie UI/agent/policy (`src/client/features/birdie/**`, `src/server/modules/birdie/agent.go`, `prompt_policy.go`, `resolver.go`, `service.go`, `quota*.go`) may be altered to change learner functionality, routes, API payloads, scoring rules, or Birdie retrieval/policy behavior.
- **FR-010 (Auto-Approve Published Content on Both `staging` and `production` — `BUG-ADM-05`)**: `autoApprovePublished` in `src/server/modules/birdie/runtime.go` MUST honor opt-in `BIRDIE_AUTO_APPROVE_PUBLISHED=true` whenever `BIRDIE_RAG_ENABLED=true` and `APP_ENV` is either `"staging"` or `"production"` (`main`). It MUST default to `false` when unset or `"false"`, fail closed with `ErrInvalidConfiguration` on invalid booleans, and remain `false` when `APP_ENV` is `"development"` or unset. `.env.example` MUST document that this flag applies to both `staging` and `production`.

### Security Requirements *(Constitution Principle I — Security-First)*

- **SEC-001 (Server-Side RBAC & Origin Protection)**: All new/modified endpoints (`GET/DELETE .../teachings`, `POST .../media-assets`) MUST execute behind `adminGuard` (`sessionauth.Authenticate` + `auth.RequireAdmin`), re-verify active admin session inside write transactions (`RecheckAdminSession`), and remain protected by Go `http.NewCrossOriginProtection()`.
- **SEC-002 (Upload Content Validation & Path Safety)**: Media uploads MUST enforce `http.MaxBytesReader` (24 MiB), reject non-allowlisted MIME types via actual byte inspection (never trusting client `Content-Type` or extension alone), reject SVG/HTML/active content, generate random UUID object keys (never using client filenames in paths), and sanitize descriptions.
- **SEC-003 (Secret & Storage Hygiene)**: Any optional R2 upload environment variables (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`, `R2_PUBLIC_URL`) MUST NEVER be hardcoded or committed; `.env.example` MUST document placeholders only, and upload failures MUST NOT leak credentials or internal storage paths in API error responses.
- **SEC-004 (Parameterized SQL & Error Hygiene)**: All `teachings` and `media_assets` SQL queries MUST use parameterized pgx bindings; database diagnostics MUST NOT leak to HTTP responses.

### Key Entities

- **Teaching**: Lesson-owned instructional block (`id`, `lessonId`, `kind` in `{vocabulary, grammar, tips_tricks, strategy, examples}`, `title`, `body`, `displayPhase` in `{before, after, both}`, `position`). Mutable/deletable only while parent lesson `status = 'draft'`; frozen into `fg04_lesson_manifests.payload` on publish.
- **MediaAsset** *(existing table `media_assets` from migration `0017_media_assets`)*: Registered static image or audio asset (`id`, `storage` in `{'local', 'r2'}`, `bucket`, `object_key`, `public_url`, `kind` in `{'image', 'audio'}`, `mime_type`, `byte_size`, `sha256`, `width`/`height`/`duration_ms`, `review_status`). Referenced by `draftMediaCandidate` (`id`, `version=1`, `kind`, `role`, `description`) and compiled into `attempts.Resource` upon draft publication.
- **LessonDraftDetail**: Optimistically versioned admin editing projection (`id`, `revision`, `composition`, `toeicPart`, `skill`, `groups`, `teachings`).

---

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: `ADM-01` retest transitions from `Partial` to `Pass` — Admin UI displays 100% of teachings on `draft`, `published`, and `archived` lessons, and `GET /api/v1/admin/lessons/{id}/teachings` returns 100% camelCase keys verified by unit & integration tests.
- **SC-002**: `ADM-04` retest transitions from `Partial` to `Pass` — Admin uploads a real local Part 1 photo (PNG/JPEG) and audio (WAV/MP3), publishes a 3-question Part 1 lesson, and an unmodified Learner completes it in Chrome with photo/audio rendered and exact score `1/3` (`33.33%`).
- **SC-003**: `ADM-06` retest transitions from `Partial` to `Pass` — Admin deletes a teaching from a draft via UI/API (`204`), published lessons reject teaching delete with `409 CONTENT_IMMUTABLE`, and archiving a published teaching lesson immediately transitions Birdie World Map chat from `mode=rag` to `mode=llm` (`sources=[]`) with zero server restart.
- **SC-004**: 100% of existing FG04 (`./server/modules/lessons/...`) and FG08 (`./server/modules/birdie/...`, `./server/cmd/api`) Go tests and all existing client Vitest suites pass with **zero modified lines** in learner FG04/FG08 feature modules.
- **SC-005**: Every new or modified business rule (Go backend and TypeScript frontend) has a passing companion unit-test file covering normal, boundary, invalid-input, and unauthorized-access cases (Constitution Principle II).

---

## Assumptions

- Existing migration `0017_media_assets` is already applied across local and staging PostgreSQL 18 databases; no schema migration is required.
- In `development`, uploaded media files are written to the configured `MEDIA_FIXTURES_DIR` and served at `/media/fixtures/<uuid>.<ext>`, which existing learner preflight (`allowedMediaURL`) already accepts without any FG04 learner code change.
- In `staging`, uploaded media files use the configured R2 bucket and `R2_PUBLIC_URL` (`https://media-staging.shel.id.vn/<object_key>`), which existing learner preflight (`allowedMediaURL`) and `PublicMediaReader` already accept without any FG04 learner code change; if R2 write credentials are absent, upload cleanly returns `503 MEDIA_UNAVAILABLE`.
- Birdie RAG live provider rate-limiting (`429 PROVIDER_RATE_LIMIT` from Experiential Labs free tier) is an external upstream quota condition tracked separately under `TASK-77`/`TASK-92`, not a defect in Admin code.
- `APP_ENV=development` keeps `autoApprovePublished=false` so local development requires explicit `BIRDIE_APPROVED_LESSONS` fixtures; both deployed environments (`staging` and `main`/`production`) support opt-in `BIRDIE_AUTO_APPROVE_PUBLISHED=true`.

---
description: "Dependency-ordered task list for FG04-FG08-Admin Fix"
---

# Tasks: FG04-FG08-Admin Fix

**Input**: Design documents from `src/specs/011-fg04-fg08-admin-fix/`  
**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [bug-report.md](bug-report.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/admin-content-api.md](contracts/admin-content-api.md)

**Tests**: Mandatory companion unit tests for ALL business logic (Constitution Principle II), PostgreSQL integration tests for critical admin API flows, security/RBAC checks (Constitution Principle I), and full FG04/FG08 learner regression suites.

**Hard Constraint**: Do **NOT** modify any files in `src/server/modules/lessons/**`, `src/client/features/lessons/**`, `src/client/features/birdie/**`, or learner logic in `src/server/modules/birdie/**` (only the operator env gate `autoApprovePublished` in `runtime.go` + its companion tests in `review_approval_test.go` / `birdie_rag_integration_test.go`).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Maps task to User Story (`US1` = `BUG-ADM-01/02`, `US2` = `BUG-ADM-04`, `US3` = `BUG-ADM-03`, `US4` = `UI-ADM-05`)

---

## Phase 1: Setup & Baseline Verification

**Purpose**: Confirm clean branch, baseline tests, and strict learner non-modification guard before editing code.

- [x] T001 Verify branch `fix/fg04-fg08-admin-fix` is up to date with `staging` (`4ea6dd3b`) and capture baseline pass of `go test -count=1 ./server/modules/content/...` from `src/`
- [x] T002 [P] Capture baseline pass of client content tests via `npm test -- --run features/content` from `src/client/`

---

## Phase 2: Foundational (Shared API Types & Config Placeholders)

**Purpose**: Shared types and environment placeholders needed across multiple user stories.

- [x] T003 [P] Add camelCase `Teaching` interface and `MediaUploadResult` type in `src/client/features/content/types.ts`
- [x] T004 [P] Document non-secret placeholders (`R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`) in `.env.example` (SEC-003)

**Checkpoint**: Shared frontend types and env placeholders ready; user stories US1–US4 can proceed.

---

## Phase 3: User Story 1 - Monitor Teachings & Questions Across All Lesson Statuses (Priority: P1) 🎯 MVP

**Goal**: Fix `BUG-ADM-02` (camelCase JSON contract on `/admin/lessons/{id}/teachings`) and `BUG-ADM-01` (read-only Teachings view on `published` and `archived` lessons in `/admin/lessons/:id`).

**Independent Test**: `GET /api/v1/admin/lessons/{id}/teachings` returns camelCase keys (`id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`) with RBAC enforcement; `/admin/lessons/:id` renders `Teachings (N)` in read-only mode on `published` and `archived` lessons.

### Backend (`BUG-ADM-02`)

- [x] T005 [P] [US1] Add companion unit test asserting camelCase JSON serialization of `content.Teaching` in `src/server/modules/content/teaching_test.go`
- [x] T006 [US1] Add camelCase JSON struct tags (`id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`) to `Teaching` in `src/server/modules/content/model.go`
- [x] T007 [US1] Add integration assertion for `GET /api/v1/admin/lessons/{id}/teachings` camelCase response and learner `403`/guest `401` denial in `src/server/modules/content/integration_test.go`

### Frontend (`BUG-ADM-01`)

- [x] T008 [P] [US1] Add `listLessonTeachings(lessonId)` API helper in `src/client/features/content/content-api.ts`
- [x] T009 [P] [US1] Create read-only `ReadOnlyTeachingsPanel` component (displaying kind badge, title, displayPhase, position, body, empty state, and published-archive RAG guidance note) in `src/client/features/content/ReadOnlyTeachingsPanel.tsx`
- [x] T010 [P] [US1] Create companion unit tests for `ReadOnlyTeachingsPanel` (populated list, empty state, published vs archived notice, no mutation buttons) in `src/client/features/content/ReadOnlyTeachingsPanel.test.tsx`
- [x] T011 [US1] Wire `listLessonTeachings` and `ReadOnlyTeachingsPanel` into `LessonEditorPage` for non-draft lessons (`!isDraft`) in `src/client/features/content/lesson-editor-page.tsx`
- [x] T012 [US1] Create companion unit tests for `LessonEditorPage` verifying published/archived lessons render both Questions and ReadOnlyTeachingsPanel in `src/client/features/content/lesson-editor-page.test.tsx`

**Checkpoint**: User Story 1 complete — `ADM-01` resolves `BUG-ADM-01` and `BUG-ADM-02` independently.

---

## Phase 4: User Story 2 - Delete Teachings Cleanly & Preserve Birdie RAG Sync (Priority: P1)

**Goal**: Fix `BUG-ADM-04` by implementing `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` (draft-only + optimistic `baseRevision`) and a `Delete teaching` control in `DraftPublicationPanel`, while keeping published immutability and archive-based Birdie RAG sync intact with zero changes to FG08 learner code.

**Independent Test**: Deleting a teaching on a `draft` returns `204`, deletes the DB row, and updates UI; `DELETE` on `published`/`archived` returns `409 CONTENT_IMMUTABLE`; stale `baseRevision` returns `409 STALE_VERSION`; archiving a published teaching lesson still immediately transitions Birdie World Map from `mode=rag` to `mode=llm` (`sources=[]`).

### Backend (`BUG-ADM-04`, `BUG-ADM-05`)

- [x] T013a [P] [US2] Expand `autoApprovePublished` in `src/server/modules/birdie/runtime.go` to accept opt-in `BIRDIE_AUTO_APPROVE_PUBLISHED=true` on both `APP_ENV=staging` and `APP_ENV=production` (`main`), and update `.env.example` documentation
- [x] T013b [P] [US2] Update companion unit tests in `src/server/modules/birdie/review_approval_test.go` (`TestAutoApprovePublished`) and integration tests in `src/server/cmd/api/birdie_rag_integration_test.go` (`TestBirdieAutoApprovesPublishedContentOnProduction`) verifying both `staging` and `production` opt-in, default-off, invalid-flag fail-closed, and `development` ignored behavior
- [x] T013 [P] [US2] Add unit tests for teaching deletion business rules (draft delete success, `baseRevision` validation, stale revision `ErrStaleDraft`, `published`/`archived` `ErrImmutable`, missing/foreign `ErrNotFound`) in `src/server/modules/content/teaching_test.go`
- [x] T014 [US2] Implement `deleteTeachingRow` SQL helper in `src/server/modules/content/repository.go` and `Service.DeleteTeaching(ctx, lessonID, teachingID, baseRevision)` using `lockDraft` + `readPublicationDraft` in `src/server/modules/content/teaching.go`
- [x] T015 [US2] Register `DELETE /lessons/{id}/teachings/{teachingID}` and implement `handler.deleteTeaching` (parsing optional `baseRevision` query param, returning `204 No Content`) in `src/server/modules/content/handler.go`
- [x] T016 [US2] Add PostgreSQL integration tests covering `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` (204 draft delete, 409 `STALE_VERSION`, 409 `CONTENT_IMMUTABLE` on published/archived, 404 foreign/missing, 401/403 RBAC) in `src/server/modules/content/integration_test.go`

### Frontend (`BUG-ADM-04`)

- [x] T017 [P] [US2] Add `deleteTeaching(lessonId, teachingId, baseRevision)` API client function in `src/client/features/content/content-api.ts`
- [x] T018 [US2] Add `Delete teaching` button (with confirmation prompt, busy state, and error display) per teaching item in `src/client/features/content/DraftPublicationPanel.tsx`
- [x] T019 [US2] Add companion unit tests covering `Delete teaching` confirmation, cancellation, `204` refresh, and `409 STALE_VERSION` error handling in `src/client/features/content/DraftPublicationPanel.test.tsx`

**Checkpoint**: User Story 2 complete — `ADM-06` draft teaching deletion and published-archive RAG sync verified independently.

---

## Phase 5: User Story 3 - Register & Attach New TOEIC Part 1 Image & Audio Media in Admin (Priority: P2)

**Goal**: Fix `BUG-ADM-03` by implementing `POST /api/v1/admin/lessons/{id}/media-assets` backed by existing `media_assets` table (migration `0017`) and pluggable `LocalFixtureStorage` (dev) / `R2MediaStorage` (staging when configured), merging registered assets into `media-candidates` and `resolveDraftGroups`, and adding an upload UI in `DraftPublicationPanel` with zero changes to FG04 learner preflight.

**Independent Test**: Admin uploads a local PNG photo and WAV/MP3 audio to a Part 1 `draft` lesson (`201 Created`), selects them in `GroupBuilder`, publishes to Night City, and unmodified Learner completes the attempt with rendered photo/audio and exact grading; invalid/oversized/SVG files fail with `422`/`413`; unconfigured storage fails closed with `503 MEDIA_UNAVAILABLE`.

### Backend (`BUG-ADM-03`)

- [x] T020 [P] [US3] Implement `MediaStorage` interface, strict magic-byte/MIME/size validator (<= 24 MiB; PNG/JPEG/WebP + MP3/WAV/OGG/M4A; rejects SVG/HTML/polyglot; UUID keys), `LocalFixtureStorage`, and stdlib SigV4 `R2MediaStorage` in `src/server/modules/content/media_storage.go`
- [x] T021 [P] [US3] Create companion unit tests for `media_storage.go` (valid image/audio magic bytes, dimension extraction, disallowed MIME/SVG/traversal rejection, 24 MiB boundary, local file write, mocked `httptest` R2 SigV4 PUT & error redaction) in `src/server/modules/content/media_storage_test.go`
- [x] T022 [US3] Implement `Service.RegisterDraftMedia` (reusing existing `media_assets` table with SHA-256 deduplication and `lockDraft` immutability guard) and merge registered `media_assets` into `loadPublishedDraftMedia` / `draftMediaCandidates` in `src/server/modules/content/draft_media.go`
- [x] T023 [US3] Update `resolveDraftGroups` in `src/server/modules/content/draft_definition.go` so newly registered `media_assets` candidates compile cleanly into `fg04_lesson_manifests.payload` with URLs accepted by existing learner `allowedMediaURL`
- [x] T024 [P] [US3] Create companion unit tests for `draft_media.go` (part-to-role compatibility for Parts 1–4, deduplication, candidate merging with published manifest assets, nil-storage `503 MEDIA_UNAVAILABLE`) in `src/server/modules/content/draft_media_test.go`
- [x] T025 [US3] Replace `mediaRegistrationUnavailable` stub with multipart `handler.registerMediaAsset` (enforcing `http.MaxBytesReader`, `adminGuard`, and `RecheckAdminSession`) in `src/server/modules/content/handler.go` and wire `MediaStorage` from env (`MEDIA_FIXTURES_DIR` in dev or R2 creds) in `src/server/cmd/api/main.go`
- [x] T026 [US3] Add PostgreSQL integration test covering upload Part 1 PNG + WAV -> `media-candidates` -> `PUT /draft-definition` -> `POST /publish-revision` -> learner `GET /api/v1/lessons/{id}/preflight` returning HTTP 200 with uploaded URLs (plus `401`/`403`/`409`/`422`/`503` checks) in `src/server/modules/content/integration_test.go`

### Frontend (`BUG-ADM-03`)

- [x] T027 [P] [US3] Add `uploadDraftMedia(lessonId, file, role, description)` `FormData` helper in `src/client/features/content/content-api.ts`
- [x] T028 [US3] Add accessible media upload form (file picker, role select `photo`/`audio`/`graphic`, optional description, inline `422`/`503` error display, auto-refreshing `Existing resource` dropdown) to `src/client/features/content/DraftPublicationPanel.tsx`
- [x] T029 [US3] Add companion unit tests for media upload form (successful upload refreshing candidates, `422` validation error display, `503 MEDIA_UNAVAILABLE` graceful fallback keeping existing selector usable) in `src/client/features/content/DraftPublicationPanel.test.tsx`

**Checkpoint**: User Story 3 complete — `ADM-04` Part 1 photo upload, publication, and unmodified learner attempt/grading verified independently.

---

## Phase 6: User Story 4 - Preserve Draft Save Confirmation Feedback in Admin Editor (Priority: P3)

**Goal**: Fix `UI-ADM-05` so `"Draft saved."` / `"Teaching deleted."` / `"Media uploaded."` banners persist after `lesson.draftRevision` increments and remounts `DraftPublicationPanel`.

**Independent Test**: Saving groups or teachings in `/admin/lessons/:id` keeps a visible `role="status"` success banner rendered after the reload finishes.

- [x] T030 [US4] Lift draft status callback (`onDraftSaved(message: string)`) from `DraftPublicationPanel` into `LessonEditorPage`'s top-level `notice` state in `src/client/features/content/DraftPublicationPanel.tsx` and `src/client/features/content/lesson-editor-page.tsx`
- [x] T031 [US4] Add companion unit test confirming `"Draft saved."` remains visible after `lesson.draftRevision` increments in `src/client/features/content/lesson-editor-page.test.tsx`

**Checkpoint**: User Story 4 complete — all 5 defects resolved.

---

## Phase 7: Cross-Cutting Security, Non-Regression & QA Retest

**Purpose**: Enforce strict zero-change boundary on learner FG04 & FG08 features, execute full test suites, and re-verify `ADM-01`–`ADM-07`.

- [x] T032 Verify zero modifications in learner FG04 & FG08 UI/feature directories via `git diff --stat staging -- src/server/modules/lessons src/client/features/lessons src/client/features/birdie` (must be empty) and confirm `src/server/modules/birdie/` diff touches only `runtime.go` (`autoApprovePublished`) and `review_approval_test.go`
- [x] T033 Run full Go backend test suite including mandatory FG04 & FG08 learner regression (`go test -count=1 ./server/modules/content/... ./server/modules/lessons/... ./server/modules/birdie/... ./server/cmd/api`) from `src/`
- [x] T034 [P] Run full client Vitest suite and production build (`npm test -- --run` and `npm run build`) from `src/client/`
- [x] T035 Re-execute Chrome 1280 × 800 E2E scenarios from [quickstart.md](quickstart.md) (`ADM-01`, `ADM-04` with real Part 1 photo upload, `ADM-05`, `ADM-06`, `ADM-07`) using zero-token deterministic fixtures (0 LLM tokens spent; optional minimal-token live Birdie smoke deferred until explicitly requested)

---

## Dependencies & Execution Order

### Phase Dependencies
- **Phase 1 (Setup)** → **Phase 2 (Foundational)** → **Phases 3–6 (User Stories)** → **Phase 7 (Regression & QA Retest)**.
- **US1 (`BUG-ADM-01`/`02`)** and **US2 (`BUG-ADM-04`)** are both **P1** and can run largely in parallel after Phase 2 (except shared edits to `content-api.ts` and `integration_test.go`).
- **US3 (`BUG-ADM-03`)** is **P2** and independent of US1/US2 backend code (`media_storage.go`, `draft_media.go`).
- **US4 (`UI-ADM-05`)** is **P3** and best applied right after US2/US3 edits to `DraftPublicationPanel.tsx` and `lesson-editor-page.tsx`.

### Suggested Incremental Delivery (MVP First)
1. **Increment 1 (P1 — Admin Visibility & Teaching Lifecycle)**: Complete Phases 1–4 (`T001`–`T019`) → immediately fixes `BUG-ADM-01`, `BUG-ADM-02`, and `BUG-ADM-04`.
2. **Increment 2 (P2 — Part 1 Media Authoring)**: Complete Phase 5 (`T020`–`T029`) → fixes `BUG-ADM-03` end-to-end with zero learner code changes.
3. **Increment 3 (P3 — UX Polish & Full Regression)**: Complete Phases 6–7 (`T030`–`T035`) → fixes `UI-ADM-05`, proves zero learner FG04/FG08 regression, and updates QA report.

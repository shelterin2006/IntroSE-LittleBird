# Phase 0 Research: FG04-FG08-Admin Fix

**Feature**: `011-fg04-fg08-admin-fix`  
**Date**: 2026-12-17  
**Spec**: [spec.md](spec.md)

## Research Decisions

### R-01: Fixing Admin Teachings API JSON Contract (`BUG-ADM-02`) without Breaking Existing Callers
- **Decision**: Add explicit camelCase JSON struct tags (`id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`) to `content.Teaching` in `src/server/modules/content/model.go`.
- **Rationale**:
  - `GET /api/v1/admin/lessons/{id}/draft-definition` already returns camelCase teaching objects via `draftTeaching` (`id` + embedded `TeachingWrite` which has camelCase tags).
  - `src/client/features/content/content-api.ts` does not yet call `GET /api/v1/admin/lessons/{id}/teachings` (no existing UI consumer expects PascalCase).
  - Adding tags to `content.Teaching` aligns `GET/POST/PUT /api/v1/admin/lessons/{id}/teachings` with every other DTO in `src/server/modules/content/model.go` and unblocks the read-only published/archived teachings UI (`BUG-ADM-01`).
- **Alternatives Considered**: Creating a separate `TeachingDTO` struct. Rejected because `Teaching` is already a flat value type whose fields map 1-to-1 to the JSON contract; tagging `Teaching` directly avoids redundant copying while remaining strictly backward-safe inside `content`.

### R-02: Rendering Teachings for `published` and `archived` Lessons (`BUG-ADM-01`)
- **Decision**: Add `listLessonTeachings(lessonId)` to `src/client/features/content/content-api.ts`, load teachings alongside `getLesson(id)` in `LessonEditorPage` when `!isDraft`, and render a dedicated read-only `ReadOnlyTeachingsPanel` component showing `Teachings (N)` with kind badge, title, display phase, position, and formatted body (plus an operator note explaining that archiving a published lesson removes its teachings from learners and Birdie RAG).
- **Rationale**:
  - Keeps `DraftPublicationPanel` focused on draft authoring and avoids changing `GET /api/v1/admin/lessons/{id}` (though optionally `authoringLessonDetail` stays backward compatible).
  - Uses the already-existing `GET /api/v1/admin/lessons/{id}/teachings` endpoint (now returning camelCase via R-01).
  - Zero impact on learner endpoints (`GET /api/v1/lessons/{id}` already returns teachings cleanly).
- **Alternatives Considered**: Mounting `DraftPublicationPanel` in read-only mode for published/archived lessons. Rejected because `GET /draft-definition` and `GET /media-candidates` deliberately lock and require `status === "draft"` via `lockDraft`, returning `409 CONTENT_IMMUTABLE` on published/archived lessons.

### R-03: Deleting Individual Teachings (`BUG-ADM-04`) While Preserving FG08 Learner Code
- **Decision**:
  - Add `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` (with optional `?baseRevision=<n>` optimistic lock, mirroring `DELETE /api/v1/admin/questions/{id}?baseRevision=<n>`) implemented in `src/server/modules/content/teaching.go` + `handler.go`.
  - Enforce `lockDraft` inside a transaction: only `draft` lessons allow deletion (`204 No Content`); `published` and `archived` lessons return `409 CONTENT_IMMUTABLE`; revision mismatch returns `409 STALE_VERSION`; missing/foreign teaching ID returns `404 NOT_FOUND`.
  - Add a `Delete teaching` button (with confirmation) per teaching item in `DraftPublicationPanel.tsx` and wire it to `deleteTeaching(lessonId, teachingId, draft.revision)`.
  - For `published` lessons, keep the immutability invariant (required by FG04 pinned attempts and FG08 pinned review snapshots) and rely on the already-verified `Archive` action (`POST /api/v1/admin/lessons/{id}/archive`), which immediately excludes the lesson from `delivery.ListPublishedReadOnly` so Birdie switches to `mode=llm` (`sources=[]`) with zero server restart and **zero changes to `src/server/modules/birdie/**`**.
- **Rationale**: Modifying `fg04_lesson_manifests` in-place on published lessons would violate FG04/FG08 version-pinning guarantees. Preserving draft-only deletion + published archive keeps learner FG04/FG08 100% untouched.
- **Alternatives Considered**: Allowing hard delete of teachings on published lessons and mutating `fg04_lesson_manifests` in-place. Rejected because it breaks version immutability (`CONTENT_IMMUTABLE`) and risks corrupting submitted learner attempt reviews and Birdie source rechecks.

### R-04: Admin Media Registration (`BUG-ADM-03`) Compatible with Unmodified Learner FG04 Preflight
- **Decision**:
  - Introduce a small, pluggable `MediaStorage` interface inside `src/server/modules/content/media_storage.go` with two implementations:
    1. **LocalFixtureStorage** (enabled when `APP_ENV=development` and `MEDIA_FIXTURES_DIR` is configured): writes validated bytes to `<MEDIA_FIXTURES_DIR>/<uuid><ext>` and records `storage='local'`, `bucket='local-fixtures'`, `object_key='<uuid><ext>'`, `public_url='/media/fixtures/<uuid><ext>'`.
    2. **R2MediaStorage** (enabled when `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET`, and `R2_PUBLIC_URL` are all configured): uploads validated bytes via AWS Signature V4 HTTP `PUT` to Cloudflare R2 S3-compatible endpoint (using Go standard library `net/http` + `crypto/hmac` + `crypto/sha256`—zero new Go dependencies required!) and records `storage='r2'`, `bucket=R2_BUCKET`, `object_key='admin-uploads/<uuid><ext>'`, `public_url='<R2_PUBLIC_URL>/admin-uploads/<uuid><ext>'`.
    3. **Unavailable (nil storage)**: when neither is configured, `POST /api/v1/admin/lessons/{id}/media-assets` fails closed with HTTP `503 MEDIA_UNAVAILABLE`.
  - Validate uploads strictly on the server: `http.MaxBytesReader` (24 MiB, matching `preflight.go` `AssetBytes`), magic-byte inspection for PNG/JPEG/WebP and MP3/WAV/OGG/M4A (rejecting SVG/HTML/unknown types), SHA-256 deduplication in the existing `media_assets` table (from migration `0017_media_assets`—**no new migration required**).
  - Extend `loadPublishedDraftMedia` / `draftMediaCandidates` / `resolveDraftGroups` in `src/server/modules/content/draft_media.go` and `draft_definition.go` to also load registered `media_assets` rows compatible with the lesson's TOEIC Part (mapping `kind='image'` -> `attempts.ResourcePhoto`/`ResourceGraphic` and `kind='audio'` -> `attempts.ResourceAudio`, with `Body = public_url`, `Available = true`, and standard project review metadata).
- **Rationale**:
  - Existing learner preflight (`src/server/modules/lessons/delivery/preflight.go:102-111`) ALREADY accepts both `/media/fixtures/<file>` AND `https://<R2_PUBLIC_URL_HOST>/<path>`!
  - Existing `media_assets` table (migration `0017`) ALREADY has the exact columns needed (`storage`, `bucket`, `object_key`, `public_url`, `kind`, `mime_type`, `byte_size`, `sha256`, `width`, `height`, `duration_ms`, `review_status`).
  - Zero new Go third-party dependencies, zero DB migrations, and **zero changes to learner FG04 delivery/preflight/media code**.
- **Alternatives Considered**:
  - Adding the full AWS SDK v2 for Go. Rejected to avoid bloating `go.mod` when R2 single-object `PUT` with SigV4 takes ~80 lines of pure stdlib Go and is trivially unit-testable with `httptest.Server`.
  - Storing image bytes directly as Base64 inside `fg04_lesson_manifests.payload`. Rejected because learner preflight (`allowedMediaURL`) expects URLs and large base64 blobs bloat PostgreSQL JSONB manifests.

### R-05: Preserving `"Draft saved."` Confirmation Notice (`UI-ADM-05`)
- **Decision**: Change `DraftPublicationPanel`'s `onDraftSaved` prop to `onDraftSaved: (message: string) => Promise<void>` so `LessonEditorPage` sets its top-level `notice` (`{ kind: "success", text: message }`) before/after reloading the lesson, rather than storing `status` inside the remounted `DraftPublicationPanel`.
- **Rationale**: `key={lesson.draftRevision}` intentionally resets local form state when revision changes; lifting the status banner to `LessonEditorPage` matches how `onQuestionSaved` already works on line 159 of `lesson-editor-page.tsx`.
- **Alternatives Considered**: Removing `key={lesson.draftRevision}`. Rejected because keeping the key guarantees stale draft forms never linger after concurrent or external revision changes.

### R-06: Supporting Opt-In `BIRDIE_AUTO_APPROVE_PUBLISHED` on Both `staging` and `production` (`main`) (`BUG-ADM-05`)
- **Decision**: Update `autoApprovePublished` in `src/server/modules/birdie/runtime.go` from `env("APP_ENV") != "staging"` to `appEnv != "staging" && appEnv != "production"`, keeping the flag opt-in (default `false`), requiring `BIRDIE_RAG_ENABLED=true`, rejecting invalid boolean strings with `ErrInvalidConfiguration`, and leaving `APP_ENV=development` unaffected.
- **Rationale**:
  - `.github/workflows/deploy.yml` deploys `staging` with `APP_ENV=staging` and `main` with `APP_ENV=production`.
  - Without `production` support, Admin-published lessons and teachings promoted to or authored on `main` would never enter Birdie RAG automatically, forcing manual env updates and server restarts.
  - Because `SubmittedReviewReader` and `lessonSources` already check `lessons.status = 'published'` and pinned versions dynamically in PostgreSQL, widening the opt-in env gate introduces **zero changes** to Birdie's learner UX, prompt policy, retrieval pipeline, quota accounting, or version-pinning security guarantees.
- **Alternatives Considered**: Enabling auto-approval unconditionally in all environments (including `development` and unit tests). Rejected because local dev and unit tests rely on explicit `BIRDIE_APPROVED_LESSONS` fixtures and default-off behavior.

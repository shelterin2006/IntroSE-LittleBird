# Admin Content API & UI Contracts: FG04-FG08-Admin Fix

**Feature**: `011-fg04-fg08-admin-fix`  
**Auth Guard**: All routes below require `adminGuard` (`401 UNAUTHENTICATED` for guests, `403 FORBIDDEN` for learners) + `http.NewCrossOriginProtection()` for mutations. Write operations re-verify active admin session inside the database transaction.

---

## 1. `GET /api/v1/admin/lessons/{id}/teachings` *(Fixed JSON Contract — `BUG-ADM-02`)*

Returns all teachings belonging to lesson `{id}` regardless of lesson status (`draft`, `published`, `archived`), ordered by `position ASC, id ASC`.

- **Success (`200 OK`)**:
```json
{
  "data": [
    {
      "id": "822c28ba-dc3b-4ad2-b750-1d089a8fed67",
      "lessonId": "52c5c520-1947-40cd-a759-3eee2b2e533d",
      "kind": "grammar",
      "title": "Chrono-Voucher Inversion Rule",
      "body": "When a sentence begins with 'Seldom had...', invert auxiliary and subject.",
      "displayPhase": "both",
      "position": 1
    }
  ]
}
```
- **Errors**: `401 UNAUTHENTICATED`, `403 FORBIDDEN`, `404 NOT_FOUND`.

---

## 2. `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` *(New — `BUG-ADM-04`)*

Deletes a single teaching row from a `draft` lesson.

- **Query Parameters**:
  - `baseRevision` *(optional positive integer)*: optimistic concurrency guard matching `LessonDraftDetail.revision`.
- **Success**: `204 No Content` (empty body).
- **Errors**:
  - `401 UNAUTHENTICATED` / `403 FORBIDDEN`
  - `404 NOT_FOUND`: invalid UUID, lesson not found, or teaching does not belong to `{id}`
  - `409 CONTENT_IMMUTABLE`: parent lesson is `published` or `archived`
  - `409 STALE_VERSION`: provided `baseRevision` does not match current draft revision
  - `422 VALIDATION_ERROR`: invalid `baseRevision` query value (e.g., `0`, negative, non-numeric)

---

## 3. `POST /api/v1/admin/lessons/{id}/media-assets` *(Implemented — `BUG-ADM-03`)*

Uploads and registers a new image or audio file for a `draft` lesson into the configured storage adapter (`local` in development when `MEDIA_FIXTURES_DIR` is set, or `r2` when R2 write credentials are configured) and persists metadata in `media_assets`.

- **Request**: `multipart/form-data` (max body size 24 MiB + multipart overhead)
  - `file` *(required)*: binary image (`image/png`, `image/jpeg`, `image/webp`) or audio (`audio/mpeg`, `audio/wav`, `audio/ogg`, `audio/mp4`)
  - `role` *(required)*: `photo`, `audio`, or `graphic` (must be compatible with both detected media kind and the lesson's TOEIC Part)
  - `description` *(optional)*: plain text label, trimmed, max 200 characters
- **Success (`201 Created`)**:
```json
{
  "data": {
    "id": "9f2a1c40-6b4e-4d1e-8c1a-7c9d2b5e1022",
    "version": 1,
    "kind": "photo",
    "role": "photo",
    "description": "Office desk photograph"
  }
}
```
- **Errors**:
  - `401 UNAUTHENTICATED` / `403 FORBIDDEN`
  - `404 NOT_FOUND`: lesson `{id}` does not exist
  - `409 CONTENT_IMMUTABLE`: lesson `{id}` is `published` or `archived`
  - `413 PAYLOAD_TOO_LARGE` (or `422 VALIDATION_ERROR` with `file` field error): file exceeds 24 MiB
  - `422 VALIDATION_ERROR`: missing file, empty file, disallowed magic bytes/MIME (e.g., SVG/HTML/EXE), incompatible `role` for file kind or TOEIC Part, or description > 200 chars
  - `503 MEDIA_UNAVAILABLE`: storage backend is not configured or upstream storage write failed (no credentials or local paths leaked)

---

## 4. `GET /api/v1/admin/lessons/{id}/media-candidates` *(Extended — `BUG-ADM-03`)*

Continues returning the exact existing JSON envelope `{ "data": [ { "id", "version", "kind", "role", "description" } ] }`, now merging:
1. Existing published manifest media candidates for `lesson.ToeicPart` (unchanged), AND
2. Registered rows from `media_assets` compatible with `lesson.ToeicPart` whose `public_url` satisfies `allowedMediaURL`.

---

## 5. Operator Environment Contract: `BIRDIE_AUTO_APPROVE_PUBLISHED` (`BUG-ADM-05`)

| `APP_ENV` | `BIRDIE_RAG_ENABLED` | `BIRDIE_AUTO_APPROVE_PUBLISHED` | Result |
| --- | --- | --- | --- |
| `staging` or `production` (`main`) | `true` | `true` | Enabled (`true`) — published lessons/teachings enter Birdie RAG without restart |
| `staging` or `production` (`main`) | `true` | unset or `false` | Disabled (`false`, default-off) |
| `staging` or `production` (`main`) | `true` | invalid string (e.g. `"all"`) | Fail closed (`ErrInvalidConfiguration`) |
| `staging` or `production` (`main`) | `false` | `true` | Disabled (`false`) |
| `development` or unset | `true` | `true` | Disabled (`false`, use explicit `BIRDIE_APPROVED_LESSONS`) |

---

## 6. Learner FG04 & FG08 Non-Modification Guarantee

| Surface | Existing Routes / Modules | Change Allowed? |
| --- | --- | --- |
| FG04 Learner Delivery & Preflight | `GET /api/v1/lessons/**`, `src/server/modules/lessons/delivery/**` | **NO — 0 lines changed** |
| FG04 Learner Attempts & Grading | `POST/PUT/GET /api/v1/attempts/**`, `src/server/modules/lessons/attempts/**`, `grading/**` | **NO — 0 lines changed** |
| FG04 Learner UI | `src/client/features/lessons/**` | **NO — 0 lines changed** |
| FG08 Birdie Learner Logic & Policy | `/api/birdie/**`, `agent.go`, `prompt_policy.go`, `resolver.go`, `service.go`, `quota*.go` | **NO — 0 lines changed** |
| FG08 Birdie Operator Env Gate | `src/server/modules/birdie/runtime.go` (`autoApprovePublished` only) | **Config gate only** (`staging` → `staging \| production`) |
| FG08 Birdie Learner UI | `src/client/features/birdie/**` | **NO — 0 lines changed** |

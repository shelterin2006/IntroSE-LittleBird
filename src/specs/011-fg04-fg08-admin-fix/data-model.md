# Data Model: FG04-FG08-Admin Fix

**Feature**: `011-fg04-fg08-admin-fix`  
**Date**: 2026-12-17  
**Schema Migrations Required**: **None** (reuses existing `teachings`, `lessons`, `fg04_lesson_manifests`, and `media_assets` tables from migrations `0003`, `0005`, `0011`, and `0017`).

---

## 1. Entities & Serialization Rules

### 1.1 `Teaching` (`src/server/modules/content/model.go` — table `teachings`)

| Field | Go Type | JSON Key | DB Column | Validation / Constraints |
| --- | --- | --- | --- | --- |
| `ID` | `string` | `id` | `id` (uuid) | Server-generated UUID |
| `LessonID` | `string` | `lessonId` | `lesson_id` (uuid FK -> `lessons.id`) | Owned by parent lesson |
| `Kind` | `string` | `kind` | `kind` | One of `vocabulary`, `grammar`, `tips_tricks`, `strategy`, `examples` |
| `Title` | `string` | `title` | `title` | Trimmed, 1..200 runes |
| `Body` | `string` | `body` | `body_md` | Non-blank, 1..20000 runes |
| `DisplayPhase` | `string` | `displayPhase` | `display_phase` | One of `before`, `after`, `both` (default `before`) |
| `Position` | `int` | `position` | `position` | Integer >= 1, unique per lesson |

**State Transitions**:
- Parent lesson `status = 'draft'`: `Teaching` can be created (`POST`), updated (`PUT` / `PUT /draft-definition`), or deleted (`DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}`). Every write updates `teachings` and increments the computed draft revision.
- Parent lesson `status = 'published'`: Immutable (`409 CONTENT_IMMUTABLE` on create/update/delete). Snapshot is frozen inside `fg04_lesson_manifests.payload` and served to learners & Birdie RAG while `lessons.status = 'published'`.
- Parent lesson `status = 'archived'`: Immutable (`409 CONTENT_IMMUTABLE`). Excluded from learner catalogue and Birdie RAG immediately (`WHERE l.status = 'published'`).

---

### 1.2 `MediaAsset` (`src/server/modules/content/media_storage.go` — existing table `media_assets`)

Reuses migration `0017_media_assets.up.sql` without schema changes:

| Column | Type | Admin Upload Mapping | Constraints |
| --- | --- | --- | --- |
| `id` | `uuid` | Server-generated UUID (becomes `VersionRef.ID` with `Version: 1`) | PK |
| `storage` | `text` | `'local'` (dev `MEDIA_FIXTURES_DIR`) or `'r2'` (staging/R2) | `IN ('r2', 'local')` |
| `bucket` | `varchar(100)` | `'local-fixtures'` or `R2_BUCKET` | Non-blank |
| `object_key` | `varchar(1024)` | `<uuid>.<ext>` or `admin-uploads/<uuid>.<ext>` | No leading `/` |
| `public_url` | `varchar(2048)` | `/media/fixtures/<uuid>.<ext>` or `<R2_PUBLIC_URL>/admin-uploads/<uuid>.<ext>` | Must satisfy learner `allowedMediaURL` |
| `kind` | `text` | `'image'` or `'audio'` | Matches `mime_type` prefix |
| `mime_type` | `varchar(100)` | Detected via magic bytes: `image/png`, `image/jpeg`, `image/webp`, `audio/mpeg`, `audio/wav`, `audio/ogg`, `audio/mp4` | Strict allowlist |
| `byte_size` | `bigint` | Exact stored byte count | `1 .. 25165824` (24 MiB) |
| `sha256` | `char(64)` | Lowercase hex SHA-256 of uploaded bytes | Used for deduplication |
| `width`, `height` | `integer` | Decoded image dimensions for `kind='image'`; `NULL` for `audio` | `> 0` when set |
| `duration_ms` | `integer` | `NULL` (optional for audio; `NULL` required for image) | `> 0` when set |
| `source_ref` | `varchar(200)` | Optional deduplication key `admin-upload:<storage>:<bucket>:<sha256>` | Unique |
| `review_status` | `varchar(100)` | `'admin-registered'` (or human-provided description metadata) | Non-sensitive label |

**Mapping `MediaAsset` -> `draftMediaCandidate` -> `attempts.Resource`**:

| TOEIC Part | Allowed `media_assets.kind` | Default `role` | `attempts.ResourceKind` |
| --- | --- | --- | --- |
| Part 1 (`PHOTO_DESCRIPTION`) | `image`, `audio` | `photo` / `audio` | `attempts.ResourcePhoto` / `attempts.ResourceAudio` |
| Part 2 (`QUESTION_RESPONSE`) | `audio` | `audio` | `attempts.ResourceAudio` |
| Part 3 (`CONVERSATION`) | `audio`, `image` | `audio` / `graphic` | `attempts.ResourceAudio` / `attempts.ResourceGraphic` |
| Part 4 (`SHORT_TALK`) | `audio`, `image` | `audio` / `graphic` | `attempts.ResourceAudio` / `attempts.ResourceGraphic` |

When compiled into `fg04_lesson_manifests.payload` on publish:
- `VersionRef`: `{ ID: media_assets.id, Version: 1 }`
- `Body`: `media_assets.public_url` (stored inside `resourceSecrets`, consumed by existing unmodified learner `preflight.go` without any FG04 learner change)
- `Available`: `true`, `Protected`: `false`
- `Review`: `{ Source: "Admin-registered lesson media", RightsBasis: "Administrator-uploaded course asset", EducationalRef: "admin-media-asset:" + id }`

---

## 2. Invariants Preserved

1. **Zero schema migrations**: All tables and constraints already exist (`0001`–`0024`).
2. **Published immutability**: Neither `DELETE /teachings/{teachingID}` nor `POST /media-assets` can alter a `published` or `archived` lesson.
3. **Learner payload identity**: Published `fg04_lesson_manifests.payload` conforms identically to `persistence.EncodeLesson` / `CompilePublication`, ensuring zero behavioral change to FG04 learner delivery/grading or FG08 Birdie RAG.

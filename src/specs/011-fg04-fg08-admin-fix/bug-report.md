# Defect & Verification Summary Report: FG04-FG08-Admin Fix

**Baseline Tested**: `staging` @ `4ea6dd3b36e7c6f818f86fd175519bf54e224262`  
**QA Execution Date**: 2026-12-17 (UTC+07)  
**Environment**: Local staging-equivalent stack (`APP_ENV=staging`, `BIRDIE_AUTO_APPROVE_PUBLISHED=true`, PostgreSQL 18.7 with 24 migrations + 70 published teaching lessons + FG04/dev fixtures, Go 1.27.5, Node 24.11.0, Chrome 159 at 1280 × 800)  
**Source QA Record**: PR #55 (`docs/test/fg04-fg08-test-report-task82.md`)

---

## 1. Executive Summary

End-to-end verification of all 7 Administrator workflows (`ADM-01`–`ADM-07`) confirmed that core lesson CRUD, account management, session revocation, Part 1 learner scoring (`1/3`, `33.33%`, `+10 EXP`), archive visibility enforcement, and live Birdie RAG database reads on publish/archive work without modifying learner FG04 or FG08 code.

Five Admin-side defects (`BUG-ADM-01`–`BUG-ADM-05`) and one UX banner bug (`UI-ADM-05`) were identified. All can be resolved with **zero modifications to existing learner FG04 or FG08 features** and **zero database schema migrations** (expanding only the operator `BIRDIE_AUTO_APPROVE_PUBLISHED` environment gate in `birdie/runtime.go` from `staging` to `{staging, production}`).

| QA Case | Feature | Observed Result | Linked Defects |
| --- | --- | --- | --- |
| `ADM-01` | Admin monitors questions & teachings (82 lessons, 70 questions, 140 teachings) | Partial | `BUG-ADM-01`, `BUG-ADM-02` |
| `ADM-02` | Admin manages lessons in DB (filter, create, edit, immutability 409, delete draft) | Pass | — |
| `ADM-03` | Admin manages accounts in DB (list, create, revoke 401, disable/enable, role toggle, retention 409) | Pass | — |
| `ADM-04` | Admin creates Part 1 photo questions + learner attempt & grading (`1/3`, `33.33%`) | Partial | `BUG-ADM-03` |
| `ADM-05` | Admin creates teaching -> DB persistence + live Birdie RAG without restart | Partial *(fixture Pass; live 429)* | *(External provider 429 — see Section 3)* |
| `ADM-06` | Remove/archive teaching -> Birdie stops invoking RAG (`mode=llm`, `sources=[]`) | Partial | `BUG-ADM-04` |
| `ADM-07` | Archive newly created question lesson -> disappears for learner (404), prior attempt kept (200) | Pass | — |

---

## 2. Defect Register (In-Scope for `011-fg04-fg08-admin-fix`)

### BUG-ADM-01 — Admin UI hides Teachings on `published` and `archived` lessons
- **Severity / Priority**: Medium / P1
- **QA Case**: `ADM-01`
- **Location**: `src/client/features/content/lesson-editor-page.tsx` (line 318)
- **Reproduction**: Sign in as admin, open `/admin/lessons/:id` for any published lesson containing teachings (e.g., `s5-grammar-part5-conditionals-participles`).
- **Observed**: Page renders `Lesson details` and `Questions (5)` but omits all 2 teachings because `DraftPublicationPanel` is conditionally rendered only when `isDraft === true`.
- **Expected**: Admin can inspect all teachings in read-only mode on `published` and `archived` lessons.
- **Fix Approach (Admin-only)**: Fetch teachings via `GET /api/v1/admin/lessons/{id}/teachings` and render a dedicated read-only `Teachings` section in `LessonEditorPage` whenever `!isDraft`.

### BUG-ADM-02 — Admin Teachings API serializes PascalCase JSON keys
- **Severity / Priority**: Low / P1
- **QA Case**: `ADM-01`
- **Location**: `src/server/modules/content/model.go` (lines 72–80)
- **Reproduction**: Call `GET /api/v1/admin/lessons/{id}/teachings` as admin on a lesson with teachings.
- **Observed**: Response items return `{"ID": "...", "LessonID": "...", "Kind": "...", "Title": "...", "Body": "...", "DisplayPhase": "...", "Position": 1}` instead of camelCase because `content.Teaching` lacks JSON struct tags.
- **Expected**: CamelCase JSON keys (`id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`) consistent with all other `/api/v1/admin/**` DTOs.
- **Fix Approach (Admin-only)**: Add explicit camelCase JSON struct tags to `content.Teaching` and add companion serialization tests.

### BUG-ADM-03 — Admin cannot upload/register new Part 1 image or audio media
- **Severity / Priority**: Medium / P2
- **QA Case**: `ADM-04`
- **Location**: `src/server/modules/content/draft_media.go` (lines 105–107), `src/client/features/content/DraftPublicationPanel.tsx` (line 102)
- **Reproduction**: Open a Part 1 draft lesson and attempt to upload a new local photo or call `POST /api/v1/admin/lessons/{id}/media-assets`.
- **Observed**: Endpoint is stubbed to return HTTP `503 MEDIA_UNAVAILABLE` (`"New private media registration is unavailable. You can select existing media."`); UI has no file upload control. (Note: `./test-admin` also had 0 files at test time.)
- **Expected**: Admin can upload validated PNG/JPEG/WebP photos and MP3/WAV/OGG/M4A audio into configured storage (`MEDIA_FIXTURES_DIR` in dev or R2 when configured), register metadata in existing table `media_assets`, attach to Part 1 groups, and publish seamlessly for unmodified learner preflight.
- **Fix Approach (Admin-only)**: Implement a storage adapter (`local` + optional `r2` S3 PutObject) behind `POST /api/v1/admin/lessons/{id}/media-assets`, merge registered `media_assets` into `draftMediaCandidates`/`resolveDraftGroups`, and add an Admin upload control to `DraftPublicationPanel`.

### BUG-ADM-04 — Admin lacks individual Teaching deletion API/UI; raw DB delete bypasses compiled manifest
- **Severity / Priority**: Medium / P1
- **QA Case**: `ADM-06`
- **Location**: `src/server/modules/content/handler.go` (lines 34–36), `src/server/modules/content/teaching.go`, `src/client/features/content/DraftPublicationPanel.tsx` (lines 85–99)
- **Reproduction**: Call `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` or inspect `DraftPublicationPanel` for a delete button. Separately, run `DELETE FROM teachings WHERE id = ...` in SQL while the lesson stays `published` and query Birdie on the World Map.
- **Observed**:
  1. `DELETE .../teachings/{teachingID}` returns `405 METHOD_NOT_ALLOWED`; UI only provides `Add teaching` / `Edit teaching`.
  2. Raw SQL delete from `teachings` leaves the teaching inside `fg04_lesson_manifests.payload`, so Birdie still returns `mode=rag` (`sources=2`) until the lesson is archived (`POST /archive`), after which Birdie immediately switches to `mode=llm` (`sources=[]`) with zero restart.
- **Expected**: Admin can delete teachings on `draft` lessons via API (`204`) and UI, published lessons enforce immutability (`409 CONTENT_IMMUTABLE`), and the read-only published UI clearly guides operators to archive/replace published lessons so Birdie RAG updates cleanly without touching FG08 learner code.
- **Fix Approach (Admin-only)**: Implement `Service.DeleteTeaching` + `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` with optimistic `baseRevision` check, add `Delete` button in `DraftPublicationPanel`, and add clear archive-to-remove-from-RAG guidance on published lessons.

### BUG-ADM-05 — `BIRDIE_AUTO_APPROVE_PUBLISHED=true` ignored on `main` (`APP_ENV=production`)
- **Severity / Priority**: Medium / P1
- **QA Case**: `ADM-05`, `ADM-06`
- **Location**: `src/server/modules/birdie/runtime.go` (lines 47–56), `src/server/modules/birdie/review_approval_test.go`, `.env.example` (line 63)
- **Reproduction**: Deploy or start the API from `main` with `APP_ENV=production`, `BIRDIE_RAG_ENABLED=true`, and `BIRDIE_AUTO_APPROVE_PUBLISHED=true`, then publish a new teaching lesson as Admin and query Birdie on the World Map.
- **Observed**: `autoApprovePublished` checked `env("APP_ENV") != "staging"`, forcing auto-approval to `false` on `production` (`main`), so newly published admin lessons/teachings were ignored by Birdie RAG without manual env whitelisting and restart.
- **Expected**: Opt-in `BIRDIE_AUTO_APPROVE_PUBLISHED=true` works consistently on both `staging` (`APP_ENV=staging`) and `main` (`APP_ENV=production`), remaining default-off when unset/`false` and failing closed on invalid boolean values.
- **Fix Approach (Operator env gate only)**: Allow `appEnv == "staging" || appEnv == "production"` in `autoApprovePublished`, add production test cases to `TestAutoApprovePublished` and `TestBirdieAutoApprovesPublishedContentOnProduction`, and update `.env.example`.

### UI-ADM-05 — `"Draft saved."` banner disappears immediately on `DraftPublicationPanel` remount
- **Severity / Priority**: Low / P3
- **QA Case**: `ADM-04`, `ADM-05`
- **Location**: `src/client/features/content/lesson-editor-page.tsx` (line 318), `src/client/features/content/DraftPublicationPanel.tsx` (lines 53–58)
- **Observed**: Saving groups/teachings triggers `onDraftSaved()` which increments `lesson.draftRevision`; `key={lesson.draftRevision}` unmounts and remounts `DraftPublicationPanel`, wiping local `status` (`"Draft saved."`).
- **Fix Approach (Admin-only)**: Lift draft-save confirmation notices to `LessonEditorPage` (via `onDraftSaved(message)` callback) so confirmation banners persist reliably.

---

## 3. Out-of-Scope Operational Observations (Do NOT Change Learner FG04/FG08)

1. **`APP_ENV=development` local guard**: Local development (`APP_ENV=development`) keeps `autoApprovePublished=false` so dev fixtures remain explicitly controlled via `BIRDIE_APPROVED_LESSONS`, while both `staging` and `main` (`production`) support opt-in `BIRDIE_AUTO_APPROVE_PUBLISHED=true`.
2. **External Provider Rate Limit (`429 PROVIDER_RATE_LIMIT`)**: Live Experiential Labs calls (`deepseek-v4.1-flash-1214-uncensored:free`) hit upstream 429 rate limits on the prior key during `ADM-05`/`ADM-06`. A replacement `EXPLABS_API_KEY` has been configured in local gitignored `.env` (never committed to Git). All iterative QA uses zero-token fixtures, reserving at most 1–2 minimal-token live requests (`LLM_MAX_TOKENS=160`, `LLM_REASONING_EFFORT=none`) for final smoke verification only.
3. **`./test-admin` empty directory**: The local `./test-admin` folder contained 0 files during QA; manual verification with real user-supplied Part 1 photos should place PNG/JPEG samples in `./test-admin` once `BUG-ADM-03` is implemented.

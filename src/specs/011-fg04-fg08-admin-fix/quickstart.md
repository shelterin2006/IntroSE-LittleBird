# Quickstart & Validation Guide: FG04-FG08-Admin Fix

**Feature**: `011-fg04-fg08-admin-fix`  
**Contracts**: [contracts/admin-content-api.md](contracts/admin-content-api.md) | **Data Model**: [data-model.md](data-model.md)

---

## 1. Prerequisites

- Go `1.27.5`, Node.js `24.22.x`, PostgreSQL 18.7 (loopback disposable DB).
- Build production client bundle from `src/client`:
  ```powershell
  Push-Location src/client; npm run build; Pop-Location
  ```
- Confirm zero edits were introduced into learner FG04 or FG08 behavior:
  ```powershell
  git diff --stat staging -- src/server/modules/lessons src/client/features/lessons src/client/features/birdie
  ```
  Expected output: empty (0 files changed). Inside `src/server/modules/birdie/`, only `runtime.go` (`autoApprovePublished` env gate) and `review_approval_test.go` may appear.

---

## 2. Automated Unit & Integration Verification (Mandatory Gates)

### Backend Unit + PostgreSQL Integration Tests
From `src/` with `TEST_DATABASE_URL` pointing to a disposable PostgreSQL 18 instance:

```powershell
# Operator env gate unit tests for staging & production (main)
go test -count=1 -v ./server/modules/birdie -run TestAutoApprovePublished

# Admin content fixes + companion unit/integration tests
go test -count=1 -v ./server/modules/content/...

# Mandatory FG04 & FG08 Learner Regression Suites (MUST pass unchanged)
go test -count=1 ./server/modules/lessons/... ./server/modules/birdie/... ./server/cmd/api
```

### Frontend Unit Tests & Build
From `src/client/`:

```powershell
npm test -- --run features/content
npm test -- --run
npm run build
```

---

## 3. End-to-End Validation Scenarios (Re-verifying `ADM-01`–`ADM-07`)

1. **Scenario 1 (`ADM-01` — `BUG-ADM-01` & `BUG-ADM-02`)**:
   - Call `GET /api/v1/admin/lessons/{publishedLessonId}/teachings` as admin -> verify `200 OK` and camelCase keys (`id`, `lessonId`, `kind`, `title`, `body`, `displayPhase`, `position`).
   - Open `/admin/lessons/{publishedLessonId}` and `/admin/lessons/{archivedLessonId}` in Chrome (1280 × 800) -> verify read-only `Teachings` list renders all teaching titles and bodies with no edit/delete controls.
2. **Scenario 2 (`ADM-06` — `BUG-ADM-04`)**:
   - In a `draft` lesson with 2 teachings, click `Delete teaching` on one -> verify `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}?baseRevision=...` returns `204`, DB row removed, and `"Teaching deleted."` notice stays visible (`UI-ADM-05`).
   - Call `DELETE .../teachings/{teachingID}` on a `published` lesson -> verify `409 CONTENT_IMMUTABLE`.
   - Publish a teaching lesson (`APP_ENV=staging`, `BIRDIE_AUTO_APPROVE_PUBLISHED=true`), confirm Birdie World Map returns `mode=rag` citing the new teaching (no restart), archive the lesson via Admin UI, and confirm Birdie World Map immediately returns `mode=llm`, `sources=[]` (no restart).
3. **Scenario 3 (`ADM-04` — `BUG-ADM-03`)**:
   - In a Part 1 `draft` lesson (with `MEDIA_FIXTURES_DIR` configured in dev, or R2 credentials in staging), upload a valid PNG photo (e.g., from `./test-admin`) and a WAV/MP3 audio file via the upload control -> verify `POST /api/v1/admin/lessons/{id}/media-assets` returns `201` and inserts into `media_assets`.
   - Upload an invalid file (e.g., `.svg` or `.txt` renamed to `.png`) -> verify `422 VALIDATION_ERROR` and nothing saved.
   - Attach the uploaded photo and audio in `GroupBuilder`, save groups (verify `"Draft saved."` persists — `UI-ADM-05`), publish to Night City, switch to Learner account, and complete the 3-question Part 1 quiz (1 right, 1 wrong, 1 blank) -> verify unmodified learner preflight loads the uploaded photo/audio and grading returns `1 / 3` (`33.33%`).
4. **Scenario 4 (Security & RBAC)**:
   - Repeat `GET/DELETE .../teachings` and `POST .../media-assets` with a learner cookie (`403 FORBIDDEN`) and unauthenticated (`401 UNAUTHENTICATED`).
   - Repeat `POST .../media-assets` without storage credentials configured -> verify `503 MEDIA_UNAVAILABLE` with no credential or path leakage.
5. **Scenario 5 (Minimal-Token Live Provider Smoke — Final Gate Only)**:
   - Run ONLY after Scenarios 1–4 and all zero-token fixture tests pass.
   - Load `EXPLABS_API_KEY` from local gitignored `.env` with strict token-saving overrides: `LLM_MAX_TOKENS=160`, `LLM_REASONING_EFFORT=none`.
   - Execute at most **2 short requests** (1 short World Map prompt verifying `mode=rag` on a newly published teaching under `APP_ENV=staging` or `production` + `BIRDIE_AUTO_APPROVE_PUBLISHED=true`, and 1 short prompt after archiving verifying `mode=llm`, `sources=[]`). Do NOT retry in a loop on HTTP 429.

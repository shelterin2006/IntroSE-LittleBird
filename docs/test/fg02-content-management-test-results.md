# FG02 Content Management – API and Admin UI Test Cases and Results

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Jira:** SCRUM-33 · **Scope:** admin content API (`src/server/modules/content/`) and admin UI (`src/client/`).
Schema-only checks are in [fg02-database-test-results.md](fg02-database-test-results.md).

## 1. Environment

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

| Item | Value |
| --- | --- |
| Date | 2026-11-17 |
| Branch | `feat/SCRUM-33-fg02-content-db` |
| OS | Windows 11 Pro 10.0.26200 |
| Go / PostgreSQL | go1.27.3, PostgreSQL 18.6; router `github.com/go-chi/chi/v5` v5.5.0 |
| Node / frontend | Node.js v24.19.0 (baseline 24.22.x, see limitations); React 19.3.1, React Router 8.5.1, Vite 8.3.6, TypeScript 6.0.3 |
| Browser | Chromium driven by agent-browser 0.38.1, 1280 px wide viewport |
| Identity | `DEV_PRINCIPAL=admin` or `learner` with `APP_ENV=development` (FG01 sessions not yet merged) |

## 2. How to Run

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

```bash
set -a; . ./.env; set +a                    # APP_ENV=development, DEV_PRINCIPAL=admin, DATABASE_URL, TEST_DATABASE_URL
docker compose -f docker-compose.dev.yml --env-file .env up -d db
(cd src && go run ./server/cmd/migrate)
docker exec -i littlebird-dev-db psql -U "$DB_USER" -d "$DB_NAME" < src/database/seeds/content_dev.sql
(cd src && go test -count=1 -v ./...)       # automated tests
MEDIA_FIXTURES_DIR="$PWD/src/database/seeds/media" go -C src run ./server/cmd/api
(cd src/client && npm ci && npm run dev)    # http://127.0.0.1:5173/admin/lessons
```

## 3. Automated Test Cases (API)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

| ID | Requirement | Test | Result |
| --- | --- | --- | --- |
| API-01 | FR-005: only administrators author content | `TestAccessMatrix`: all 10 admin routes return 401 for guests and 403 for learners | Pass |
| API-02 | Error envelope everywhere | `TestRouterErrorsUseEnvelope`: unknown path 404 and unsupported method 405 use `{error:{code,message,requestId}}` | Pass |
| API-03 | US1: create, reload, edit | `TestDraftCreateReloadEdit`: draft v1 owned by the admin; question with options and key survives reload; edits replace options atomically | Pass |
| API-04 | Edge cases: duplicates and invalid input | `TestValidationAndConflicts`: duplicate slug/position 409, 2 options 422, foreign correct label 422, disallowed audio 422, non-single-choice 422, client-set status/version 422, malformed JSON 400, unknown ID 404; nothing partial saved | Pass |
| API-05 | US2: invalid publication rejected | `TestPublishRejectsInvalidMaterial`: empty lesson, part/skill mismatch and Listening without audio return 422 with field paths; lessons stay draft; corrected lesson publishes | Pass |
| API-06 | FR-006: published content immutable | `TestPublishedContentIsImmutable`: edit, delete and add on published content return 409 | Pass |
| API-07 | FR-005: no key leakage | `TestPublicReaderNeverExposesKeys`: learner DTO JSON contains no explanation, correctness or answer; drafts not discoverable; server-only key reader correct | Pass |
| API-08 | US3 / FR-007: archive keeps history | `TestArchiveKeepsExistingAttemptsUsable`: archived lesson hidden from discovery and new attempts, still readable for existing attempts | Pass |
| API-09 | Edge case: archive racing attempt start | `TestArchiveWaitsForAttemptStart`: archive waits for the attempt transaction's lock, then succeeds | Pass |
| API-10 | US3: delete rules | `TestDeleteRules`: draft delete 204; referenced question/lesson 409 `CONTENT_REFERENCED` | Pass |
| API-11 | Lists | `TestListPaginationAndFilters`: page/pageSize/total, creation order, status filter, invalid query 422 | Pass |
| API-12 | Business rules (unit) | `TestValidateLessonCreate`, `TestValidateQuestionWrite`, `TestValidatePublish`, `TestNewAudioPolicyRejectsInvalidOrigins` | Pass |
| API-13 | Development identity is safe | `TestDevPrincipalRefusesOutsideDevelopment`, `TestDevPrincipalIgnoresRequestHeaders`, `TestRequireAdmin` | Pass |
| API-14 | Fixture media cannot leak files | `TestFixtureHandler`: audio served with explicit type and `nosniff`; directory listing, non-audio files, directories named `.wav`, `..` and encoded `..` all 404; the API refuses `MEDIA_FIXTURES_DIR` outside `APP_ENV=development` | Pass |

Command: `go test -count=1 -v ./...` from `src/` — 29 tests, all passed; `go vet ./...` clean.

**Lint:** ESLint 8.57.1 with the Super-Linter v7.4.0 template reports 234 errors on `src/client` (React automatic
JSX runtime and extensionless TypeScript imports). With `.github/linters/.eslintrc.yml` it reports 0.

## 4. Manual Test Cases (Admin UI)

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

| ID | Steps | Expected | Result |
| --- | --- | --- | --- |
| UI-01 | Open `/admin/lessons` | Table lists the seeded Part 2 (draft) and Part 5 (published) lessons with part, skill, status, question count and version | Pass |
| UI-02 | New lesson → title, slug `Bad Slug`, description → Create draft | Error under Slug, focus moves to Slug, title and description keep their values | Pass |
| UI-03 | Correct slug → Create draft | Editor opens at `/admin/lessons/{id}` with "Questions (0)" | Pass |
| UI-04 | Publish with no questions → confirm | Rejected; "Questions: Add at least one question before publishing"; lesson stays draft | Pass |
| UI-05 | Add question without choosing the correct answer → Save | "Some fields need attention"; typed prompt and options kept | Pass |
| UI-06 | Choose A → Save | "Question saved."; card shows A marked Correct and the explanation | Pass |
| UI-07 | Edit → Add option D → select D → Remove option D → Save | Correct choice cleared; "Choose the correct answer from this question's options" | Pass |
| UI-08 | Stop the API → change prompt → Save | "Cannot reach the server … Your input has been kept."; edited prompt still in the form; no success message for this save | Pass |
| UI-09 | Restart API → Save → Publish → confirm | "Lesson published…"; form read-only; only Archive remains | Pass |
| UI-10 | Archive → confirm; list with Status = Archived | "Lesson archived."; notice that attempts keep their content; lesson listed under Archived | Pass |
| UI-11 | Open the seeded Listening Part 2 draft | Three audio players; each `/media/fixtures/part2-q*.wav` returns 200 `audio/wav` | Pass |
| UI-12 | Restart API with `DEV_PRINCIPAL=learner` → open `/admin/lessons` | "You do not have permission to manage learning content."; no table; API returns 403 | Pass |
| UI-13 | `npm run build` | TypeScript strict check and Vite build succeed | Pass |
| UI-14 | Listening lesson with questions 2 and 3 missing audio → Publish; delete question 2; Publish again; edit question 3 | Errors first on cards 2 and 3; after the delete they are cleared, not shifted; republish marks only question 3; its edit form opens with the audio error | Pass |
| UI-15 | Change the lesson title without saving | Publish disabled with "Save or undo the lesson detail changes before publishing." | Pass |
| UI-16 | Save details | "Lesson details saved." stays visible, the heading updates and Publish is enabled again | Pass |

## 5. Known Limitations

Performed by: Tạ Đức Dũng (AI-assisted) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- **T025:** archive during a real FG04 attempt needs FG04's attempt start; API-08 and API-09 cover the FG02 side.
- **T029:** access was tested with `DEV_PRINCIPAL`; rerun API-01 and UI-12 with FG01 sessions and CSRF once merged.
- Checked at 1280 px only; 1024 px layout, keyboard-only navigation and contrast measurements are not yet recorded.
- Local Node.js is v24.19.0; the baseline is 24.22.x (`npm` reports `EBADENGINE`). Build results should be
  confirmed on 24.22.x.
- The Go API and admin UI are not yet in the deployment `Dockerfile`; Staging still serves the static preview.
  The current `Dockerfile` copies all of `src/` into the nginx web root, which would also publish Go and SQL
  sources (no secrets) — a DevOps follow-up.
- The Super-Linter job on this PR finished in about one second with no per-language results, so its
  `FILTER_REGEX_INCLUDE` step currently lints no files; a green check does not yet prove lint compliance.
- Super-Linter v7.4.0 ships golangci-lint 2.1.6, which may not load Go 1.27 modules once Go linting runs.

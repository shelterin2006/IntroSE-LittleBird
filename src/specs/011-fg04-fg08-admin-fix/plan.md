# Implementation Plan: FG04-FG08-Admin Fix

**Branch**: `fix/fg04-fg08-admin-fix` | **Date**: 2026-12-17 | **Spec**: [spec.md](spec.md)  
**Input**: Feature specification from `src/specs/011-fg04-fg08-admin-fix/spec.md` and [bug-report.md](bug-report.md)

## Summary

Resolve the five functional Admin/operator defects (`BUG-ADM-01`–`BUG-ADM-05`) and one draft-save banner UX bug (`UI-ADM-05`) discovered during TASK-82 Admin QA (`ADM-01`–`ADM-07`) while maintaining a **strict zero-modification boundary on existing learner-facing FG04 and FG08 features**:
1. Tag `content.Teaching` with camelCase JSON fields (`BUG-ADM-02`) and render a read-only `Teachings` panel in `LessonEditorPage` for `published` and `archived` lessons (`BUG-ADM-01`).
2. Add `DELETE /api/v1/admin/lessons/{id}/teachings/{teachingID}` with draft-only & optimistic `baseRevision` enforcement plus a `Delete teaching` button in `DraftPublicationPanel` (`BUG-ADM-04`), and widen `autoApprovePublished` in `src/server/modules/birdie/runtime.go` from `staging` only to `{staging, production}` so opt-in `BIRDIE_AUTO_APPROVE_PUBLISHED=true` works identically on both `staging` and `main` deployments (`BUG-ADM-05`) without touching any FG08 learner feature.
3. Implement `POST /api/v1/admin/lessons/{id}/media-assets` backed by the existing `media_assets` table (migration `0017`) and pluggable `LocalFixtureStorage` (dev) / `R2MediaStorage` (staging when configured) adapters, merge registered assets into `media-candidates` and `resolveDraftGroups`, and add an upload control to `DraftPublicationPanel` (`BUG-ADM-03`)—producing URLs already accepted by unmodified FG04 learner preflight.
4. Lift `"Draft saved."` / `"Teaching deleted."` confirmation notices to `LessonEditorPage` so remounting `DraftPublicationPanel` on `key={lesson.draftRevision}` no longer wipes feedback (`UI-ADM-05`).

## Technical Context

**Language/Version**: Go 1.27 (`go1.27.5`), TypeScript 6.0.3 (`strict: true`), Node.js 24.22.x (per root `requirements.txt`)  
**Primary Dependencies**: Go standard library, `github.com/go-chi/chi/v5`, `github.com/jackc/pgx/v5`, React 19.3.1, React Router, Vite 8.3.x, Vitest + React Testing Library, Playwright (E2E)  
**Storage**: PostgreSQL 18.7 (existing tables `lessons`, `teachings`, `fg04_lesson_manifests`, `media_assets`; zero new migrations); local `MEDIA_FIXTURES_DIR` (dev) and Cloudflare R2 S3-compatible object storage (staging, optional write creds)  
**Testing**: Go `go test` (unit + PostgreSQL integration tests in `./server/modules/content`, `./server/modules/birdie`, and `./server/cmd/api` using zero-token deterministic fixtures), client `npm test` (Vitest companion unit tests), FG04/FG08 learner regression suites (`./server/modules/lessons/...`, `./server/modules/birdie/...`), Chrome 1280 × 800 E2E re-verification, plus a single minimal-token live smoke using the updated `EXPLABS_API_KEY` in local ignored `.env`  
**Target Platform**: Linux container (`docker/Dockerfile`) and Windows local dev; desktop Chrome/Edge/Firefox/Safari (1280 × 800, down to 1024 px without horizontal scroll)  
**Project Type**: Full-stack web application (Go JSON API + React/Vite TypeScript SPA)  
**Performance Goals**: Admin API responses < 500 ms (p95); media upload validation & write bounded by 24 MiB limit and request timeout  
**Constraints**: Zero changes to learner FG04 (`src/server/modules/lessons/**`, `src/client/features/lessons/**`) or learner FG08 UI/agent/policy (`src/client/features/birdie/**`, `birdie/{agent,prompt_policy,resolver,service,quota*}.go`); only the operator env gate `autoApprovePublished` in `birdie/runtime.go` expands to `{staging, production}`; zero new Go/npm third-party dependencies; zero schema migrations  
**Scale/Scope**: Admin content management module only (~8 backend files + ~5 frontend files + companion unit/integration tests)

## Constitution Check

*GATE: Evaluated before Phase 0 research and re-checked after Phase 1 design against `src/.specify/memory/constitution.md` (v2.2.0).*

| # | Gate | Pre-Phase 0 | Post-Phase 1 | Evidence & Notes |
| --- | --- | --- | --- | --- |
| 1 | **Scope & ownership** | Satisfied | Satisfied | Traces to TASK-82 QA findings (`BUG-ADM-01`–`04`, `UI-ADM-05`) across FG02/FG04/FG08 Admin flows. Explicit learner FG04/FG08 non-modification boundary documented in `spec.md` & `contracts/`. Assign Jira follow-up ticket before implementation PR. |
| 2 | **Technical decisions** | Satisfied | Satisfied | Aligned with root `requirements.txt` (`go1.27.5`, Node 24.22.x, TS 6.0.3 strict, React 19.3.1, Vite 8.3.x). Zero new third-party dependencies; reuses `0017_media_assets` table and existing `allowedMediaURL` preflight contract. |
| 3 | **Structure & documentation** | Satisfied | Satisfied | Spec Kit artifacts stay under `src/specs/011-fg04-fg08-admin-fix/`; code changes stay under `src/server/modules/content/`, `src/server/cmd/api/main.go`, `src/client/features/content/`; `.env.example` updated for optional R2 upload placeholders; QA report updates go to `docs/test/` with PDF export upon retest. |
| 4 | **Validation (Principle II)** | Satisfied | Satisfied | Every new/modified business rule has a mandatory companion unit-test file mapped in `tasks.md`: `teaching_test.go`, `media_storage_test.go`, `draft_media_test.go`, `integration_test.go`, `ReadOnlyTeachingsPanel.test.tsx`, `DraftPublicationPanel.test.tsx`, `lesson-editor-page.test.tsx`, plus full FG04/FG08 learner regression suites. |
| 5 | **Security & AI accountability (Principle I)** | Satisfied | Satisfied | Protected data, trust boundaries, threats, and controls defined in `spec.md` (`SEC-001`–`SEC-004`): `adminGuard` + `RecheckAdminSession`, `CrossOriginProtection`, `MaxBytesReader` (24 MiB), magic-byte MIME validation, UUID keys, no secrets in Git/logs, `.env.example` placeholders only. |
| 6 | **Delivery & review** | Satisfied | Satisfied | Branch `fix/fg04-fg08-admin-fix` created from latest `staging` (`4ea6dd3b`); PR will target `staging` for independent review, CI checks, and staging verification before release to `main`. |
| 7 | **Product quality** | Satisfied | Satisfied | Admin UI checked at 1280 × 800 and 1024 px with keyboard-accessible controls, visible error/status banners, and zero horizontal scroll; learner FG04/FG08 regression gates guarantee zero degradation. |

## Project Structure

### Documentation (this feature)

```text
src/specs/011-fg04-fg08-admin-fix/
├── spec.md                              # Feature specification & learner non-regression boundary
├── bug-report.md                        # Consolidated QA defect register & impact report
├── plan.md                              # This file
├── research.md                          # Phase 0 architecture & security decisions
├── data-model.md                        # Teaching & MediaAsset entities and state rules
├── quickstart.md                        # End-to-end validation & regression runbook
├── checklists/
│   └── requirements.md                  # Spec quality checklist
├── contracts/
│   └── admin-content-api.md             # Admin REST & UI contracts + non-modification table
└── tasks.md                             # Dependency-ordered executable task list
```

### Source Code (repository root — Admin scope ONLY)

```text
src/server/
├── cmd/api/
│   ├── main.go                          # Wire optional MediaStorage (local dev or R2) into content.Service
│   └── birdie_rag_integration_test.go   # [BUG-ADM-05] Integration test for auto-approve on both staging & production
├── modules/birdie/
│   ├── runtime.go                       # [BUG-ADM-05] Expand autoApprovePublished env gate to staging & production
│   └── review_approval_test.go          # [Companion Unit Tests] TestAutoApprovePublished for staging, production & dev
└── modules/content/
    ├── model.go                         # [BUG-ADM-02] Add camelCase JSON struct tags to Teaching
    ├── handler.go                       # [BUG-ADM-03/04] Mount DELETE /teachings/{teachingID} & POST /media-assets
    ├── teaching.go                      # [BUG-ADM-04] Service.DeleteTeaching with lockDraft + baseRevision
    ├── teaching_test.go                 # [Companion Unit Tests] Teaching JSON tags & DeleteTeaching rules
    ├── media_storage.go                 # [BUG-ADM-03] MediaStorage interface, magic-byte validation, Local & R2 adapters
    ├── media_storage_test.go            # [Companion Unit Tests] Upload validation, path safety, SigV4/local storage
    ├── draft_media.go                   # [BUG-ADM-03] Register media_assets & merge into loadPublishedDraftMedia/candidates
    ├── draft_media_test.go              # [Companion Unit Tests] Candidate merging, part compatibility, deduplication
    ├── draft_definition.go              # [BUG-ADM-03] Resolve registered media_assets inside resolveDraftGroups
    └── integration_test.go              # [Integration Tests] PostgreSQL E2E for teaching CRUD/delete & media upload/publish

src/client/features/content/
├── types.ts                             # [BUG-ADM-01/02] Teaching camelCase type
├── content-api.ts                       # [BUG-ADM-01/03/04] listTeachings, deleteTeaching, uploadDraftMedia
├── ReadOnlyTeachingsPanel.tsx           # [BUG-ADM-01] Read-only teachings list for published/archived lessons
├── ReadOnlyTeachingsPanel.test.tsx      # [Companion Unit Tests] Published/archived rendering & empty state
├── DraftPublicationPanel.tsx            # [BUG-ADM-03/04/UI-ADM-05] Delete teaching, media upload form, lifted status callback
├── DraftPublicationPanel.test.tsx       # [Companion Unit Tests] Delete teaching, upload validation/503, lifted notices
├── lesson-editor-page.tsx               # [BUG-ADM-01/UI-ADM-05] Render ReadOnlyTeachingsPanel + preserve draft-saved notice
└── lesson-editor-page.test.tsx          # [Companion Unit Tests] Published/archived teachings & persistent save banner

.env.example                             # [SEC-003] Document non-secret placeholders for R2 upload variables
```

**Unmodified Learner Directories (Enforced Non-Regression Boundary)**:
- `src/server/modules/lessons/**` (0 edits)
- `src/client/features/lessons/**` (0 edits)
- `src/client/features/birdie/**` (0 edits)
- `src/server/modules/birdie/**` except `runtime.go` (`autoApprovePublished` env gate) and `review_approval_test.go` (0 learner behavior changes)

**Structure Decision**: Keep all fixes strictly inside the existing `src/server/modules/content` Go module and `src/client/features/content` React feature folder, wired once in `src/server/cmd/api/main.go`. This isolates every change to Administrator authoring while preserving 100% of FG04 and FG08 learner modules untouched.

## Low-Token Live Provider Verification Policy

To avoid exhausting the Experiential Labs key quota or triggering upstream `429 PROVIDER_RATE_LIMIT` / `PROVIDER_COOLDOWN`:
- **Secret Handling (Constitution Principle I)**: The replacement `EXPLABS_API_KEY` MUST remain exclusively in the gitignored local `.env` file (and operator deployment secrets on `staging`/`main`); NEVER place key literals in tracked specs, plans, tests, or logs.
- **Zero-Token Default**: All unit tests, PostgreSQL integration tests, and iterative Chrome E2E runs MUST use the deterministic provider fixture (`configureBirdieTestProvider`) consuming **0 upstream tokens**.
- **Minimal Live Smoke Gate (Final Step Only)**: Run live provider verification **once** after all deterministic tests pass, with minimal token caps (`LLM_MAX_TOKENS=160`, `LLM_REASONING_EFFORT=none`), short prompts (<= 15 words), at most **2 live requests** total (1 RAG hit after publish + 1 non-RAG/LLM check after archive), and **no retry loops** if an upstream 429 occurs.

## Complexity Tracking

No Constitution violations. All 7 gates are satisfied without exceptions.

# Implementation Plan: FG09 Vocabulary Notebook (UC-VOC-01)

**Branch**: `feat/fg09-vocabulary-notebook` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/006-fg09-vocabulary-notebook/spec.md`

## Summary

Implement **FG09 Vocabulary Notebook (UC-VOC-01: Save Vocabulary & Manage Personal Vocabulary List)** across PostgreSQL, the Go HTTP API (`src/server/modules/vocabulary/`), and the React + Vite frontend (`src/client/features/vocabulary/`). Learners can save unfamiliar words/phrases during eligible practice lessons (UC-LES-01) or post-submission attempt reviews (UC-LES-03) with pre-filled lesson context and static/user-provided Vietnamese meanings and personal notes, browse/inspect saved words on the `/vocabulary` page, and delete entries—all persisted in PostgreSQL with strict server-side learner ownership (`auth.FromContext`), case/whitespace deduplication (`lower(btrim(word))`), zero external AI calls, and complete exclusion from restricted assessments (Placement Test, Zone Trial, Mock Test).

## Technical Context

**Language/Version**: Go 1.27 (`go1.27.3`), TypeScript 6.0.3 (`strict: true`), Node.js 24.22.x (per `requirements.txt`)

**Primary Dependencies**:
- Backend: `github.com/go-chi/chi/v5`, `github.com/jackc/pgx/v5/pgxpool`, internal `littlebird/server/shared/{auth,db,httpx}`
- Frontend: React 19.3.1, Vite 8.3.6, React Router 8.5.1, shared `src/client/shared/api.ts`, existing CSS tokens in `src/client/styles.css` (`#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, 10px cut corners)

**Storage**: PostgreSQL 18 (`pgx/v5`), reusing existing tables from `src/database/migrations/0012_vocabulary_memory.up.sql` (`vocabulary_entries`, `vocabulary_contexts`, `learner_vocabulary`) plus a reversible migration `0018_learner_vocabulary_note.{up,down}.sql` adding `note text NOT NULL DEFAULT ''` to `learner_vocabulary`.

**Testing**:
- Backend: Go `testing` (`go test ./server/modules/vocabulary/...`) in `src/server/modules/vocabulary/vocabulary_test.go`
- Frontend: Vitest 5.1.1 + React Testing Library 16.3.3 (`npm test` in `src/client/`)

**Target Platform**: Linux server (Go API + PostgreSQL 18) and desktop web browsers (Chrome, Edge, Firefox, Safari; 1024px+ viewport)

**Project Type**: Full-stack web application (Go REST API + React/Vite SPA + PostgreSQL migrations)

**Performance Goals**: Standard authenticated API responses under 500 ms; in-app page transitions under 1 second (proposed targets per Vision Document / UI-UX input; measured separately during verification).

**Constraints**:
- Strict learner ownership derived exclusively from `auth.FromContext`; never trust client-supplied `user_id`.
- Deduplication via `normalized_lemma = lower(btrim(word))` and `PRIMARY KEY (user_id, vocabulary_id)` returning `409 Conflict` with existing entry details.
- Preserve existing SRS columns on `learner_vocabulary` (`state`, `ease_factor`, `interval_days`, `repetitions`, `lapses`, `due_at`) for T07.
- Static/user-provided data only; zero external AI API calls.
- Save Vocabulary trigger MUST NOT appear in Placement Test, Zone Trial, or Mock Test.
- Migrations MUST use `IF NOT EXISTS` / `IF EXISTS` with no explicit `BEGIN;` or `COMMIT;` statements.

**Scale/Scope**: Single learner notebook CRUD slice (4 HTTP endpoints, 1 additive migration, 1 frontend feature module, route + nav registration, practice/review save integration, and companion unit/integration tests).

## Constitution Check

*GATE: Evaluated before Phase 0 research and re-checked after Phase 1 design.*

1. **Scope and ownership**: **Satisfied** — Scoped to FG09 UC-VOC-01 covering Backend (T06) and Frontend (U03), with testable acceptance scenarios in [spec.md](spec.md). Out-of-scope items (SRS scheduling/T07, post-save editing) are explicitly bounded in Assumptions.
2. **Technical decisions**: **Satisfied** — Uses exact `requirements.txt` baseline (Go 1.27 / `go1.27.3`, Node 24.22.x, TypeScript 6.0.3 strict, React 19.3.1, Vite 8.3.6), PostgreSQL 18 via `pgx/v5`, `chi/v5`, and existing `src/client/styles.css` tokens. No new third-party dependencies required.
3. **Structure and documentation**: **Satisfied** — Application code placed under `src/database/migrations/`, `src/server/modules/vocabulary/`, and `src/client/features/vocabulary/`; Spec Kit artifacts under `src/specs/006-fg09-vocabulary-notebook/`.
4. **Validation**: **Satisfied** — Maps every business rule (`BR-001`–`BR-005`) to companion test files:
   - Backend: `src/server/modules/vocabulary/vocabulary_test.go` (`go test ./server/modules/vocabulary/...`) covering save, case/whitespace deduplication, `409 Conflict`, cross-user ownership denial (`401`/`404`), list/detail filtering, and delete persistence.
   - Frontend: `src/client/features/vocabulary/__tests__/vocabulary.test.tsx` (`npm test` in `src/client/`) covering list rendering, empty/loading/error-retry states, save modal validation, restricted assessment exclusion, and delete flow.
5. **Security and AI accountability**: **Satisfied** — Protected data (`learner_vocabulary`, personal notes), trust boundary (authenticated `/api/v1` session via `requireLearner` + `auth.FromContext`), parameterized SQL queries, input validation, and default-deny (`401`/`403`/`404`) are designed in [contracts/vocabulary-api.md](contracts/vocabulary-api.md). Zero external AI calls; no new environment variables or secrets required.
6. **Delivery and review**: **Satisfied** — Work executes on task branch `feat/fg09-vocabulary-notebook` branched from `staging`, targeting PR into `staging` with independent review before release promotion to `main`.
7. **Product quality**: **Satisfied** — Explicit Loading, Error (with Retry), and Empty (with Map/Lessons CTA) states, UTF-8 Vietnamese support, keyboard-accessible modal/controls, and no false-positive save feedback.

**Post-Design Re-Check**: All 7 gates remain **Satisfied** after Phase 1 data model and API contract design. No Constitution violations require Complexity Tracking.

## Project Structure

### Documentation (this feature)

```text
src/specs/006-fg09-vocabulary-notebook/
├── plan.md                        # This file (/speckit-plan output)
├── research.md                    # Phase 0 research & technical decisions
├── data-model.md                  # Phase 1 PostgreSQL schema & entity model
├── quickstart.md                  # Phase 1 end-to-end validation guide
├── contracts/
│   └── vocabulary-api.md          # Phase 1 HTTP API contract (/api/v1/vocabulary)
├── checklists/
│   └── requirements.md            # Spec quality checklist
└── tasks.md                       # Phase 2 output (/speckit-tasks - not created here)
```

### Source Code (repository root)

```text
src/
├── database/
│   └── migrations/
│       ├── 0012_vocabulary_memory.up.sql          # Existing canonical vocabulary & learner_vocabulary tables
│       ├── 0018_learner_vocabulary_note.up.sql    # New: ADD COLUMN IF NOT EXISTS note text NOT NULL DEFAULT ''
│       └── 0018_learner_vocabulary_note.down.sql  # New: DROP COLUMN IF EXISTS note
├── server/
│   ├── cmd/api/
│   │   └── main.go                                # Mount vocabulary.NewHandler(pool).Register(api) under /api/v1
│   └── modules/
│       └── vocabulary/
│           ├── http.go                            # chi router, requireLearner, auth.FromContext, httpx handlers
│           ├── service.go                         # Validation, normalization, deduplication, transaction logic
│           ├── types.go                           # Request/response DTOs & domain errors
│           └── vocabulary_test.go                 # Unit + HTTP/DB tests (save, dedup, ownership, list/detail, delete)
└── client/
    ├── app.tsx                                    # Register /vocabulary route under learner RequireRole + AppShell
    ├── styles.css                                 # Existing theme tokens (#07060f, #0f0e1d, #fcee0a, #00f0ff, 10px cut corners)
    └── features/
        ├── shell/                                 # Add Vocabulary Notebook nav link in AppShell
        ├── lessons/                               # Integrate Save Word trigger in eligible practice/review views only
        └── vocabulary/
            ├── api.ts                             # Typed API client using shared/api.ts
            ├── types.ts                           # TypeScript interfaces for vocabulary entries & requests
            ├── validation.ts                      # Pure client-side validation & assessment-eligibility helpers
            ├── SaveVocabularyModal.tsx            # Pre-filled save modal with static meaning, lesson context & note
            ├── VocabularyNotebookPage.tsx         # List, detail panel/modal, delete, Loading/Error(Retry)/Empty states
            └── __tests__/
                └── vocabulary.test.tsx            # Vitest + RTL tests for list, states, modal validation, delete
```

**Structure Decision**: Follow the established modular monolith layout in `src/server/modules/<domain>/` (matching `profile`), numbered SQL migrations in `src/database/migrations/`, and feature-sliced React modules in `src/client/features/<domain>/`.

## Complexity Tracking

No Constitution violations were identified; this section is intentionally empty.

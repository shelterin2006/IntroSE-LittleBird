# Implementation Plan: FG09 Vocabulary Notebook & Spaced Review (UC-VOC-01 & UC-VOC-02)

**Branch**: `feat/fg09-vocabulary-notebook` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/006-fg09-vocabulary-notebook/spec.md`

## Summary

Implement **FG09 Vocabulary Notebook (UC-VOC-01: T06 + U03)** and **Spaced Review (UC-VOC-02: T07 + U04)** across PostgreSQL, the Go HTTP API (`src/server/modules/vocabulary/`), and the React + Vite frontend (`src/client/features/vocabulary/`).

- **UC-VOC-01 (T06 & U03 — Completed)**: Learners save unfamiliar words during eligible practice lessons (UC-LES-01) or post-submission attempt reviews (UC-LES-03), browse/inspect saved words on `/vocabulary`, and soft-delete entries—with strict server-side learner ownership (`auth.FromContext`), case/whitespace deduplication (`lower(btrim(word))`), zero external AI calls, and complete exclusion from restricted assessments.
- **UC-VOC-02 (T07 & U04 — Extension)**: Learners see their live due-for-review count and "Start Review" entry point on `/vocabulary`, launch a flashcard review session at `/vocabulary/review` ordered by earliest `due_at <= now()`, flip cards (front: word + optional context; back: Vietnamese meaning, IPA, example, personal note, 4 recall ratings `Again`/`Hard`/`Good`/`Easy`), and submit idempotent ratings (`reviewEventId` UUID) processed by a deterministic SM-2 variant (`sm2-v1` in `srs.go`, documented in [srs-rules.md](srs-rules.md)) inside a single PostgreSQL transaction with row locking (`FOR UPDATE`) and immutable `vocabulary_review_events` persistence.

## Technical Context

**Language/Version**: Go 1.27 (`go1.27.3`), TypeScript 6.0.3 (`strict: true`), Node.js 24.22.x (per `requirements.txt`)

**Primary Dependencies**:
- Backend: `github.com/go-chi/chi/v5`, `github.com/jackc/pgx/v5/pgxpool`, internal `littlebird/server/shared/{auth,db,httpx}`
- Frontend: React 19.3.1, Vite 8.3.6, React Router 8.5.1, shared `src/client/shared/api.ts`, existing CSS tokens in `src/client/styles.css` (`#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, 10px cut corners)

**Storage**: PostgreSQL 18 (`pgx/v5`), reusing existing tables and columns with **zero new migrations required**:
- `src/database/migrations/0012_vocabulary_memory.up.sql`: `vocabulary_entries`, `vocabulary_contexts`, `learner_vocabulary` (already includes `state`, `ease_factor`, `interval_days`, `repetitions`, `lapses`, `due_at`, `last_reviewed_at`, and `learner_vocabulary_due_idx`), and `vocabulary_review_events` (`id` UUID PK idempotency key, `user_id`, `vocabulary_id`, `rating`, `previous_due_at`, `next_due_at`, `previous_interval_days`, `next_interval_days`, `scheduler_version`, `reviewed_at`).
- `src/database/migrations/0018_learner_vocabulary_note.up.sql`: `note` column on `learner_vocabulary`.
- `src/database/migrations/0019_learner_vocabulary_snapshot_and_soft_delete.up.sql`: personal snapshot columns (`meaning_vi`, `definition_en`, `ipa`, `example_en`, `example_vi`, `context_*`) and `deleted_at` soft-delete column on `learner_vocabulary`.

**Testing**:
- Backend: Go `testing` (`go test ./server/modules/vocabulary/...`) in `src/server/modules/vocabulary/srs_test.go` (pure SM-2 unit tests) and `src/server/modules/vocabulary/vocabulary_test.go` (HTTP + PostgreSQL integration tests).
- Frontend: Vitest 5.1.1 + React Testing Library 16.3.3 (`npm test` in `src/client/`) in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx`.

**Target Platform**: Linux server (Go API + PostgreSQL 18) and desktop web browsers (Chrome, Edge, Firefox, Safari; 1024px+ viewport)

**Project Type**: Full-stack web application (Go REST API + React/Vite SPA + PostgreSQL migrations)

**Performance Goals**: Standard authenticated API responses under 500 ms; in-app page transitions under 1 second (proposed targets per Vision Document / UI-UX input; measured separately during verification).

**Constraints**:
- Strict learner ownership derived exclusively from `auth.FromContext`; never trust client-supplied `user_id`.
- Deduplication via `normalized_lemma = lower(btrim(word))` and `PRIMARY KEY (user_id, vocabulary_id)` returning `409 Conflict` with existing entry details.
- Deterministic SRS (`sm2-v1`) executed solely on the server (`srs.go`); zero external AI API calls and complete independence from FG08 Birdie AI.
- Idempotent review submission via client-generated UUID `reviewEventId` stored as `vocabulary_review_events.id`, guarded inside a single PostgreSQL transaction with `SELECT ... FOR UPDATE` on `learner_vocabulary`.
- Soft-delete integrity: `deleted_at IS NULL` enforced on due queue and review submission (`404` on soft-deleted cards), while `vocabulary_review_events` (`ON DELETE RESTRICT`) remain intact.
- Save Vocabulary trigger MUST NOT appear in Placement Test, Zone Trial, or Mock Test.
- Migrations MUST use `IF NOT EXISTS` / `IF EXISTS` with no explicit `BEGIN;` or `COMMIT;` statements (no new migration needed for T07).

**Scale/Scope**: Full FG09 Vocabulary Notebook & Spaced Review slice (UC-VOC-01 + UC-VOC-02: 6–7 HTTP endpoints, pure `sm2-v1` scheduler, 2 frontend pages `/vocabulary` and `/vocabulary/review`, and companion unit/integration tests).

## Constitution Check

*GATE: Evaluated before Phase 0 research and re-checked after Phase 1 design.*

1. **Scope and ownership**: **Satisfied** — Scoped to FG09 UC-VOC-01 (T06 + U03) and UC-VOC-02 (T07 + U04), with testable acceptance scenarios in [spec.md](spec.md) and deterministic SRS rules in [srs-rules.md](srs-rules.md).
2. **Technical decisions**: **Satisfied** — Uses exact `requirements.txt` baseline (Go 1.27 / `go1.27.3`, Node 24.22.x, TypeScript 6.0.3 strict, React 19.3.1, Vite 8.3.6), PostgreSQL 18 via `pgx/v5`, `chi/v5`, and existing `src/client/styles.css` tokens (`#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, 10px cut corners). No new third-party dependencies or schema migrations required.
3. **Structure and documentation**: **Satisfied** — Application code placed under `src/server/modules/vocabulary/` and `src/client/features/vocabulary/`; Spec Kit artifacts (including `srs-rules.md`) under `src/specs/006-fg09-vocabulary-notebook/`.
4. **Validation**: **Satisfied** — Maps every business rule (`BR-001`–`BR-010`) to companion test files:
   - Backend Unit (`srs_test.go`): `go test ./server/modules/vocabulary/...` covering all 4 ratings (`again`/`hard`/`good`/`easy`), repeated reviews, lapses, `ease_factor >= 1.30` floor, `state` transitions (`new` -> `learning` -> `review` -> `mastered`), and deterministic timestamps.
   - Backend Integration (`vocabulary_test.go`): `go test ./server/modules/vocabulary/...` covering UC-VOC-01 CRUD + UC-VOC-02 due-queue filtering (due vs future vs soft-deleted), transactional review submission + `vocabulary_review_events` persistence, idempotency on retried `reviewEventId`, invalid rating (`422`), and cross-user/unauthenticated denial (`401`/`404`).
   - Frontend (`src/client/features/vocabulary/__tests__/vocabulary.test.tsx`): `npm test` in `src/client/` covering UC-VOC-01 flows + UC-VOC-02 due-count banner, card flip, rating submission + next schedule display, next card advance, session completion, empty states ("No saved words yet" vs "All caught up for today"), and failed-submit retry reusing the same `reviewEventId`.
5. **Security and AI accountability**: **Satisfied** — Protected data (`learner_vocabulary`, `vocabulary_review_events`), trust boundary (authenticated `/api/v1` session via `requireLearner` + `auth.FromContext`), parameterized SQL queries, row locking (`FOR UPDATE`), input validation (`422`), idempotency, soft-delete enforcement (`404`), and default-deny (`401`/`403`/`404`) are designed in [contracts/vocabulary-api.md](contracts/vocabulary-api.md). Zero external AI calls; independent of FG08 Birdie AI; no new secrets or `.env` variables required.
6. **Delivery and review**: **Satisfied** — Work executes on task branch `feat/fg09-vocabulary-notebook` branched from `staging`, targeting PR into `staging` with independent review before release promotion to `main`.
7. **Product quality**: **Satisfied** — Explicit Loading, Error (with Retry), and Empty (with Map/Lessons CTA) states, UTF-8 Vietnamese support, keyboard-accessible modal/controls, and no false-positive save feedback.

**Post-Design Re-Check**: All 7 gates remain **Satisfied** after Phase 1 data model and API contract design. No Constitution violations require Complexity Tracking.

## Project Structure

### Documentation (this feature)

```text
src/specs/006-fg09-vocabulary-notebook/
├── plan.md                        # This file (/speckit-plan output)
├── srs-rules.md                   # T07 deliverable: deterministic SM-2 variant (sm2-v1) specification
├── research.md                    # Phase 0 research & technical decisions
├── data-model.md                  # Phase 1 PostgreSQL schema & entity model (UC-VOC-01 + UC-VOC-02)
├── quickstart.md                  # Phase 1 end-to-end validation guide
├── contracts/
│   └── vocabulary-api.md          # Phase 1 HTTP API contract (/api/v1/vocabulary & review endpoints)
├── checklists/
│   └── requirements.md            # Spec quality checklist
└── tasks.md                       # Phase 2 output (/speckit-tasks)
```

### Source Code (repository root)

```text
src/
├── database/
│   └── migrations/
│       ├── 0012_vocabulary_memory.up.sql                          # Existing: canonical vocab, learner_vocabulary (with SRS), vocabulary_review_events
│       ├── 0018_learner_vocabulary_note.{up,down}.sql             # Existing: personal note column
│       └── 0019_learner_vocabulary_snapshot_and_soft_delete.{up,down}.sql  # Existing: personal snapshot & deleted_at
├── server/
│   ├── cmd/api/
│   │   └── main.go                                                # Mount vocabulary.NewHandler(pool).Register(api) under /api/v1
│   └── modules/
│       └── vocabulary/
│           ├── http.go                                            # chi router (+ review-queue, /{id}/review, /{id}/reviews)
│           ├── srs.go                                             # New (T07): pure deterministic sm2-v1 scheduler functions
│           ├── srs_test.go                                        # New (T07): unit tests for all 4 ratings, lapses, bounds, states
│           ├── service.go                                         # Extend: GetReviewQueue, SubmitReview (tx + FOR UPDATE + idempotency), ListReviews
│           ├── types.go                                           # Extend: ReviewQueueResponse, SubmitReviewInput, ReviewResult, ReviewEvent
│           └── vocabulary_test.go                                 # Extend: HTTP/DB tests for due queue, tx review, idempotency, 422/401/404
└── client/
    ├── app.tsx                                                    # Extend: register /vocabulary/review under learner RequireRole + AppShell
    ├── styles.css                                                 # Existing theme tokens (#07060f, #0f0e1d, #fcee0a, #00f0ff, 10px cut corners)
    └── features/
        ├── shell/                                                 # Existing Vocabulary Notebook nav link in AppShell
        ├── lessons/                                               # Existing Save Word trigger in eligible practice/review views only
        └── vocabulary/
            ├── api.ts                                             # Extend: getReviewQueue(), submitVocabularyReview(), listVocabularyReviews()
            ├── types.ts                                           # Extend: ReviewRating, ReviewQueueResponse, ReviewCard, ReviewResult
            ├── validation.ts                                      # Existing validation & assessment-eligibility helpers
            ├── SaveVocabularyModal.tsx                            # Existing save modal (UC-VOC-01)
            ├── VocabularyNotebookPage.tsx                         # Extend (U04): live due count badge + "Start Review" CTA -> /vocabulary/review
            ├── VocabularyReviewPage.tsx                           # New (U04): flashcard flip, 4 recall ratings, next schedule, summary, empty/error states
            └── __tests__/
                └── vocabulary.test.tsx                            # Extend (U04): due banner, flip, submit, advance, summary, empty states, retry UUID reuse
```

**Structure Decision**: Follow the established modular monolith layout in `src/server/modules/<domain>/` (matching `profile`), numbered SQL migrations in `src/database/migrations/`, and feature-sliced React modules in `src/client/features/<domain>/`.

## Complexity Tracking

No Constitution violations were identified; this section is intentionally empty.

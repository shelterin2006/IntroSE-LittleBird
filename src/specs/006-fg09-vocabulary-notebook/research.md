# Research & Technical Decisions: FG09 Vocabulary Notebook (UC-VOC-01)

**Feature**: `006-fg09-vocabulary-notebook` | **Date**: 2026-12-02

## 1. Reusing `0012_vocabulary_memory` Schema + Additive Migration `0018`

- **Decision**: Reuse `vocabulary_entries`, `vocabulary_contexts`, and `learner_vocabulary` from `src/database/migrations/0012_vocabulary_memory.up.sql`, and add `src/database/migrations/0018_learner_vocabulary_note.{up,down}.sql` to add `note text NOT NULL DEFAULT ''` to `learner_vocabulary`.
- **Rationale**:
  - `vocabulary_entries` already enforces `normalized_lemma = lower(btrim(normalized_lemma))`, `UNIQUE (normalized_lemma, part_of_speech, sense_key)`, and `CHECK (status = 'draft' OR btrim(meaning_vi) <> '')`.
  - `vocabulary_contexts` already stores `lesson_id`, `question_id`, `teaching_id`, `source_type`, `context_text`, `source_title_snapshot`, and `source_part_snapshot` with `ON DELETE SET NULL` so saved words survive content edits/deletions.
  - `learner_vocabulary` already has `PRIMARY KEY (user_id, vocabulary_id)` (enforcing per-learner ownership and deduplication) and pre-defines SRS columns (`state`, `ease_factor`, `interval_days`, `repetitions`, `lapses`, `due_at`) needed by T07.
  - Adding `note` via `ALTER TABLE learner_vocabulary ADD COLUMN IF NOT EXISTS note text NOT NULL DEFAULT '';` (without `BEGIN;`/`COMMIT;`, matching the repository's migration runner) keeps the change minimal and reversible.
- **Alternatives considered**: Creating a separate `vocabulary_notes` table (rejected: unnecessary join and complexity for a 1:1 personal note per learner vocabulary card).

## 2. Backend Module & Auth Boundary Pattern

- **Decision**: Implement `src/server/modules/vocabulary/` mirroring `src/server/modules/profile/http.go` (`requireLearner` middleware, `auth.FromContext`, `httpx.HandlerFunc`, `httpx.DecodeJSON`, `httpx.WriteData`, `httpx.WriteError`) and mount `vocabulary.NewHandler(pool).Register(api)` under `/api/v1` in `src/server/cmd/api/main.go`.
- **Rationale**: Keeps authentication, role enforcement (`auth.RoleLearner`), error envelopes, and router composition uniform across all learner-facing endpoints, and guarantees `user_id` is never read from client payloads.
- **Alternatives considered**: Putting vocabulary routes inside `lessons` module (rejected: FG09 is a distinct functional group that will grow with T07 spaced review).

## 3. Deduplication & Conflict Response Semantics

- **Decision**: Normalize incoming words with `lower(btrim(word))`, resolve or insert the canonical `vocabulary_entries` row (`status = 'published'`, using `(normalized_lemma, part_of_speech, sense_key)`), optionally attach a `vocabulary_contexts` row when lesson context is supplied, and insert into `learner_vocabulary`. If `(user_id, vocabulary_id)` already exists, return `409 Conflict` with error code `VOCABULARY_ALREADY_SAVED` and the existing saved entry summary in the error payload.
- **Rationale**: Satisfies both `FR-004` (prevent duplicate saves and return existing entry info) and the existing `PRIMARY KEY (user_id, vocabulary_id)` constraint without silently overwriting the learner's existing note or SRS state.
- **Alternatives considered**: Silent upsert (`ON CONFLICT DO UPDATE`) returning `200 OK` (rejected: spec explicitly requires returning `409 Conflict` with existing entry info when already saved).

## 4. Frontend Feature Architecture & Assessment Restriction Guard

- **Decision**: Create `src/client/features/vocabulary/` using `src/client/shared/api.ts` and existing `src/client/styles.css` cyberpunk/dark tokens (`#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, 10px cut corners). Register `/vocabulary` under `RequireRole role="learner"` + `AppShell` in `src/client/app.tsx`. Gate the "Save Word" trigger through a pure helper `canSaveVocabularyInContext(contextType)` that returns `true` only for eligible practice lessons (`UC-LES-01`) and post-submission practice reviews (`UC-LES-03`), and `false` for Placement Test, Zone Trial, and Mock Test.
- **Rationale**: Centralizing eligibility in a pure function makes `BR-004` directly unit-testable in Vitest and prevents accidental rendering of the Save button in restricted assessments.
- **Alternatives considered**: Inline conditional checks scattered across lesson components (rejected: error-prone and harder to unit test).

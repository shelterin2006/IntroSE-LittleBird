# Data Model: FG09 Vocabulary Notebook (UC-VOC-01)

**Feature**: `006-fg09-vocabulary-notebook` | **Date**: 2026-12-02

## 1. Existing Tables Reused (`0012_vocabulary_memory.up.sql`)

### `vocabulary_entries`
Canonical dictionary entries shared across learners.

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Canonical vocabulary ID |
| `lemma` | `varchar(200)` | `NOT NULL`, `btrim(lemma) <> ''` | Display word/phrase |
| `normalized_lemma` | `varchar(200)` | `NOT NULL`, `normalized_lemma = lower(btrim(normalized_lemma))` | Deduplication key |
| `part_of_speech` | `varchar(50)` | `NOT NULL`, `btrim(part_of_speech) <> ''` | e.g., `noun`, `verb`, `adj`, `phrase` |
| `sense_key` | `varchar(100)` | `NOT NULL DEFAULT ''` | Disambiguates word senses |
| `meaning_vi` | `varchar(2000)` | `NOT NULL DEFAULT ''`, required non-blank when `status <> 'draft'` | Static or user-provided Vietnamese meaning |
| `definition_en` | `varchar(2000)` | `NOT NULL DEFAULT ''` | Optional English definition |
| `ipa` | `varchar(200)` | `NOT NULL DEFAULT ''` | Optional IPA pronunciation |
| `example_en` | `varchar(2000)` | `NOT NULL DEFAULT ''` | Optional English example |
| `example_vi` | `varchar(2000)` | `NOT NULL DEFAULT ''` | Optional Vietnamese example |
| `status` | `text` | `NOT NULL DEFAULT 'draft'`, `IN ('draft', 'published', 'archived')` | Learner saves use `'published'` |

- **Unique Constraint**: `UNIQUE (normalized_lemma, part_of_speech, sense_key)`

### `vocabulary_contexts`
Source lesson/question/teaching context snapshots linked to `vocabulary_entries`.

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| `id` | `uuid` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Context record ID |
| `vocabulary_id` | `uuid` | `NOT NULL REFERENCES vocabulary_entries(id) ON DELETE RESTRICT` | Linked canonical word |
| `lesson_id` | `uuid` | `REFERENCES lessons(id) ON DELETE SET NULL` | Nullable source lesson |
| `question_id` | `uuid` | `REFERENCES questions(id) ON DELETE SET NULL` | Nullable source question |
| `teaching_id` | `uuid` | `REFERENCES teachings(id) ON DELETE SET NULL` | Nullable source teaching |
| `source_type` | `text` | `NOT NULL`, `IN ('lesson', 'question', 'teaching')` | Context origin |
| `context_text` | `varchar(4000)` | `NOT NULL`, `btrim(context_text) <> ''` | Source sentence/context |
| `source_title_snapshot` | `varchar(200)` | `NOT NULL`, `btrim(source_title_snapshot) <> ''` | Lesson title snapshot |
| `source_part_snapshot` | `smallint` | `NOT NULL`, `BETWEEN 1 AND 7` | TOEIC Part 1–7 snapshot |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` | Used to select latest context |

### `learner_vocabulary`
Per-learner personal notebook membership and SRS state (preserving T07 columns).

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id) ON DELETE RESTRICT` | Always derived from `auth.FromContext` |
| `vocabulary_id` | `uuid` | `NOT NULL REFERENCES vocabulary_entries(id) ON DELETE RESTRICT` | Linked canonical word |
| `note` *(new in 0018)* | `text` | `NOT NULL DEFAULT ''` | Learner's personal note |
| `state` | `text` | `NOT NULL DEFAULT 'new'` | Preserved for T07 SRS |
| `ease_factor` | `numeric(4,2)` | `NOT NULL DEFAULT 2.50` | Preserved for T07 SRS |
| `interval_days` | `integer` | `NOT NULL DEFAULT 0` | Preserved for T07 SRS |
| `repetitions` | `integer` | `NOT NULL DEFAULT 0` | Preserved for T07 SRS |
| `lapses` | `integer` | `NOT NULL DEFAULT 0` | Preserved for T07 SRS |
| `due_at` | `timestamptz` | `NOT NULL DEFAULT now()` | Preserved for T07 SRS |
| `last_reviewed_at` | `timestamptz` | Nullable | Preserved for T07 SRS |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` | Saved timestamp |
| `updated_at` | `timestamptz` | `NOT NULL DEFAULT now()` | Last updated timestamp |

- **Primary Key**: `PRIMARY KEY (user_id, vocabulary_id)` — enforces learner ownership and prevents duplicates.

## 2. New Reversible Migration (`0018`)

- `src/database/migrations/0018_learner_vocabulary_note.up.sql`:
  - `ALTER TABLE learner_vocabulary ADD COLUMN IF NOT EXISTS note text NOT NULL DEFAULT '';`
- `src/database/migrations/0018_learner_vocabulary_note.down.sql`:
  - `ALTER TABLE learner_vocabulary DROP COLUMN IF EXISTS note;`
- No `BEGIN;` or `COMMIT;` statements (managed by the migration runner).

## 3. Validation Rules

- `word` (`lemma`): required after `btrim`, max 200 chars; normalized via `lower(btrim(word))`.
- `partOfSpeech`: required after `btrim` (defaultable only if explicitly provided; max 50 chars).
- `meaningVi`: required non-blank when publishing (`status = 'published'`), max 2000 chars.
- `note`: optional, trimmed, max 2000 chars.
- `context` (when provided): `contextText` non-blank (max 4000 chars), `lessonTitle` non-blank (max 200 chars), `toeicPart` integer 1..7, `sourceType` in `('lesson', 'question', 'teaching')`.

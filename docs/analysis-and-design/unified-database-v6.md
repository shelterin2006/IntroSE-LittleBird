# Unified Database v6 – Implemented Schema (migrations 0010–0017)

> **Project:** Little Bird – Virtual World English Learning Platform
> **Status:** Schema implemented and tested on disposable PostgreSQL 18; backend slices pending · **Date:** 2026-12-01
> **Design source:** `LittleBird_Unified_Database_Architecture_v6.md` (team design, revision 2026-11-29)
> **Related:** [Database decision record](decisions/database-engine-and-migrations.md) · [FG02 data model](../../src/specs/002-fg02-content-management/data-model.md) · [FG04 data model](../../src/specs/004-fg04-lessons-validation/data-model.md)

---

## 1. Scope

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

This change implements the **database layer** of the v6 design: every table, view and constraint
from the roadmap (v6 §11) as forward-only SQL migrations with down files and integration tests.
Existing tables, columns and write contracts are unchanged, except that `lesson_attempts` gains the
`test` kind (0015) and `questions` gains three nullable columns (0016). Migration `0016` fits the
ETS 2024 Tests 1–10 data (§5).

These parts of v6 are **not** in this change. Each one is a separate backend slice:

| v6 item | Still needed |
| :--- | :--- |
| ADR-04 (Fix 04) | Lesson publication compiler that writes teachings into `fg04_lesson_manifests`; codec, validator and phase-aware API projection |
| ADR-03 (Fix 03) | Assessment JSON Schema, form compiler, generation of `assessment_question_refs`, `StartTest` provider and runtime policies |
| ADR-02 service rules | Draft-only teaching CRUD, draft-only lesson delete with placement cleanup, archive flow |
| FG06/FG07 | Placement API and client migration away from the hard-coded `SECTORS` list |

PR #16 (FG05) already uses migration number `0009`. The v6 migrations therefore start at `0010`.
They do not depend on `0009`, so the two PRs can merge in either order. The runner applies any
missing file in name order.

## 2. Migrations

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| File | v6 section | Adds |
| :--- | :--- | :--- |
| `0010_world_placements` | §5 | `game_maps`, `map_locations`, `lesson_placements` |
| `0011_teachings` | §6, §7 | `teachings` (Option A, CASCADE), views `question_classification`, `teaching_classification` |
| `0012_vocabulary_memory` | §8 | `vocabulary_entries`, `teaching_vocabulary`, `vocabulary_contexts`, `learner_vocabulary`, `vocabulary_review_events` |
| `0013_assessment_forms` | §9.4–9.5 | `assessment_forms`, `assessment_manifests`, `assessment_question_refs` |
| `0014_assessment_placements` | §5 | `assessment_placements` |
| `0015_test_attempts` | §8.4, §9.5 | `lesson_attempts.kind` gains `test`, `UNIQUE (id, kind)`, `assessment_attempt_details`, `assessment_score_summaries` |
| `0016_question_difficulty` | data fit (§5) | `question_difficulty_levels` (1–6 scale), nullable `questions.source_number`, `difficulty_level`, `difficulty_status`; `question_classification` gains the difficulty |
| `0017_media_assets` | data fit (§5) | `media_assets` (registry of audio and image files in Cloudflare R2 or local fixtures) and `question_media` (question ↔ file, role, order) |

Every migration only adds tables, views, columns and constraints; none rewrites existing rows. `0015`
swaps one CHECK and adds a unique index on `lesson_attempts`; `0016` adds nullable columns and a
unique index on `questions`. Each takes a brief lock on its table.

```mermaid
erDiagram
    game_maps ||--o{ map_locations : contains
    map_locations ||--o{ lesson_placements : hosts
    lessons ||--o{ lesson_placements : placed_at
    lessons ||--o{ teachings : owns
    lessons ||--o{ questions : owns
    question_difficulty_levels ||--o{ questions : rates
    questions ||--o{ question_media : uses
    media_assets ||--o{ question_media : linked
    teachings ||--o{ teaching_vocabulary : lists
    vocabulary_entries ||--o{ teaching_vocabulary : linked
    vocabulary_entries ||--o{ vocabulary_contexts : occurs_in
    lessons o|--o{ vocabulary_contexts : source
    questions o|--o{ vocabulary_contexts : source
    teachings o|--o{ vocabulary_contexts : source
    users ||--o{ learner_vocabulary : saves
    vocabulary_entries ||--o{ learner_vocabulary : memorized
    learner_vocabulary ||--o{ vocabulary_review_events : reviews
    users ||--o{ assessment_forms : creates
    assessment_forms ||--o| assessment_manifests : publishes
    assessment_forms ||--o{ assessment_question_refs : references
    questions ||--o{ assessment_question_refs : protected_by
    map_locations ||--o{ assessment_placements : hosts
    assessment_forms ||--o{ assessment_placements : placed_at
    lesson_attempts ||--o| assessment_attempt_details : test_metadata
    assessment_manifests ||--o{ assessment_attempt_details : pinned_by
    attempt_results ||--o| assessment_score_summaries : summarized
    assessment_attempt_details ||--o| assessment_score_summaries : test_only
```

## 3. Deletion matrix as implemented

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Reference | Action | Effect |
| :--- | :--- | :--- |
| `teachings.lesson_id → lessons` | CASCADE | A draft lesson deletes its teachings, as with questions (ADR-02) |
| `teaching_vocabulary.teaching_id → teachings` | CASCADE | Removes the link only |
| `teaching_vocabulary.vocabulary_id`, `vocabulary_contexts.vocabulary_id`, `learner_vocabulary.vocabulary_id → vocabulary_entries` | RESTRICT | Canonical words cannot disappear under links, contexts or learner cards |
| `vocabulary_contexts.lesson_id / question_id / teaching_id` | SET NULL | Context row and its title/Part/sentence snapshots survive source deletion |
| `vocabulary_review_events → learner_vocabulary`, `learner_vocabulary.user_id → users` | RESTRICT | Memory history is never cascaded away |
| `lesson_placements.lesson_id`, `lesson_placements.location_id`, `map_locations.map_id` | RESTRICT | Placements must be cleaned up explicitly before deleting an eligible draft lesson |
| `assessment_question_refs.question_id → questions` | RESTRICT | A question used by any draft or published form cannot be deleted, and neither can its lesson |
| `assessment_question_refs.form_id → assessment_forms` | CASCADE | Deleting an eligible draft form removes only its derived refs |
| `assessment_manifests.form_id`, `assessment_placements.*`, `assessment_attempt_details.*`, `assessment_score_summaries.*` | RESTRICT | Published forms, placements and test history are protected |
| `question_media.question_id → questions` | CASCADE | Deleting a draft question removes only its file links |
| `question_media.media_asset_id → media_assets` | RESTRICT | A file record cannot disappear while a question uses it; files in R2 are never deleted through the database |

## 4. Decisions beyond the v6 SQL sketch

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

| Topic | Implemented choice | Reason |
| :--- | :--- | :--- |
| Text lengths | `title varchar(200)`, `body_md varchar(20000)`, word fields `varchar(2000)` | Same bounds as `lessons.title` and `questions.prompt`; v6 left them as `TEXT` |
| Location kind | `training`, `tower`, `portal`, `other`; `training` requires a Part | v6 asks to validate kinds against the UI: Part sectors plus the NEXUS Tower |
| Coordinates | `x`, `y` NOT NULL and finite (rejects NaN/±Infinity) | v6 §4 requires finite, valid coordinates |
| `required_level` | 1–10 on maps, locations, placements and forms | v6 §9.5 range; matches the 10 FG05 levels |
| `normalized_lemma` | Must equal `lower(btrim(...))` | Keeps the uniqueness key `(normalized_lemma, part_of_speech, sense_key)` meaningful |
| Published word | `meaning_vi` must be non-blank | v6: publication requires reviewed educational content |
| SRS fields | `ease_factor` default 2.50, `state` new/learning/review/mastered | Defaults only; `scheduler_version` on each review records the algorithm that the team approves |
| Review idempotency | `vocabulary_review_events.id` is the client event id (primary key) | A retried review conflicts instead of applying twice |
| Test-only details | Generated `attempt_kind = 'test'` plus FK `(attempt_id, attempt_kind) → lesson_attempts (id, kind)` | Enforces in the database that a non-test attempt can never have test metadata and that a test attempt cannot be re-kinded (v6 left this to the service) |
| Score summary | FK to both `attempt_results` and `assessment_attempt_details`; `available` ⇔ score present; TOEIC ranges 10–990, 5–495; only an available estimate may qualify as a full mock | No fabricated scores; summaries exist only for graded test attempts |
| Triggers | None | v6 ADR-01 and §6.7 rule out synchronization and lifecycle triggers |

**Service-enforced rules.** The schema cannot enforce the following cross-row and lifecycle
rules, so the backend slices in §1 must enforce them:

- a placed lesson's Part must equal its training location's Part;
- teachings and questions can be edited only while their lesson is a draft;
- a lesson can be physically deleted only if it was never published;
- a published form and its manifest are immutable, and their identity and version must match;
- `assessment_question_refs` must stay synchronized with the form document;
- every `test` attempt must have exactly one details row;
- review events are append-only.

## 5. Fit to the ETS 2024 Tests 1–10 data

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

Phúc's FullTest-Grade bundle contains ten exports. Each has manifest schema 2.0, 200 questions and
103 groups. The table shows where each new data element is stored.

| Export element | Stored in | Notes |
| :--- | :--- | :--- |
| `questions[].difficulty.level` (1–6) | `questions.difficulty_level` → `question_difficulty_levels` | Source-side difficulty, used for search and assessment selection. The learner-facing 1–10 `level` stays in the FG04 manifest |
| `questions[].difficulty.review_status` | `questions.difficulty_status` | `automatic_estimate` in all 2000 questions; `reviewed` once a person classifies the question |
| `study_guidance.difficulty_scale` | `question_difficulty_levels` rows (seeded by `0016`) | Same scale in all ten tests: Rất dễ … Rất khó, with descriptions |
| `questions[].number` | `questions.source_number`, unique per lesson | Identifies "Test N, question n"; FG02 `position` restarts in every Part lesson |
| Part 6 `blanks[]` and marker `_______[n]` | Marker kept in the passage text; `n` = `questions.source_number` | The marker resolves to exactly one question in its lesson; no extra table |
| `study_guidance.part_tips` (Vietnamese) | `teachings` with kind `tips_tricks`, phase `before`, one per lesson | Identical in all ten tests. Option A stores one copy per Part lesson (10 copies per Part), the accepted cost of lesson-owned teaching |
| `assets[]` of kind `audio` / `picture` (path, MIME, size, SHA-256, source clip times) | `media_assets`: `storage` `r2`, `bucket` `littlebird-staging`, `object_key` `ets2024/<exam>/<path>`, `public_url`, `byte_size`, `sha256`, `duration_ms` (clip end − start), `width`/`height` (read from the PNG) | One row per file; the importer recomputes size and SHA-256 from the file and rejects a mismatch with the manifest |
| Group `asset_refs` (listening, stimulus) | `question_media` with role `audio`, `photo` (Part 1) or `page` (Parts 6–7 source pages) | A shared Part 3/4 audio is one file linked to its three questions |

The `difficulty_status` value says whether a level is an estimate or a reviewed classification.

**Fit check.** A throwaway script loaded all ten tests (70 lessons, 2000 questions) and then applied
`0010`–`0016`. It filled the new columns and teachings from the manifests:

- all 2000 questions received a number and a difficulty, with levels 1–5 in use: 74, 265, 1113, 496
  and 52 questions;
- each lesson received one tips teaching, 70 in total;
- in all 10 Part 6 lessons, the markers matched the questions' `source_number` values exactly.

`server/cmd/importexam` writes all of these: the question number, difficulty and status, one tips
teaching per lesson, the `media_assets` rows and the `question_media` links. The FG04
learner-facing `level` stays per Part. The new flags are
`-media-storage r2 -media-bucket <bucket> -media-key-prefix ets2024/<exam>/`. The URL in
`-media-base` must end with the same key prefix.

**Load result (PostgreSQL 18.7, a copy of the staging state with Test 1 from the first export).**
All ten tests were imported:

| Rows | Count |
| :--- | ---: |
| Published lessons | 70 |
| Questions (each with difficulty and exam number) | 2000 |
| Tips teachings | 70 |
| Media files (540 audio, 330 images, 816 MB) | 870 |
| Question–file links (audio 1000, page 1000, photo 60) | 2060 |

- The 17 sourced explanations were kept.
- No question still points at the old `ets2024-t01-full/` prefix.
- The per-exam SQL bundles generated from that database gave the same counts on a second copy,
  twice. They refuse to run before `0017` is applied or when no administrator exists.

## 6. Verification

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

`src/database/unified_schema_test.go` runs against `TEST_DATABASE_URL` (PostgreSQL 18), each test
in an isolated schema:

| Test | Proves |
| :--- | :--- |
| `TestWorldPlacementConstraints` | Training needs a Part; Part 8, NaN/∞ coordinates, unknown kinds, duplicate slugs/placements and level 11 are rejected; placed lessons and populated maps cannot be deleted; explicit cleanup allows deletion |
| `TestDeletingDraftLessonKeepsVocabularyAndMemory` | ADR-02 end to end: teachings and links cascade; context sources become NULL with snapshots kept; word, card and review survive; the existing question INSERT contract still works; the views return the lesson's Part/skill |
| `TestTeachingAndVocabularyConstraints` | Kind, phase, position and title rules; one card per learner and sense; replayed review id rejected; review of an unsaved word rejected; saved words cannot be deleted |
| `TestAssessmentFormConstraints` | Draft/published lifecycle CHECK; slug and version uniqueness; questions and lessons used by forms protected; published and placed forms protected; deleting a draft form removes only its refs |
| `TestTestAttemptDetails` | `test` kind accepted, unknown kinds rejected; details cannot attach to diagnostic attempts or unpublished forms; test attempts cannot be re-kinded or deleted; score summary rules |
| `TestV6MigrationsUpgradeAndRollBackPopulatedDatabase` | Applies 0010+ on a populated pre-v6 schema without changing existing rows; down files remove every v6 object (tables and question columns) and restore the two-kind CHECK; re-applying succeeds |
| `TestQuestionDifficultyAndSourceNumber` | Existing question INSERTs work without the new columns; difficulty must exist in the scale and always comes with a status; exam number unique per lesson and at most 200; a scale level in use cannot be deleted; the view returns the difficulty |
| `TestMediaAssetsAndQuestionLinks` | One object per bucket key; key, MIME/kind, duration-only-for-audio, paired width/height and SHA-256 format checks; one file per question position; a linked file cannot be deleted; deleting a draft lesson removes links but keeps files |
| `importexam` tests | Source fields, R2 keys and URLs, picture size, audio duration, links and tips from a FullTest-shaped export; difficulty 7 and changed files rejected; URL/key prefix agreement; two runs against PostgreSQL give the same rows |

Results are recorded in the pull request.

## 7. Rollout

Performed by: Tạ Đức Dũng (with Claude) | Reviewed by: | Edited by:

- Staging applies the migrations automatically when `docker/entrypoint.sh` runs `littlebird-migrate`
  on deploy. These migrations do not modify any existing content rows; the new columns are empty
  until the importer writes them.
- v6 does not authorize a production migration. Production follows the normal
  `staging → main` release.
- The `0015` down migration fails while any `test` attempt exists. This is intended: rollback never
  deletes test history.

# Data Model: Generate and Manually Review Teaching Lessons (TASK-79)

**Feature**: [spec.md](spec.md) | **Jira**: [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79)

No new database tables or migrations are required. This feature maps generated lesson packages directly onto the existing FG02/FG04 schema (`0003_content.up.sql`, `0011_teachings.up.sql`, `0005_fg04_attempts.up.sql`).

## Entities

### 1. Teaching Lesson Package (`DraftImport` JSON)

Top-level JSON unit generated per lesson under `src/database/seeds/teaching_lessons/*.json`.

| Field | Type | Required | Validation Rules |
| --- | --- | --- | --- |
| `lesson` | `LessonCreate` | Yes | Valid slug, title, description, `toeicPart` in `{5, 6, 7}`, `skill = "reading"`. |
| `teachings` | `TeachingWrite[]` | Yes (for TASK-79 packages; optional in Go struct for backward compatibility) | At least 2 entries for TASK-79 packages: core teaching (`vocabulary`, `grammar`, or `strategy`) + tips (`tips_tricks`). Positions strictly sequential `1..N`. |
| `questions` | `QuestionWrite[]` | Yes | At least 1 question (5 per TASK-79 package). Positions strictly sequential `1..M`. |

### 2. Lesson (`lessons` table)

| Field | Type | Constraints |
| --- | --- | --- |
| `slug` | `string` | `^[a-z0-9]+(-[a-z0-9]+)*$`, max 100 chars, unique across `lessons`. |
| `title` | `string` | Non-empty after trim, max 200 chars. |
| `description` | `string` | Max 4000 chars. |
| `toeicPart` | `integer` | `5`, `6`, or `7` for Reading teaching lessons. |
| `skill` | `string` | `"reading"` (must match Parts 5–7). |
| `status` | `string` | Starts as `"draft"` on import; transitions to `"published"` only via `content.Service.Publish` after manual review. |

### 3. Teaching Module & Study Tip (`teachings` table)

| Field | Type | Constraints |
| --- | --- | --- |
| `kind` | `string` | One of `vocabulary`, `grammar`, `tips_tricks`, `strategy`, `examples`. |
| `title` | `string` | Non-empty after trim, max 200 chars. |
| `body` (`body_md`) | `string` | Non-empty after trim, max 20000 chars. UTF-8 Vietnamese/English text. |
| `displayPhase` | `string` | One of `before`, `after`, `both` (default `before`). |
| `position` | `integer` | Positive integer `>= 1`, unique per lesson (`UNIQUE (lesson_id, position)`). |

### 4. Practice Question, Options & Answer Key (`questions`, `question_options`, `answer_keys`)

| Field | Type | Constraints |
| --- | --- | --- |
| `position` | `integer` | Sequential `1..M`, unique per lesson. |
| `type` | `string` | `"single_choice"`. |
| `prompt` | `string` | Non-empty, max 20000 chars. Part 5 requires blank (`__`); Parts 6–7 do not require blanks in comprehension prompts. |
| `passage` | `string \| null` | `null` for Part 5; non-empty (max 20000 chars) for Part 6/7 reading passages. |
| `audioUrl` | `null` | Must be `null` for Reading Parts 5–7. |
| `options` | `OptionWrite[4]` | 4 options with unique labels `A`, `B`, `C`, `D` and distinct non-empty trimmed text (max 2000 chars each). |
| `correctOptionLabel` | `string` | Must match one of the question's option labels (`A`–`D`). Stored in `answer_keys`, excluded from learner pre-submission payloads. |
| `explanation` | `string` | Non-empty after trim, max 10000 chars. Explains why the correct option is right; excluded from learner pre-submission payloads. |

## Planned Content Set (3 Packages)

| File | Slug | Focus | TOEIC Part | Teaching Kinds | Questions |
| --- | --- | --- | --- | --- | --- |
| `vocab-office-communication.json` | `s5-vocab-office-communication` | Vocabulary | Part 5 (`reading`) | `vocabulary`, `tips_tricks` | 5 |
| `grammar-verb-tenses-connectors.json` | `s5-grammar-verb-tenses-connectors` | Grammar | Part 5 (`reading`) | `grammar`, `tips_tricks` | 5 |
| `reading-workplace-notices.json` | `s5-reading-workplace-notices` | Reading | Part 7 (`reading`) | `strategy`, `tips_tricks` | 5 |

## Lifecycle & State Transitions

```text
Generated JSON (unreviewed)
   │  python3 scripts/generate_teaching_lessons.py --validate
   ▼
Validated JSON (structure & rules pass)
   │  Manual review & sign-off in docs/test/TASK-79-teaching-lessons-review-checklist.md
   ▼
Reviewed JSON (approved)
   │  go run ./server/cmd/ingest ... < <file>.json
   ▼
Draft Lesson in PostgreSQL (lessons + teachings + questions + options + answer_keys)
   │  content.Service.Publish (via -publish flag or Admin API POST /api/v1/admin/lessons/{id}/publish)
   ▼
Published Lesson + compiled fg04_lesson_manifests (immutable; visible to learners in LessonStudy)
```

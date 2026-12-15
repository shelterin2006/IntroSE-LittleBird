# Interface Contracts: Teaching Lesson Generation & Ingestion (TASK-79)

**Feature**: [spec.md](spec.md) | **Jira**: [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79)

## 1. Python Generator & Validator CLI (`scripts/generate_teaching_lessons.py`)

### Commands

```bash
# Generate the 3 validated teaching lesson packages into src/database/seeds/teaching_lessons/
python3 scripts/generate_teaching_lessons.py --output-dir src/database/seeds/teaching_lessons

# Validate existing JSON packages (e.g., after manual review edits) without overwriting
python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons
```

### Exit Codes & Output

- **Exit `0`**: All packages generated and/or validated with 0 errors. Prints a concise JSON or line summary (slug, part, teaching count, question count).
- **Exit `1`**: One or more validation rules failed. Prints item-level error details (`<file> :: <field>: <reason>`) to `stderr` and writes no invalid output.

### JSON Package Contract (strictly matches `content.DraftImport`)

```json
{
  "lesson": {
    "slug": "s5-vocab-office-communication",
    "title": "TOEIC Part 5 Vocabulary: Office Communication",
    "description": "Core business vocabulary and collocations for TOEIC 650.",
    "toeicPart": 5,
    "skill": "reading"
  },
  "teachings": [
    {
      "kind": "vocabulary",
      "title": "Key Workplace Collocations",
      "body": "...",
      "displayPhase": "before",
      "position": 1
    },
    {
      "kind": "tips_tricks",
      "title": "TOEIC Part 5 Vocabulary Tips",
      "body": "...",
      "displayPhase": "both",
      "position": 2
    }
  ],
  "questions": [
    {
      "position": 1,
      "type": "single_choice",
      "prompt": "The operations manager will ____ the revised schedule before Friday.",
      "passage": null,
      "audioUrl": null,
      "options": [
        { "label": "A", "text": "distribute" },
        { "label": "B", "text": "distribution" },
        { "label": "C", "text": "distributive" },
        { "label": "D", "text": "distributor" }
      ],
      "correctOptionLabel": "A",
      "explanation": "..."
    }
  ]
}
```

## 2. Go Ingestion CLI (`src/server/cmd/ingest`)

### Command

```bash
# From src/
DATABASE_URL="$DATABASE_URL" go run ./server/cmd/ingest \
  -environment development \
  -approved-database littlebird_ingestion_dev \
  -admin-id "<active-admin-uuid>" \
  [-publish] < database/seeds/teaching_lessons/vocab-office-communication.json
```

### Behavior & Security Contract

- **Authorization**: Rejects any `-admin-id` that is not an active `role='admin'` user in `users`.
- **Target Guard**: Rejects non-loopback hosts, non-development/test environments, or unapproved database names.
- **Strict Decoding**: Uses `json.Decoder` with `DisallowUnknownFields()` and 8 MiB payload limit.
- **Atomicity**: Inserts `lessons`, `teachings`, `questions`, `question_options`, and `answer_keys` in a single database transaction.
- **Idempotency**: Re-running with an identical payload for an existing slug returns `created: false` without duplicating rows. Re-running with a mutated payload for an existing slug fails with immutable-content conflict (`ErrImmutable`).
- **Optional Publication (`-publish`)**: Default `false` (imports as `draft`). When `-publish=true`, calls `content.Service.Publish(ctx, lesson.ID)` to compile `fg04_lesson_manifests` and transition `status` to `published`.

### Stdout Response JSON

```json
{
  "lessonId": "00000000-0000-4000-8000-000000000001",
  "slug": "s5-vocab-office-communication",
  "status": "published",
  "created": true,
  "questionCount": 5,
  "teachingCount": 2
}
```

## 3. Learner Delivery Contract (Existing FG04 API — Unchanged)

- `GET /api/v1/lessons/{lessonId}` returns `teachings` (filtered to `displayPhase` in `before`/`both` for Mixed lessons) and `groups` (questions + options only; `correctOptionId` and `explanation` redacted until submission).
- Post-submission grading returns per-question correctness and `explanation` per existing FG04 contract.

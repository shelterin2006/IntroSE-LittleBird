# Research & Design Decisions: Generate and Manually Review Teaching Lessons (TASK-79)

**Feature**: [spec.md](spec.md) | **Jira**: [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79) | **Date**: 2026-12-14

## Decision 1: Offline Python Stdlib Generator & Validator

- **Decision**: Build a zero-dependency Python 3 script at `scripts/generate_teaching_lessons.py` (with companion `unittest` suite at `scripts/test_generate_teaching_lessons.py`) that generates 3 original TOEIC 650-level lesson JSON packages (Vocabulary Part 5, Grammar Part 5, Reading Part 7) into `src/database/seeds/teaching_lessons/` and validates them against all FG02/FG04 rules via `--validate`.
- **Rationale**:
  - Directly fulfills TASK-79's requirement ("Dùng script Python sinh 2–3 đề và teaching tương ứng cho vocabulary, reading, grammar; bổ sung tips phù hợp").
  - Using Python standard library only (`json`, `re`, `pathlib`, `argparse`, `unittest`) avoids adding any unlisted third-party dependencies, honoring `requirements.txt` and Constitution Technology Standards.
  - Separating generation/validation from database import makes manual human review of the JSON files straightforward and allows re-running `--validate` after manual edits.
- **Alternatives considered**:
  - Calling an external LLM API at runtime to generate lessons: rejected because it introduces non-determinism, API key handling risk, and harder manual review before import.
  - Hand-writing raw SQL seed files: rejected because SQL bypasses FG02 Go validation and `fg04_lesson_manifests` compilation (`publication.go`), risking invalid manifests or silent drift from `content.Service`.

## Decision 2: Reuse Existing `teachings` Schema & Extend `content.Service.ImportDraft`

- **Decision**: Keep the existing PostgreSQL schema unchanged (0 new migrations) by storing teaching sections and tips in `teachings` (`0011_teachings.up.sql`, using `kind IN ('vocabulary', 'grammar', 'strategy', 'tips_tricks', 'examples')`, `display_phase IN ('before', 'after', 'both')`), and minimally extend `content.DraftImport` (`src/server/modules/content/import.go`) + `src/server/cmd/ingest/main.go` to accept optional `teachings`, support Reading Parts 5–7 (including `passage` for Parts 6–7), and optionally publish via existing `content.Service.Publish`.
- **Rationale**:
  - `lessons`, `questions`, `question_options`, `answer_keys`, `teachings`, and `fg04_lesson_manifests` already support Mixed lessons (questions + teachings) end-to-end (`0003_content.up.sql`, `0011_teachings.up.sql`, `publication.go`).
  - `content.Service.ImportDraft` already enforces active-admin authorization, advisory locking per slug, transactional writes, and idempotent retries; reusing `writeTeaching` (`teaching.go`) and `Publish` (`service.go` / `publication.go`) guarantees zero duplicated validation logic and automatic `fg04_lesson_manifests` compilation.
  - Keeping `Teachings` optional and preserving Part 5 blank/no-passage rules maintains 100% backward compatibility with existing `import_test.go` callers.
- **Alternatives considered**:
  - Creating a brand-new bulk-import HTTP endpoint: rejected as unnecessary surface area and security scope when `cmd/ingest` + `ImportDraft` already exists and is scoped to isolated admin ingestion.
  - Storing tips in a new database column or table: rejected because `teachings.kind = 'tips_tricks'` is already explicitly supported by `0011_teachings.up.sql` and `teaching.go`.

## Decision 3: Zero Frontend Code Changes (Reuse `LessonStudy.tsx`)

- **Decision**: Reuse `src/client/features/lessons/LessonStudy.tsx` as-is to render imported Mixed lessons (teaching modules, tips, and practice questions).
- **Rationale**:
  - Verified in `src/client/features/lessons/LessonStudy.tsx` (lines 173–180) that `LessonStudy` already maps over `state.lesson.teachings` (rendering title + `whiteSpace: "pre-wrap"` body) followed by `state.lesson.groups` (`QuestionGroup`) and preserves pre-submission answer-key redaction via `delivery/projection.go`.
  - No frontend code or dependency changes are needed unless manual browser verification reveals a rendering defect.
- **Alternatives considered**:
  - Adding a new Markdown renderer dependency for `body_md`: rejected under Ponytail and `requirements.txt` baseline discipline; plain structured text with line breaks renders cleanly with `whiteSpace: "pre-wrap"`.

## Decision 4: Manual Review Checklist Location & Governance

- **Decision**: Record the manual review checklist in `docs/test/TASK-79-teaching-lessons-review-checklist.md` (with `Performed by | Reviewed by | Edited by` attribution headers and PDF export per Constitution Documentation Standards), covering every lesson, teaching block, tip, question, answer key, and explanation before import/publish.
- **Rationale**:
  - Matches Constitution Documentation Standards (`docs/test/` for test/verification records) and directly satisfies TASK-79's acceptance criterion ("có checklist review").
  - Keeps user-testing scope strictly bounded (no additional user-testing round beyond the existing 10 participants).
- **Alternatives considered**:
  - Embedding review checkboxes inside the JSON files: rejected because `cmd/ingest` uses `decoder.DisallowUnknownFields()`, and review records belong in `docs/test/`.

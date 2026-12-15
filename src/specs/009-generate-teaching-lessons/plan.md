# Implementation Plan: Generate and Manually Review Teaching Lessons (TASK-79)

**Branch**: `feat/generate-teaching-lessons` *(to be created from `staging` before implementation)* | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `src/specs/009-generate-teaching-lessons/spec.md` (Jira: [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79))

## Summary

Deliver 3 original, manually reviewed TOEIC 650-level teaching lesson packages covering **vocabulary** (Part 5), **grammar** (Part 5), and **reading** (Part 7)—each pairing structured teaching modules and actionable TOEIC tips with 5 single-choice practice questions, answer keys, and explanations. Reuse the existing `teachings` table (`0011_teachings.up.sql`), `LessonStudy.tsx` frontend renderer, and Go `content.Service` (`ImportDraft` + `Publish`), adding only:
1. A zero-dependency Python 3 generator and validator (`scripts/generate_teaching_lessons.py`) with companion `unittest` suite (`scripts/test_generate_teaching_lessons.py`) producing reviewed JSON packages in `src/database/seeds/teaching_lessons/`.
2. Minimal extension of `content.DraftImport` (`src/server/modules/content/import.go`) and `src/server/cmd/ingest/main.go` to support `teachings`, Reading Parts 5–7 (including `passage`), and optional `-publish` via existing `content.Service.Publish`.
3. A completed manual review checklist at `docs/test/TASK-79-teaching-lessons-review-checklist.md` (and PDF export) verifying content, answers, explanations, and tips prior to import.

## Technical Context

**Language/Version**: Python 3 (stdlib only; local 3.14.10) for offline content generation/validation; Go `1.27` (`go1.27.3` per `requirements.txt`) for ingestion/publication extension; TypeScript `6.0.3` (strict) + React `19.3.1` + Vite `8.3.6` (existing frontend, no code changes planned).

**Primary Dependencies**: Python stdlib (`json`, `re`, `pathlib`, `argparse`, `unittest`); existing Go modules (`pgx/v5`, `littlebird/server/modules/content`, `littlebird/server/shared/db`). Zero new third-party dependencies.

**Storage**: Existing PostgreSQL schema (`lessons`, `questions`, `question_options`, `answer_keys`, `teachings`, `fg04_lesson_manifests`); reviewed JSON packages stored in `src/database/seeds/teaching_lessons/`.

**Testing**: Python `unittest` (`scripts/test_generate_teaching_lessons.py`), Go `go test` (`src/server/modules/content/import_test.go`, `src/server/cmd/ingest/main_test.go`), existing Vitest frontend tests (`src/client/features/lessons/LessonStudy.test.tsx`), and manual review checklist (`docs/test/TASK-79-teaching-lessons-review-checklist.md`).

**Target Platform**: Linux/macOS/Windows developer CLI for generation/validation/ingestion; Desktop web browser (Chrome/Edge/Firefox/Safari, 1280×800 down to 1024px) for learner lesson display.

**Project Type**: Full-stack web application (Go backend + React/Vite frontend) with offline Python content-authoring CLI script.

**Performance Goals**: Offline generation and validation complete in under 2 seconds; lesson display reuses existing FG04 delivery path (proposed targets in Constitution: <500 ms API, <1 s in-app page change).

**Constraints**: Zero new database migrations; zero new external dependencies; strict backward compatibility for existing Part 5 `DraftImport` callers; UTF-8 Vietnamese text integrity; no secrets in scripts, JSON packages, or checklists; no additional user-testing round beyond existing 10 participants.

**Scale/Scope**: 3 complete Mixed lesson packages (Vocabulary Part 5, Grammar Part 5, Reading Part 7), 6 teaching/tips modules, 15 single-choice questions, and 1 complete manual review checklist for Sprint 5 Final Demo (2026-12-18).

## Constitution Check

*Evaluated pre-design (before Phase 0) and re-verified post-design (after Phase 1).*

| Gate | Status | Evidence & Notes |
| --- | --- | --- |
| 1. Scope and ownership | **Satisfied** | Linked to [TASK-79](https://nguyendiepthan.atlassian.net/browse/TASK-79), assigned to Huỳnh Thanh Phúc (`htphuc2413`), reported by Diệp Thân Nguyễn. Maps to FG02 + FG04. Explicitly excludes extra user-testing rounds. |
| 2. Technical decisions | **Satisfied** | Checked `requirements.txt` (`go = 1.27`, React `19.3.1`, TS `6.0.3` strict). Adds zero new application dependencies; Python stdlib script is offline authoring tooling (explicitly requested in TASK-79). |
| 3. Structure and documentation | **Satisfied** | Application code/data under `src/server/` and `src/database/seeds/teaching_lessons/`; offline authoring script under `scripts/`; manual review checklist under `docs/test/TASK-79-teaching-lessons-review-checklist.md` (with attribution headers and PDF export). |
| 4. Validation | **Satisfied** | Every business rule mapped to deterministic companion unit tests: `scripts/test_generate_teaching_lessons.py` (Python validation rules: schema, option count/uniqueness, answer key, teaching kind/phase/order, Part/skill consistency, Vietnamese UTF-8) and `src/server/modules/content/import_test.go` + `src/server/cmd/ingest/main_test.go` (Go import, teachings, Parts 5–7, idempotency, admin auth, publish). Manual review checklist in `docs/test/`. |
| 5. Security and AI accountability | **Satisfied** | Active admin check enforced in `ImportDraft`; loopback/isolated-DB guard enforced in `cmd/ingest`; pre-submission answer keys & explanations redacted by existing FG04 projection; zero secrets in tracked files; AI assistance logged in `AI-LOG-Huynh-Thanh-Phuc.md`. |
| 6. Delivery and review | **Satisfied (execution pending)** | Implementation will run on a dedicated branch from `staging` (`feat/generate-teaching-lessons`), open a PR into `staging` using the PR template, pass local tests + independent review, and verify before release promotion to `main`. |
| 7. Product quality | **Satisfied** | Vietnamese-capable UTF-8 text preserved through JSON → PostgreSQL → `LessonStudy.tsx`; zero layout changes; existing accessibility/rendering verified in browser and `LessonStudy.test.tsx`. |

**Post-Design Re-Check**: All 7 Constitution Check gates remain **Satisfied** after Phase 1 (`data-model.md`, `contracts/teaching-lesson-import.md`, `quickstart.md`). Zero unresolved policy conflicts or complexity violations.

## Project Structure

### Documentation (this feature)

```text
src/specs/009-generate-teaching-lessons/
├── spec.md                              # Feature specification (TASK-79)
├── plan.md                              # This file (/speckit-plan output)
├── research.md                          # Phase 0 design decisions
├── data-model.md                        # Phase 1 entity & validation model
├── quickstart.md                        # Phase 1 runnable validation guide
├── checklists/
│   └── requirements.md                  # Spec quality checklist
├── contracts/
│   └── teaching-lesson-import.md        # CLI, JSON package, and ingest contracts
└── tasks.md                             # Phase 2 output (/speckit-tasks)
```

### Source Code & Content Artifacts (repository root)

```text
scripts/
├── generate_teaching_lessons.py         # Python stdlib generator & validator CLI
└── test_generate_teaching_lessons.py    # Companion unittest suite (business rules)

src/database/seeds/teaching_lessons/
├── vocab-office-communication.json      # Reviewed Vocabulary (Part 5) lesson + teachings + tips
├── grammar-verb-tenses-connectors.json  # Reviewed Grammar (Part 5) lesson + teachings + tips
└── reading-workplace-notices.json       # Reviewed Reading (Part 7) lesson + teachings + tips

src/server/
├── modules/content/
│   ├── import.go                        # Minimal extension: teachings + Reading Parts 5-7
│   └── import_test.go                   # Updated companion unit/integration tests
└── cmd/ingest/
    ├── main.go                          # Optional -publish flag + teachingCount output
    └── main_test.go                     # Updated CLI unit tests

docs/test/
├── TASK-79-teaching-lessons-review-checklist.md   # Manual review checklist & sign-off
└── TASK-79-teaching-lessons-review-checklist.pdf  # Course submission PDF export
```

**Structure Decision**: Reuse the existing `scripts/`, `src/database/seeds/`, `src/server/modules/content/`, `src/server/cmd/ingest/`, and `docs/test/` directories. No new packages, services, migrations, or frontend components are introduced.

## Complexity Tracking

No Constitution violations or complexity exceptions are required.

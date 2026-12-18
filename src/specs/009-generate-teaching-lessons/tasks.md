---
description: "Actionable, dependency-ordered tasks for TASK-79 (Generate and manually review teaching lessons)"
---

# Tasks: Generate and Manually Review Teaching Lessons (TASK-79)

**Input**: Design documents from `src/specs/009-generate-teaching-lessons/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/teaching-lesson-import.md`, `quickstart.md`

**Tests**: Mandatory companion unit tests for all business logic per Constitution Core Principle II (`scripts/test_generate_teaching_lessons.py`, `src/server/modules/content/import_test.go`, `src/server/cmd/ingest/main_test.go`).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (`US1`, `US2`, `US3`)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Prepare task branch from `staging`, output directory, and baseline test verification.

- [X] T001 Create task branch `feat/generate-teaching-lessons` from latest `staging` (never from `main`) and create directory `src/database/seeds/teaching_lessons/`
- [X] T002 Verify existing baseline tests pass before edits (`cd src && go test ./server/modules/content/... ./server/cmd/ingest/...` and `cd src/client && npm test -- features/lessons/LessonStudy.test.tsx`)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Extend existing Go ingestion service and CLI minimally so validated Mixed lessons (Reading Parts 5–7 + `teachings`) can be imported atomically and optionally published.

**⚠️ CRITICAL**: Complete before User Story 3 import/verification (can run in parallel with User Story 1 Python work if desired, but required before end-to-end ingestion).

- [X] T003 Extend `DraftImport` and `Service.ImportDraft` in `src/server/modules/content/import.go` to accept optional `Teachings []TeachingWrite` (`json:"teachings,omitempty"`), allow Reading Parts `5`, `6`, and `7` (`SkillReading`, `ToeicPart >= 5 && ToeicPart <= 7`; retain blank `__` and `Passage == nil` for Part 5; require non-empty trimmed `Passage` <= 20000 chars and allow prompt without `__` for Parts 6–7), validate and insert teachings via existing `writeTeaching` in the same transaction, and compare `teachings` during idempotent retry checks
- [X] T004 Extend `src/server/cmd/ingest/main.go` to add optional `-publish` boolean flag (default `false`, enforcing draft-only import until manual review checklist sign-off is complete) that calls existing `content.Service.Publish(ctx, lesson.ID)` after `ImportDraft` (preserving active-admin check, loopback/isolated-DB guard, and `DisallowUnknownFields()`), and include `teachingCount` in stdout JSON output
- [X] T005 [P] Add companion unit and integration tests for `teachings` import, Reading Parts 5–7 (`passage` validation), idempotency, immutable-conflict rejection, non-admin rejection, and `-publish` behavior in `src/server/modules/content/import_test.go` and `src/server/cmd/ingest/main_test.go`

**Checkpoint**: Go ingestion & publication pipeline supports Mixed Reading Parts 5–7 lessons with `teachings` and passes `go test ./server/modules/content/... ./server/cmd/ingest/...`.

---

## Phase 3: User Story 1 - Generate Validated Teaching & Practice Lesson Packages (Priority: P1) 🎯 MVP

**Goal**: Generate 3 original TOEIC 650 lesson packages (Vocabulary Part 5, Grammar Part 5, Reading Part 7) with paired teaching modules, actionable tips, and 5 single-choice questions each, validated deterministically against all FG02/FG04 rules.

**Independent Test**: Run `python3 -m unittest discover -s scripts -p "test_generate_teaching_lessons.py" -v` and `python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons`; all unit tests pass and all 3 generated JSON packages pass validation with exit code `0`.

### Implementation & Companion Tests for User Story 1

- [X] T006 [P] [US1] Implement Python stdlib validation engine in `scripts/generate_teaching_lessons.py` enforcing all `data-model.md` constraints verbatim: `lesson.slug` (`^[a-z0-9]+(-[a-z0-9]+)*$`, max 100 chars), `lesson.title` (non-empty trimmed, max 200 chars), `lesson.description` (max 4000 chars), `lesson.toeicPart` in `{5, 6, 7}`, `lesson.skill == "reading"`; `teachings` (`>= 2` entries including at least one `tips_tricks`, `kind` in `{'vocabulary','grammar','tips_tricks','strategy','examples'}`, `title` non-empty trimmed max 200 chars, `body` non-empty trimmed max 20000 chars, `displayPhase` in `{'before','after','both'}`, sequential `position` `1..N`); `questions` (`>= 1` entries, `type == "single_choice"`, sequential `position` `1..M`, `prompt` non-empty trimmed max 20000 chars with `__` required for Part 5, `passage` null for Part 5 and non-empty trimmed max 20000 chars for Parts 6–7, `audioUrl` null, 4 options labeled `A`–`D` with distinct non-empty trimmed text max 2000 chars, `correctOptionLabel` in `A`–`D`, `explanation` non-empty trimmed max 10000 chars)
- [X] T007 [P] [US1] Write companion Python `unittest` suite in `scripts/test_generate_teaching_lessons.py` covering valid generation, boundary lengths, UTF-8 Vietnamese diacritics, and rejection cases (missing explanation, duplicate option labels or text, invalid `correctOptionLabel`, invalid teaching `kind`/`displayPhase`, non-sequential positions, Part/skill mismatch, missing `passage` on Part 7, missing `__` on Part 5)
- [X] T008 [US1] Implement deterministic content definitions and CLI (`--output-dir`, `--validate`) in `scripts/generate_teaching_lessons.py` generating 3 original TOEIC 650 packages (`s5-vocab-office-communication` Part 5, `s5-grammar-verb-tenses-connectors` Part 5, `s5-reading-workplace-notices` Part 7; each with core teaching + `tips_tricks` + 5 single-choice questions with Vietnamese/English explanations) into `src/database/seeds/teaching_lessons/`
- [X] T009 [US1] Run `python3 -m unittest discover -s scripts -p "test_generate_teaching_lessons.py" -v`, generate `src/database/seeds/teaching_lessons/vocab-office-communication.json`, `src/database/seeds/teaching_lessons/grammar-verb-tenses-connectors.json`, and `src/database/seeds/teaching_lessons/reading-workplace-notices.json`, and confirm `python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons` exits `0`

**Checkpoint**: User Story 1 complete — 3 validated lesson packages exist and all Python business-rule unit tests pass.

---

## Phase 4: User Story 2 - Manual Content Review & Sign-Off Checklist (Priority: P1)

**Goal**: Manually inspect every generated lesson's teaching content, tips, practice questions, answer keys, and explanations and record full sign-off in a structured review checklist before data import.

**Independent Test**: Review `docs/test/TASK-79-teaching-lessons-review-checklist.md` to confirm 100% of lessons (3), teaching/tips blocks (6), and questions/answers/explanations (15) are checked and signed off, and `--validate` still exits `0` after any edits.

### Implementation for User Story 2

- [X] T010 [US2] Create manual review checklist in `docs/test/TASK-79-teaching-lessons-review-checklist.md` (with `Performed by: | Reviewed by: | Edited by:` headers per Constitution Documentation Standards) covering per-lesson and per-question checks for linguistic accuracy, TOEIC 650 alignment, teaching clarity, tips usefulness, unambiguous answer key, explanation accuracy, and Vietnamese diacritics
- [X] T011 [US2] Manually review all 3 generated packages (`src/database/seeds/teaching_lessons/vocab-office-communication.json`, `src/database/seeds/teaching_lessons/grammar-verb-tenses-connectors.json`, `src/database/seeds/teaching_lessons/reading-workplace-notices.json`), fix any content/answer/explanation/tips issues found, and record all check results, fixes, and final approval in `docs/test/TASK-79-teaching-lessons-review-checklist.md`
- [X] T012 [US2] Re-run `python3 scripts/generate_teaching_lessons.py --validate src/database/seeds/teaching_lessons` after manual edits to confirm 0 validation errors prior to import (final PDF export runs in `T016` after Phase 5 appends learner-display evidence)

**Checkpoint**: User Story 2 complete — all 3 packages are manually reviewed, signed off in `docs/test/TASK-79-teaching-lessons-review-checklist.md`, and pass re-validation.

---

## Phase 5: User Story 3 - Import Approved Lessons & Verify Learner Display (Priority: P2)

**Goal**: Atomically import and publish the 3 reviewed packages into PostgreSQL, confirm idempotency, verify learner rendering in Night City (`Net Café` for Part 5, `Media Tower` for Part 7), and verify security/redaction controls.

**Independent Test**: Import all 3 JSON files with `-publish`, re-run to confirm `"created": false`, open each lesson in `LessonStudy` as a learner to verify teachings, tips, questions, Vietnamese text, and pre-submission answer-key redaction, and confirm non-admin rejection.

### Implementation & Verification for User Story 3

- [X] T013 [US3] Import and publish all 3 approved JSON packages into the local development/ingestion database via `go run ./server/cmd/ingest -environment development -approved-database littlebird_ingestion_dev -admin-id "$ADMIN_USER_ID" -publish` (from `src/`), then re-run once to confirm idempotency (`"created": false`, zero duplicate rows)
- [X] T014 [US3] Start the local API server pointing `DATABASE_URL` to `littlebird_ingestion_dev` and verify learner display in the local web app: confirm `s5-vocab-office-communication` and `s5-grammar-verb-tenses-connectors` appear in Night City **Net Café** (`net-cafe`) and `s5-reading-workplace-notices` appears in Night City **Media Tower** (`media-tower`), open each in `LessonStudy` (`src/client/features/lessons/LessonStudy.tsx`) to verify teaching sections, tips, Vietnamese diacritics, practice questions, and post-submission explanations, and record evidence in `docs/test/TASK-79-teaching-lessons-review-checklist.md`
- [X] T015 [US3] Verify security acceptance checks: confirm `cmd/ingest` rejects a learner (non-admin) UUID without modifying database rows, and confirm `GET /api/v1/lessons/{lessonId}` excludes `correctOptionId` and `explanation` prior to learner submission

**Checkpoint**: All 3 user stories complete and independently verified end-to-end.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final regression checks, AI-LOG evidence, and PR readiness for `staging`.

- [X] T016 [P] Export final `docs/test/TASK-79-teaching-lessons-review-checklist.pdf` matching the completed Markdown checklist, run full regression suite (`python3 -m unittest discover -s scripts -p "test_generate_teaching_lessons.py" -v`, `cd src && go test ./server/modules/content/... ./server/cmd/ingest/...`, `cd src/client && npm test -- features/lessons/LessonStudy.test.tsx`), and verify `git diff` contains zero secrets or unintended files
- [X] T017 Update `AI-LOG-Huynh-Thanh-Phuc.md` with TASK-79 AI assistance evidence and prepare PR targeting `staging` linking Jira `TASK-79` with test output and review checklist evidence

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: Start immediately (`T001` → `T002`).
- **Phase 2 (Foundational — Go Ingest)**: Depends on Phase 1 (`T003` → `T004`, with `T005` in parallel once `T003`–`T004` signatures are fixed). Blocks Phase 5 (US3).
- **Phase 3 (US1 — Python Generator & Validator)**: Depends on Phase 1. Independent of Phase 2 (`T006` and `T007` in parallel → `T008` → `T009`).
- **Phase 4 (US2 — Manual Review & Checklist)**: Depends on `T009` (`T010` → `T011` → `T012`).
- **Phase 5 (US3 — Import & Display Verification)**: Depends on Phase 2 (`T003`–`T005`) AND Phase 4 (`T012`) (`T013` → `T014` → `T015`).
- **Phase 6 (Polish)**: Depends on Phase 5 (`T016` → `T017`).

### Parallel Opportunities

```bash
# After Phase 1, Phase 2 (Go) and Phase 3 (Python) can run concurrently:
# Stream A (Go):    T003 -> T004 -> T005
# Stream B (Python): T006 & T007 [P] -> T008 -> T009
```

## Implementation Strategy

### MVP First (User Story 1 + User Story 2)
1. Complete Phase 1 (Setup) and Phase 3 (US1) → 3 validated JSON lesson packages + passing Python unit tests.
2. Complete Phase 4 (US2) → manually reviewed & signed-off checklist (`docs/test/TASK-79-teaching-lessons-review-checklist.md` + PDF).
3. Complete Phase 2 (Go ingest extension) + Phase 5 (US3) → live DB import, Night City display verification, and security checks.
4. Complete Phase 6 (Polish) → regression suite, AI-LOG, and PR into `staging`.

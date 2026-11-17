---
description: "Task list for FG02 Content Management Foundation"
---

# Tasks: FG02 Content Management Foundation
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Input:** [spec.md](spec.md), [plan.md](plan.md), [data-model.md](data-model.md), [contracts/http.md](contracts/http.md), [quickstart.md](quickstart.md)

**Tests:** Required. The spec defines independent tests per story and the Constitution requires unit tests for business logic, integration tests for persistence, and manual test cases in `docs/test/`.

**Ownership:** All tasks are delivered by Tạ Đức Dũng in SCRUM-33. T025 and T029 stay open because they need FG04 attempts and FG01 sessions; their FG02 side is covered by `TestArchiveWaitsForAttemptStart`, `TestArchiveKeepsExistingAttemptsUsable` and `TestAccessMatrix`.

**Paths:** Go module at `src/` (`src/server/...`), SQL at `src/database/`, admin SPA at `src/client/`, as proposed in [foundation-spec.md](../../../docs/requirements/foundation-spec.md) and [database-engine-and-migrations.md](../../../docs/analysis-and-design/decisions/database-engine-and-migrations.md).

## Format: `[ID] [P?] [Story] Description`
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- **[P]**: can run in parallel (different files, no dependency on an unfinished task).
- **[Story]**: US1 author content, US2 publish valid material, US3 retire content.

## Phase 1: Setup
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- [x] T001 Add local PostgreSQL service in `docker-compose.dev.yml` and placeholders in `.env.example`
- [x] T002 Record database engine, driver and migration proposal in `docs/analysis-and-design/decisions/database-engine-and-migrations.md`
- [x] T003 Initialize Go module `src/go.mod` (go 1.27, toolchain go1.27.3) with `github.com/jackc/pgx/v5`
- [x] T004 [P] Initialize Vite + React + TypeScript (strict) admin app in `src/client/` with baseline versions and React Router

## Phase 2: Foundational (blocks all stories)
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- [x] T005 Content schema migration `src/database/migrations/0003_content.up.sql` / `.down.sql` (lessons, questions, question_options, answer_keys with composite FK); `0002` is reserved for sessions, profiles and onboarding
- [x] T006 Shared users baseline `src/database/migrations/0001_users.up.sql` only if FG01 has not provided it; FG01 owner reviews
- [x] T007 Migration runner `src/server/shared/db/db.go`, embedded files `src/database/embed.go` and `src/server/cmd/migrate/main.go`
- [x] T008 [P] Error envelope, request ID and JSON decoding in `src/server/shared/httpx/`
- [x] T009 [P] Principal, `RequireAdmin` and development-only fixture principal in `src/server/shared/auth/`
- [x] T010 API entry point and route wiring in `src/server/cmd/api/main.go`

## Phase 3: User Story 1 — Author learning content (P1)
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Independent test:** create a draft with a valid question, reload it, edit it, confirm saved values.

- [x] T011 [P] [US1] Field validation for lesson and question writes in `src/server/modules/content/validate.go` with table tests
- [x] T012 [US1] Repository and service for draft lesson/question CRUD in `src/server/modules/content/{repository,service}.go`
- [x] T013 [US1] Handlers for `GET/POST/PATCH/DELETE /api/v1/admin/lessons…` and `/admin/questions/{id}` in `src/server/modules/content/handler.go` using the `chi` router
- [x] T014 [US1] Integration tests: create/reload/edit, duplicate slug 409, duplicate position 409, foreign correct option 422, 401/403 matrix
- [x] T015 [P] [US1] Admin lesson list, lesson form and question form in `src/client/features/content/` with loading/empty/validation/permission/network states that keep unsaved input

## Phase 4: User Story 2 — Publish valid material (P1)
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Independent test:** attempt to publish invalid material, correct it, publish it, inspect it as a learner.

- [x] T016 [US2] Publication validation (nonempty, 3–4 options, one key, explanation, part/skill, Listening audio) in `validate.go` with table tests
- [x] T017 [US2] Transactional publish with row lock in `service.go`; reject with field details and no partial change
- [x] T018 [US2] Key-free public reader and server-only key reader for FG03/FG04 in `src/server/modules/content/reader.go`
- [x] T019 [US2] Tests: every invalid-publication case, published content immutable (409), public JSON contains no key or explanation
- [x] T020 [US2] Publish action and field-level error display in the admin editor

## Phase 5: User Story 3 — Retire content without corrupting history (P2)
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

**Independent test:** start a learner attempt, archive its lesson, confirm the existing attempt can still finish.

- [x] T021 [US3] Archive action with row lock; `LockLessonForAttempt` shares the lock and rejects archived lessons
- [x] T022 [US3] Delete only unreferenced drafts; map referencing foreign-key violations to 409
- [x] T023 [US3] Tests: archive then new start rejected, draft delete 204, published delete 409
- [x] T024 [US3] Archive action and read-only state for published/archived lessons in the admin editor
- [ ] T025 [US3] End-to-end archive with a real FG04 attempt (blocked until FG04 attempt start exists)

## Phase 6: Polish and Evidence
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

- [x] T026 [P] Original sample content seed `src/database/seeds/content_dev.sql`, fixture audio in `src/database/seeds/media/` and source notes in `src/database/seeds/README.md`
- [x] T027 [P] Integration notes for FG03/FG04 in `docs/analysis-and-design/fg02-integration-notes.md`
- [x] T028 Manual test cases and results in `docs/test/fg02-content-management-test-results.md` (API and admin UI) and `docs/test/fg02-database-test-results.md` (schema)
- [x] T030 Schema tests in `src/database/schema_test.go`: idempotent migrations, content constraints, cascade within content and RESTRICT from other modules, seed meets publication rules
- [ ] T029 Replace the development fixture principal with the FG01 session middleware and rerun the access matrix (blocked until FG01 is merged)

## Dependencies
Performed by: Tạ Đức Dũng (AI-assisted draft) | Reviewed by: Pending peer review | Edited by: Tạ Đức Dũng

Setup → Foundational → US1 → US2 → US3 → Polish. T015, T020 and T024 depend on the matching server tasks. T025 depends on FG04; T029 depends on FG01.

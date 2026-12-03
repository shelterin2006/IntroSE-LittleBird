# Tasks: FG09 Vocabulary Notebook (UC-VOC-01)

**Input**: Design documents from `src/specs/006-fg09-vocabulary-notebook/`
**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/vocabulary-api.md](contracts/vocabulary-api.md), [quickstart.md](quickstart.md)

**Tests**: Mandatory per IntroSE-LittleBird Constitution (Core Principle II) and user request — includes Go backend unit/integration tests (`src/server/modules/vocabulary/vocabulary_test.go`) and Vitest frontend tests (`src/client/features/vocabulary/__tests__/vocabulary.test.tsx`).

**Organization**: Tasks are grouped into Foundation (database + shared types/helpers) followed by User Story phases (US1–US4) covering Backend (**T06**) and Frontend (**U03**) so each story is independently implementable and testable.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: Maps to user stories in `spec.md` (`US1`, `US2`, `US3`, `US4`)
- Exact repository-relative file paths are included in every task.

---

## Phase 1: Setup & Database Migration (T06)

**Purpose**: Prepare the additive PostgreSQL migration for personal notes while preserving `0012_vocabulary_memory.up.sql` tables and T07 SRS columns.

- [x] T001 [P] Create forward migration adding `note text NOT NULL DEFAULT ''` to `learner_vocabulary` (`ALTER TABLE ... ADD COLUMN IF NOT EXISTS`, no `BEGIN;`/`COMMIT;`) in `src/database/migrations/0018_learner_vocabulary_note.up.sql`
- [x] T002 [P] Create rollback migration dropping `note` from `learner_vocabulary` (`ALTER TABLE ... DROP COLUMN IF EXISTS`, no `BEGIN;`/`COMMIT;`) in `src/database/migrations/0018_learner_vocabulary_note.down.sql`
- [x] T003 Apply migrations via `go run ./server/cmd/migrate` from `src/` and verify `learner_vocabulary` retains existing SRS columns alongside `note`

---

## Phase 2: Foundational Backend & Frontend Scaffolding (T06 + U03)

**Purpose**: Core types, validation/normalization helpers, auth middleware, and typed API client required before story-specific handlers and UI components.

- [x] T004 [P] Define vocabulary request/response DTOs (`SaveVocabularyInput`, `VocabularyContextInput`, `VocabularyItem`, `VocabularyListResponse`) and domain errors (`ErrNotFound`, `ErrAlreadySaved`, `ValidationError`) in `src/server/modules/vocabulary/types.go`
- [x] T005 [P] Implement pure word normalization (`lower(btrim(word))`) and input validation (`ValidateSaveInput`) in `src/server/modules/vocabulary/service.go`
- [x] T006 Create HTTP handler scaffold with `requireLearner` middleware (`auth.FromContext`, `auth.RoleLearner`), error mapper (`401`/`403`/`404`/`409`/`422`), and route registration stub in `src/server/modules/vocabulary/http.go`
- [x] T007 Wire `vocabulary.NewHandler(pool).Register(api)` under `/api/v1` in `src/server/cmd/api/main.go`
- [x] T008 [P] Define TypeScript interfaces for vocabulary entries, lesson context, save payload, and duplicate conflict response in `src/client/features/vocabulary/types.ts`
- [x] T009 [P] Implement pure client-side validation (`validateSaveVocabularyForm`) and assessment-eligibility guard (`canSaveVocabularyInContext` allowing only practice lessons & post-submission reviews, blocking Placement Test, Zone Trial, and Mock Test) in `src/client/features/vocabulary/validation.ts`
- [x] T010 Create typed Vocabulary API client (`saveVocabulary`, `listVocabulary`, `getVocabularyDetail`, `deleteVocabulary`) using `src/client/shared/api.ts` in `src/client/features/vocabulary/api.ts`

**Checkpoint**: Migration applied, `/api/v1/vocabulary` router mounted, and frontend API client + pure validation helpers ready.

---

## Phase 3: User Story 1 — Save Unfamiliar Vocabulary During Practice or Review (Priority: P1) 🎯 MVP

**Goal**: Learners can save an unfamiliar word/phrase from an eligible practice lesson (`UC-LES-01`) or post-submission attempt review (`UC-LES-03`) with pre-filled lesson context, static Vietnamese meaning, and personal note; duplicates return `409 Conflict` with existing entry details; Save trigger is hidden in restricted assessments.

**Independent Test**: Sign in as a learner, save a word from an eligible practice lesson or review, verify pre-filled context and persistence after F5, verify duplicate save with different casing/spaces returns `409 Conflict`, and verify no Save button appears in Placement Test, Zone Trial, or Mock Test.

### Backend (T06)

- [x] T011 [US1] Implement transactional `Save` method in `src/server/modules/vocabulary/service.go`: normalize word (`lower(btrim(word))`), find or insert canonical `vocabulary_entries` (`status = 'published'`), attach `vocabulary_contexts` when lesson context is provided, and insert into `learner_vocabulary` scoped to `principal.UserID` (returning `ErrAlreadySaved` with existing entry info on `(user_id, vocabulary_id)` conflict)
- [x] T012 [US1] Implement `POST /api/v1/vocabulary` handler in `src/server/modules/vocabulary/http.go` returning `201 Created` on save, `409 Conflict` (`VOCABULARY_ALREADY_SAVED` + existing entry details) on duplicate, and `422` on validation failure
- [x] T013 [US1] Add Go tests for `POST /api/v1/vocabulary` covering valid save with context/note, case & whitespace deduplication (`"  Invoice  "` vs `"invoice"`), `409 Conflict` payload, blank input `422`, and unauthenticated `401` in `src/server/modules/vocabulary/vocabulary_test.go`

### Frontend (U03)

- [x] T014 [US1] Build `SaveVocabularyModal` component pre-filling word, part of speech, static Vietnamese meaning, lesson context (lesson ID, title, TOEIC part, source sentence), and editable personal note, styled with existing tokens (`#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, 10px cut corners) and handling `409 Conflict` gracefully in `src/client/features/vocabulary/SaveVocabularyModal.tsx`
- [x] T015 [US1] Integrate the "Save Word" button and `SaveVocabularyModal` into eligible practice lesson and post-submission attempt review views guarded by `canSaveVocabularyInContext` (ensuring complete absence in Placement Test, Zone Trial, and Mock Test) in `src/client/features/lessons/LessonStudy.tsx` and `src/client/features/lessons/AttemptStudy.tsx`
- [x] T016 [US1] Add Vitest tests covering `SaveVocabularyModal` pre-fill, form validation, `409 Conflict` duplicate feedback, and `canSaveVocabularyInContext` restriction checks in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx`

**Checkpoint**: User Story 1 is independently functional and tested end-to-end.

---

## Phase 4: User Story 2 — Browse and Inspect Personal Vocabulary Notebook (Priority: P1) 🎯 MVP

**Goal**: Learners can open `/vocabulary` to view their saved words (word, part of speech, Vietnamese meaning, personal note, lesson context badge) and inspect full word details (source context sentence and lesson source), persisting accurately after F5.

**Independent Test**: Navigate to `/vocabulary` as a learner with saved words, verify list items and lesson context badges, select an item to view full details, and reload (F5) to verify persistence.

### Backend (T06)

- [x] T017 [US2] Implement `List` (supporting optional `?lesson_id=` and `?q=`, joined with `vocabulary_entries` and latest `vocabulary_contexts`) and `GetByID` queries strictly filtered by `user_id = $1` in `src/server/modules/vocabulary/service.go`
- [x] T018 [US2] Implement `GET /api/v1/vocabulary` and `GET /api/v1/vocabulary/{vocabularyId}` handlers (`404` when missing or owned by another learner) in `src/server/modules/vocabulary/http.go`
- [x] T019 [US2] Add Go tests for `GET /api/v1/vocabulary` (list, `?lesson_id=`, `?q=`) and `GET /api/v1/vocabulary/{vocabularyId}` (detail + cross-user `404` isolation) in `src/server/modules/vocabulary/vocabulary_test.go`

### Frontend (U03)

- [x] T020 [US2] Build `VocabularyNotebookPage` displaying saved word cards (word, part of speech, Vietnamese meaning, personal note, lesson context badge), search/filter bar, and full detail panel/modal (source context sentence, lesson source, IPA/examples) in `src/client/features/vocabulary/VocabularyNotebookPage.tsx`
- [x] T021 [US2] Register `/vocabulary` route under learner `RequireRole` + `AppShell` in `src/client/app.tsx` and add Vocabulary Notebook navigation link in `src/client/features/shell/AppShell.tsx`
- [x] T022 [US2] Add Vitest tests for `VocabularyNotebookPage` list rendering, lesson context badges, and full word detail inspection in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx`

**Checkpoint**: User Stories 1 & 2 together form the core MVP (save, list, inspect, reload-persistent).

---

## Phase 5: User Story 3 — Delete Saved Vocabulary Entry (Priority: P2)

**Goal**: Learners can permanently remove any of their own saved words from their Vocabulary Notebook, persisting after F5 and transitioning cleanly to the Empty state when the last word is deleted.

**Independent Test**: Delete a word from `/vocabulary`, verify it disappears immediately, reload (F5) to confirm persistence, and delete the last word to confirm Empty state transition.

### Backend (T06)

- [x] T023 [US3] Implement `Delete` method executing `DELETE FROM learner_vocabulary WHERE user_id = $1 AND vocabulary_id = $2` (returning `ErrNotFound` when 0 rows affected) in `src/server/modules/vocabulary/service.go`
- [x] T024 [US3] Implement `DELETE /api/v1/vocabulary/{vocabularyId}` handler (`200 OK` or `204 No Content`, `404` if missing or owned by another learner) in `src/server/modules/vocabulary/http.go`
- [x] T025 [US3] Add Go tests for `DELETE /api/v1/vocabulary/{vocabularyId}` covering successful deletion, persistence check, already-deleted `404`, and cross-user `404` denial in `src/server/modules/vocabulary/vocabulary_test.go`

### Frontend (U03)

- [x] T026 [US3] Add delete action with confirmation and error handling (never showing a failed delete as successful) to `VocabularyNotebookPage` in `src/client/features/vocabulary/VocabularyNotebookPage.tsx`
- [x] T027 [US3] Add Vitest tests for the delete flow (confirmation, removal from list, transition to Empty state on last item, and error handling) in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx`

---

## Phase 6: User Story 4 — Resilient UI States & Strict Learner Isolation (Priority: P2)

**Goal**: Ensure explicit Loading, Error (with functional Retry), and Empty (with CTA back to `/learn/map`) states in the UI, and verify zero external AI calls and strict server-side learner ownership.

**Independent Test**: Simulate loading delay, network error + Retry click, zero-item empty state CTA, and cross-learner API requests (`401`/`403`/`404`).

- [x] T028 [US4] Ensure `VocabularyNotebookPage` and `SaveVocabularyModal` implement explicit Loading, Error (with working Retry button), and Empty (with CTA link back to `/learn/map`) states in `src/client/features/vocabulary/VocabularyNotebookPage.tsx` and `src/client/features/vocabulary/SaveVocabularyModal.tsx`
- [x] T029 [P] [US4] Add Vitest tests verifying Loading state, Error state with functional Retry re-fetch, and Empty state CTA navigation in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx`
- [x] T030 [P] [US4] Add Go security/ownership test verifying client-supplied `user_id` payloads are ignored and cross-user read/delete requests return `404` (and unauthenticated return `401`) in `src/server/modules/vocabulary/vocabulary_test.go`

---

## Phase 7: Polish & Verification

**Purpose**: Full verification across Go tests, TypeScript typecheck, Vitest suite, and static-data/security audit.

- [x] T031 Run `go test -v ./server/modules/vocabulary/...` and `go test ./server/...` from `src/` to verify all backend tests pass
- [x] T032 Run `npm run typecheck`, `npm test`, and `npm run build` from `src/client/` to verify frontend TypeScript strictness, Vitest suite, and production bundle
- [x] T033 Verify zero external AI API calls exist in `src/server/modules/vocabulary/` and `src/client/features/vocabulary/`, and execute the F5 persistence & restricted-assessment smoke check from `src/specs/006-fg09-vocabulary-notebook/quickstart.md`

---

## Dependencies & Execution Order

- **Phase 1 (T001–T003)** blocks backend DB operations (T011, T017, T023).
- **Phase 2 (T004–T010)** blocks all user stories; backend (T004–T007) and frontend (T008–T010) scaffolding can run in parallel.
- **US1 (T011–T016)** and **US2 (T017–T022)** can proceed in parallel once Phase 2 completes (recommended order: US1 → US2 → US3 → US4).
- **US3 (T023–T027)** depends on US2's `VocabularyNotebookPage` for UI delete wiring, while backend `DELETE` (T023–T025) can run in parallel with US2 frontend.
- **US4 (T028–T030)** polishes and hardens UI states and ownership checks across all prior stories.
- **Phase 7 (T031–T033)** runs after all stories are complete.

## Implementation Strategy

- **MVP First**: Complete Phase 1 → Phase 2 → US1 (Save) → US2 (Browse & Detail) to deliver a complete, F5-persistent Vocabulary Notebook MVP.
- **Incremental Hardening**: Add US3 (Delete) and US4 (Resilient UI States & Security Verification), then run Phase 7 full verification before opening the PR into `staging`.

---

## Phase 8: Convergence

- [x] T034 Extend `TestPostgresVocabularyPersistenceAndOwnership` in `src/server/modules/vocabulary/vocabulary_test.go` to execute `GET /api/v1/vocabulary` (unfiltered, `?q=`, and `?lesson_id=`) and `GET /api/v1/vocabulary/{vocabularyId}` (owner `200 OK` and cross-user `404`) against live PostgreSQL per plan: Automated Tests (partial)
- [x] T035 Add Vitest component test in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx` verifying `AttemptStudy` renders `Save Word` during an active `lesson` attempt and omits `Save Word` during an active `diagnostic` (Placement Test) attempt per US1/AC1, US1/AC4 (partial)
- [x] T036 Sync the selected word detail (`?selected=<vocabularyId>`) and search query (`?q=`) with URL search params in `src/client/features/vocabulary/VocabularyNotebookPage.tsx` so full page reload (F5) restores both the list and the selected word detail from PostgreSQL per US2/AC3 (partial)
- [x] T037 Add a Delete action with confirmation inside the word detail view (`<aside className="vocab-detail">`) in `src/client/features/vocabulary/VocabularyNotebookPage.tsx` and cover it in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx` per US3/AC1 (partial)


---

# UC-VOC-02 Extension: FG09 Spaced Review (T07 Backend & U04 Frontend)

**Scope**: Adds `UC-VOC-02 — Review Saved Vocabulary` (Backend **T07** + Frontend **U04**) without modifying any completed `UC-VOC-01` tasks (`T001`–`T037`) or breaking existing `UC-VOC-01` behavior.
**Design Inputs**: [spec.md](spec.md) (`US5`–`US7`), [plan.md](plan.md), [srs-rules.md](srs-rules.md), [data-model.md](data-model.md), [contracts/vocabulary-api.md](contracts/vocabulary-api.md).

---

## Phase 9: UC-VOC-02 — SRS Rules & Pure Go Scheduler (T07)

**Goal**: Lock down the deterministic `sm2-v1` spaced-repetition rules and implement pure, zero-AI, unit-tested Go scheduling logic.

**Independent Test**: Run `go test -v -run TestSchedule ./server/modules/vocabulary/...` and verify deterministic outputs for all 4 ratings, repeated reviews, lapses, `ease_factor >= 1.30` floor, `state` transitions, and timestamps.

- [x] T038 [US6] Review and verify the deterministic `sm2-v1` rules specification (initial values, `again`/`hard`/`good`/`easy` transitions, `ease_factor >= 1.30`, `interval_days`, `repetitions`, `lapses`, `due_at`, `mastered` threshold) in `src/specs/006-fg09-vocabulary-notebook/srs-rules.md`
- [x] T039 [US6] Implement pure deterministic SM-2 scheduler (`SchedulerVersion = "sm2-v1"`, `ScheduleReview`, rating validation, `ease_factor` floor `>= 1.30` rounded to 2 decimal places, `state` transitions `new` -> `learning` -> `review` -> `mastered`, deterministic `now` parameter) in `src/server/modules/vocabulary/srs.go`
- [x] T040 [US6] Add Go unit tests covering all 4 ratings (`again`/`hard`/`good`/`easy`), repeated reviews, lapses, `ease_factor` minimum bound (`1.30`), `state` transitions (`new` -> `learning` -> `review` -> `mastered`), invalid rating rejection, and deterministic timestamps in `src/server/modules/vocabulary/srs_test.go`

---

## Phase 10: UC-VOC-02 — Backend Review Queue & Transactional Idempotent Review API (T07)

**Goal**: Expose authenticated learner endpoints for due-card retrieval and transactional, idempotent recall-rating submission backed by PostgreSQL (`learner_vocabulary` + `vocabulary_review_events`).

**Independent Test**: Run `go test -v ./server/modules/vocabulary/...` against PostgreSQL and verify due-queue filtering (due vs future vs soft-deleted), transactional review persistence, idempotent retry on `reviewEventId`, `422` validation, and `401`/`404` ownership/soft-delete enforcement.

- [x] T041 [P] [US5] Define Spaced Review DTOs (`ReviewCard`, `ReviewQueueResponse`, `SubmitReviewInput`, `ReviewResult`, `ReviewEvent`, `ReviewHistoryResponse`) and `ErrReviewEventConflict` in `src/server/modules/vocabulary/types.go`
- [x] T042 [US5] Implement `GetReviewQueue` in `src/server/modules/vocabulary/service.go` returning active (`deleted_at IS NULL`) cards owned by `principal.UserID` where `due_at <= now()` ordered by `due_at ASC`, including personal snapshot fields, current SRS state, `dueCount`, and `totalSavedCount`
- [x] T043 [US6] Implement transactional `SubmitReview` in `src/server/modules/vocabulary/service.go`: validate UUIDs and rating (`422`), lock active `learner_vocabulary` row (`FOR UPDATE`, `deleted_at IS NULL`, `404` if missing/soft-deleted/other user), check idempotency on `vocabulary_review_events.id = reviewEventId` (return stored result for same `(user_id, vocabulary_id)`, `409` on cross-card/user conflict), compute next SRS state via `srs.go`, insert into `vocabulary_review_events`, update `learner_vocabulary`, and commit
- [x] T044 [P] [US7] Implement `ListReviews` in `src/server/modules/vocabulary/service.go` returning `vocabulary_review_events` for the authenticated learner's card ordered by `reviewed_at DESC`
- [x] T045 [US5] Register and implement `GET /api/v1/vocabulary/review-queue`, `POST /api/v1/vocabulary/{vocabularyId}/review`, and `GET /api/v1/vocabulary/{vocabularyId}/reviews` under `requireLearner` (`auth.FromContext`, error mapping for `401`/`403`/`404`/`409`/`422`) in `src/server/modules/vocabulary/http.go`
- [x] T046 [US7] Add Go HTTP and PostgreSQL integration tests in `src/server/modules/vocabulary/vocabulary_test.go` covering due-queue filtering (due vs future vs soft-deleted, `dueCount`, `totalSavedCount`), transactional review submission + `vocabulary_review_events` persistence, idempotency on retried `reviewEventId`, invalid rating/UUID (`422`), soft-deleted card (`404`), and cross-user/unauthenticated denial (`401`/`404`)

---

## Phase 11: UC-VOC-02 — Frontend Spaced Review UI & Vitest Tests (U04)

**Goal**: Surface the live due count and "Start Review" entry point on `/vocabulary` and deliver the interactive `/vocabulary/review` flashcard session with flip, 4 recall ratings, next-schedule feedback, completion summary, empty states, and idempotent retry on save failure.

**Independent Test**: Run `npm test` in `src/client/` and verify due-count banner, card flip, rating submission + next schedule display, next card advance, session completion summary, differentiated empty states, and failed-submit retry reusing the same `reviewEventId`.

- [x] T047 [P] [US5] Add TypeScript review interfaces (`ReviewRating`, `ReviewCard`, `ReviewQueueResponse`, `SubmitReviewInput`, `ReviewResult`) in `src/client/features/vocabulary/types.ts` and extend `src/client/features/vocabulary/api.ts` with `getReviewQueue()` and `submitVocabularyReview(vocabularyId, { reviewEventId, rating })`
- [x] T048 [US5] Update `VocabularyNotebookPage` in `src/client/features/vocabulary/VocabularyNotebookPage.tsx` to display the live due-for-review badge/count and a "Start Review" button linking to `/vocabulary/review` without breaking existing UC-VOC-01 list, detail, search, or delete behavior
- [x] T049 [US6] Build `VocabularyReviewPage` in `src/client/features/vocabulary/VocabularyReviewPage.tsx` and register `/vocabulary/review` under learner `RequireRole` + `AppShell` in `src/client/app.tsx`: flashcard flip (front: word + optional context hiding meaning; back: Vietnamese meaning, IPA, example, personal note, 4 recall buttons `Again`/`Hard`/`Good`/`Easy`, clean fallback when optional fields are missing), per-card `crypto.randomUUID()` `reviewEventId` reused on retry after save failure (error banner + Retry without advancing), next-schedule feedback banner (`intervalDays` / `dueAt`) + advance to next card, session completion summary (total reviewed + rating breakdown + Notebook/Lessons links), Loading state, and differentiated Empty states ("No saved words yet" vs "All caught up for today"), styled with `src/client/styles.css` tokens (`#07060f`, `#0f0e1d`, `#fcee0a`, `#00f0ff`, 10px cut corners)
- [x] T050 [US7] Add Vitest tests in `src/client/features/vocabulary/__tests__/vocabulary.test.tsx` covering due-count banner & Start Review CTA, flashcard flip (hiding/revealing meaning and missing optional fields), rating submission + next-schedule display + card advance, session completion summary, differentiated empty states ("No saved words yet" vs "All caught up for today"), and failed-submit retry reusing the exact same `reviewEventId`

---

## Phase 12: UC-VOC-02 — Full Verification

- [x] T051 Run `go test -v ./server/modules/vocabulary/...` and `go test ./server/...` from `src/` to verify all UC-VOC-01 and UC-VOC-02 backend unit and PostgreSQL integration tests pass
- [x] T052 Run `npm run typecheck`, `npm test`, and `npm run build` from `src/client/` to verify frontend TypeScript strictness, Vitest suite, and production bundle with zero regressions on UC-VOC-01

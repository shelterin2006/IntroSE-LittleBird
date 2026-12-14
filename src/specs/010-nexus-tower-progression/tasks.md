---
description: "Actionable, dependency-ordered tasks for TASK-80 (Minimal NEXUS Tower Progression)"
---

# Tasks: Minimal NEXUS Tower Progression (TASK-80)

**Input**: Design documents from `src/specs/010-nexus-tower-progression/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/tower-api.md`, `quickstart.md`

**Tests**: Mandatory companion unit tests for all business logic per Constitution Core Principle II (`src/server/modules/world/tower_test.go`, `src/client/features/tower/TowerPage.test.tsx`, `DiagnosisPage.test.tsx`, `WorldMap.test.tsx`).

**Commit Discipline (User Requirement)**: Create **1 Conventional Commit after every completed task** on branch `feat/nexus-tower-progression`.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (`US1`, `US2`, `US3`)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create clean task branch from `origin/staging` and verify baseline tests.

- [X] T001 Create task branch `feat/nexus-tower-progression` from latest `origin/staging` (never from `main`) and verify baseline `go test ./server/modules/world/...` and `cd src/client && npm test -- --run features/diagnostic/DiagnosisPage.test.tsx features/world/WorldMap.test.tsx` pass; commit Spec Kit artifacts in `src/specs/010-nexus-tower-progression/`

---

## Phase 2: Foundational (Shared Tower Domain & Level Rule)

**Purpose**: Implement authoritative 3-floor schedule (`Lv 1 / Lv 3 / Lv 5`), shared `levelForEXP` evaluation, and floor status/best-score derivation before HTTP endpoints or UI.

- [X] T002 Implement core Tower types (`TowerState`, `TowerFloor`, `TowerStartResult`), fixed 3-floor schedule (`Floor 1 · Entry Drill` `requiredLevel=1`, `Floor 2 · Mid-Tier Mock` `requiredLevel=3`, `Floor 3 · Tower Trial` `requiredLevel=5`), deterministic floor-to-lesson binding, and pure status/best-score derivation (`"locked" | "available" | "in_progress" | "cleared"`, never downgrading `bestCorrectCount` on lower replay) in `src/server/modules/world/tower.go`
- [X] T003 Add companion unit tests for level-boundary evaluation (`Lv 1..5` vs `1 / 3 / 5`), floor status state machine (`locked`, `available`, `in_progress`, `cleared`), best-score retention on lower replay, and deterministic lesson binding in `src/server/modules/world/tower_test.go`

**Checkpoint**: Pure Tower business logic compiles and passes `go test -v ./server/modules/world/...`.

---

## Phase 3: User Story 2 - Level-Gated Tower Floor Unlocking & Persistent Progress API (Priority: P1) 🎯 MVP

**Goal**: Expose authoritative `GET /api/v1/world/tower` and `POST /api/v1/world/tower/floors/{floor}/start` endpoints reusing `world.Store` (`levelForEXP`, `lesson_exp_awards`, `lesson_attempts`) and `attempts.Service.StartLesson`, enforcing `403 FLOOR_LOCKED` on locked floors and idempotent resume on active attempts.

**Independent Test**: Run `go test -v ./server/modules/world/...` verifying `200 OK` Tower state, `403 FLOOR_LOCKED` when `learner.level < requiredLevel` (zero attempt created), `404 NOT_FOUND` on invalid floor number, `201 Created` on unlocked start, and `200 OK` with `resumed: true` on active-attempt retry.

### Implementation & Companion Tests for User Story 2 & 3 Backend

- [X] T004 [US2] Implement `Store.Tower(ctx, ownerID)` (reading `lesson_exp_awards`, submitted diagnostic scan status, published graded lessons, and owner-scoped `lesson_attempts` in one `RepeatableRead` snapshot) and `Store.StartTowerFloor(ctx, ownerID, floorNum, starter)` (authoritatively rejecting `level < requiredLevel` with `ErrFloorLocked`, resuming active `in_progress` attempt, or delegating to `starter.StartLesson`) in `src/server/modules/world/tower.go`
- [ ] T005 [US2] Register `GET /world/tower` and `POST /world/tower/floors/{floor}/start` (mapping `ErrFloorLocked` to `403 FLOOR_LOCKED` and invalid floor to `404 NOT_FOUND`) in `src/server/modules/world/handler.go` and wire the attempt starter in `src/server/cmd/api/main.go`
- [ ] T006 [US2] Add HTTP handler and live-DB integration tests (locked floor `403 FLOOR_LOCKED`, unlocked start `201`, idempotent resume `200`, invalid floor `404`, unauthenticated `401`) in `src/server/modules/world/tower_test.go`

**Checkpoint**: Backend Tower API is complete, security-enforced, and passes `go test -v ./server/modules/world/... ./server/cmd/api/...`.

---

## Phase 4: User Story 1 & 3 - Tower Climb UI & Post-Scan / Map Transitions (Priority: P1/P2)

**Goal**: Build the minimal `/learn/tower` climb page displaying learner level, 3 ordered floors (`Lv 1 / Lv 3 / Lv 5`), lock/progress states (`Locked · Requires Lv X`, `Available`, `In Progress`, `Cleared · Best X/Y`), and Start/Continue/Review/Replay actions, plus 1-click transitions from `DiagnosisPage` and `WorldMap`.

**Independent Test**: Run `cd src/client && npm test -- --run features/tower/TowerPage.test.tsx features/diagnostic/DiagnosisPage.test.tsx features/world/WorldMap.test.tsx` and `npm run build`; verify post-scan CTA navigates to `/learn/tower`, locked floors are disabled with required level text, and unlocked/in-progress/cleared floors render accurate actions and scores.

### Implementation & Companion Tests for Frontend

- [ ] T007 [P] [US1] Create typed Tower API client (`readTower`, `startTowerFloor`, `TowerState`, `TowerFloor`) in `src/client/features/tower/tower-api.ts`
- [ ] T008 [US1] Implement minimal 3-floor `TowerPage` component (learner level header, scan guidance banner when `!scanComplete`, vertical floor cards with non-color state badges, internal-result disclaimer, Start/Continue/Review/Replay controls, and error/loading states) in `src/client/features/tower/TowerPage.tsx`, register `/learn/tower` in `src/client/app.tsx`, and add minimal styles in `src/client/styles.css`
- [ ] T009 [US1] Add post-scan **Enter NEXUS Tower** transition link in `src/client/features/diagnostic/DiagnosisPage.tsx` and **Enter NEXUS Tower** entry link on the NEXUS Tower card in `src/client/features/world/WorldMap.tsx`
- [ ] T010 [US3] Add companion frontend unit tests covering locked/unlocked/in-progress/cleared floor rendering, `403 FLOOR_LOCKED` error handling, Start/Continue navigation to `/learn/attempts/:id`, and post-scan/map links in `src/client/features/tower/TowerPage.test.tsx`, `src/client/features/diagnostic/DiagnosisPage.test.tsx`, and `src/client/features/world/WorldMap.test.tsx`

**Checkpoint**: Full scan → Tower → unlocked test → persistent progress UI works end-to-end and passes `npm run build` + Vitest.

---

## Phase 5: Polish, Verification & Documentation

**Purpose**: Record manual test evidence (Markdown + PDF with MD022-clean formatting and attribution headers) and run full regression checks before PR.

- [ ] T011 Write manual test cases and verification evidence (with `Performed by: | Reviewed by: | Edited by:` headers and blank lines around headings for `MD022`) in `docs/test/TASK-80-nexus-tower-progression.md` and export `docs/test/TASK-80-nexus-tower-progression.pdf`
- [ ] T012 Run full regression suite (`cd src && go test ./server/modules/world/... ./server/cmd/api/...`, `cd src/client && npm run build && npm test -- --run features/tower/TowerPage.test.tsx features/diagnostic/DiagnosisPage.test.tsx features/world/WorldMap.test.tsx`), verify zero secrets in `git diff`, and mark all tasks complete in `src/specs/010-nexus-tower-progression/tasks.md`

---

## Dependencies & Execution Order

- **Phase 1 (`T001`)** → creates `feat/nexus-tower-progression` from `origin/staging`.
- **Phase 2 (`T002` → `T003`)** → core Tower rules + unit tests.
- **Phase 3 (`T004` → `T005` → `T006`)** → backend DB/HTTP + integration tests.
- **Phase 4 (`T007` → `T008` → `T009` → `T010`)** → frontend API, `TowerPage`, `DiagnosisPage`/`WorldMap` transitions, and companion UI tests.
- **Phase 5 (`T011` → `T012`)** → docs/PDF + final regression verification.
- **Commit Rule**: Every task (`T001`–`T012`) gets its own clean Conventional Commit immediately upon completion.
